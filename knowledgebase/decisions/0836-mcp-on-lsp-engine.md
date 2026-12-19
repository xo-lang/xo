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
