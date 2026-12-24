# E22-009 - Add Approved Fix Workspaces And Bounded Repair Loop

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Execute an approved plan in an isolated incident workspace, preserving the operator checkout
and escalating scope changes instead of silently authorizing new work.

## Dependencies

- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-005](E22-005-add-codex-cli-adapter.md)
- [E22-007](E22-007-add-read-only-incident-diagnosis-and-proposal.md)
- [E22-008](E22-008-add-telegram-approvals-and-text-clarification.md)

## Scope

- atomic approval 1 admission and protected base/profile/proposal references
- owned incident worktrees/branches and bounded engineer jobs
- regression reproduction evidence, change limits and controlled repair scheduling
- cancel/restart recovery and workspace retention/cleanup policy

## Acceptance Criteria

- no engineer job starts without a current explicit approval 1 matching project/profile/proposal/base/scope; replay cannot schedule a second independent edit attempt
- engineer receives the approved task and bounded evidence without live-log MCP, production/Git credentials or ability to change its effective policy
- work proceeds in an owned isolated worktree; unrelated operator edits and other project workspaces remain unchanged
- regression reproduction is recorded against the approved base before the fix and against the candidate after it; unavailable reproduction is explicit and blocks readiness unless the operator approves a documented plan revision
- profile-owned path/change-size/iteration/time limits are enforced; new scope, changed base or profile requires a revised proposal and fresh approval 1
- retry/fix cycles have a fixed budget; exhaustion, lost leases, cancellation or ambiguous partial execution produces attention/reconciliation rather than an unbounded loop
- new/deleted/renamed/binary files and executable modes are retained for the later full snapshot; workspace cleanup never deletes pending review/publication evidence

## Assumptions

- local candidate changes remain unpublished; creating a branch/worktree is not permission to push
- regression and check commands come from trusted profile configuration, not agent/log-supplied shell

## Implementation Notes

- workflow services own edit admission and repair policy; runner owns worktree/process execution under 004 capabilities
- store attempt/base/tree references before handing work to subsequent stages; do not reuse an uncertain mutable workspace blindly
- review-driven repairs are connected in 011 and use the same scope/limit checks

## Progress Checklist

- [ ] implement approval-bound workspace/job admission
- [ ] record regression evidence and enforce path/change/repair limits
- [ ] add dirty-checkout, cancellation and interrupted-workspace recovery cases
- [ ] verify no external publication and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- service/fake-runner tests cover approved success, missing/stale approvals, expanded scope, budget exhaustion and replay
- temporary repo tests cover dirty operator checkout, new/deleted/binary changes, cleanup protection and lease loss
- regression fixture fails on base and passes on candidate; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
