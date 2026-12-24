# E22-006 - Add Claude CLI Adapter

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Add Claude Code as an independently selectable provider using the same workflow and
capability contracts as Codex, without sharing credentials or assuming billing equivalence.

## Dependencies

- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)

## Scope

- Claude Code CLI version/capability/auth preflight and non-interactive adapter
- role-specific direct argv invocation, structured results, session metadata and bounded output
- explicit subscription/API selection and prevention of unintended paid fallback
- provider-neutral compatibility tests for diagnosis, engineer and reviewer jobs

## Acceptance Criteria

- profile can select Claude for supported roles without changing workflow service code; two providers can review the same frozen snapshot in separate sessions
- invocation explicitly supplies the selected AGENTS.md/repository-doc snapshot and approved scope; do not assume Claude discovers Codex instruction files or allow repo text to expand capabilities
- preflight verifies the actual installed version/account and runtime isolation; unsupported tools/auth modes stay unavailable
- subscription mode rejects conflicting API configuration that would silently change billing; API use is explicit and credentials remain separate from repository commands
- no raw OAuth-token extraction, subscription forwarding through an unofficial API or automatic paid fallback is implemented
- adapter classifies missing CLI, expired auth, usage limit, malformed output, timeout/cancellation and failed exit; these never become approval or a positive review
- fresh reviewer sessions do not inherit engineer transcripts, another provider session or peer verdicts; output caps preserve explicit truncation/errors
- preflight separately records public progress, cancellation and image-input support for the actual
  CLI/model; bounded structured events exclude secrets/reasoning and freeze context/snapshot IDs
- supported images reach the actual image mechanism; unsupported input is refused without false
  review claims or provider/billing switches; queued Q&A uses a separate read-only session
- preflight supported exact model/native-effort/auth combinations per account/CLI; map the frozen
  tuple through --model/--effort without equating effort names with another provider
- record requested/resolved/observed settings; disable/restrict fallback/clamping and reject mismatch;
  unobservable mandatory exact settings stay unverified and block enablement/completion
- preserve explicit billing mode, with no silent alias/model/effort downgrade or paid entitlement probe

## Assumptions

- Claude Code auth and automation capabilities must be revalidated when implementation begins
- mixed-provider review is one required tested acceptance path, not a diversity requirement for
  every incident; two same-provider isolated reviewer slots are allowed unless policy requires otherwise

## Implementation Notes

- verify current official CLI behavior: https://code.claude.com/docs/en/headless and https://code.claude.com/docs/en/authentication
- keep provider-specific parsing and auth decisions inside the adapter; the coordinator sees typed common outcomes
- use the same host capability broker as 004 and fail if the selected invocation cannot protect credentials

## Progress Checklist

- [ ] record supported Claude version/auth/isolation combinations
- [ ] implement provider adapter and safe structured result mapping
- [ ] add fake CLI, auth-conflict and independent-session tests
- [ ] run optional authorized smoke and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- shared adapter contract tests plus Claude-specific fake outputs/exit codes and conflicting auth configuration tests
- verify no credential/env/token text reaches logs, artifacts or repository subprocesses
- opt-in authenticated smoke with explicit billing choice; task test, task build, task lint
- fake events/images exercise quiet progress, unsupported capabilities, real image binding and stop ack
- test unsupported/stale catalog choices, account denial, effort clamp/model fallback, unobservable
  runtime parameters and immutable-attempt overrides; verify mapping against
  [official model configuration](https://code.claude.com/docs/en/model-config) before implementation

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
