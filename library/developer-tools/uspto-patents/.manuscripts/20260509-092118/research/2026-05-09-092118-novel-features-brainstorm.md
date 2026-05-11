# Novel Features Brainstorm — USPTO Patents CLI

## Customer model

### Persona 1: Sarah, IP litigation associate at a mid-size firm
- **Today:** Patent Center in one tab, PTAB E2E in another, spreadsheet tracking 15 patents-in-suit. Manual navigation, one-by-one file wrapper downloads, copy-pasting transaction dates.
- **Weekly ritual:** Every Monday reviews active litigation docket, checks for new PTAB filings, pulls updated transaction histories, updates prosecution timeline spreadsheet.
- **Frustration:** Building prosecution timeline across a patent family. A single patent might have 3 continuations, 2 divisionals, and a CIP — each with its own transaction history, assignment chain, and PTAB proceedings.

### Persona 2: Marcus, patent portfolio analyst at a biotech startup
- **Today:** Runs assignee searches in Patent Center, exports to CSV, manually tracks pending/granted/abandoned. No diff capability.
- **Weekly ritual:** Every Friday runs assignee searches for 5 competitors and own company, downloads results, updates master spreadsheet.
- **Frustration:** No portfolio-level view. No change tracking over time.

### Persona 3: Dr. Priya, independent inventor and prior-art searcher
- **Today:** Searches for prior art, clicks into each result, bookmarks, checks prosecution histories one-by-one.
- **Weekly ritual:** 2-3 times per week runs prior-art searches, reviews 20-50 results, checks prosecution histories on top 5-10 hits.
- **Frustration:** The search-to-prosecution-history loop. No way to batch-pull prosecution summaries.

### Persona 4: Agent pipeline (AI/ML team doing patent landscape analysis)
- **Today:** Fragile Python script, manual pagination, sleep-based rate limiting, no checkpoint.
- **Weekly ritual:** Weekly ingestion of new patent data for 10-20 technology areas.
- **Frustration:** No local queryable store. Every analysis requires live API calls at 60/min. Failures require restart from scratch.

## Killed candidates

| Feature | Kill reason | Closest surviving sibling |
|---------|-------------|--------------------------|
| Assignment chain visualization | Already absorbed as feature #5 | Prosecution one-look |
| Claim-narrowing detector | Requires LLM/NLP | Prosecution timeline |
| Art-unit heatmap | Monthly use; superseded by portfolio snapshot | Portfolio snapshot |
| Stale applications report | Thin wrapper over `sql` command | Portfolio diff |
| Bulk sync with checkpoint | Enhancement flag on absorbed `sync`, not standalone | Batch prosecution pull |
| Continuity gap finder | Monthly/audit use; niche | Family tree traversal |
| PTAB exposure check | Too close to piping absorbed commands | Prosecution one-look |
