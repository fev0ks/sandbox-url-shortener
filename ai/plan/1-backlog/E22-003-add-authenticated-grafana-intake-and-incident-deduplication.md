# E22-003 - Add Authenticated Grafana Intake And Incident Deduplication

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Admit trusted Grafana alert events into durable incidents without launching duplicate
investigations or treating arbitrary log text as execution instructions.

## Dependencies

- [E22-001](E22-001-define-workflow-contracts-and-project-profiles.md)
- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)

## Scope

- bounded authenticated HTTP intake with a documented supported Grafana payload/version
- trusted service/environment-to-project routing and firing/resolved handling
- persistent fingerprints, grouping, cooldown and rate/concurrency admission controls
- synthetic event fixtures plus E20 integration contract

## Acceptance Criteria

- unauthenticated, malformed, oversized, unknown-project and ambiguous-service events are rejected before scheduling work
- successful acknowledgement follows durable admission; a lost response/repeated event cannot create another active workflow for the same project/environment/service/rule/error fingerprint
- firing updates retain first/last seen and occurrence evidence; resolved events update state without granting approval, claiming a fix or pushing changes
- grouped payloads are bounded and handled per alert with explicit partial/rejection outcomes; fingerprints distinguish projects and environments
- cooldown/reopen policy is explicit for a recurrence after resolution; retry and restart preserve noise controls
- alert details, links and labels are untrusted data; they cannot choose a repository, command, MCP URL or publication destination
- one real E20 alert can reach the intake when E20 routing is available; development does not depend on completing all E20 work

## Assumptions

- Grafana is the first intake adapter; E20 retains alert evaluation and severity ownership
- only authentication supported by the installed Grafana version is enabled after compatibility verification

## Implementation Notes

- keep HTTP parsing/authentication in transport and admission/deduplication in services; normalize bounded event data into the 001 contract
- persist deduplication decisions alongside job admission; return actionable bounded transport errors
- configure credentials outside checked-in profiles; document rotation and reject events after revocation

## Progress Checklist

- [ ] define supported payload and auth contract with E20
- [ ] implement admission, fingerprinting and cooldown
- [ ] add grouped/replayed/resolved event and outage tests
- [ ] verify synthetic intake and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- HTTP/service tests for success, malformed/auth failures, grouping, spoofed routing, duplicates and firing/resolved ordering
- restart/concurrency tests prove one active investigation; state-store outage must not acknowledge lost work
- opt-in real Grafana contact-point smoke after E20 setup; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
