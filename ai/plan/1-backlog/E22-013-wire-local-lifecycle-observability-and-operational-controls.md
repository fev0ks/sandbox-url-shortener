# E22-013 - Wire Local Lifecycle, Observability And Operational Controls

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Make the complete coordinator/host-runner workflow operable with explicit resource controls,
private credentials and documented recovery, without coupling it to application availability.

## Dependencies

- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)
- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-012](E22-012-add-approval-gated-git-publisher-and-reconciliation.md)

## Scope

- service-owned Dockerfile/config and Compose control-plane integration; native host runner startup
- Task lifecycle/quality commands, coordinator migrations through runtime/migration workflows
- structured logs/metrics, kill switch, provider/auth readiness and bounded resource policy
- artifact/workspace retention, secret provisioning and operator runbook

## Acceptance Criteria

- coordinator can start/stop/restart independently of shortener and MCP; its mandatory state-store readiness is accurate and provider/MCP outages do not disable replies/private artifact viewing
- host runner setup explicitly selects supported OS/isolation/auth modes; no home/keychain/Docker-socket mount or credential-copy workaround is required
- project/global concurrency, wall time, output/artifact bytes and repair/run budgets are enforced before dispatch; spend limits are used only where supported and never silently trigger a different paid auth mode
- kill switch disables new diagnosis/edit/publish jobs and exposes cancellation/reconciliation status; restarting cannot silently re-enable disabled execution
- logs/metrics include stable project/incident/job/operation/duration fields without tokens, raw payloads or high-cardinality sensitive content
- retention removes only owned expired workspaces/artifacts, preserves pending approvals/publication and documents audit retention plus recoverable orphan handling
- runbook covers CLI login renewal, rate limits, provider selection, optional dependency outage, state restore, approval invalidation and uncertain push
- final Grafana/Telegram integration documents E20 routing and exactly one inbound bot update consumer
- configure heartbeat cadence, provider-progress/stale thresholds and Telegram edit cadence separately;
  expose waiting/delivery delay and local authenticated status/kill when bot delivery is unavailable
- per-project Q&A/media count/byte/pixel/time limits protect the worker and artifact store; runbook
  covers forum audience/permissions, screenshot privacy and supported image-input capability
- cancellation timeout escalates to attention/process termination policy without silent success or
  automatic restart; stopped is shown only after confirmation, with unknown/offline kept distinct

## Assumptions

- minimal bootstrap/runner startup was delivered in 002/004; this task consolidates production of the complete local workflow, not an earlier milestone dependency
- no Kubernetes runner fleet, automatic deploy or hosted public review portal is introduced

## Implementation Notes

- keep images/config/migrations service-owned, orchestration under deploy and quality gates in Taskfile; Makefile remains runtime/migration-oriented
- expose state/control-plane health separately from optional execution capability availability
- provide disabled-by-default publication and explicit profile enablement; choose documented conservative limits rather than claiming a portable dollar cap

## Progress Checklist

- [ ] wire complete local lifecycle and migration/config setup
- [ ] add controls, structured telemetry and secret provisioning
- [ ] implement safe retention/kill switch and recovery visibility
- [ ] validate runbook against local fixtures and pass review

## Validation

Planned; no implementation checks have run for this backlog task.

- local lifecycle smoke covers independent restart, mandatory PostgreSQL failure, unavailable optional provider/MCP and retained artifact viewing
- tests exercise each budget, kill switch, retention protection and secret redaction with fake providers
- verify separate liveness/progress timers, throttled card updates, offline stop and media/Q&A budgets
- task test, task build, task lint; validate Compose config without printing secrets

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
