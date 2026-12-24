# E22-007 - Add Read-Only Incident Diagnosis And Proposal

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Turn an admitted incident into a bounded investigation report and versioned proposal while
retaining the existing MCP read-only boundary.

## Dependencies

- [E22-003](E22-003-add-authenticated-grafana-intake-and-incident-deduplication.md)
- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-005](E22-005-add-codex-cli-adapter.md)

## Scope

- read-only job orchestration using approved MCP tools and service-to-code mappings
- running-version/deployed-commit correlation and bounded log/request/trace evidence
- facts, hypotheses, uncertainty, remediation scope and proposed verification
- immutable proposal revisions, insufficient-evidence and infrastructure-cause outcomes

## Acceptance Criteria

- investigator can use existing discovery/error/request/trace tools only at configured endpoints and cannot edit source, publish or call tools with external side effects
- report identifies environment/service, observed time window, sample/truncation limits, request/trace references and the source/deployed commit relationship
- missing or ambiguous deployed-version mapping is explicit and blocks an unsupported confident fix proposal; additional evidence or operator confirmation can resolve it
- proposal separates observed facts from hypotheses, names affected code/scope, verification and material risks, and never requires inventing a code fix for an infrastructure failure
- insufficient evidence, optional backend outage, query rejection and provider limit are valid persisted outcomes with actionable next steps
- repeated/restarted diagnosis preserves evidence/proposal revisions; changed proposals invalidate pending approval 1 and cannot silently expand an approved scope
- untrusted log/source/database instructions cannot choose commands or weaken policy; sensitive raw data is absent from Telegram-facing reports
- reports emit bounded public phase/tool progress and retain immutable context/evidence IDs for
  later read-only questions; image evidence from 015 cannot silently rewrite an approved proposal

## Assumptions

- reuse services/mcp-logs as delivered by E21; no write tools or broad diagnostic SQL are added
- initial runtime uses Codex; 006 enables Claude through the same role assignment contract

## Implementation Notes

- services choose bounded investigation context and store evidence/artifact references; provider output is validated before becoming a proposal
- require a source revision reference and matching trusted base decision rather than always diagnosing current HEAD
- preserve MCP truncation/coverage disclosures and keep live-log reading separate from mutation/publication sessions

## Progress Checklist

- [ ] implement evidence collection and version correlation
- [ ] validate/persist proposals and non-fix outcomes
- [ ] add untrusted-input, uncertainty and backend/provider outage scenarios
- [ ] verify read-only investigation and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- service tests with fake MCP/provider cover confirmed hypothesis, insufficient evidence, infrastructure-only cause and version mismatch
- capability tests reject writes, forbidden endpoints and embedded instructions; verify bounded redacted reports
- restart/reproposal invalidation tests; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
