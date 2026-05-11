# USPTO Patents CLI Brief

## API Identity
- Domain: Intellectual property / patent data (United States Patent and Trademark Office)
- Users: Patent attorneys, IP analysts, inventors, patent researchers, prior art searchers, startup founders, AI agents performing patent landscape analysis
- Data profile: Structured bibliographic data (JSON), file wrapper documents (PDF/XML), search with OpenSearch query syntax. ~12M+ patent applications, 4M+ granted patents, PTAB trial proceedings, assignments, continuity chains.

## Reachability Risk
- [Low] ODP API verified live (HTTP 200 with valid API key). PPUBS session creation also verified (HTTP 200). PatentsView is dead (shutdown March 2026). Office Action APIs decommissioned May 29, 2026.

## Top Workflows
1. **Patent lookup** — Get full application data by application number or patent number (resolve grant→app number automatically)
2. **Patent search** — Search by inventor, assignee, date range, status, type, art unit, docket number using OpenSearch syntax
3. **Prosecution history** — View transactions/events, continuity chains (parent/child), assignments, attorneys of record
4. **PTAB proceedings** — Search IPR/PGR/CBM trial proceedings, decisions, and documents
5. **Portfolio analysis** — Search all patents by assignee/applicant, track status, compare filing dates

## Table Stakes
- Patent lookup by number (application or grant number)
- Full-text search across patent fields
- JSON/table/CSV output for all commands
- Pagination handling for large result sets
- Patent number normalization (accept any format: grant number, application number, pub number)
- Status code lookup
- Attorney of record lookup
- Foreign priority claims

## Data Layer
- Primary entities: Patent applications (metadata, status, filing date, grant date, inventors, applicants), assignments, continuity relationships, transactions, PTAB trials/decisions/documents
- Sync cursor: Last search timestamp per entity type
- FTS/search: SQLite FTS5 over synced patent metadata for offline search

## Codebase Intelligence
- Source: patent-dev/uspto-odp Go client
- Auth: API key via `X-API-KEY` header, env var `USPTO_API_KEY`
- Data model: Applications as primary entity, with sub-resources (adjustment, assignment, attorney, continuity, foreign-priority, transactions, documents, associated-documents, meta-data)
- Rate limiting: 60 req/min for API calls, 4 req/min for file downloads
- Architecture: OpenAPI-generated client with wrapper methods for patent number resolution, continuity chain traversal, and assignment lookup

## Product Thesis
- Name: USPTO Patents CLI
- Why it should exist: No Go CLI exists for USPTO patent data. The patent-dev Go client is library-only. The MCP servers (patent_mcp_server, ip_tools) are Python and don't offer offline search, local caching, or composable shell output. Patent attorneys and IP analysts need quick command-line access for due diligence, prior art, and portfolio management without opening a browser.

## Build Priorities
1. Patent search and lookup with automatic number resolution
2. Prosecution history commands (continuity, assignments, transactions)
3. PTAB trial search and lookup
4. Local SQLite cache with offline search
5. Transcendence features (family tree visualization, portfolio dashboard, prosecution timeline)
