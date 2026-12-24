# E22 - Supervised Agent Incident Remediation

Status: active

## Summary

Plan a reusable incident coordinator that investigates observability alerts, proposes a fix,
and executes it only after a human approves the plan. Independent agents review the verified
changes before the human inspects them and separately authorizes publication.

This epic describes future work. The coordinator, Telegram approval flow and provider runners
are not implemented by creating these documents. Existing investigation tools belong to E21;
alert rules and baseline notification routing belong to E20.

## Goal

Connect the URL shortener first, then onboard another repository through a project profile
without rewriting the workflow. The operator can supervise incidents through Telegram and inspect
the complete local change before allowing an exact commit to be pushed.

## Scope

- one Go service ownership boundary: `services/incident-coordinator`
- provider-neutral workflow with role-selectable Codex and Claude Code CLI adapters
- versioned project profiles, authenticated Grafana intake and incident noise controls
- bounded read-only diagnosis through existing MCP tools and version-correlated source code
- durable PostgreSQL workflow state, approval history, job attempts and private artifact metadata
- private Telegram forum topics, live status, stop controls, text/image evidence and two approvals
- isolated host execution, regression reproduction, validation and independent agent reviews
- private local diff preview and deterministic publication of the approved Git commit
- lifecycle commands, operational limits, failure recovery and project onboarding documentation
- excludes autonomous merge/deploy, automatic PR creation, production mutation, arbitrary agent
  tools, a public artifact portal, and a general-purpose workflow or queue platform

## Key Decisions

### Service And Project Ownership

- Keep app wiring, config, workflow services, persistence, transports, provider adapters and host
  execution components inside `services/incident-coordinator`; add service-owned migrations and
  image builds there. `deploy/` contains orchestration only. Shared platform extraction waits for
  an actual second implementation that needs it.
- Use Go 1.25 and `handler/router -> service -> repository`. Services own transitions,
  authorization, side-effect ordering and retries; repositories contain persistence only.
- Start with one bounded worker and PostgreSQL-backed job admission/leases. Existing application
  Kafka and Redis are not required for this workflow.
- A trusted, versioned profile identifies the repository/remote, base ref and permitted target
  namespace, service/environment mapping, deployed-version lookup, allowed MCP endpoints, check
  commands, provider assignment by role, authorized Telegram users/chats and resource limits.
  Freeze its revision for each run; repository content and agents cannot relax it.
- Preserve the existing `architect`, `engineer` and `reviewer` role names. Provider selection is
  independent of role: a profile can use Codex for implementation and Claude for review or reverse
  that assignment. Two reviewer instances perform distinct checks without adding new repo roles.
- Explicitly pass the selected snapshot of `AGENTS.md` and relevant repository documentation to
  each provider; do not assume Claude or another CLI auto-discovers the same instruction files.
  Operator capability policy and the human-approved scope cannot be weakened by repository text.

### Per-Stage Execution Selection

- Keep trusted `profile_revision` separate from `execution_selection_revision`. The frozen policy
  allowlists providers/models/auth/billing, budgets and capabilities. Each stable stage slot has
  a selection: `analysis` maps to architect, `fixing` to engineer, and `reviewer-1`/`reviewer-2` to
  separate reviewer instances. The picker cannot change policy, check commands or reviewer count.
- Resolve project defaults, an optional named versioned preset expanded into exact values/hash,
  and explicit per-incident overrides. Pin provider, exact model ID, provider-native effort and
  already approved auth/billing mode per attempt. Later default/preset edits never mutate an
  existing incident or attempt. Show pending and effective values separately.
- Available choices depend on actual CLI version, account, model and auth mode. Catalog/config
  entries are not entitlement proof; do not equate effort labels across providers or silently
  switch aliases, downgrade, fallback models or paid billing. Regular authorized execution may
  confirm access; billable preflight probes require explicit opt-in.
- Record requested selection, resolved launch arguments, observed runtime metadata and provenance
  (CLI/auth mode without secrets, preset/hash, actor/action/time). Disable/restrict automatic model
  fallback or effort clamping where possible and detect mismatches. Mismatch invalidates the
  attempt; an unobservable mandatory exact setting remains unverified and blocks enablement or
  completion instead of being reported as confirmed.
- Selection changes apply to future attempts. Never hot-switch an active tool call; replacement
  waits for explicit Stop plus termination/reconciliation, and cannot automatically resume work.
  Selection confirmation grants no editing/push approval or new billing permission.
- Approval 1 binds scope/plan/base/trusted policy, not permitted fixer/reviewer model identity.
  Changing one reviewer selection reruns that slot on the same snapshot, retains other matching
  reports and invalidates approval 2 until all current slots are satisfied. A fixer change within
  the same plan does not itself need approval 1; changed code still invalidates checks/reviews/
  approval 2. Replacing an approved analysis proposal, scope, base, policy or implementation plan
  requires approval 1 again. Two isolated reviewers may share provider/model/effort unless policy
  explicitly requires diversity; mixed-provider review remains a tested acceptance path.

The Telegram menu is `[Agents/Models] -> analysis | fixing | reviewer-1 | reviewer-2 -> provider
-> supported model -> supported effort`. Its confirmation shows exact selection/auth mode,
unchanged billing policy, next-attempt versus stop-before-replacement effect and invalidations.
Status cards/reports show requested and actual provider/model/native effort, including unknown.
E22-016 owns selection services/overrides; 001 supplies the shared contracts used by review.

### Execution And Credentials

- The control plane may run in Compose. Native host runner processes execute CLIs near their
  supported authentication stores, using a service-owned job protocol with authentication,
  capability scopes, leases and heartbeat. The host runner is part of this service, not a new
  business service. The first release targets one explicitly supported host platform.
- A Git worktree isolates edits, not permissions. Enforce filesystem, process, environment and
  network/credential boundaries for diagnosis, editing, checks and publication. Never mount the
  user's home, keychain or Docker socket into the coordinator.
- The investigator reads bounded MCP data and code only. Treat logs, database values and source
  content as untrusted data. The engineer receives an approved plan and bounded evidence, without
  live-log MCP, production access or Git publication credentials. Repository checks receive no
  provider, MCP, Telegram or publisher credentials.
- Each CLI adapter must verify installed-version capabilities and the selected authentication
  mode. Supported subscription sign-in may be used where the actual CLI/account permits it;
  API billing is an explicit alternative, never an automatic fallback. No OAuth-token scraping,
  shared raw credentials, universal subscription promise or price estimate is part of the plan.
  An authentication mode that cannot satisfy execution isolation remains unavailable.
- The publisher is deterministic code with narrowly scoped Git access. It does not call an LLM,
  run repository hooks or execute application tests.

### Workflow And Human Gates

```mermaid
flowchart TD
    Alert[Authenticated Grafana event] --> Intake[Persist and deduplicate incident]
    Intake --> Diagnosis[Read-only investigation]
    Diagnosis --> Proposal[Evidence, hypothesis and versioned plan]
    Proposal --> Gate1{Human approves this plan}
    Gate1 -->|Approve| Edit[Isolated implementation]
    Gate1 -->|Clarify| Proposal
    Edit --> Checks[Regression reproduction and checks]
    Checks --> Reviews[Two independent reviews of frozen snapshot]
    Reviews -->|Blocker within repair budget| Edit
    Reviews -->|No blockers| Preview[Human inspects full diff and reports]
    Preview --> Gate2{Human approves this commit and destination}
    Gate2 -->|Approve| Publish[Publish exact Git object]
```

- Persist incident, attempt and notification state before scheduling side effects. Use explicit
  waiting, blocked, failed, cancelled and attention states as well as the main path. A resolved
  alert records evidence; it cannot grant either approval or imply a successful code fix.
- Diagnosis distinguishes facts from hypotheses and may finish with insufficient evidence or an
  infrastructure/configuration cause requiring human attention instead of a code change.
- Approval 1 binds actor, project/profile revision, proposal revision, approved scope and base
  commit. Changes to the plan, base or governing profile require a new approval. Clarification
  text does not grant approval or become an unrestricted command.
- Freeze the candidate commit/tree before checks/review and approval 2. Snapshot identity covers
  new, deleted, renamed and binary files, file modes, the complete patch and artifact manifest.
  Checks run against that snapshot in a disposable environment; unexpected source mutation is
  detected. Never validate one tree and publish a different one.
- Independent reviewers use fresh isolated sessions against the same snapshot and requirements,
  without author reasoning or each other's verdicts. One checks correctness/failures/concurrency;
  the other checks contracts, architecture and test coverage. Any blocker prevents readiness.
- A fix/review loop has explicit limits. Every content change invalidates affected verification,
  all snapshot-bound reviews and approval 2; a changed plan/base/profile also invalidates approval
  1. Exhausted retries or provider availability failures require attention, not automatic bypass.
- Approval 2 binds the exact final commit, tree/patch/artifact digests, required successful checks
  and review reports, profile revision, remote and branch. It is expiring and single-use, with
  durable publication intent/reconciliation rather than an unrestricted permission to push.

### Communication, Artifacts And Recovery

- Telegram uses a private forum supergroup with a topic per incident, not a broadcast channel.
  Persist and authorize `chat_id` + `message_thread_id`, actual sender and callback revision;
  reject unknown topics, stale/replayed actions and cross-project routing. Use one update consumer
  per bot. Topics are not access controls: all group members can see its topics. Projects with
  different trusted audiences require separate private groups.
- Before push, provide an authenticated loopback artifact endpoint with escaped diff text,
  complete file list, downloadable full patch, check evidence and review reports for an immutable
  snapshot. Summaries may be capped with visible truncation; the full permitted review bundle must
  remain available. A local link is for the operator's host and is not promised to work on a phone.
  Remote viewing is a separately secured follow-up; do not push early merely to obtain a PR URL.
- PostgreSQL is the source of truth for transitions, approvals, leases, attempts, audit events,
  notification delivery and publication intent. Keep bounded immutable artifact files outside
  checkouts, with checksums and lifecycle metadata in PostgreSQL. Retention must not remove a
  bundle while its approval or publication is pending.
- On restart, fence stale workers and reconcile recorded attempts. Notification retry must not
  rerun completed agents, tests or publication. After an uncertain push, inspect the recorded
  remote ref: approved OID means success; absent ref allows a controlled retry only while the
  intent remains authorized; another OID means conflict/manual attention. Do not force push or
  recreate the approved commit. Use a new incident branch by default.

### Incident Conversation And Live Controls

Keep one editable status card per incident topic, pinned only when the bot has permission.
Send separate messages for meaningful phase changes, findings and human decisions, not every
tool event. A representative card is:

```text
Topic: URL Shortener / INC-42 / redirect errors
Status as of: 2026-10-27 12:00 UTC
Phase: Independent review | Slot: reviewer-2 | Provider/model/effort: Claude / exact-id / native-value
Runtime settings: unverified (pending launch metadata)
Elapsed: 04:12 | Runner heartbeat: 8s ago | Last provider/tool event: 37s ago
Snapshot: candidate-3 | Waiting: reviewer result
[Status] [Stop]
```

- Persist phase, provider/role, elapsed/start times, last runner heartbeat, last actual public
  provider/tool event and waiting cause separately. A reachable runner does not prove model
  progress. Distinguish waiting for a human, long checks, usage limits, stale/offline runner and
  suspected stalled work; never invent a completion percentage or expose chain-of-thought.
  Throttle card edits and make delayed Telegram delivery visible.
- Status/Stop are available when applicable; approval buttons appear only at the correct gate.
  Control requests do not wait behind queued model questions; the card shows its own updated-at
  time so coordinator/notification silence is visible independently of worker timestamps.
  Stop records requested, delivered/acknowledged, termination-confirmed and stopped states, with
  unavailable/unknown outcomes and last contact kept distinct. Fence stale generations and use
  bounded graceful cancellation followed by process-group/child termination. Do not claim work
  stopped before confirmation. A dispatched push must be reconciled; stopping cannot undo a
  remote commit and never authorizes automatic resume/retry. Local authenticated status/kill
  controls remain usable when Telegram is unavailable.
- The user can ask a question in the topic at any phase; acknowledge it immediately with current
  status. Answer in a separate read-only session against an identified immutable context/snapshot.
  One worker may queue the answer until a safe checkpoint and must say it is queued. Never start
  a second writer or inject chat into an active editor transcript. Requested scope changes create
  a revised proposal and return to approval 1.
- Accept bounded PNG/JPEG screenshots as photos or image documents only from authorized topic
  senders. Check bytes, magic, dimensions/pixels, count and download/decode time before provider
  submission; store hashes/source-message IDs privately outside checkouts. No arbitrary URL,
  archive or SVG ingestion. Caption, OCR and pixels remain untrusted evidence, not approvals.
- Pass images through a verified provider/model image-input mechanism; OCR or a path alone is not
  image review. Unsupported capability is explicit, without silently changing provider/billing or
  claiming the image was examined. Tell the operator that images reach Telegram and the selected
  provider; automatic redaction of sensitive pixels is not promised. Never log token-bearing
  Telegram download URLs. Outgoing images are limited to explicitly allowed prepared workspace
  artifacts after a leakage check, with no automatic capture of the user's desktop. Images do not
  replace the full diff, tests or independent reviews.
- E22-008 owns forum/status/buttons and transport routing; E22-015 owns queued question/evidence
  service logic. Provision only required bot permissions (`can_manage_topics`, plus pin permission
  when enabled), and verify reception of ordinary human text under the actual admin/privacy setup.
  See [topic creation](https://core.telegram.org/bots/api#createforumtopic) and
  [bot message visibility](https://core.telegram.org/bots/faq#what-messages-will-my-bot-get).

## Existing Capabilities And Dependencies

- [E20 - Alerting And Incident Notifications](E20-alerting-and-incident-notifications.md) owns
  alert evaluation, severity and baseline delivery. E22 owns incident admission and remediation
  dialogue. Develop against authenticated synthetic events before real E20 rules are available;
  final integration must prove at least one real rule-to-coordinator path.
- [E21 - MCP Agent Investigation Tools](E21-mcp-agent-investigation-tools.md) supplies the existing
  read-only logs, traces and approved SELECT tools. Preserve its read-only boundary and
  [security contract](../../../services/mcp-logs/README.md#security-notes).
- If E20 and E22 share a Telegram bot, E22 owns its sole inbound update consumer; E20 can retain
  outbound alert delivery. Share explicit transport configuration rather than competing pollers.
- The [repository rules](../../../AGENTS.md), [skills memory](../../skills.md) and
  [plan-board lifecycle](../README.md) apply to implementation of every task.

## Task Links

All tasks start in backlog. Dependencies below refer to delivery prerequisites, not permission
to implement unrelated stages. The Claude adapter can proceed independently after runner support.

| Task | Deliverable | Depends on |
| --- | --- | --- |
| [E22-001](../1-backlog/E22-001-define-workflow-contracts-and-project-profiles.md) | Workflow contracts and versioned project profiles | None |
| [E22-002](../1-backlog/E22-002-bootstrap-coordinator-state-and-recovery.md) | Coordinator, durable state and recovery | 001 |
| [E22-003](../1-backlog/E22-003-add-authenticated-grafana-intake-and-incident-deduplication.md) | Grafana admission and noise controls | 001, 002 |
| [E22-004](../1-backlog/E22-004-add-native-host-runner-and-capability-isolation.md) | Native runner and capability isolation | 001, 002 |
| [E22-005](../1-backlog/E22-005-add-codex-cli-adapter.md) | Codex adapter and auth preflight | 004 |
| [E22-006](../1-backlog/E22-006-add-claude-cli-adapter.md) | Claude adapter and auth preflight | 004 |
| [E22-007](../1-backlog/E22-007-add-read-only-incident-diagnosis-and-proposal.md) | Diagnosis and evidence-backed proposal | 003, 004, 005 |
| [E22-008](../1-backlog/E22-008-add-telegram-approvals-and-text-clarification.md) | Human dialogue and revision-bound approvals | 002, 007 |
| [E22-009](../1-backlog/E22-009-add-approved-fix-workspaces-and-bounded-repair-loop.md) | Approved local fixes and repair limits | 004, 005, 007, 008 |
| [E22-010](../1-backlog/E22-010-add-validation-snapshots-and-private-diff-preview.md) | Verified snapshots and private full diff | 009 |
| [E22-011](../1-backlog/E22-011-add-independent-snapshot-bound-agent-reviews.md) | Independent review and readiness gate | 006, 010 |
| [E22-012](../1-backlog/E22-012-add-approval-gated-git-publisher-and-reconciliation.md) | Exact approved push and reconciliation | 008, 010, 011 |
| [E22-013](../1-backlog/E22-013-wire-local-lifecycle-observability-and-operational-controls.md) | Deployment, limits and operator controls | 002, 004, 012 |
| [E22-014](../1-backlog/E22-014-validate-end-to-end-workflow-and-document-project-onboarding.md) | End-to-end acceptance and reusable onboarding | 003-013, 015, 016 |
| [E22-015](../1-backlog/E22-015-add-incident-conversation-and-image-evidence.md) | Queued questions and bounded image evidence | 002, 004-008 |
| [E22-016](../1-backlog/E22-016-add-role-execution-selection-and-telegram-overrides.md) | Per-stage provider/model/effort selection | 001, 002, 004-006, 008 |

## Delivery Milestones

1. **Diagnosis only:** 001-005, 007 and the notification/clarification portion of 008. Minimal
   explicit local start commands belong to bootstrap/runner tasks; completion of 013 is not
   needed to run this milestone. All editing and publication capabilities stay disabled.
2. **Reviewed local fix:** complete 006, 008-011 and 015-016. Both reviewer providers can participate;
   the human can inspect a local bundle, ask questions and add image evidence in its forum topic.
   Push remains disabled while 012 is incomplete.
   Trusted project defaults remain usable before incident-specific overrides from 016 are enabled.
3. **Approved publication:** complete 012-014, real alert integration and failure recovery.
   A second fixture repository must use a new profile without changes to the workflow core.

## Review

Concept review findings, 2026-10-29. Each item names the tasks that must absorb it. Items are
proposals until the owning task text is updated; none changes the decisions above by itself.

### R1. Narrow The Committed Scope

The epic approaches the general workflow platform it excludes (16 tasks, new service, native
runner, two CLI adapters, Telegram forum, image ingestion, presets).

- Treat milestone 1 as a go/no-go checkpoint: measure diagnosis usefulness (see R7) before
  committing to milestones 2 and 3.
- Mark [E22-015](../1-backlog/E22-015-add-incident-conversation-and-image-evidence.md) and
  [E22-016](../1-backlog/E22-016-add-role-execution-selection-and-telegram-overrides.md) as
  stretch work after milestone 2 core (009-011). Trusted project defaults are sufficient for
  the first reviewed fix; 014 acceptance must not require 015/016 until they are promoted.
- Affected: 015, 016, 014 (dependency list), Delivery Milestones.

### R2. Remote CI Exposure On Push

Local checks run without credentials, but a pushed branch can trigger remote CI that executes
agent-written workflow, Taskfile/Makefile or generation changes with repository secrets.

- Add a deterministic protected-path denylist to the project profile (for example `.github/**`,
  CI config, `deploy/**`, check-command definitions, hook configuration). A snapshot touching a
  protected path is a blocker that no agent review or approval 2 can override.
- The publisher re-checks the denylist against the approved snapshot and pushes only to the
  dedicated incident branch namespace; document that remote CI on that namespace must not see
  production secrets.
- Affected: [E22-001](../1-backlog/E22-001-define-workflow-contracts-and-project-profiles.md)
  (profile field and contract), [E22-010](../1-backlog/E22-010-add-validation-snapshots-and-private-diff-preview.md)
  (detection at snapshot), [E22-012](../1-backlog/E22-012-add-approval-gated-git-publisher-and-reconciliation.md)
  (enforcement and branch namespace), [E22-014](../1-backlog/E22-014-validate-end-to-end-workflow-and-document-project-onboarding.md)
  (negative test and onboarding note).

### R3. Mechanical Scope Enforcement

Approval 1 binds "approved scope" but no step verifies the result stays inside it.

- Define approved scope as a concrete path/package set in the proposal contract. At snapshot
  time compare changed paths (including renames, deletions, new and binary files) against it;
  out-of-scope changes are a blocker handled before reviews and need a revised proposal and
  approval 1 to proceed.
- Affected: E22-001 (scope representation), [E22-007](../1-backlog/E22-007-add-read-only-incident-diagnosis-and-proposal.md)
  (proposal must emit it), [E22-009](../1-backlog/E22-009-add-approved-fix-workspaces-and-bounded-repair-loop.md)
  (repair loop respects it), E22-010 (comparison and tests).

### R4. Approval 2 Needs A Realistic Inspection Path

The only complete diff view is loopback on the host, while approval 2 is a Telegram button, so
an operator away from the host either approves blind or cannot approve.

- Decide before E22-012 starts, and record in the task: either (a) approval 2 is accepted only
  with evidence that the operator opened the bundle on the host (view receipt bound to the
  snapshot digest), or (b) a separately secured remote view (for example tailnet-only) moves
  from follow-up into the MVP. Do not leave it implicit.
- Telegram may carry only a capped summary with a visible truncation marker; it must not
  imply the diff was reviewed there.
- Affected: E22-010 (view receipt or remote endpoint), [E22-008](../1-backlog/E22-008-add-telegram-approvals-and-text-clarification.md)
  (button availability and wording), E22-012 (precondition check), Open Questions.

### R5. Egress Policy For Text Evidence

Logs, traces, SELECT results and diagnosis text reach Telegram and the selected provider; only
image redaction is discussed.

- Add a profile-level egress policy: field allowlist or redaction rules applied before evidence
  is stored in a proposal, sent to a provider or posted to Telegram, with PII called out.
  Unredactable evidence is withheld with a visible placeholder rather than sent.
- Affected: E22-001 (policy contract), E22-007 (apply to evidence and proposal), E22-008
  (apply to Telegram messages), [E22-015](../1-backlog/E22-015-add-incident-conversation-and-image-evidence.md)
  (operator notice wording stays consistent).

### R6. Reviewer Independence And Arbitration

Two reviewers on the same provider/model share blind spots, and nothing says who resolves a
disputed blocker, so a false positive can exhaust the repair budget.

- Default profile assignment is mixed-provider; a single-reviewer MVP is acceptable if cost is
  a concern. Same-provider pairs remain allowed only by explicit profile choice.
- Define blocker arbitration: a blocker the fixer rebuts with evidence, or one repeated across
  repair rounds without code change, escalates to human attention with both reports attached
  instead of consuming further repair attempts.
- Affected: [E22-011](../1-backlog/E22-011-add-independent-snapshot-bound-agent-reviews.md)
  (defaults and arbitration), E22-009 (budget accounting), E22-016 (diversity policy),
  E22-001 (profile field).

### R7. Success Criteria And Cost Controls

No definition of success, per-incident budget or storm ceiling exists beyond profile limits.

- Record per-incident outcome (useful diagnosis, accepted proposal, merged fix, infra-only,
  insufficient evidence), time to proposal, and provider usage. Set an initial target and
  review it at the milestone 1 checkpoint (R1).
- Add a per-incident and per-day budget (attempts, wall time, provider usage where observable)
  and a global concurrent/open-incident ceiling. Exceeding a budget moves to attention.
- Affected: [E22-003](../1-backlog/E22-003-add-authenticated-grafana-intake-and-incident-deduplication.md)
  (storm ceiling), [E22-013](../1-backlog/E22-013-wire-local-lifecycle-observability-and-operational-controls.md)
  (budgets and outcome metrics), E22-014 (target and acceptance evidence).

### R8. Fix Base Versus Deployed Version

Diagnosis is correlated to the deployed version, but fixes branch from the profile base ref.

- State which is authoritative. Default: diagnose at the deployed commit, base the fix on the
  profile base ref, and record both. If the incident cause is absent at the base ref or the fix
  does not apply cleanly, finish with attention instead of proposing an unrelated change.
- Affected: E22-001 (profile lookup contract), E22-007 (mismatch outcome), E22-009 (base
  selection and freeze).

### R9. Provider Terms And Host Availability

Open Questions covers technical compatibility but not whether unattended subscription use is
permitted, nor machine availability.

- Before starting [E22-005](../1-backlog/E22-005-add-codex-cli-adapter.md) and
  [E22-006](../1-backlog/E22-006-add-claude-cli-adapter.md), confirm each provider's current
  terms for unattended use of the chosen auth mode and record the result. If not permitted,
  that mode stays unavailable.
- Affected: E22-004 (host selection includes sleep/availability behavior), E22-005, E22-006,
  Open Questions.

### R10. Document Hygiene

- Move task-level detail (status card layout, bot permissions, Telegram menu path) out of the
  epic into 008, 015 and 016 to avoid drift; keep only decisions here.
- Change `Status: active` to `planned` while every task is in backlog.
- Consider splitting E22-008 along the milestone boundary (notification/clarification versus
  approvals) so milestone 1 does not depend on approval work.
- Decide Telegram long polling versus webhook in 008 and record the Compose networking
  consequence; this backs the single inbound consumer rule.

## Open Questions

- Which installed CLI versions and authentication modes can satisfy unattended use and credential
  isolation on the chosen host? Each adapter must demonstrate compatibility before enablement;
  unsupported modes stop rather than fall back to paid API use or weaker isolation.
- Which always-available machine will host the native runner? The first runner task must select
  and document one supported platform and its concrete isolation mechanism before implementation.
- Remote artifact viewing and additional alert/chat adapters remain follow-ups; the MVP uses
  authenticated local viewing and Telegram, without a public endpoint or mobile-viewing promise.
