# 0836: xo mcp answers from xo lsp's engine

Status: Accepted (owner, xw decision #965, 2026-12-18, item 3: "one
engine for lsp and mcp; mcp gains refs, symbols, hover and vet",
through the lead; stage (a) approved as written; task #2474, from the
#2463 audit). Amends 0261 for `xo mcp` only: the command line lookups
stay stateless.

## Context

`xo mcp` (compiler/cli/servers/mcp.xo) answers every tool by running the
xo command line as a child process (`exec`, with `--json`) and reshaping
its output. Its tools are check, query, edit, explain, fmt, test and
build. It has no references, no symbol search, no type or hover at a
position, and no vet: an agent on MCP greps for uses and reads files for
signatures.

The lookups `xo def`, `refs`, `type`, `doc` and `symbols` (decision 0261)
already run on `xo lsp`'s engine, the lsp Session, but stateless: each
run checks the program from disk. The #2463 audit measured the cost of
that against the warm server:

- `xo type FILE:LINE:COL`: 0.8 to 1.3 s a call; lsp hover 0.2 ms warm.
- `xo refs NAME` in compiler/: about 0.7 s; lsp references 120 ms when
  repeated (task #2473) and 1.2 to 2.7 s for the first request of a name (a one-file module, compiler/).
- completion and the other position requests: the same Session, the same
  caches (task #2472).

An agent asks many lookups in a row about one program, which is the
case a resident session serves and a child per call does not. The two
servers also answered differently where they ran different code: the
audit found references that `xo refs` and `xo lsp` disagreed on (#2469)
and definitions that only one of them got right (#2471).

gopls takes the same path: `gopls mcp` serves its MCP tools from a gopls
session, either its own (headless) or the editor's (attached). That
comparison is from the gopls documentation as remembered, not
re-checked for this record (unverified).

## Decision

1. **One resident Session.** `xo mcp` holds an lsp Session, the type
   `xo lsp` uses (lsp.xo), for the directory it was started in. It
   answers the new tools in process, from the same functions that answer
   the lsp methods. It does not start `xo lsp` or talk to one. The
   existing tools keep running the command line until a later stage
   moves them (point 7).

2. **Disk is the source of truth.** MCP has no didOpen or didChange. Before each
   tool call the server compares the size and modification time of the
   files its views checked, and of xo.mod, xo.lock and xo.work above
   them, with what it recorded at the last check. This is the stamp `xo
   serve` uses (serve.xo, decision 0283 stage 1). A change, a new file
   or a removed one moves the Session's generation, which drops its
   views and the wide checks of task #2473, so the next request checks
   again. With no change the request answers from the warm views.

3. **The new tools**, each answering compact JSON with 1-based lines and
   byte columns, as the command line lookups do (decision 0289):
   - `refs`: `target` is a NAME in any form `xo refs` takes or
     FILE:LINE:COL. It returns the declaration and every reference
     (file, line, col, end_col, and whether it is the declaration).
     A name resolves to its declaration's position first, as
     agent.xo resolves it (decision 0289). The references are then
     the lsp method's (`ref_locations`).
   - `symbols`: with `query`, the lsp's workspace/symbol. With
     `file`, its documentSymbol. Each entry has name, kind, file,
     line and container.
   - `hover`: `position` FILE:LINE:COL. It returns kind, signature,
     doc, the declaration's location, and the expression's type where
     no declaration is named. These are the fields of the lsp hover
     (`describe_at`, `type_at`), split rather than joined as markdown.
   - `vet`: `dirs`. It returns the vet diagnostics the lsp publishes
     (`core.vet_view`), with code, severity, message, position and the
     machine fix when there is one, in check's diagnostic shape.

4. **Conversion at one place.** The lsp answers in UTF-16 code units,
   0-based. The MCP tools convert each location once, through the
   Session's text of the file (the conversion the lsp uses for incoming
   positions, run the other way). No tool computes a location of its
   own.

5. **Equality is tested.** A test runs `xo lsp` and `xo mcp` on the
   same fixture and asks both servers at the same positions: refs
   against references, hover, symbols against workspace/symbol and
   documentSymbol, and vet against the published warnings. Each MCP
   answer, after the conversion of point 4, must equal the lsp answer.
   A second test edits a file on disk between two MCP calls and expects
   the second answer to see the edit (point 2).

6. **One call at a time.** MCP over standard input and output is one
   stream. The server reads a call, answers it, and reads the next.
   A call that arrives while a check runs waits for it and is then
   answered from that check, or from a newer one if its stamp moved
   (point 2). A `notifications/cancelled` for a call still waiting
   drops it with no answer. A running check is not interrupted.

7. **Stages.** (a) The Session, the stamp and the four tools, with the
   tests of point 5. (b) check and query move into the Session, after (a)
   has run in agents' use. Their child-process answers are the reference
   that test (b) compares against. edit, fmt, test, build and explain
   stay child processes: they write files or run programs, and nothing
   there is warm to reuse.

## Consequences

- A lookup after the first one in an MCP session costs the warm path
  (milliseconds to about 0.1 s), not a process start and a check.
- One answer per question across the editor and the agent. A fix to
  the lsp engine (#2467, #2468, #2469) fixes MCP too, and point 5's
  test fails when they part.
- `xo mcp` holds a checked program in memory, as `xo lsp` does: the
  same views, bounded by the same limits (too_wide, the view per open
  directory). It starts its first view on the first lookup, not at
  start.
- The stamp in point 2 walks the checked files on every call: the cost
  `xo serve` pays now. Measured on the Mac (2026-12-18, a stat of each
  .xo, xo.mod, xo.lock and xo.work under the module root and std, the
  median of five warm runs; a Python walk standing in for the Xo one):
  aws/service/ec2 (its own xo.mod), 883 files, 15 ms; compiler/, 1515
  files, 17 ms; std alone, 856 files, 15 ms. A workspace rooted at the
  whole aws repository (6443 files) would pay 215 ms a call, which is
  why the walk covers the files the views checked, not the tree under
  the root. A lookup after an edit pays one check, as the command line
  does.
- The command line lookups stay stateless (decision 0261): a shell user
  or a script gets the answer from disk with no server.

## Alternatives

- **Keep a child per call and add the four tools on `xo refs`, `xo
  type`, `xo symbols` and `xo vet`.** This was the least code: the
  command line lookups exist. But every call pays the 0.7 to 1.3 s of
  the audit. Answers still come from a second code path (agent.xo's
  name resolution and output), which is where #2469 and #2471 parted
  from the lsp. Rejected for speed and for the second path.
- **Attach to the editor's `xo lsp`** (gopls's attached mode). MCP would
  share the editor's views and its unsaved text. But it needs a
  discovery channel (a socket per server) and a rule for answering
  from text the editor has not saved, which an agent editing files on
  disk would not expect. Left for later: point 1 does not rule it out,
  since the Session is the same type.
- **Answer from `xo serve`.** The resident checker caches whole command
  responses by directory stamp. It has no Session to answer positions
  from, and making it one is this decision with a socket in between.
  Rejected.

## Addendum (stage (b), task #2485, 2026-12-19): check and query keep the command's answer

Status: Accepted (lead, xw message #2704, option 2 of #2703, after
option A of #2700 was built and measured).

**Decision.** Point 7's stage (b) does not move the check into the
server. `check` and `query` still run the command line (`xo check
--json`, `xo query --json`), which computes every answer, so each is the
command's by construction. What moves is the reuse: the server keeps each
answer, and a call whose stamp still holds is answered from it without
running the command.

- **What the command reports.** With `XO_INTERNAL_MCP_READS=FILE` in its
  environment, `xo check` (run_check) and `xo query` (semantic_query,
  its one-check path) write to FILE what their check read
  (Checker.reads, check.reads_report): a header line `xo reads 1`, a
  line `dir D` for the directory of every source file each checker read
  (std's too, its files made from the std record included; core
  Session.reads gathers the members of a per module check) and `file F`
  for every file an embed constant embeds, then `end`. The variable is
  internal, for `xo mcp` alone; no user-facing page names it.
- **The stamp (point 2)** of a kept answer covers what the report names:
  the .xo files of each directory (so an edit, a new file and a removed
  one move it), each embedded file, xo.mod, xo.lock and xo.work in those
  directories and above them, and the directories just below each
  directory the call named. The stamp of the earlier answer's files is
  taken before the command runs, so an edit during the run is seen by the
  next call. A report that is missing, cut or not one (mcp_kept.xo
  parse_reads) keeps no answer.
- **Kept.** One answer per command line (the key is its arguments), at
  most MCP_KEPT = 16, the oldest dropped: each is the command's output, a
  few kilobytes. No checker is kept.
- **Never kept.** `check` with `fix` (it writes files), a walk
  (`DIR/...`, whose stamp would be the whole tree), a query whose check
  went member by member (callers past 32 importers) and `query hash`
  (no check): their reports are absent, so the rule above applies.
  `XO_INTERNAL_MCP_KEEP=off` keeps nothing: the reference server of the
  equality test.

**Why option A was dropped.** Option A ran `xo check`'s loader
(core.load_check) in the server's process and kept the answers there.
It answered the same text as the command on every test call, but on
compiler/xo (the Mac, support check on, interleaved rounds of six
calls with an edit before each, heavy.sh c1-2485-ab1) a check after an
edit took 4.86 and 4.76 s in process against 4.47 and 4.37 s as a child,
about 9% more, and the server's resident set stayed at about 2.0 GB
after its first check and 2.2 GB after 20 (c1-2485-mem1, c1-2485-ab1),
against 7 MB. Nothing was kept but JSON: the size class free lists keep
the check's peak, and decision 0676's page sweep returns idle pages on
Linux only, so on darwin, where agents run `xo mcp`, the memory stays
(task #2495 files the darwin sweep). A check after every edit is the
case MCP_INSTRUCTIONS asks agents for, so A made that case slower and
held the memory for the win of unchanged repeats alone, which the
hybrid keeps.

**Tests.** TestMCPCheckQueryMatchChild asks a keeping server and an
`XO_INTERNAL_MCP_KEEP=off` one the same 31 calls (a clean package, an
error, an error with a machine fix, `fix=true` on two copies, the module
root, a two module workspace, every query kind, repeated calls answered
from what was kept, and error answers) and requires the same text.
TestMCPCheckSeesDiskEdit edits an imported package, a doc comment and a
new file between calls; TestMCPCheckSeesOtherModuleEdit edits a file of
another workspace module the checked package imports. A build whose kept
answers never go stale fails both on five calls (heavy.sh c1-2485-mut2).
mcp_kept_test.xo
holds that a missing, cut or foreign report keeps nothing.

**Consequences.** On compiler/xo (the Mac, a quiet round of ten calls
each, heavy.sh c1-2485-hyb-meas): an unchanged repeat answers in 0.00 s
against 4.28 s for the first call; with an edit before each call the
median is 4.26 s kept against 4.30 s with nothing kept (each runs the
command), and the server stays at 8 MB resident against 7 MB. A stamp
walks the directories the answer's check read, std's included, at
each call to that answer.

## Addendum (task #2500, 2026-12-19): the tools hold the McpLsp alone

The lookups changed the resident McpLsp inside `Mutex.with`, whose
closure keeps the value it was given (core 5.4), so the Session's views
map was shared at every store, became a log table (decision 0291) and
kept each replaced check: about 1.6 GB more per on-disk edit (on
compiler/, 3,070 to 11,296 MB over five edits). A tool now takes the
McpLsp out of its mutex (take_lsp: an empty one stays; xo mcp serves one
call at a time), works on it as its only holder and puts it back
(put_lsp): 3,957 MB at each of the five edits. The check and query
tools' kept answers go the same way. gotchas/mutex-with-map-log-keeps-replaced-values.md.
