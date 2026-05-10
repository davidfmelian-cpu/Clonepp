# Build Log — bird-pp-cli (reprint)

## Strategy
Reuse prior research + 12 prior hand-written transcendence files; let the current machine (v4.2.2) produce a fresh generator output for everything else.

## Phase 2 Generate
- Source: $RESEARCH_DIR/bird.yaml (reused from prior manuscript)
- All 8 quality gates passed: go mod tidy, govulncheck, go vet, go build, runnable binary, --help, version, doctor
- One template warning: `workflows/comm_health.go.tmpl` not found (non-fatal, generator skips)

## Phase 3 Build (transcendence)
Reused 12 hand-written transcendence command files from the prior run's in-flight working dir. All compile and tests pass.

| # | Command | File |
|---|---|---|
| 1 | sms tail | sms_tail.go |
| 2 | messages audit | messages_audit.go (+ test) |
| 3 | sms send-batch | sms_send_batch.go (+ test) |
| 4 | sms reconcile | sms_reconcile.go |
| 5 | tenant doctor | tenant_doctor.go |
| 6 | conversations timeline | conversations_timeline.go |
| 7 | conversations stale | conversations_stale.go |
| 8 | messages failures | messages_failures.go (+ test) |
| 9 | sms search | sms_search.go |
| 10 | compliance auto-block | compliance_auto_block.go |
| 11 | messages from | messages_from.go |
| 12 | workspace rules diff | workspace_rules_diff.go |

Plus support: transcendence_register.go (wiring), sms_flat_send.go (flat ergonomic --to/--body wrapper).

## NOT carried over from prior run
- verify_defaults.go: the F2 workaround it shipped is no longer needed since the machine fixed Load() error semantics. (The buildURL-layer residue was handled by narrative re-authoring instead.)

## Generator deltas (machine improvements since prior run)
- config.go.tmpl no longer errors at Load() when endpoint_template_vars is missing; client returns actionable buildURL error instead.
- Highlights bullets in root.go are auto-synced by dogfood from novel_features_built.

## Hand-written code fixes during this run
- sms_flat_send.go: dryRunOK() before --channel-id validation
- sms_send_batch.go: dryRunOK() before --csv/--body-template/--channel-id validation
