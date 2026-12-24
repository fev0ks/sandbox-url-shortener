# E22-010 - Add Validation Snapshots And Private Diff Preview

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Freeze the complete candidate, validate that exact content and provide a private full review
bundle before either human publication approval or push.

## Dependencies

- [E22-009](E22-009-add-approved-fix-workspaces-and-bounded-repair-loop.md)

## Scope

- immutable candidate commit/tree and full artifact manifest with stable digests
- profile-defined check execution in credential-free disposable copies and mutation detection
- authenticated loopback diff/artifact transport with safe text rendering and patch download
- bounded summaries, completeness status, retention and snapshot invalidation

## Acceptance Criteria

- candidate identity captures tracked and new/untracked intended files, deletions, renames, binaries and modes; unknown/unapproved files cause attention rather than omission
- create the final local commit including intended metadata before approval 2; later stages cannot recreate or amend it without a new snapshot
- regression evidence and required profile checks reference the same source snapshot; failing/skipped/missing/truncated/unknown checks never count as success
- checks run without provider/MCP/chat/Git credentials and their filesystem/network effects cannot mutate the approved source; unexpected source mutation is detected and invalidates the candidate
- private endpoint requires authentication on every artifact request, binds loopback by default, authorizes incident/project scope and rejects path traversal/symlink/cross-project access
- render untrusted filenames/diff/output as escaped text; full file list, patch, check reports and later reviewer reports remain available even when Telegram/inline summaries are capped
- artifact manifest explicitly identifies unsupported binary rendering or omitted content; incomplete bundles cannot become publication-ready
- new content invalidates snapshot-bound checks/reviews/approval 2; pending bundles survive restart and cannot be removed by retention

## Assumptions

- local host viewing is the MVP; no mobile/remote/public viewer or PR is required before push
- candidate commit is local only and contains no credentials or prohibited data

## Implementation Notes

- validation services orchestrate runner checks; artifact repository handles bounded immutable storage and checksums
- store source snapshot separately from append-only report artifacts; finalize a versioned complete manifest before approval 2
- use private transport authorization outside Telegram text and avoid embedding reusable credentials in shared URLs

## Progress Checklist

- [ ] implement full snapshot/commit and manifest generation
- [ ] run trusted checks and detect unexpected mutation
- [ ] add authenticated escaped preview/download endpoints
- [ ] verify completeness, invalidation and retention; pass review

## Validation

Planned; no implementation checks have run for this backlog task.

- temporary-repository tests include untracked files, deletion/rename/binary/mode changes and post-check mutation
- HTTP security tests cover auth, cross-project reads, path traversal, active HTML filenames/output and truncated summaries with complete download
- restart/check-failure/retention tests; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
