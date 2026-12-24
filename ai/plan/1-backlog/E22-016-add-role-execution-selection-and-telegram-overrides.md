# E22-016 - Add Role Execution Selection And Telegram Overrides

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Let the operator choose provider, exact model and native effort separately for analysis, fixing
and each independent reviewer. Keep execution selection distinct from trusted policy and human
execution approvals, with an immutable selection and truthful runtime metadata for each attempt.

## Dependencies

- [E22-001](E22-001-define-workflow-contracts-and-project-profiles.md)
- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)
- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-005](E22-005-add-codex-cli-adapter.md)
- [E22-006](E22-006-add-claude-cli-adapter.md)
- [E22-008](E22-008-add-telegram-approvals-and-text-clarification.md)

## Scope

- stable analysis/fixing/reviewer slot selections under a frozen policy/profile revision
- defaults, named versioned presets and per-incident overrides with expanded values/provenance
- account/CLI/model/auth-aware option validation and Telegram Agents/Models controls
- requested/resolved/observed metadata, immutable attempt settings and scoped invalidation

## Acceptance Criteria

- map analysis to architect, fixing to engineer and stable reviewer IDs to reviewer instances;
  each tuple pins provider, exact model ID, provider-native effort and already approved auth/billing
  mode, without changing policy, checks, capabilities, budgets or required reviewer count
- resolve defaults -> optional versioned preset -> incident override, storing expanded exact values
  and preset hash; later default/preset changes cannot mutate existing incidents or attempts
- validate combinations against policy and actual CLI/account/auth capabilities; catalog/config
  availability is not entitlement proof and effort labels have no cross-provider equivalence;
  unsupported/incompatible pending selections return a visible error rather than fallback
- record requested selection, resolved launch parameters, observed runtime metadata and nonsecret
  provenance (CLI/auth mode, preset/hash, actor/action/time); disable/restrict silent model fallback
  or effort clamping, reject detected mismatch, and leave unobservable mandatory settings unverified
  with enablement/completion blocked; never invent effective-model/effort confirmation
- menu selects stage -> provider -> supported model -> supported effort and shows current/pending
  values plus exact confirmation/auth mode/invalidation effects; callbacks bind actor, incident,
  slot and revision with atomic stale/concurrent rejection, without granting edit/push/billing rights
- freeze selection per attempt; apply changes only to future attempts, or explicitly stop and wait
  for confirmed termination/reconciliation before replacement; no mid-tool switch or automatic resume
- a reviewer selection change reruns only that slot on the same snapshot, preserves other current
  reports/checks and approval 1, and invalidates approval 2 until every current slot passes; both
  reviewers may use identical settings in separate sessions unless trusted policy requires diversity
- a fixer selection change within the same approved plan does not itself require approval 1;
  changed code invalidates snapshot/checks/reviews/approval 2; a replacement approved analysis plan
  or scope/base/policy/implementation-plan change requires a revised proposal and approval 1 again
- status/reports show pending/requested versus actual provider/model/native effort, including
  unknown; do not switch aliases, downgrade settings, change billing or run billable entitlement
  probes without explicit opt-in; regular authorized execution may establish access

## Assumptions

- project defaults work before this picker; providers expose only capabilities actually verified
- reviewer readiness consumes shared 001 contracts; there is no dependency cycle with 011

## Implementation Notes

- selection services perform policy validation/CAS and invalidation; Telegram remains a transport
  and adapters map native flags/settings without treating UI choices as operator-policy edits
- persist active-attempt versus pending-next-attempt state; retain provenance in review artifacts
  so restarts and preset edits cannot make an old report satisfy a different slot revision
- revalidate native model/effort behavior against [Codex settings](https://learn.chatgpt.com/docs/developer-settings)
  and [Claude model configuration](https://code.claude.com/docs/en/model-config) during implementation

## Progress Checklist

- [ ] implement defaults/preset/override selection resolution and immutable provenance
- [ ] validate capabilities and requested/resolved/observed mismatch outcomes
- [ ] add revision-bound menu/confirmation and stop-before-replacement behavior
- [ ] verify slot-specific invalidation and both review-provider configurations; pass review

## Validation

Planned; no implementation checks have run for this backlog task.

- fake adapter/catalog tests cover unsupported/stale/account-denied combinations, effort caps,
  model fallback, unobservable mandatory parameters, frozen presets and no billing/secret leakage
- service/menu tests cover stale callbacks/CAS, same-provider isolated reviewers, one-slot reruns,
  fixer/source invalidation, plan changes and active-job stop confirmation; task test/build/lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
