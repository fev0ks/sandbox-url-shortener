# E22-012 - Add Approval-Gated Git Publisher And Reconciliation

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Publish exactly the human-approved local Git object to its approved destination, with durable
intent and reconciliation for network failures or crashes around push.

## Dependencies

- [E22-008](E22-008-add-telegram-approvals-and-text-clarification.md)
- [E22-010](E22-010-add-validation-snapshots-and-private-diff-preview.md)
- [E22-011](E22-011-add-independent-snapshot-bound-agent-reviews.md)

## Scope

- approval 2 validation/consumption and isolated non-agent publisher execution
- exact commit/tree/artifact/check/review/profile/remote/branch binding
- new incident branch policy, durable publish intent and expected remote-ref state
- uncertain-outcome reconciliation, conflict detection and notification separation

## Acceptance Criteria

- publisher starts only with current approval 2 from an authorized human, current approval 1, complete checks/reviews and matching exact commit/tree/manifest/profile/remote/branch
- publisher has narrow Git credentials and cannot call an LLM, execute repo hooks/checks or use destinations/options from agent output
- push publishes the already approved object without amendment/recommit, force push, merge, deployment or automatic PR creation; default destination is a fresh incident branch
- persist intent and expected remote-ref state before the external call; use an atomic create-only ref update for the new branch so an existing unknown ref cannot be overwritten
- after timeout/crash, an observed approved OID records success without another push; an absent ref permits only a controlled authorized retry; another OID produces conflict/manual attention
- approval expiry/cancellation blocks unstarted retries; an already performed push is still reconciled and audited accurately even if its acknowledgement was lost
- concurrent callbacks/jobs cannot publish twice, notification failure never republishes, and any candidate/destination change requires fresh matching verification/approval
- invalid credentials, remote outage, changed ref and failed reconciliation retain bounded actionable state without leaking Git secrets
- stop before dispatch blocks publication; stop after dispatch reports pending/unknown until remote
  reconciliation and cannot undo an existing remote commit or authorize automatic resume/retry

## Assumptions

- human approval authorizes publication only; merge/deploy remain separate out-of-scope actions
- profile remote/branch namespaces are operator-owned and no update to an existing shared branch is needed for MVP

## Implementation Notes

- publisher is a capability-scoped execution component of incident-coordinator, separated from provider and repository-code environments
- use a persisted idempotency identity plus remote-ref reconciliation; do not promise exactly-once network delivery
- record success/failure/unknown transitions independently of Telegram delivery; check approved artifact integrity immediately before dispatch

## Progress Checklist

- [ ] implement approval-bound publication intent and scoped publisher
- [ ] add create-only branch/ref conflict enforcement
- [ ] implement uncertain-result reconciliation and cancellation handling
- [ ] verify exact-object publication and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- temporary bare-remote tests cover approved success, no approval, stale artifact/destination, concurrent ref creation and no-force behavior
- fault injection drops push responses and crashes before/after ref update; reconciliation must classify success/absent/conflict correctly
- tests verify notification retry does not republish and no repo hook executes; task test, task build, task lint
- race stop with dispatch/remote success and assert truthful status, reconciliation and no rollback claim

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
