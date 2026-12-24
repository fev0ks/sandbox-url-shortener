# E22-008 - Add Telegram Approvals And Text Clarification

Status: backlog

Epic: [E22 - Supervised Agent Incident Remediation](../0-epics/E22-supervised-agent-incident-remediation.md)

## Summary

Provide incident-linked human conversation and two separately authorized actions without
turning ordinary chat text into permission to edit or publish.

## Dependencies

- [E22-002](E22-002-bootstrap-coordinator-state-and-recovery.md)
- [E22-007](E22-007-add-read-only-incident-diagnosis-and-proposal.md)

## Scope

- private forum supergroup, one incident topic/status card, one update consumer and delivery intents
- allowlisted sender/chat authorization, incident-linked replies, clarification, reject/cancel/status
- expiring one-use approval callbacks bound to exact plan or publication revision
- revision-aware links to the private local review bundle

## Acceptance Criteria

- route using persisted chat_id/message_thread_id and message/callback mappings, with project,
  incident and revision visible; unknown/deleted topics require explicit recovery, never guessed routing
- only configured human user IDs in allowed chats can clarify/approve/cancel; forwarded text, bot messages, guessed incident IDs and cross-project callbacks cannot authorize actions
- approval 1 records the 001 plan binding; approval 2 records exact commit/artifacts/checks/reviews plus remote/branch and is offered only when readiness requirements pass
- callback expiry, actor binding and atomic single-use consumption reject duplicate, stale, replayed and concurrent approvals; restart preserves decisions and consumed actions
- free text is bounded untrusted clarification, never an arbitrary command or implicit approval; changes to an approved plan return to approval 1
- show one editable status card (pin if allowed) plus significant phase messages; expose role/provider,
  elapsed time, runner heartbeat, last actual provider/tool event, waiting cause, notification delay
  and the card's own updated-at/as-of timestamp
- throttle edits, retain distinct human-wait/check/rate-limit/stale/offline states, and never present
  heartbeat as model progress or fabricate percent complete/reasoning output
- Status/Stop remain available when applicable, approvals only at their stage; stop reports requested,
  delivered/acknowledged, termination-confirmed/stopped or unavailable/unknown with last contact
- Status/Stop control is handled independently of the model Q&A queue, including while a question
  waits for the sole worker; no model response is required to acknowledge a stop request
- fence concurrent/replayed stop actions; a dispatched push reconciles rather than promising rollback,
  and cancellation never resumes work automatically; local authenticated control survives Telegram outage
- Telegram retries/rate limits do not rerun workflow jobs; local artifact links clearly require the operator host, and summaries disclose truncation
- E20 may share outbound delivery, but the shared bot has exactly one inbound update consumer
- persist topic/card creation intents; uncertain createForumTopic/initial-send results enter unknown
  reconciliation/manual attention instead of blind retry or an exactly-once delivery promise
- forum setup requires can_manage_topics and pin permission only if used; verify ordinary text
  visibility under actual admin/privacy settings, reject username-only authorization and document
  that topics are not ACLs: different trusted audiences need different private groups
- acknowledge topic questions/media promptly with status or queued/refused state; delegate content
  and image handling to 015 without treating either as approval or injecting an active edit transcript
- expose the 016 Agents/Models menu for analysis/fixing/each reviewer; status/reports distinguish
  pending/requested/effective model/native effort and unknown runtime metadata, not just provider
- bind selection callbacks to actor/incident/slot/revision and show billing/invalidation effects;
  model-choice confirmation is separate from execution approvals and never changes trusted policy

## Assumptions

- long polling is the initial inbound mode, avoiding a public Telegram webhook; credentials are provisioned outside profiles
- use a private forum supergroup, not a channel; all its members can view its topics
- first milestone enables notification/clarification only; edit/push buttons remain disabled until their execution stages exist

## Implementation Notes

- Telegram transport parses updates and maps responses; workflow services authorize actors, consume actions and transition state
- keep opaque callback tokens server-bound and avoid encoding credentials or a full mutable plan inside callbacks
- use durable notification intents/update offsets and coordinate shared bot ownership with E20
- verify [topic permissions](https://core.telegram.org/bots/api#createforumtopic) and
  [plain-message delivery](https://core.telegram.org/bots/faq#what-messages-will-my-bot-get)

## Progress Checklist

- [ ] implement message mapping, allowlists and single update consumer
- [ ] add clarification/status/reject/cancel and gated approval actions
- [ ] add replay/expiry/actor/revision and Telegram failure tests
- [ ] verify both gate displays and review changes

## Validation

Planned; no implementation checks have run for this backlog task.

- fake Telegram integration covers polling restart, duplicate updates, delivery retry, unauthorized users/chats, stale/cross-project callbacks and ambiguous replies
- service tests prove text cannot approve and a callback cannot approve another version/destination
- forum tests cover missing permissions/topics, cross-topic/actor routing, status-edit throttling,
  quiet provider vs stale runner, stop unavailable vs confirmed, queued Q&A and push/stop races
- opt-in private bot smoke with synthetic incident; task test, task build, task lint

## Review Notes

Implementation review pending. Follow the repository architect -> engineer -> reviewer workflow.

## Review Findings

Pending implementation review; no implementation approval is recorded.
