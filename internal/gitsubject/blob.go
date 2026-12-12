package gitsubject

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// allowlistedBasePaths are the only documents ReadBlob may fetch from a
// revision. The allowlist is checked before Git runs: trusted-base
// resolution needs exactly these two documents and nothing else.
var allowlistedBasePaths = map[string]struct{}{
	".assurectl/policy.json":   {},
	".assurectl/contract.json": {},
}

// ReadBlob returns the bytes of one allowlisted document at an
// already-resolved object id, using the same trusted executable, sanitized
// environment, and argument-list execution as the subject resolver
// (ADR-0009: no free-form paths, no revision expressions, no shell).
func ReadBlob(ctx context.Context, worktree, revision, path string) ([]byte, error) {
	if _, allowed := allowlistedBasePaths[path]; !allowed {
		return nil, fmt.Errorf("read base blob: path %q is not allowlisted", path)
	}
	if err := validateObjectID(revision); err != nil {
		return nil, fmt.Errorf("read base blob: %w", err)
	}
	data, err := runGit(ctx, worktree, "show", revision+":"+path)
	if err != nil {
		return nil, fmt.Errorf("read base blob %s at %s: %w", path, revision, err)
	}
	return data, nil
}

// worktreeCacheKeep bounds the number of revision checkouts retained in
// a cache directory. Eviction is least-recently-published first and
// never removes an entry with outstanding references (#46).
const worktreeCacheKeep = 32

// worktreeEntry serializes publication per revision within this process
// and counts outstanding users of the entry. The supported deployment
// is one long-lived App process with a process-local cache directory;
// cross-process observers still never see a partial entry because
// publication is a same-filesystem rename of a fully validated staging
// directory.
type worktreeEntry struct {
	mu   sync.Mutex
	refs int
}

var worktreeEntries sync.Map // final worktree path -> *worktreeEntry

func worktreeEntryFor(worktree string) *worktreeEntry {
	entry, _ := worktreeEntries.LoadOrStore(worktree, &worktreeEntry{})
	return entry.(*worktreeEntry)
}

// ReleaseWorktree drops one reference previously taken by a successful
// FetchWorktree. Releasing a path this process never fetched (fixture
// roots, foreign paths) is a no-op, and the count never goes negative.
func ReleaseWorktree(worktree string) {
	value, ok := worktreeEntries.Load(worktree)
	if !ok {
		return
	}
	entry := value.(*worktreeEntry)
	entry.mu.Lock()
	if entry.refs > 0 {
		entry.refs--
	}
	entry.mu.Unlock()
}

// pruneWorktreeCache evicts least-recently published cache entries
// beyond keep, skipping entries that are locked (fetch in flight) or
// referenced (evaluation in flight). Stale staging directories older
// than an hour (from interrupted fetches in this or a previous process)
// are removed best-effort. Errors are ignored: pruning is retention
// hygiene, never a correctness gate.
func pruneWorktreeCache(cacheDir string, keep int) {
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return
	}
	type candidate struct {
		path  string
		mtime time.Time
	}
	var published []candidate
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".staging-") {
			if info, err := entry.Info(); err == nil && time.Since(info.ModTime()) > time.Hour {
				_ = os.RemoveAll(filepath.Join(cacheDir, name))
			}
			continue
		}
		if validateObjectID(name) != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		published = append(published, candidate{path: filepath.Join(cacheDir, name), mtime: info.ModTime()})
	}
	sort.Slice(published, func(i, j int) bool { return published[i].mtime.Before(published[j].mtime) })

	excess := len(published) - keep
	for _, candidate := range published {
		if excess <= 0 {
			break
		}
		value, tracked := worktreeEntries.Load(candidate.path)
		if !tracked {
			if os.RemoveAll(candidate.path) == nil {
				excess--
			}
			continue
		}
		entry := value.(*worktreeEntry)
		if !entry.mu.TryLock() {
			continue // fetch in flight for this revision
		}
		if entry.refs == 0 {
			_ = os.RemoveAll(candidate.path)
			worktreeEntries.Delete(candidate.path)
			excess--
		}
		entry.mu.Unlock()
	}
}

// worktreeMatchesRevision reports whether dir is a complete checkout at
// exactly revision. A directory that merely contains .git (an
// interrupted init) does not match.
func worktreeMatchesRevision(ctx context.Context, dir, revision string) bool {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return false
	}
	out, err := runGit(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == revision
}

// FetchWorktree materializes a worktree at an already-resolved object id by
// fetching it from the configured remote into a managed cache directory —
// the server-side counterpart of ReadBlob for the reference App (ADR-0010).
// The remote comes from App configuration, never from webhook payloads; the
// revision must already be a resolved object id; execution reuses the same
// vetted Git path as the resolver.
//
// Publication is all-or-nothing: the worktree is built in a staging
// directory, verified to be checked out at exactly revision, and only
// then renamed into its cache entry. An interrupted attempt therefore
// leaves no entry behind and never blocks a later retry, and a stale
// partial entry is discarded and rebuilt rather than trusted.
func FetchWorktree(ctx context.Context, remote, revision, cacheDir string) (string, error) {
	if err := validateObjectID(revision); err != nil {
		return "", fmt.Errorf("fetch worktree: %w", err)
	}
	if strings.TrimSpace(remote) == "" || strings.TrimSpace(cacheDir) == "" {
		return "", fmt.Errorf("fetch worktree: remote and cache directory are required")
	}

	worktree := filepath.Join(cacheDir, revision)

	entry := worktreeEntryFor(worktree)
	entry.mu.Lock()
	defer entry.mu.Unlock()

	if worktreeMatchesRevision(ctx, worktree, revision) {
		entry.refs++
		return worktree, nil
	}
	// Drop any partial or stale entry so the rebuild starts clean.
	_ = os.RemoveAll(worktree)

	staging, err := os.MkdirTemp(cacheDir, ".staging-"+revision+"-*")
	if err != nil {
		return "", fmt.Errorf("fetch worktree: create staging directory: %w", err)
	}
	published := false
	defer func() {
		if !published {
			_ = os.RemoveAll(staging)
		}
	}()

	steps := [][]string{
		{"init", "-q", staging},
		{"-C", staging, "remote", "add", "origin", remote},
		{"-C", staging, "fetch", "-q", "origin", revision},
		{"-C", staging, "checkout", "-q", "--detach", "FETCH_HEAD"},
	}
	for _, step := range steps {
		if _, err := runGit(ctx, cacheDir, step...); err != nil {
			return "", fmt.Errorf("fetch worktree: git %s: %w", strings.Join(step, " "), err)
		}
	}
	if !worktreeMatchesRevision(ctx, staging, revision) {
		return "", fmt.Errorf("fetch worktree: staged checkout is not at revision %s", revision)
	}
	if err := os.Rename(staging, worktree); err != nil {
		// A concurrent publisher (another process) may have won the
		// rename; accept its entry only if it validates exactly.
		if worktreeMatchesRevision(ctx, worktree, revision) {
			entry.refs++
			return worktree, nil
		}
		return "", fmt.Errorf("fetch worktree: publish cache entry: %w", err)
	}
	published = true
	entry.refs++
	pruneWorktreeCache(cacheDir, worktreeCacheKeep)
	return worktree, nil
}
