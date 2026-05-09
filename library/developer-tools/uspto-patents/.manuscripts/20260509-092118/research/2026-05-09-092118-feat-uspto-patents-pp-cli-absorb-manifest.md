# USPTO Patents CLI — Absorb Manifest

## Sources Analyzed
1. **USPTO ODP API** — OpenAPI 3.0.1 spec, 53 endpoints, api.uspto.gov
2. **patent-dev/uspto-odp** — Go client library with continuity traversal, patent number resolution
3. **riemannzeta/patent_mcp_server** — FastMCP server, 52 tools (20 active post-API-shutdowns)
4. **parkerhancock/ip_tools** — Python MCP + library, 63 tools, async-first, AI-agent-focused
5. **patent-dev/bulk-file-loader** — Go CLI for bulk data file downloads
6. **ip-tools/uspto-opendata-python** — Python client for USPTO APIs

## Absorbed (match or beat everything that exists)

| # | Feature | Best Source | Our Implementation | Added Value |
|---|---------|-----------|-------------------|-------------|
| 1 | Patent search by query | ODP API, patent_mcp_server | `applications search --query` | OpenSearch syntax, pagination, field selection, offline cache |
| 2 | Patent lookup by number | ODP API, ip_tools | `applications get <number>` | Auto-resolves grant→app number, cached |
| 3 | Application metadata | ODP API | `applications meta-data <number>` | Cached, offline-searchable |
| 4 | Patent term adjustment | ODP API, patent_mcp_server | `applications adjustment <number>` | JSON/table output |
| 5 | Assignment/ownership records | ODP API, ip_tools | `applications assignment <number>` | Full chain with conveyance types |
| 6 | Attorney of record | ODP API | `applications attorney <number>` | JSON output |
| 7 | Continuity chain (one level) | ODP API, patent-dev client | `applications continuity <number>` | Parent/child with relationship types |
| 8 | Foreign priority claims | ODP API | `applications foreign-priority <number>` | JSON/table output |
| 9 | Transaction/event history | ODP API, patent_mcp_server | `applications transactions <number>` | Filterable event log |
| 10 | File wrapper documents | ODP API | `applications documents <number>` | List + metadata |
| 11 | Associated documents | ODP API | `applications associated-documents <number>` | Grant/pub XML metadata |
| 12 | Status code lookup | ODP API | `status-codes list` | Offline reference, cached |
| 13 | Search result download/export | ODP API | `applications search --download` | Bulk CSV/JSON export |
| 14 | PTAB trial proceedings search | ODP API, patent_mcp_server | `trials search --query` | Search IPR/PGR/CBM |
| 15 | PTAB trial lookup | ODP API | `trials get <number>` | Full proceeding data |
| 16 | PTAB decisions search | ODP API | `trials decisions search` | Search trial decisions |
| 17 | PTAB decision get | ODP API | `trials decisions get <id>` | Full decision data |
| 18 | PTAB trial decisions by trial | ODP API | `trials decisions --trial <number>` | All decisions for a trial |
| 19 | PTAB documents search | ODP API | `trials documents search` | Search trial documents |
| 20 | PTAB document get | ODP API | `trials documents get <id>` | Full document data |
| 21 | PTAB trial documents by trial | ODP API | `trials documents --trial <number>` | All docs for a trial |
| 22 | Appeal decisions search | ODP API | `appeals search` | Search appeal decisions |
| 23 | Appeal decision get | ODP API | `appeals get <id>` | Full appeal decision |
| 24 | Interference decisions search | ODP API | `interferences search` | Search interference decisions |
| 25 | Petition decisions search | ODP API | `petitions search` | Search petition decisions |
| 26 | Petition decision get | ODP API | `petitions get <id>` | Full petition decision |
| 27 | Bulk datasets search | ODP API, bulk-file-loader | `datasets search` | Find available datasets |
| 28 | Bulk dataset details | ODP API | `datasets get <id>` | Product info |
| 29 | Bulk file download | ODP API, bulk-file-loader | `datasets download <id> <file>` | Download bulk data files |
| 30 | Local SQLite sync | CLI pattern | `sync` | Cache search results locally |
| 31 | Offline FTS5 search | SQLite FTS5 | `search <query>` | Full-text search over cached patents |
| 32 | SQL query | SQLite | `sql <query>` | Direct SQL against local cache |
| 33 | Doctor/health check | Generated | `doctor` | Verify API key, connectivity, rate-limit headroom |
| 34 | JSON/table/CSV output | Generated | `--json`, `--csv`, `--select` | Agent-native output for all commands |
| 35 | Patent number normalization | patent-dev/uspto-odp | Auto-resolve any format | Accept grant#, app#, pub# transparently |

## Transcendence (only possible with our approach)

| # | Feature | Command | Score | How It Works | Evidence |
|---|---------|---------|-------|-------------|----------|
| 36 | Prosecution timeline | `applications timeline <number>` | 10/10 | Calls transactions, continuity, and PTAB-proceedings endpoints, merge-sorts all events by date into single chronological stream with event-type labels | Brief top workflow #3; codebase intelligence confirms separate sub-resource endpoints |
| 37 | Family tree traversal | `applications family <number>` | 9/10 | Recursively walks continuity endpoint (parent→child and child→parent) to build full patent family tree; renders as indented tree or flat table | Brief top workflow #3; Go client confirms single-level continuity endpoint |
| 38 | Portfolio snapshot | `portfolio snapshot <assignee>` | 8/10 | Runs assignee search, syncs to local SQLite, queries locally for aggregate stats: total/pending/granted/abandoned, filing-year histogram, top art units | Brief top workflow #5; IP analysts identified as primary users |
| 39 | Portfolio diff | `portfolio diff <assignee>` | 9/10 | Compares current search results against previously synced SQLite snapshot; outputs new filings, status changes, new assignments as structured diff | Brief top workflow #5; no existing tool answers "what changed?" |
| 40 | Batch prosecution pull | `applications batch-history <number>...` | 7/10 | Accepts list of app numbers (or stdin pipe), fetches transactions + continuity + assignment for each with rate-limit throttling, outputs combined table | Brief prior-art workflow; codebase confirms 60 req/min limit |
| 41 | Related-art cross-reference | `related <number>` | 7/10 | Queries local SQLite for synced applications sharing same art unit, assignee, or inventor; returns ranked matches with overlap dimensions | Brief prior-art workflow; local join produces cross-entity insight |
| 42 | Prosecution one-look | `applications one-look <number>` | 9/10 | Calls status, assignment, continuity, attorney, adjustment, PTAB-search in parallel; renders single-screen current-state summary | Brief data model shows 8+ sub-resources; codebase confirms architecture |
