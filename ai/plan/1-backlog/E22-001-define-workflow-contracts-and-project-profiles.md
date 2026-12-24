# E22-001 - Define Workflow Contracts And Project Profiles

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Specify the project-neutral workflow, capability model and version identities before building
transports or execution. Make both human gates explicit and independently enforceable.

## Dependencies

None.

## Scope

- state/transition table, typed job/result envelopes, approval and artifact identity contracts
- versioned trusted profile schema and one URL-shortener example, without credentials
- provider assignment to architect/engineer/reviewer roles and separate reviewer instances
- ownership and protocol boundaries for control plane, runner, notification delivery and publisher

## Acceptance Criteria

- every transition identifies prerequisites, allowed actor, durable effect and invalidation rules; waiting, cancellation, insufficient evidence, failure, conflict and recovery paths are explicit
- approval 1 binds actor, project/profile revision, plan revision, scope and base commit; approval 2 additionally binds exact candidate commit/tree, complete artifact manifest, required checks/reviews, remote and target branch
- profiles identify trusted repo/remote/base, service/environment mapping, deployed-version lookup, allowed MCP endpoints, check argv, providers, actor/chat allowlists and time/output/repair/concurrency limits
- each provider receives the selected versioned repository-instruction snapshot, including AGENTS.md and relevant docs; repository text cannot override operator capability policy or human-approved scope
- profile revisions are immutable for a run; agent changes to policy, runner/auth config or check definitions cannot weaken the current run
- commands and destinations come from operator configuration, never log text or model-proposed shell commands
- contract fixtures cover a second repository profile, unsupported versions, duplicate actions and stale/cross-project approvals
- contracts bind forum chat/topic/card IDs, immutable question/evidence context revisions, attachment
  hashes, public progress events and stop generations; runner heartbeat and model activity differ
- profiles define trusted forum audiences and separate heartbeat/progress/stale thresholds, status
  edit cadence and Q&A/media budgets; topics cannot substitute for group-level access controls
- distinguish frozen policy/profile_revision from execution_selection_revision per analysis/fixing/
  stable reviewer slot; tuple includes provider, exact model ID, native effort and approved auth mode
- define defaults -> versioned expanded preset/hash -> incident override precedence, immutable
  attempts and requested/resolved/observed provenance, without granting policy/billing changes
- approval 1 binds plan/scope/base/policy, not allowed model choice; selection-only reviewer changes
  invalidate that slot/approval 2, while source or plan changes retain stronger existing invalidation

## Assumptions

- E22 is planned functionality; E20 supplies alert rules and E21 supplies read-only investigation tools
- the initial workflow uses one worker and a single explicitly supported native host platform

## Implementation Notes

- keep contracts under services/incident-coordinator and record concrete schemas/transition decisions before dependent tasks enter active
- use typed identifiers/revisions and constant contract keys; separate diagnostic evidence from executable instructions
- record authentication and capability preflight as an enablement requirement, without subscription or billing guarantees

## Progress Checklist

- [ ] write transition, identity and capability tables
- [ ] define and validate profile/job/result schemas
- [ ] add URL-shortener and second-project contract fixtures
- [ ] resolve architect findings and review the contracts

## Validation

Planned; no implementation checks have run for this backlog task.

- schema and service-level tests for valid/invalid profiles and transitions, including cross-project isolation
- manual walkthrough of both human gates, content mutation and uncertain publication against the transition table
- contract cases cover unknown topics, queued questions, unsupported image input and unconfirmed stop
- selection contracts cover unsupported combinations, frozen presets, current reviewer-slot revisions
  and mismatched/unobservable mandatory runtime settings without assuming entitlement from a catalog
- document-link checks and git diff --check for design artifacts

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
