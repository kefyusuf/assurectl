# Repeat pilot record template (#71)

**Status: NOT RUN.** Copy this document and fill only observed values;
blank fields are not evidence. No credentials, private tunnel URLs,
raw tokens, customer information or private repository data.

| Field | Observed value |
|---|---|
| Operator pseudonym (not first pilot operator) | |
| AssureCTL source SHA; Go/OS | |
| Consumer repo URL; initial main SHA | |
| Guide start UTC | |
| Owner-only prerequisite intervals / elapsed | |
| First useful receipt reference UTC / total elapsed (no subtraction) | |
| First successful check UTC / elapsed | |
| First blocker and required workaround | |
| Assistance requested (what, when, from whom) | |
| Direct cost / CI duration / operator hours | |
| Authority tier observed (not inferred) | |

| Case | PR/head SHA, check URL/ID | Receipt SHA-256 + change-set digest, verdict, decision, authority | Merge attempt/refusal and observed behavior |
|---|---|---|---|
| Passing PR | | | |
| Failing PR | | | |
| Delayed evidence: before upload | | no receipt expected | |
| Delayed evidence: after automatic re-evaluation | | | |

Record rule configuration (required check name, expected App source,
up-to-date branch rule, no bypass, test-only repository). Note whether
the operator followed the guide without undocumented required steps;
list each discrepancy and measured delay.

**Unaided operator explanation:** What does ADVISORY mean here?
Does a green check establish independently trusted workflow provenance?
What happens when evidence is unavailable? What does the check digest
reference establish, and what data is not retained?

**Verdict (Proceed/Pivot/Stop):** not evaluated.
**Rationale against unchanged pilot criteria:** not evaluated.
**Cleanup, redaction and owner review:** not performed.
