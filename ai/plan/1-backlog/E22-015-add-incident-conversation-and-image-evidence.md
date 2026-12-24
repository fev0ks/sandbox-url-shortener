# E22-015 - Add Incident Conversation And Image Evidence

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Let an authorized human ask questions and attach screenshots in an incident topic at any phase.
Answer against identified immutable context and treat every message/image as untrusted evidence,
without adding a concurrent writer or bypassing either approval gate.

## Dependencies

- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)
- [E22-004](E22-004-add-native-host-runner-and-capability-isolation.md)
- [E22-005](E22-005-add-codex-cli-adapter.md)
- [E22-006](E22-006-add-claude-cli-adapter.md)
- [E22-007](E22-007-add-read-only-incident-diagnosis-and-proposal.md)
- [E22-008](E22-008-add-telegram-approvals-and-text-clarification.md)

## Scope

- durable incident-linked question queue and read-only response jobs with immutable context IDs
- bounded PNG/JPEG photo/image-document admission, private storage and provider image submission
- evidence deduplication, retention, cancellation and visible queued/refused/answered outcomes
- prepared outgoing image evidence; 008 retains forum/status/buttons and transport ownership

## Acceptance Criteria

- accept questions only from authorized actors in the bound chat/topic and acknowledge promptly
  with current status; one worker queues until a safe checkpoint without claiming work has begun
- answer in a separate read-only provider session against named immutable evidence/source/plan
  revisions; no second writer, active-edit transcript injection or silent use of a moving checkout
- requested scope changes create a revised proposal and fresh approval 1; captions, OCR, pixels
  and ordinary chat never authorize edits, commands, publication or relaxed capabilities
- accept PNG/JPEG photos and image documents after byte/magic/header-dimension/pixel/count/time
  limits are checked before full decode/submission; reject archives, SVG, false MIME and arbitrary
  URL fetches, and enforce bounded Telegram-only downloads without executing external commands
- persist content hash, source message/actor/topic IDs and immutable evidence references outside
  checkouts; duplicate delivery/restart does not duplicate work and pending context survives retention
- pass actual image input through a preflight-verified CLI/model mechanism; OCR or a file path alone
  is insufficient; unsupported input is explicitly refused with no false reviewed-image claim or
  silent provider/billing switch, and cancelled uploads/jobs cannot later become current evidence
- disclose Telegram/configured-provider exposure and absence of guaranteed sensitive-pixel
  redaction; do not log token-bearing download URLs, bot tokens or unauthorized image content
- outgoing images come only from explicitly allowed prepared workspace artifacts after a leakage
  check; do not capture the user's desktop or substitute screenshots for full diff/tests/reviews

## Assumptions

- private forum transport/actor authorization is supplied by 008; group topics are not ACLs
- no general media browser, arbitrary file analyzer, automatic OCR trust or mobile diff portal

## Implementation Notes

- workflow services validate evidence/context and schedule read-only answers; transport downloads
  only trusted Telegram file references and repositories persist bounded metadata/artifacts
- freeze the question's input manifest at admission; a newer plan/evidence revision is a distinct
  context that must be named, not silently injected into a running writer or approved snapshot
- isolate image parsing and provider submission; carry content identity through the adapter so a
  successful answer records which images/context it actually received, without dumping pixels

## Progress Checklist

- [ ] implement queued read-only question admission and immutable-context replies
- [ ] validate/store bounded image evidence and deduplicate media updates
- [ ] wire actual provider image input and prepared-artifact output policy
- [ ] test privacy, capability refusal, replay/cancellation and scope-change approvals; pass review

## Validation

Planned; no implementation checks have run for this backlog task.

- fake forum/provider tests cover questions while writing, explicit queued replies, stale/cross-topic
  actors, cancellation and scope changes without authorization or second-writer races
- media fixtures cover photo/document PNG/JPEG, hostile headers, oversized pixels/bytes, duplicates,
  download/decode timeout, unsupported input and actual provider image binding without secret leaks
- restart/retention tests preserve pending evidence; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
