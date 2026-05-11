# Polish Pass — bird-pp-cli

## Result
- ship_recommendation: ship
- further_polish_recommended: no

## Deltas
| Gate | Before | After |
|---|---|---|
| Scorecard | 87/100 | 87/100 |
| Verify | 100% | 100% |
| Dogfood | PASS | PASS |
| Tools-audit | 3 pending | 0 pending |
| Publish-validate | FAIL | PASS |

## Fixes Applied
- Generated tools-manifest.json via mcp-sync (publish-validate manifest check)
- Copied phase5-skip.json into $CLI_DIR/.manuscripts/<run-id>/proofs/ (publish-validate phase5 check)
- Wrote mcp-descriptions.json overrides for workspace_antispam_get + workspace_rules_delete (thin-mcp-description)
- Ran mcp-sync to propagate description overrides
- Marked missing-read-only on `reconcile` accepted (heuristic false positive; --retry-failed mutates external state)

## Skipped Findings
- missing-read-only on `reconcile`: false positive
- Phase 4.85 output review: SKIP (no live API key)

## Remaining Issues
None blocking. Sub-max scorecard dims (insight 4/10, mcp_tool_design 5/10, workflows 6/10, cache_freshness 5/10) are structural to the API surface, not polish-addressable.
