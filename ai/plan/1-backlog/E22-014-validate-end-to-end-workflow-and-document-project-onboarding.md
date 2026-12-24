# E22-014 - Validate End-To-End Workflow And Document Project Onboarding

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Prove the supervised workflow and its failure boundaries end to end, then demonstrate that a
second project needs configuration rather than another coordinator implementation.

## Dependencies

- [E22-003](E22-003-add-authenticated-grafana-intake-and-incident-deduplication.md)
- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-005](E22-005-add-codex-cli-adapter.md)
- [E22-006](E22-006-add-claude-cli-adapter.md)
- [E22-007](E22-007-add-read-only-incident-diagnosis-and-proposal.md)
- [E22-008](E22-008-add-telegram-approvals-and-text-clarification.md)
- [E22-009](E22-009-add-approved-fix-workspaces-and-bounded-repair-loop.md)
- [E22-010](E22-010-add-validation-snapshots-and-private-diff-preview.md)
- [E22-011](E22-011-add-independent-snapshot-bound-agent-reviews.md)
- [E22-012](E22-012-add-approval-gated-git-publisher-and-reconciliation.md)
- [E22-013](E22-013-wire-local-lifecycle-observability-and-operational-controls.md)
- [E22-015](E22-015-add-incident-conversation-and-image-evidence.md)
- [E22-016](E22-016-add-role-execution-selection-and-telegram-overrides.md)

## Scope

- deterministic fake-provider/MCP/Telegram scenario harness and temporary Git remotes
- happy path plus denial, replay, crash, isolation, budget and publication-ambiguity scenarios
- real alert routing acceptance and optional installed-provider smoke
- second fixture repository/profile and final operator/project onboarding documentation

## Acceptance Criteria

- synthetic authenticated alert produces evidence/proposal, waits for approval 1, fixes only after approval, passes regression/checks/two reviews, presents complete local bundle, waits for approval 2 and pushes the exact approved object
- no edits occur before approval 1 and no remote update occurs before approval 2; stale/cross-project/unauthorized callbacks and arbitrary clarification text cannot bypass either gate
- scenario matrix covers duplicate/grouped/resolved alerts, mismatched deployed code, insufficient evidence, backend/provider outage, malformed output, usage limits, cancellation and repair exhaustion
- crash/restart tests cover persisted admission, lease loss, approval consumption, snapshot/report mutation and publication before/after remote success with a lost acknowledgement
- independent review contexts remain isolated and any source change invalidates verification/reviews/approval; check subprocesses cannot obtain provider/MCP/chat/Git credentials
- second fixture project uses only another profile/check configuration and demonstrates separate incidents/artifacts/actors/remote destinations without core workflow changes
- at least one real E20 alert-to-coordinator route is verified; optional Codex/Claude live smoke records actual versions/auth modes and requires operator-enabled credentials/billing, without replacing deterministic acceptance tests
- runbook states what is implemented, how to inspect locally, both approval meanings, subscription/API limitations, recovery/cancel/kill-switch behavior and how to onboard another project
- forum cases cover permissions/privacy setup, unknown/deleted topics, cross-topic/actor actions,
  duplicate callbacks and the shared-group audience limitation; status separates stale/offline
  runner, quiet model, human wait/checks/rate limits and delayed Telegram delivery
- questions asked during edits are acknowledged/queued then answered read-only against frozen
  context; scope changes return to approval 1, with no second writer or transcript injection
- photo/image-document cases include valid PNG/JPEG, wrong magic, malicious/oversized images,
  duplicate media/restart, unsupported model input and privacy-safe provider submission
- active-process stop is distinguished from unreachable/unknown runner; test child termination,
  stale generations and publication races without claiming rollback or silently resuming work
- selection cases exercise independent analysis/fixing/reviewer tuples, frozen preset overrides,
  unsupported/account-restricted choices, stale callbacks/CAS, runtime fallback/effort caps and
  mandatory settings that cannot be observed; no silent provider/model/billing substitution
- verify mixed-provider and same-provider isolated review paths, one-slot rerun on unchanged content,
  fixer-change content invalidation and stop-confirmed replacement of an active attempt; selection
  confirmation never supplies either execution approval or mutates trusted policy

## Assumptions

- default tests are offline/fake-provider and do not consume subscription/API usage or send real user notifications
- real integration acceptance is performed only after configured services/credentials are available and must be recorded as executed or explicitly outstanding

## Implementation Notes

- keep harness/assets under the owning service; reuse existing runtime quality conventions instead of inventing a general test platform
- use temporary repos/remotes and controlled process/network faults so publication and replay behavior are observable
- update project memory/operator documentation to reflect actual delivered behavior only when implementation tasks complete

## Progress Checklist

- [ ] implement the acceptance matrix and deterministic fixtures
- [ ] prove both human gates, isolation and all recovery boundaries
- [ ] onboard second fixture project without core changes
- [ ] record real routing/optional provider smoke and finalize runbook/review

## Validation

Planned; no implementation checks have run for this backlog task.

- run deterministic service acceptance, race-sensitive concurrency and bare-remote publication scenarios with no live keys
- include fake forum/status/events/media transport, quiet/stale providers, queued Q&A, cancellation
  and image-capability denial; verify image bytes actually reach the supported provider mechanism
- perform explicit opt-in E20 routing and per-provider smoke; record versions, selected auth mode and results without tokens
- run task test, task build, task lint and verify every E22 acceptance criterion before epic completion

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
