# E22-004 - Add Native Host Runner And Capability Isolation

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Implement a service-owned native host runner that executes scoped jobs without exposing
operator credentials or the main working tree to repository-controlled code.

## Dependencies

- [E22-001](E22-001-define-workflow-contracts-and-project-profiles.md)
- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)

## Scope

- authenticated control-plane/runner job protocol, identity, capability registration and leases
- one explicitly selected host OS and concrete filesystem/process/network isolation mechanism
- separate execution environments for diagnosis, editing, checks and deterministic publication
- workspace ownership, cancellation, timeout, heartbeat and orphan recovery

## Acceptance Criteria

- runner authenticates the coordinator and coordinator authorizes runner identity/capability; cross-project, stale-lease and unregistered-capability jobs cannot execute
- worktrees are created under an owned root without changing or cleaning the operator checkout; path traversal, symlink escapes and unknown working directories are rejected
- read-only diagnosis cannot edit, engineer jobs cannot reach live-log MCP/prod/Git credentials, and repository checks cannot read provider/MCP/Telegram/publisher credentials
- provider credentials used by a CLI are not readable through its shell tools or repository subprocesses; the selected auth/runtime mode must prove this separation before enablement
- coordinator receives no home/keychain/Docker-socket mounts; policy changes proposed by a job do not change its effective permissions
- start acknowledgement, cancellation, process-group termination and lease fencing are durable; uncertain interrupted work requires reconciliation before another attempt
- minimal local runner lifecycle commands support the diagnosis milestone; unsupported host/auth isolation fails visibly instead of running with broader access
- runner liveness, last safe provider/tool event and waiting reason use distinct persisted timestamps;
  missing progress can trigger attention/timeout but is not proof that a reachable model is hung
- stop uses idempotent generations and request/delivery/ack/termination outcomes, with bounded
  graceful cancellation then process-group/child kill; unknown/offline never appears as stopped
- questions execute read-only against frozen context at a safe checkpoint; one worker queues them
  explicitly rather than adding a second writer or injecting input into an active edit session

## Assumptions

- control plane may run in Compose, but native CLI execution remains a separate process/OS permission boundary
- one concurrent job is enough initially; a remote or multi-host fleet is outside this task

## Implementation Notes

- select the concrete first host/isolation mechanism in the architect pass; document a compatibility matrix rather than claiming portability
- spawn allowlisted executable argv directly with explicit cwd/env; use a restricted invocation broker when the supported CLI needs protected credentials
- capability isolation must be enforced by the host runtime and credential broker, not only prompts or CLI tool permission labels

## Progress Checklist

- [ ] select host platform and document concrete isolation boundary
- [ ] implement authenticated job claim, leases and execution envelopes
- [ ] add environment/filesystem/network denial and process cleanup fixtures
- [ ] verify crash/cancel recovery and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- fake-executable tests for argv, env, cwd, output limits, timeout, cancellation and stale attempts
- host integration tests attempt credential reads, unauthorized network access, path escapes and repo-hook execution
- control-plane restart/runner loss tests; task test, task build, task lint
- exercise stale heartbeat vs quiet provider, child-process stop, offline runner and stale results

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
