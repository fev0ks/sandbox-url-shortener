# E22-005 - Add Codex CLI Adapter

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Run supported Codex CLI versions through the provider-neutral job contract with explicit
authentication selection, bounded output and predictable failure handling.

## Dependencies

- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)

## Scope

- Codex executable/version discovery, capability/auth preflight and argv construction
- fresh/resumable session identity, structured job results and safe output collection
- role-scoped tools and supported subscription/API modes that satisfy runner isolation
- adapter-level limits and error classification

## Acceptance Criteria

- preflight reports installed version, supported capabilities and configured auth mode without exposing credentials; missing CLI/login/required MCP blocks only affected jobs
- subscription sign-in is enabled only after the actual version/account/isolation combination passes; API mode requires explicit operator configuration and never becomes an automatic fallback
- launch uses direct argv with fixed trusted options; alert, source and Telegram content are passed only as data
- invocation explicitly supplies the selected snapshot of AGENTS.md/relevant repo docs and approved scope; automatic CLI discovery cannot substitute for the frozen instruction contract
- output/events are size/time bounded and sanitized; malformed/truncated structured results, failed exits and interrupted runs cannot be treated as successful approval or completion
- session IDs are bound to project/role/attempt; reviewers always start fresh and one incident cannot resume another incident session
- permission settings cannot be relaxed by repository config, generated files or model output; unsupported mandatory restrictions fail closed
- preflight separately records public progress, cancellation and image-input support for the actual
  CLI/model; bounded structured events exclude secrets/reasoning and freeze context/snapshot IDs
- supported images reach the actual image mechanism; unsupported input is refused without false
  review claims or provider/billing switches; queued Q&A uses a separate read-only session
- preflight supported exact model/native-effort/auth combinations per account/CLI; map the frozen
  tuple through --model and model_reasoning_effort config, never assume catalog presence grants access
- record requested/resolved/observed settings; disable/restrict fallback/clamping and reject mismatch;
  unobservable mandatory exact settings stay unverified and block enablement/completion
- preserve explicit billing mode, with no silent alias/model/effort downgrade or paid entitlement probe

## Assumptions

- Codex is the first provider for the diagnosis milestone; provider billing depends on selected official auth and account settings
- no live billable call is required for unit/integration tests

## Implementation Notes

- implement an adapter behind the 001 interface; verify current official non-interactive behavior at implementation time: https://learn.chatgpt.com/docs/non-interactive-mode
- reuse official CLI authentication without scraping/copying raw OAuth tokens; do not expose auth stores to check commands
- persist safe provider/session/version metadata and classify unavailable, auth-required, limit-reached, invalid-output and cancelled outcomes

## Progress Checklist

- [ ] record supported CLI/version/auth capability matrix
- [ ] implement invocation, structured parsing and session correlation
- [ ] add fake CLI and auth/output failure fixtures
- [ ] run optional operator-authorized smoke and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- fake CLI tests cover successful structured output, prompt injection as data, invalid JSON/events, output caps, limits and nonzero exit
- runner isolation tests prove auth data is inaccessible to agent shell tools/check commands
- opt-in installed/authenticated CLI smoke only after preflight; task test, task build, task lint
- fake events/images exercise quiet progress, unsupported capabilities, real image binding and stop ack
- test unsupported/stale catalog choices, account denial, effort clamp/model fallback, unobservable
  runtime parameters and immutable-attempt overrides; verify mapping against
  [official settings](https://learn.chatgpt.com/docs/developer-settings) before implementation

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
