# E22-011 - Add Independent Snapshot-Bound Agent Reviews

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Require two independent review reports for the verified candidate and resolve blockers through
the bounded repair path before offering the human final inspection and publication approval.

## Dependencies

- [E22-006](E22-006-add-claude-cli-adapter.md)
- [E22-010](E22-010-add-validation-snapshots-and-private-diff-preview.md)

## Scope

- two reviewer instances with distinct correctness and architecture/contract/test scopes
- fresh isolated Codex/Claude sessions against identical candidate and requirements
- structured findings/verdicts, blocking readiness policy and report artifacts
- bounded repair/revalidate/rereview cycle and revision invalidation

## Acceptance Criteria

- two stable reviewer slots retain separate fresh sessions even with the same provider/model/effort;
  operator policy may require diversity, but mixed providers are not mandatory for every incident
- both reviewers inspect the same complete source snapshot and intended behavior, without engineer conversation/reasoning or peer verdicts before submitting their own result
- review tools cannot modify candidate/code, publish, access production or retrieve another role session; report authenticity is tied to its job/attempt/provider and snapshot
- required successful checks and both valid reports must be present; any open blocker, missing report, provider failure or malformed verdict prevents readiness
- findings carry severity, concrete location/evidence and actionable reasoning; an automated majority vote cannot override an unresolved blocker
- engineer repairs remain within approval 1 scope/limits; any content change reruns required verification and both snapshot-bound reviews, invalidates approval 2 and generates a new review bundle
- repair budget exhaustion or disagreement needing a scope decision raises human attention; the UI cannot label the change ready while blockers remain
- shared 001 contracts bind each report to its slot selection revision and actual settings; a model/
  effort/provider change reruns only that slot on the same snapshot and invalidates approval 2,
  retaining other matching reports without requiring approval 1 or new checks for unchanged content

## Assumptions

- different providers reduce shared blind spots but do not guarantee correctness; human final inspection remains mandatory
- a read-only preview can exist before review completion, but publication approval is disabled until readiness passes

## Implementation Notes

- workflow services own readiness and repair scheduling; adapters receive independent context bundles and a fixed result schema
- review reports reference snapshot IDs/digests and link to full private artifacts, not only a summary verdict
- retain resolved findings for the human while distinguishing them from active blockers

## Progress Checklist

- [ ] implement independent context assembly and review job admission
- [ ] validate reports, aggregate blockers and gate readiness
- [ ] connect bounded repairs with snapshot invalidation
- [ ] verify mixed-provider review and pass implementation review

## Validation

Planned; no implementation checks have run for this backlog task.

- fake-provider tests prove no cross-session context/peer verdict leakage, identical snapshot inputs and role restrictions
- cases cover valid reports, conflicting/blocking findings, missing/invalid output, provider limit and content mutation
- test same-provider isolated sessions and one-slot selection changes: other reports remain valid,
  approval 1 remains current and approval 2 stays invalid until current slot requirements pass
- end-to-end local fixture repairs a blocker then reruns checks and both reviews; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
