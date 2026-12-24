# E22-002 - Bootstrap Coordinator State And Recovery

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Create the Go control-plane runtime and durable workflow skeleton so restarts cannot forget
approvals, attempts or pending side effects.

## Dependencies

- [E22-001](E22-001-define-workflow-contracts-and-project-profiles.md)

## Scope

- services/incident-coordinator/cmd/incident-coordinator, app wiring, service-owned config and migrations
- PostgreSQL persistence for incidents, profile revisions, proposals, snapshots, approvals, jobs/leases, audit events and notification/publication intents
- bounded private artifact metadata/storage interface and explicit local startup command
- transition concurrency, attempt fencing and restart recovery without external queues

## Acceptance Criteria

- service wiring follows handler -> service -> repository; workflow services can be unit tested with injected repositories, clock and job runner
- migrations and runtime grants affect only coordinator-owned data; application tables are not writable through its state repository
- state updates, durable scheduling intents and audit records are transactionally consistent; repeated requests and concurrent transitions cannot consume one approval twice
- expired leases do not let stale workers mutate authoritative state or publish artifacts as current; restart classifies interrupted jobs before any retry
- notification retry never repeats a completed agent/check/push; unknown external outcomes remain visible for reconciliation
- readiness fails when mandatory PostgreSQL state is unavailable, while optional CLI/MCP outage does not prevent receiving human responses or viewing persisted local artifacts
- artifact paths are outside repositories, bounded and checksum-addressed; interrupted writes never become approved snapshots
- persist forum/topic/status-message IDs, job heartbeat/public-progress timestamps, waiting causes,
  stop generations/ack/termination outcomes, queued questions and attachment/context references
- durable notification intents preserve topic/card edits and delivery delay after restart; repeated
  media/update delivery cannot duplicate evidence jobs or lose an acknowledged stop request
- persist stage-slot selection revisions, expanded preset values/hash and per-attempt requested/
  resolved/observed metadata; actor/action/time and compare-and-set transitions survive restart
- pending overrides never rewrite active attempt/policy; report readiness compares each reviewer
  report to its current slot selection and snapshot before accepting approval 2

## Assumptions

- use the existing PostgreSQL infrastructure with a service-owned schema/role and migration history
- provider jobs remain disabled until a compatible runner and adapter register

## Implementation Notes

- services own transaction boundaries and transition policy; repositories own SQL/scanning and typed persistence errors
- use persisted attempts, fencing tokens and compare-and-set versions; do not promise exactly-once external execution after a crash
- add only minimal local start/stop configuration here so diagnosis can run before final lifecycle task 013

## Progress Checklist

- [ ] bootstrap entrypoint, config and readiness
- [ ] add coordinator schema/repositories and in-memory test doubles
- [ ] implement transactional transitions, durable intents and lease recovery
- [ ] verify concurrent/replayed transitions and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- service unit tests for legal/illegal transitions, transaction failure, replay and cancellation
- PostgreSQL integration tests for migration/grant isolation, concurrent approval consumption and stale leases
- restart tests at scheduling and artifact-write boundaries; task test, task build, task lint
- restart fixtures include pending topic/card updates, stale progress, stop delivery and media refs

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
