# 0832: pkg.xolang.org search and catalog in a Worker with D1

Status: Accepted as step 1b, one Worker with no D1 (owner ask #960, said
yes 2026-12-18 8:20am; live since 8:35am). Items 2 and 3's D1 are not
taken. Proposed by xo-1, task #2402, 2026-12-17 (owner direction: decision
#941 and "a Worker with a SQLite DB"). Amends 0589. What shipped:
"Outcome" below.

## Context

Decision 0589 serves pkg.xolang.org as static files in R2. Its search is
a static index too: the builder (xo-lang/pkgsite builder/search.py)
writes a base file and shards named by their content's hash, and the
browser fetches the shards a query needs. Every build regenerates the
whole index.

Measured on 2026-12-17 (GitHub Actions runs of xo-lang/pkgsite build.yml):

| Run | Build (render) | Upload to R2 | Files uploaded | Unchanged, skipped |
|---|---|---|---|---|
| 49983708176 (std 0.63.2) | 170 s | 1214 s | 43,597 | 3,041 |
| 49961361211 (scheduled) | | | 42,383 | 4,859 |
| 49946263466 (restore) | | | 44,882 | 3,252 |
| 49702426634 (scheduled) | | | 42,719 | 3,626 |

The upload is 88% of the run. Run 49961361211's artifact holds 47,090
search files (search/x 42,026, search/p 3,515, search/q 1,548) and about
150 pages. Between two full-catalog runs (49961361211, 49983708176) only
953 of the 42,026 x/ files have the same content, and none the same name:
x/ files live under x/H/, H a hash of all of them, and their symbol IDs
are global rank positions, so any added or changed package shifts the IDs
in every posting page and chunk. Making the build deterministic does not
help; the format is not incremental. Each run is also 43,000 R2 Class A
writes ($4.50 per million past the free million a month, 0568).

Can Xo serve the Worker? Checked on this Mac on 2026-12-17 with workerd
2026-12-16 (Cloudflare's open source Workers runtime, run locally; no
account, nothing deployed):

- An Xo `wasi:http` component (`xo build --targets=wasip2/wasm`, xo at
  426ceefff9) runs in workerd: its core module is imported as a Worker
  wasm module, and the `wasi:http` 0.2.0 imports are the JavaScript of
  internal/selfhost/testdata/wasm_http/host.mjs, fed from the Worker's
  Request. `GET /` and `GET /search?q=xml` answered 200 in 1 to 7 ms, an
  unknown path 404.
- D1 is asynchronous and the component's imports are synchronous. With
  JSPI (`WebAssembly.Suspending` on an import, `WebAssembly.promising` on
  the handler) the component waited on an async import (a 50 ms timer
  standing in for a D1 query) and answered after it (81 ms). So a D1 query
  can be a synchronous call in Xo.
- Unverified: that production Workers enable JSPI as local workerd does,
  and the Worker's cold start with a 560 KB module. Both need a deploy.

## Decision (proposed)

1. Pages stay static in R2 (0589 unchanged): a module version's pages are
   written once, by the build that renders them.
2. Search and the catalog move to a Worker on pkg.xolang.org/search and
   /catalog with a D1 database (SQLite): a table of packages (path, module,
   version, summary, rank) and one of symbols (package, name), with
   SQLite's FTS5 for the substring and prefix queries the shards answer
   today. A build upserts the rows of the versions it built; nothing is
   regenerated. The browser's search box calls /search?q=.
3. The Worker is Xo: a `wasi:http` component with a small JavaScript host
   (the shape of host.mjs) that gives it D1 through JSPI. If production
   Workers lack JSPI, the fallback is the same Worker with its D1 query in
   the JavaScript host and Xo rendering the answer.
4. A build then uploads only the pages it rendered: a std release's about
   110 modules, a scheduled run's new versions. Target: a whole run in a
   few minutes, measured per step on real runs before and after.

Step 1b (below, measured 2026-12-17) answers search from one Worker
with the index packed into it and no D1: every measured query under 10 ms
of CPU, answers equal to today's script on the whole suite. If the owner
takes it, item 2's D1 is not needed for search: a build packs the index
and deploys the Worker (the deploy token is then the owner's call, as in
"The build's token"), pages stay in R2, and the 47,090 shard files leave
R2 as in step 4. The catalog route would read the same packed file.

## Rollout

0. A throwaway Worker on workers.dev (no D1, no custom route) serving the
   Xo component of the local check: verifies JSPI in production (an async
   import the component waits on) and measures cold start and CPU time per
   request. Deleted after.
   Measured 2026-12-17, 7:26pm (the lead, wrangler on the Mac, Free plan,
   deployed then deleted): JSPI works in production (/now answered with
   x-jspi-waits 1). /search?q=xml, 20 requests from the Mac: cold 83 to
   94 ms wall; warm minimum 66 ms, median 83 to 86 ms, p90 92 to 102 ms.
   CPU per request from 20 tail events: minimum 0, median 2, maximum 4 ms;
   all 20 outcomes ok, none exceededCpu. So the component fits Free's
   10 ms of CPU for this route, with room for a D1 query's own time
   (which step 2 measures).
   1b. The owner asked (2026-12-17, lead message #2537) whether search
   can skip D1 and run in one Worker. Built and measured the same night
   (xo-1, task #2402; pkgsite branch xo-1-2402-pack): builder/searchpack.py
   packs the live index (pkg.xolang.org/search/index.json, 1,873 packages,
   637,212 symbols) into one binary file that worker/main.xo, an Xo
   `wasi:http` component, embeds (`embed("search.bin")`) and reads in
   place. One instance serves every request of an isolate. Symbols are
   numbered in rank order (the single-index script's tiers, case, length,
   path, index order), each a list of parts in a dictionary of distinct
   parts; postings from each part to its symbols are in rank order, so for
   each rank key the search merges only the postings that can hold that
   key's rows and stops at 50. Lowercase and case-sensitive trigram tables
   and lists of the first symbols of large prefix ranges and common
   trigrams bound the merges. Locally its answers equal the single-index
   script's (tests/search_rank.js) on all 240 queries of the suite (the
   live sample, edge cases, dot-spanning and sparse exact-key queries).
   The same queries against SQLite (the D1 schema, branch xo-1-2402-step1,
   pkgsite PR 19): equal answers, median 7.5 ms, p90 25.9 ms, max 228 ms
   locally, before any network or D1 cost.

   Three throwaway deploys (the lead, wrangler 4.175.0 on the Mac, Free
   plan, workers.dev, deployed, measured with measure.sh's queries and the
   tail's cpuTime, then deleted):

   | Deploy (2026-12-17) | Upload (gzip) | Cold request | CPU per request (tail) | Over 10 ms |
   |---|---|---|---|---|
   | v1, 9:01pm: a linear scan of names in rank order | 34,552 KiB (9,871) | 119 ms | median 72 ms, max 234 | most: D 145 to 234, client. 106 to 120, example 108 to 121 |
   | v2, reported 9:26pm: part dictionary, rank-order postings | 45,392 KiB (16,728) | 160 ms | median 3 ms over 36 events | D 37 to 63 (each isolate's first request, which built the instance), Nex 24, deserial 17, serialize 14 to 18 |
   | v3, reported 9:46pm: v2 plus the trigram and hot-list tables, the instance built and warmed at isolate start | 53,315 KiB (20,055) | 1,826 ms wall (one sample) | median 2 ms, max 9 over 40 events, all ok | none (googlecl 8 to 9, acco 8, tlis 6, D 1 to 4) |

   v3 meets Free's 10 ms of CPU for every measured query. Its startup,
   profiled locally (`wrangler check startup`), is 30 ms of CPU of the
   1 s limit (11 ms without the five warm-up searches), so the one 1,826
   ms cold request is still unexplained (the first fetch of a 53 MB
   script into that location is the likely cause); the startup time
   wrangler deploy prints and a second cold sample settle it. The upload
   is 53 MB of the 64 MiB limit; the index grows with the catalog, so the
   pack's size is checked on every build.

1. The search tests (pkgsite tests/test_search_shards.py) are ported first
   into one suite that runs the same queries against the static index and
   against the Worker, and must give the same answers from both.
2. The Worker with D1 on a route beside the static search
   (pkg.xolang.org/api/search), loaded from one full build; the suite runs
   against it on every build.
3. The search box switches to the Worker only once the suite passes there.
   The static index keeps being written and uploaded for one release.
4. Then the shard writer is removed and the search files are deleted
   from R2.

## Rollback

Until step 4, the search box points back at the static index (a one line
change in the home page's script, redeployed by the next build); the
shard writer is kept for one release after the switch for this. After
step 4, a rollback is the previous release's builder, which writes the
shards again in one full run (today's 20 minutes).

## Outcome (2026-12-18)

- Search is the Worker `xo-search` on the route
  `pkg.xolang.org/api/search*`, the Xo component of step 1b with the
  packed index embedded; no D1. A route at `pkg.xolang.org/search` never
  saw `/search?q=`: Cloudflare matches routes on the query string too and
  refuses patterns that name one (API code 10022), so the Worker sits
  under `/api/`, where a small JavaScript wrapper (xo-lang/pkgsite
  worker/live.mjs) maps `/api/search` to the component's `/search`.
- First deploy (the lead, wrangler OAuth on the Mac): Startup Time 110 ms,
  then 122 ms after a redeploy from the current catalog (1,887 packages,
  std at v0.64.1). pkgsite's SearchWorkerTest passed against the live
  Worker with the index it was packed from.
- The home page's script asks `/api/search?q=`; the build writes no
  search shards (pkgsite PR 21, its decision 0004 superseding 0003).
  The shard files stay on R2 for one release as the rollback.
- Size: the first Worker was 60,970,697 bytes, 91% of the 64 MiB limit.
  Pack format XOSRCH03 (pkgsite PR 23, task #2450: u24 and u16 arrays, no
  case-sensitive trigram index, symbol part offsets in blocks of 16) made
  it 46,665,501 (69.5%; live version 17435c25, Startup Time 93 ms) with
  the same rows on 378 live queries and the same query time. build.yml
  stops a deploy over 64 MiB and warns from 90%.
- The build deploys the Worker after each publish (pkgsite build.yml's
  search-worker job), which replaces "The build's token" below: a token
  the owner creates, the repository secret CLOUDFLARE_API_TOKEN, with
  Workers Scripts Edit on the account and Workers Routes Edit and Zone
  Read on the xolang.org zone, plus the repository variable
  CLOUDFLARE_ACCOUNT_ID. Until both are set the job deploys nothing.
- pkgsite PR 22 (task #2402; merged after one scheduled run on the
  shardless build, which gives the before time) makes the upload compare
  only the build's pages with the bucket, by one head-object each,
  instead of listing the whole bucket. Per-step times before and after come from real runs and
  are in task #2402's report.

## Cost (Cloudflare's pages, read 2026-12-17)

| Limit | Free | Paid ($5 a month) | Source |
|---|---|---|---|
| Worker requests | 100,000 a day | 10 million a month, then $0.30 per million | developers.cloudflare.com/workers/platform/pricing |
| Worker CPU per request | 10 ms | 30 s default | developers.cloudflare.com/workers/platform/limits |
| Worker size | 64 MiB uncompressed | same | same |
| D1 rows read | 5 million a day | 25 billion a month | developers.cloudflare.com/d1/platform/pricing |
| D1 rows written | 100,000 a day | 50 million a month, then $1 per million | same |
| D1 database size | 500 MB | 10 GB | developers.cloudflare.com/d1/platform/limits |
| D1 queries per request | 50 | 1,000 | same |

D1 supports FTS5: "D1 supports a subset of SQLite extensions for added
functionality, including: ... FTS5 module ... for full-text search
(including fts5vocab)" (developers.cloudflare.com/d1/sql-api/sql-statements).

The data today (run 49983708176's index): 1,886 packages in 1,837
modules, 735,349 symbols. The first load writes about 737,000 rows plus
FTS5's own index rows, past the Free plan's 100,000 writes a day, so the
Workers Paid plan is needed (inside its 50 million writes a month). After
that a std release writes about 110 packages' symbols (tens of
thousands of rows) and a scheduled run its new versions'. Free's 10 ms of
CPU per request holds for the component alone (step 0: median 2 ms,
maximum 4 ms over 20 requests); a D1 query adds its own, which step 2
measures. Unmeasured: queries a day (pkg.xolang.org
has no traffic numbers yet), the database's size with FTS5 (must stay
under 10 GB; step 2 measures it), and how D1 counts rows read for an FTS5
MATCH (the pricing page does not say; step 2 reads meta.rows_read). At
25 billion reads a month included, reads are not the limit unless a query
scans the symbol table.

## The build's token

One Cloudflare API token, a GitHub Actions secret of xo-lang/pkgsite:
D1 edit on that one database, nothing else (no Workers, no R2, no other
database, no DNS). The Worker itself is deployed by the owner or by a
separate token the owner holds; the build never deploys code.

## Consequences

- The R2 upload drops from about 43,000 files a run to the pages built.
- The search index's 47,090 files leave R2 (deleted once the Worker
  serves search), and builder/search.py's shard writer goes.
- New infrastructure: a Worker, a D1 database and a Cloudflare API token
  for the build to upsert rows. Creating them is the owner's call.
- Search answers come from a query, not a client-side index walk; the
  search tests (tests/test_search_shards.py) move to the Worker's queries.

## Alternatives

- Deterministic shards: tried in analysis; global symbol IDs make nearly
  every shard change on any catalog change (953 of 42,026 reused).
- Stable, append-only symbol IDs in the static index: fewer changed
  chunks, but a gram's posting pages still change whenever a symbol with
  that gram is added, and popular grams are in every run.
- Render every page in the Worker: no page uploads at all, but every
  visit pays a render and xo doc's output would have to live in D1.
- The Worker in JavaScript: works, but Xo should serve its own site where
  it can (0447's wasi:http target).
