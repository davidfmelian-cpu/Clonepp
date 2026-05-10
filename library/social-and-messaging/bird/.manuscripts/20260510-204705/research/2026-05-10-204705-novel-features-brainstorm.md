# Bird CLI — Novel Features Brainstorm (audit trail)

## Customer model

**Persona A — "Alex, the customer-support engineer at a fintech"**
- *Today:* Opens a Slack thread with "did this OTP land?", needs to confirm a transactional SMS reached `+31...` ten minutes ago. Currently pastes a curl command with `Authorization: AccessKey ...` into a private gist, parses the JSON in their head.
- *Weekly ritual:* Mondays — pulls last week's failed SMS deliveries (`status=failed` interactions) for the support stand-up, joins them against conversation IDs to spot which numbers complain repeatedly. Friday — adds three new fraudster numbers to the workspace block list.
- *Frustration:* Bird's dashboard is two clicks per message and has no cross-channel timeline. The Go SDK works but lives inside the app, not their laptop. There is no terminal-native way to ask "what's the delivery state of message X" without touching production code.

**Persona B — "Priya, the marketing/notification ops lead"**
- *Today:* Pushes 1,500 reminder SMS for a flash sale by writing a Python script around `MessageBird` SDK, captures CSV of message IDs, then never reconciles. Two hours later marketing asks "how many landed?" — she shrugs.
- *Weekly ritual:* Builds a recipient CSV in Sheets, copies to laptop, fires the batch at 09:00, post-hoc checks 1% sample by hand. Wednesdays — bulk-imports compliance opt-outs from the previous week's HELP/STOP keyword fires into the block list.
- *Frustration:* Bulk dispatch + delivery reconciliation is glue code she rewrites every campaign. Compliance keyword fires arrive as conversation messages but nothing auto-files them into the block list. No single command takes "send-csv → wait → tell-me-the-failures."

**Persona C — "Mira, the conversational-AI bot vendor"**
- *Today:* Builds a triage bot that picks up active SMS conversations, replies, and assigns to humans. Debugs by tailing her own server logs, has no easy way to inspect what Bird *thinks* the conversation thread looks like (participants, status transitions, channel config).
- *Weekly ritual:* Sanity-checks each new tenant: "does the SMS channel exist? is messageability green for a sample contact? is anti-spam on? are HELP/STOP keywords configured?" Today this is a 12-curl checklist she runs in a scratch Postman.
- *Frustration:* Every onboarding is identical and manual. She wants a single `doctor`-style command that says "tenant ready" or "missing X." Also wants to grep across all her tenants' conversation logs locally without re-fetching.

**Persona D — "Sam, the SRE owning the SMS pipeline"**
- *Today:* Lives in `pageToken` paging hell. When a 429 fires at 03:00 they want a quick "show me the last hour of message interactions and where the failures clustered." Dashboard is too slow, exports are too coarse.
- *Weekly ritual:* Friday afternoon — exports the week's messages to a CSV for Looker, audits which channel sent the most, notices stale conversations that should be auto-closed, sweeps orphan participants.
- *Frustration:* The API has no aggregation endpoint; every count is "list-and-fold-in-bash." They want SQL over a local mirror, plus a single delivery-audit command that fans out interactions and folds outcomes.

## Candidates (pre-cut)

(See full list above; reproduced inline in survivors and kills below for traceability.)

## Survivors and kills

### Survivors (12)

| # | Feature | Command | Score | Persona | Buildability |
|---|---------|---------|-------|---------|---------------|
| 1 | Live SMS tail | `sms tail --channel <id> --since 5m` | 7/10 | A, C | Polls Channels API messages list + interactions since cursor |
| 2 | Delivery audit | `messages audit <message-id>` | 8/10 | A, D | GET messages/{id} + interactions, fold into ordered timeline, exit non-zero on failure |
| 3 | CSV bulk dispatch | `sms send-batch --csv recipients.csv --body-template ...` | 8/10 | B | Reads CSV, sends per-row with idempotency-key, persists batch in local store |
| 4 | Batch reconcile | `sms reconcile <batch-id> [--retry-failed]` | 7/10 | B, D | Reads batch from store, fetches interactions per message, groups failures |
| 5 | Tenant readiness check | `tenant doctor [--test-contact <id>]` | 7/10 | C | Sequence of channel/config/antispam/keywords/messageability probes with checklist exit |
| 6 | Conversation timeline | `conversations timeline <conv-id>` | 7/10 | A, C | SQL join over conversations + messages + participants + interactions |
| 7 | Stale finder | `conversations stale --older-than 14d --status active` | 6/10 | C | Local SQL: conversations with no message in N days |
| 8 | Failure cluster | `messages failures --since 24h --group-by reason` | 8/10 | A, D | Local SQL over interactions GROUP BY reason |
| 9 | Body+identifier search | `sms search "<text>" [--from +31... \| --to +31...]` | 8/10 | A, B | FTS5 over messages.body + join to participants.identifierValue |
| 10 | Auto-block from STOP fires | `compliance auto-block --since 7d [--apply]` | 7/10 | B | Local query for inbound STOP-keyword messages, emit CSV; --apply pipes to bulk-add |
| 11 | Customer cross-channel history | `messages from <e164>` | 7/10 | A | Joins participants → conversations → messages by identifier |
| 12 | Bulk-rule diff | `workspace rules diff <local.csv> [--apply]` | 6/10 | B | Reads CSV, lists current rules, computes set diff, --apply calls bulk-add |

### Killed candidates

| Feature | Kill reason | Closest surviving sibling |
|---------|-------------|---------------------------|
| `sms costs --since 7d --group-by channel` | Reimplementation: Bird payloads don't include cost — would invent prices | `messages failures` (#8) |
| `conversations sentiment --since 7d` | LLM dependency (classification) | `messages failures` (#8); `messages from <e164>` (#11) |
| `conversations assign <conv-id> --to <id>` | Duplicate of `participants add` + `conversations update` — pure repackaging | Absorb #14 + #4 |
| `bird doctor` (Bird-flavored) | Generator emits framework `doctor`; Bird readiness lives in `tenant doctor` | `tenant doctor` (#5) |
| `conversations watch <conv-id> --poll 10s` | Subset of `sms tail` at conversation grain; debugging value covered by `conversations timeline` | `sms tail` (#1) + `conversations timeline` (#6) |
| `participants orphans` | Framework `orphans` covers it via generated store; borderline novelty | Framework `orphans` |
| `messages export` | Generator-provided | Framework `export` |
| `bird sql` / `bird search` | Foundation, generator-provided | Framework `sql` + `search` |
