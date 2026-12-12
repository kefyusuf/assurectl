package gitsubject

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// commitBaseDocument creates the parent directory before committing, since
// the shared commitFile helper writes single files only.
func commitBaseDocument(t *testing.T, repo, path, body string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(repo, filepath.Dir(filepath.FromSlash(path))), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	return commitFile(t, repo, path, body)
}

func TestReadBlobReturnsBaseDocument(t *testing.T) {
	repo := newTestRepository(t)
	policyBody := `{"schema_version": "assurectl/policy/v0", "requirements": []}`
	commit := commitBaseDocument(t, repo, ".assurectl/policy.json", policyBody)

	data, err := ReadBlob(context.Background(), repo, commit, ".assurectl/policy.json")
	if err != nil {
		t.Fatalf("ReadBlob() error = %v", err)
	}
	if string(data) != policyBody {
		t.Fatalf("ReadBlob() = %q, want %q", data, policyBody)
	}
}

func TestReadBlobRejectsDisallowedPaths(t *testing.T) {
	repo := newTestRepository(t)
	commit := commitBaseDocument(t, repo, ".assurectl/policy.json", "{}")

	for _, path := range []string{
		".assurectl/other.json",
		"other/policy.json",
		"../outside.json",
		"/abs/policy.json",
		`.assurectl\policy.json`,
		".assurectl/policy.json ",
		"",
	} {
		if _, err := ReadBlob(context.Background(), repo, commit, path); err == nil {
			t.Fatalf("ReadBlob() accepted path %q", path)
		}
	}
}

func TestReadBlobRequiresResolvedRevision(t *testing.T) {
	repo := newTestRepository(t)
	commitBaseDocument(t, repo, ".assurectl/policy.json", "{}")

	for _, revision := range []string{"HEAD", "HEAD~1", "main", "abc", ""} {
		if _, err := ReadBlob(context.Background(), repo, revision, ".assurectl/policy.json"); err == nil {
			t.Fatalf("ReadBlob() accepted unresolved revision %q", revision)
		}
	}
}

func TestReadBlobErrorsOnMissingBlob(t *testing.T) {
	repo := newTestRepository(t)
	commit := commitBaseDocument(t, repo, ".assurectl/contract.json", "{}")

	// The revision exists but carries no policy document.
	if _, err := ReadBlob(context.Background(), repo, commit, ".assurectl/policy.json"); err == nil {
		t.Fatalf("ReadBlob() accepted a missing blob")
	} else if !strings.Contains(err.Error(), ".assurectl/policy.json") {
		t.Fatalf("error should name the path: %v", err)
	}
}

func TestFetchWorktreePublishesExactRevision(t *testing.T) {
	repo := newTestRepository(t)
	source := commitBaseDocument(t, repo, ".assurectl/policy.json", "{}")
	cache := t.TempDir()

	worktree, err := FetchWorktree(context.Background(), repo, source, cache)
	if err != nil {
		t.Fatalf("FetchWorktree() error = %v", err)
	}
	if filepath.Base(worktree) != source {
		t.Fatalf("worktree = %q, want cache entry named by revision", worktree)
	}
	if got := strings.TrimSpace(runTestGit(t, worktree, "rev-parse", "HEAD")); got != source {
		t.Fatalf("HEAD = %q, want %q", got, source)
	}
	if _, err := os.Stat(filepath.Join(worktree, ".assurectl", "policy.json")); err != nil {
		t.Fatalf("checked-out document missing: %v", err)
	}

	// A second call is a validated cache hit at the same path.
	again, err := FetchWorktree(context.Background(), repo, source, cache)
	if err != nil || again != worktree {
		t.Fatalf("cache hit = %q, %v; want %q", again, err, worktree)
	}
}

// TestFetchWorktreeRecoversAfterInterruptedFetch proves a failed attempt
// (remote unavailable) does not poison the cache: a retry with the
// remote available returns a worktree checked out at the exact revision.
// It also proves a pre-existing partial entry (a directory holding only
// .git, as an interrupted init would leave) is rebuilt, not trusted.
func TestFetchWorktreeRecoversAfterInterruptedFetch(t *testing.T) {
	repo := newTestRepository(t)
	source := commitBaseDocument(t, repo, ".assurectl/policy.json", "{}")
	cache := t.TempDir()
	missingRemote := filepath.Join(t.TempDir(), "does-not-exist")

	if _, err := FetchWorktree(context.Background(), missingRemote, source, cache); err == nil {
		t.Fatal("FetchWorktree() accepted an unavailable remote")
	}
	// No partial entry may be published for the failed attempt.
	if _, err := os.Stat(filepath.Join(cache, source)); !os.IsNotExist(err) {
		t.Fatalf("failed attempt left a cache entry (stat err = %v)", err)
	}

	worktree, err := FetchWorktree(context.Background(), repo, source, cache)
	if err != nil {
		t.Fatalf("retry after interruption error = %v", err)
	}
	if got := strings.TrimSpace(runTestGit(t, worktree, "rev-parse", "HEAD")); got != source {
		t.Fatalf("retry HEAD = %q, want %q", got, source)
	}

	// Poison the entry the way an interrupted init would: keep only an
	// empty .git directory. The next call must rebuild, not return it.
	poison := filepath.Join(cache, source)
	if err := os.RemoveAll(poison); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(poison, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	rebuilt, err := FetchWorktree(context.Background(), repo, source, cache)
	if err != nil {
		t.Fatalf("rebuild over partial entry error = %v", err)
	}
	if got := strings.TrimSpace(runTestGit(t, rebuilt, "rev-parse", "HEAD")); got != source {
		t.Fatalf("rebuilt HEAD = %q, want %q", got, source)
	}
}

// TestFetchWorktreeConcurrentAttemptsConverge proves simultaneous
// attempts for the same revision all observe a complete, exact-revision
// worktree (never partially prepared state).
func TestFetchWorktreeConcurrentAttemptsConverge(t *testing.T) {
	repo := newTestRepository(t)
	source := commitBaseDocument(t, repo, ".assurectl/policy.json", "{}")
	cache := t.TempDir()

	var wg sync.WaitGroup
	errs := make(chan error, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			worktree, err := FetchWorktree(context.Background(), repo, source, cache)
			if err != nil {
				errs <- err
				return
			}
			out, err := runGit(context.Background(), worktree, "rev-parse", "HEAD")
			if err != nil {
				errs <- err
				return
			}
			if got := strings.TrimSpace(string(out)); got != source {
				errs <- &fetchHeadMismatchError{got, source}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}

// TestPruneWorktreeCacheEvictsOldestUnreferenced proves bounded cache
// retention: beyond the keep limit, least-recently published entries go
// first, and an entry still referenced by a running fetch/evaluation is
// never evicted (#46).
func TestPruneWorktreeCacheEvictsOldestUnreferenced(t *testing.T) {
	cache := t.TempDir()
	names := make([]string, 5)
	for i := range names {
		names[i] = strings.Repeat("a", 39) + string(rune('0'+i))
		dir := filepath.Join(cache, names[i])
		if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		published := time.Now().Add(-time.Duration(len(names)-i) * time.Hour)
		if err := os.Chtimes(dir, published, published); err != nil {
			t.Fatal(err)
		}
	}

	pruneWorktreeCache(cache, 2)
	for i, name := range names {
		_, err := os.Stat(filepath.Join(cache, name))
		if i < 3 && !os.IsNotExist(err) {
			t.Fatalf("oldest entry %s survived prune (err=%v)", name, err)
		}
		if i >= 3 && err != nil {
			t.Fatalf("newest entry %s wrongly evicted: %v", name, err)
		}
	}

	// A referenced entry survives even when it is the oldest and the
	// cache is over the limit.
	referenced := filepath.Join(cache, names[0])
	if err := os.MkdirAll(filepath.Join(referenced, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	entry := worktreeEntryFor(referenced)
	entry.mu.Lock()
	entry.refs = 1
	entry.mu.Unlock()
	pruneWorktreeCache(cache, 1)
	if _, err := os.Stat(referenced); err != nil {
		t.Fatalf("referenced entry evicted: %v", err)
	}
	ReleaseWorktree(referenced)
	ReleaseWorktree(referenced) // double release must not go negative or panic
}

type fetchHeadMismatchError struct{ got, want string }

func (e *fetchHeadMismatchError) Error() string {
	return "HEAD = " + e.got + ", want " + e.want
}

func TestReadBlobWorksFromNestedWorktree(t *testing.T) {
	repo := newTestRepository(t)
	policyBody := `{"schema_version": "assurectl/policy/v0", "requirements": []}`
	commit := commitBaseDocument(t, repo, ".assurectl/policy.json", policyBody)

	nested := filepath.Join(repo, "nested", "directory")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir nested worktree: %v", err)
	}
	data, err := ReadBlob(context.Background(), nested, commit, ".assurectl/policy.json")
	if err != nil {
		t.Fatalf("ReadBlob() error = %v", err)
	}
	if string(data) != policyBody {
		t.Fatalf("ReadBlob() = %q", data)
	}
}
