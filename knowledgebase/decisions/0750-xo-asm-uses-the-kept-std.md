# 0750: xo asm uses the std that xo build keeps

Status: Accepted (owner, 2026-11-22, xw decision #315): xo asm uses xo
build's caches; step 2 is task #753, parked until after task #725.
Step 1 was built the same day, its gain a third of what this text first
expected (see "Step 1 as built"). (Proposed by Xo Lang 1, 2026-11-22;
task #748, from the owner's
decision of the same day, xw #313, on the narrower footing the lead
agreed: every command uses the kept caches, and one does not).

## Context

Task #735 brought `go test -short` on the timing host from 227 s to 115
to 120 s. On the way a profile of one command, `xo asm` of a 20 line
pattern program, showed std checked from source in every process (check
222 ms of 0.98 s of wall, 1.87 s of CPU), and I reported that as true of
every xo process. It is not. Measured on darwin/arm64, a five line
program whose source changes before each run, caches warm (jobs
l1-748-cmds1 and l1-748-cmds2, 2026-11-22):

| command | wall (s) | CPU (s) |
|---|---|---|
| xo build | 0.25 | 0.34 |
| xo run | 0.22 | 0.29 |
| xo test | 0.28 | 0.42 |
| xo check | 0.05 | 0.05 |
| xo vet, xo refs | 0.03 | 0.02 to 0.03 |
| xo asm | 0.51 | 0.70 |

Unchanged, every one of them takes 0.01 to 0.04 s but xo asm, 0.58 s.

The std is already kept between processes: decision 0220 (the module
check cache), 0380 and 0529 (a std module's checked interface and its
parses from the cache), 0388 (std's declarations from their records)
and the std store (std's objects). compiler/xo main.xo turns them on
for `build`, `run` and `test` only (`o.cmd == "build" || o.cmd == "run"
|| test_stdx`), and the check tools have a cache of their own (0526).
`xo asm` takes the same path as a build up to the assembly and has
none of it: `XO_CACHE_STATS=1` prints `cache chk off` and `cache parse
0/252 reused` for it, whatever XO_CHK_CACHE says, where a build prints
`cache stdx used` and checks in 12 ms.

Who runs xo asm: the codegen pattern suite (`xo dev codegen`, 104
builds, in the gate's codegen step and main's tier), internal/arm64's
and internal/llvm's assembly tests (76 and 19 s of CPU in -short on the
12 core host), and a person or an agent reading the code a function
compiles to, which is what the command is for.

## Decision (proposed)

`xo asm` uses what `xo build` uses to avoid checking and compiling std
again: the module check cache's std side, std's declaration records,
and the front end's body cache. Its output must not change: the
assembly of a program is the same text with the caches on, off, cold
and warm (the goldens under test/codegen and internal/arm64's asm tests
are the proof, with one run of each against `XO_FE_CACHE=off`).

What it does not take: the whole-result caches (an asm run prints, it
does not link), and the std store's objects as they are (assembly text
is not kept in an object; whether std's functions are printed from the
store's parts or skipped unless `--fn` names them is the first thing to
measure).

Steps, each measured before the next:

1. The front end's caches for `asm` (the condition in main.xo; the
   keys already carry the backend). Expect the check to fall from about
   220 ms to a build's 12 to 20 ms.
2. Not compiling what is not printed: with `--fn=NAME` (task #468) only
   those functions and what they inline are built past the front end.
   `xo dev codegen` passes the functions its patterns name. Today
   `--fn` filters the text after everything was compiled (6.3 MB of
   assembly for a 20 line program).
3. A guard: an instruction-count or CPU budget on `xo asm` of one
   pattern program.

## Step 1 as built (2026-11-22)

compiler/xo main.xo: `asm` joins `build` and `run` where the front
end's caches, the lazy parse, the lazy dependencies and std's records
are turned on.

- The assembly does not change: all 104 builds of the pattern suite
  (50 directories, arm64 and llvm, and the targets their patterns
  name), cold and then warm, against main's xo: 0 differ, 639 MB of
  text compared (job l1-748-identity1, darwin/arm64).
- One program, warm: 0.70 to 0.40 or 0.46 s of CPU, the check 221 to
  130 ms.
- The whole suite, which is what the expectation below was about: one
  build at a time 42 to 47 s of wall and 72 to 82 s of CPU with main's
  xo, 35 to 37 s and 70 to 74 s with this one; eight at a time 7.7 to
  7.1 s, 101 and 104 s of CPU. About 15% of the wall, the CPU the same
  within the runs' spread.
- This text first said "about half of each run". That came from
  comparing a warm run with a first, cold one (1.87 s of CPU): main's
  xo already replayed the front end's bodies for asm. Measure the base
  warm and over the suite before quoting a ratio.

What is left in a run is compiling and printing everything reachable
(6.3 MB of assembly for a 20 line program), which is step 2.

## Consequences

- Step 1 alone: about 15% of the pattern suite's wall and a third of
  one warm run's CPU; nothing to speak of in -short. Step 2 is where a
  run's cost is. It will not move -short below where it is; the rest of
  xo's CPU there (about 830 s before task #749) is the tests' own
  programs being compiled, which the kept std already serves.
- One more command whose output depends on a cache being right. The
  module check cache has skipped a body wrongly before (0220's
  addenda; gotchas/module-check-cache-skips-whole-program-passes.md),
  so asm takes `auto`'s rule and its fallback as a build does, and the
  proof run compares against the caches off.

## Alternatives

- **A new cache of the checked std for every command.** What the task
  was first filed as. It exists; only asm does not use it.
- **Leave xo asm as it is and move its tests out of -short.** Done for
  the pattern suite (task #749). It hides the cost and leaves the
  command slow for the person who runs it.
- **A resident compile server (decision 0283).** Holds the checked std
  in memory for every command; not started, and costs memory the
  shared Mac does not have.
