# 0283: A persistent compile server for the edit loop

Status: Accepted (owner, 2026-10-30; built after decision 0388 settles). Previously proposed (xo-fa, 2026-10-20; owner-approved direction through
the lead: a design record first, target a one-constant edit of xo from
6 to 8 s down to 1 to 2 s). Not started: the in-process caches below
come first, and the server is measured against them.

## Context

The agents' inner loop is rebuilding xo after an edit. Measured on the
development Mac on 2026-10-20 (main's xo, a one-constant edit and a
body-only edit of compiler/cli/core/fix.xo after a warm build, three
edits each, load 19 to 50, so wall times are noisy; decision 0271's
"What is left in an edit" section):

| Phase | Time of an edit |
|---|---|
| check | 0.75 to 0.94 s (0.22 to 0.27 s when unchanged modules are skipped, XO_CHK_CACHE=1) |
| ssa (the front end cache's commits, fe.build 0.5 to 0.7 s) | 0.67 to 0.98 s |
| inline (keys, apply, verify) | 0.75 to 0.85 s |
| insert_rc | 0.50 to 0.57 s |
| prune_unwind, add_landings, cleanup | about 0.5 s |
| emit | 0.4 to 0.48 s |
| assemble | 0.26 to 0.42 s |
| link | 0.36 to 0.38 s |
| fn_keys | 0.12 to 0.20 s |

Wall 4.6 to 5.8 s at moderate load, 7.2 to 8.4 s of CPU, peak memory 5.0
to 5.6 GB (about 3.1 GB when unchanged modules' checks are skipped). A
build starts from nothing each time: it parses or loads every file,
reads and decodes every cache entry it uses (fe.read, packs), commits
every front end entry (fe.build is mostly commits: 8,425 of 8,618
bodies hit on a warm build), and computes every key again. That fixed
work is most of an edit.

`xo serve` exists (decision 0178 stage 5, 0190): a Unix socket server
(compiler/cli/servers/serve.xo, `<user cache>/xo/serve.sock` or
$XO_SERVE_SOCKET) with a JSON line protocol, which runs each command as
a child (XO_NO_SERVE=1) and caches whole responses of `xo check` and
`xo query` keyed by the directories' file stamps. The CLI forwards only
check and query to it (compiler/xo main.xo forward_cli).

The Mac is shared by several agents and has 24 GB; on 2026-10-20 it ran
out of memory three times with two heavy jobs, and heavy.sh now runs one
at a time. A resident process holding gigabytes between builds competes
with every other agent's work.

## Decision (proposed)

1. Extend `xo serve` with an in-process `build` operation, not a child:
   the server holds the state of the last build of each build target
   (working directory, command line without -o, target; the key the
   packs use) and builds the next one from it. The CLI forwards `xo
   build` and `xo run` when a server for the same xo (cache_id, decision
   0275) and std is running; otherwise it builds itself, as today.
2. What the server keeps per build target, each validated like the
   on-disk caches it shadows: the parsed files (path, size, modification
   time, then the content hash), the checked modules (the module check
   cache's rule, XO_CHK_CACHE=auto: a module whose sources and imported
   interfaces are unchanged and whose bodies all replay is not checked
   again), the decoded front end entries and back-end entries and parts
   (no read, no decode), and the keys computed (fe keys, inline keys,
   fn keys) of the functions whose inputs did not change.
3. The output is the one-shot build's, byte for byte: `xo serve
   --verify` builds each request in process and as a child and compares
   the binaries; the identity scripts and the fixed point run through a
   server too before it is on by default.
4. Memory is bounded: the server keeps one build target unless asked for
   more, exits after an idle time (default 10 minutes), drops its state
   when the process's resident memory passes a cap (default 3 GB,
   XO_SERVE_MAX_GB), and never starts on its own: `xo serve` is run on
   purpose (an agent's edit loop, `xo run --watch`, decision 0267).
5. Order of work, each measured before the next: (a) the in-process
   caches that also help one-shot builds land first: closures in the
   front end cache (0271 step 1b relocations, in progress) so
   XO_CHK_CACHE=auto skips most modules, then the remaining relocations;
   (b) a server prototype that keeps only the parsed files and the
   decoded entries, measured on the edits above; (c) the checked modules
   and the computed keys; (d) default for `xo run --watch` only.

## Consequences

- An edit of xo through a warm server skips the parse, the cache reads
  and decodes, most commits and key computations: the target is the
  edited module's check, its bodies' SSA, and the per-function back end
  work of what changed, plus the link (about 0.4 s today; incremental
  linking is a separate, later item).
- A long-lived process is a new failure mode: stale state is prevented
  by validating every kept item as its on-disk cache entry is validated,
  and by keying the server on xo's cache_id and std; a server whose xo
  was rebuilt refuses requests from another xo (the client then builds
  itself).
- Memory competes with other work on a shared Mac: the cap, the idle
  exit and the opt-in start keep it from running unattended.
- The one-shot path stays the reference and keeps every cache it has:
  a build without a server is never slower than today.

## Alternatives

- Only on-disk caches (today's path, extended): every build still pays
  the fixed reading and decoding; measured, that is most of an edit.
- Forking a warm process per build (a zygote): saves start-up only, not
  the reading and decoding the parent would have to share.
- A daemon started automatically by the CLI: rejected for the shared
  Mac's memory (decision point 4).
- Per-module separate compilation (decision 0220 stage 3): a larger
  change to code generation; the server keeps whole-program compilation
  and its output.

## Where an edit's time goes, and what a server can remove (xo-fa, 2026-10-21)

Measured with the front end cache's closure relocation in (176bd7c3),
XO_CHK_CACHE=auto, a warm build of xo then one constant edit and three
body-only edits of compiler/cli/core/fix.xo (load 20 to 25, phases of
at least 100 ms, in ms):

| Phase | Edits |
|---|---|
| check | 869 to 921 (auto skipped 3 of 21 modules: generic bodies kept the rest, fixed by ModEntry.eager) |
| fe.build (front end commits) | 487 to 532 |
| ssa | 614 to 1,203 |
| inline (keys 163 to 172, apply 372 to 460, verify 372 to 419) | 748 to 838 |
| insert_rc (borrows 344 to 377, plan 473 to 520, keys 125 to 140) | 540 to 589 |
| prune_unwind, add_landings, cleanup | 109 to 113, 156 to 160, 243 to 268 |
| fn_keys | 126 to 147 |
| emit | 435 to 494 |
| write | 206 to 1,522 |
| assemble | 690 to 2,226 |
| link | 417 to 458 |

Wall 5.5 to 8.3 s, user 8.3 to 8.4 s, peak 5.9 to 6.5 GB. No phase that
only reads or decodes a cache (fe.read, inline.read, insert_rc.read,
run_cache) reached 100 ms. The time is in passes over every function of
the program: the checker's bodies, the commits, the inliner's keys and
verify, insert_rc's borrow and plan analyses, the unwind passes, the
function keys, emit of the whole module, assembling and linking. A
server that keeps parsed files and decoded entries (step (b) above)
removes the process start and the reads, well under a second.

What follows from it, ranked by the time each can remove:

1. Reuse per-function results of the whole-program passes when a
   function's inputs did not change (its key, and the keys of what the
   pass reads across functions): insert_rc's borrows and plan, prune,
   landings and cleanup, inline apply and verify, emit. Each is a cache
   keyed like the ones the build has (fn_keys), so it helps a one-shot
   build too and needs no resident process.
2. Assemble and write: the text assembly of the whole module (0.7 to 2.2
   s with write): direct machine code (plan-direct-machine-code, after
   native --race) or per-function object caching.
3. The checker: ModEntry.eager lets auto skip the modules with generic
   functions; measured next.
4. The server (this decision) for what is left: the start, the reads,
   and the commits of unchanged bodies (fe.build 0.5 s), by keeping the
   last build's module in memory.

A server's in-process build also needs the driver not to exit on an
error: compiler/xo exits from 73 `fail` calls and 42 `os.proc.exit`
calls. Options: fork a child per request from the warm server (exits
stay; needs an rt fork for darwin, linux has llrt linux.fork, and a
reset of the worker pool in the child, whose threads do not survive a
fork), or return errors from the driver (about 115 call sites).

## Stage A: incremental borrow inference (2026-10-21, xo-fa)

insert_rc's borrow inference (0.39 to 0.50 s of a warm edit of xo)
scanned all of xo's functions at least once in every build. Now each
function gets a body hash (ssa borrow_hash: the compiler's identity, the
target, the function in full after reuse_var_params with its types by
key, and whether each name it uses names a function), and the build
target's pack keeps the last build's flags by body hash (<slot>/borrow/
list). A function whose hash the record has and none of whose callees,
transitively, is new or changed keeps its recorded flags; the rest (the
new or changed functions and their callers, closed) start from
"borrowed" and run the rounds against those. That gives the full
inference's flags: a function outside the set reads only its own body
and its callees', all outside the set, so its part of the greatest
fixed point is the last build's, and the rounds give the set the
greatest fixed point against it. Starting every function from its
recorded flags would not: a callee that stops consuming a parameter
(owned to borrowed) must make its callers borrowed again, which the
rounds, only ever going from borrowed to owned, cannot do.

Verify mode runs the full inference; XO_BORROW_CHECK=1 runs both and
fails the build when they differ; --phase-times prints `cache borrows
KEPT/TOTAL kept`. Test: internal/arm64 TestBorrowIncremental (a callee
edited from consuming its list to not and back, each build checked and
compared with the cache-off build).

## Stage B: inline hits left undecoded (2026-10-21, xo-fa)

A warm edit of xo decoded every inline cache hit (10,207 functions;
ssa.decode_func 0.72 s of CPU) though one function's code changed. Now
an inline entry (v7) holds the function's body facts (ssa bodyfacts.xo:
its value count, entry parameter types, each value's name with its
opcode and whether a block holds it, whether an instruction faults by
itself, its immortal return fields) next to the function, and a hit no
computed function inlines stays undecoded: a shell with the fields
before its body (ssa func_head_of_entry), its facts in Module.facts, its
entry in Module.lazy. The readers after inlining take the facts through
accessors (block_names, taken_names, value_count, param_types,
value_names, fault_facts, immortal_returns_m): dead function removal,
addr_taken, part_bounds, fn_key and func_sig, by_ref_of, may_fault, the
verifier's keys and its immortal returns. A function is decoded
(force_lazy) where its body is read: the functions the verifier checks
(their verify keys not seen before), and in generate_cached the
functions of a part whose part entry misses and whose own fn entry
misses, main, and the exports. Only where the per-function cache is
used (arm64, no XO_PASSES or --race, not --release, verify or `xo asm`);
XO_LAZY_INLINE=off turns it off. fn_key faults on a function with facts
and no cache key (its key prints the body).

## Implementation stages (xo-lang-4, 2026-11-05; lead-approved order)

The 2026-11-05 measurement (bench/results/edit-loop-2026-11-05.md, "A
resident compiler") changed the order of point 5. On linux/arm64, a warm
edit to compiler/ssa built in 15.9 s through xobuild. Two cache bugs, not
process state, took most of that: cc object keys that carried the build's
random directory (9.2 s of assembling) and a dropped first pass (about
2.4 s). Without them a resident process could save at most about 1.5 s,
at about 3.3 GB. The lookups (def, refs, type, doc, symbols) were the cold
cost an agent pays most often (0.2 to 0.7 s each). They did not go through
the server, and the server's cached check missed edits outside the checked
directory. The stages now:

1. The lookup server.
   - (b) First: the response cache stamps each checked directory's module
     root (and std), not only the directory itself. A stale "ok" is a
     correctness bug.
   - (a) Then: def, refs, type, doc and symbols are forwarded to `xo serve`
     and answered through the same cache.
   - (c) Then: each lookup is measured cold against warm, with the server's
     RSS.
2. The build cache fixes that help one-shot builds: the cc object key
   and the dropped first pass, measured warm before and after (each
   outside this decision; listed here because the ceiling depends on them).
3. Remeasure the warm edit after stage 2. If what a resident process can
   still remove (cache reads and decodes, keys) is worth its memory, build
   point 5 (b) to (d) as written. That includes the driver's roughly 115
   exits, which must become returned errors, or a forked child per
   request.

## Prototype: `xo test` through a kept in-process worker (xo-lang-1, 2026-12-06; task #739, owner-approved opt in)

Opt in, both switches needed, nothing changes without them: the server started with
`XO_SERVE_INPROC=1` runs a forwarded `xo test` in a kept worker, and a client forwards
`xo test` only with `XO_SERVE_TEST=1` (`XO_TEST_SERVE` is taken by test children).

- compiler/xo main.xo: main's build, run and test tail is `build_run_test(os, args, warm)`,
  returning the exit status instead of ending the process at each of its exits.
- compiler/xo testeach.xo: `xo dev test-each` reads one request a line (`OUT\tERR\tWD\tARGS...`),
  runs `xo test` in process with the parse cache carried between requests, and prints
  `== done CODE MS N`. Its Os keeps the request's output in memory and writes it to OUT and
  ERR, also when a build failure deep in the compiler ends the process (ExitProc's exit);
  relative paths and the working directory are the request's (WdFs); a child process starts
  in the request's directory unless its Cmd names another (ExitProc.cmd and run).
- compiler/cli/servers serve.xo: the worker starts on the first request and is kept; a
  request that ends it is answered with what it wrote and its exit status, and the next
  request starts a new one.
- Test: cmd/xo TestServeTestWorker (a passing run as one-shot's, a build failure, a new
  worker after it, an edited test, `pwd` in a `--real` test and a `use c` module served
  from a server started elsewhere, a forwarding client).

Measured on host 1 (exclusive timing lease, 2026-12-06; notes t1567/warm2-h1.log): the
#1567 reproducer (a 10-file module using std/http, std's test variant built), 10
interleaved one-line body edits: one-shot `xo test` median 465.5 ms (456 to 529), served
median 336.5 ms (331 to 345), 0.723; outputs identical 10 of 10. The server is 15 MB
resident, its worker 513 MB. These are paired medians of a workflow, not an `xo bench --ab`.

Known gaps before any default: the worker's memory has no cap; the compiler reads the
process's directory in many places and the worker covers them through its Os (Fs, Proc),
so a direct system call that bypasses Os would still see the server's directory; a
default-on path is the owner's decision.
