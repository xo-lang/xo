# Release evaluation

Decision 0769 item 3 (task #875): before each 0.x tag, the owner's
evaluation stages run on an offload host against the release candidate,
and a FAIL that is a High or security bug holds the tag.

## What runs

`test/release-eval/` holds stages 30 to 37 of the owner's v0.55.1 round
(2026-11-23), as the owner wrote them, with the changes listed below.
Each stage is a directory with a `run.sh` that prints `PASS`, `FAIL`,
`KNOWN` (a filed bug, still there) and `SKIP` lines and exits with its
FAIL count. Most compare Xo with the real library or peer in a Go
program under the stage's `compare/`:

| Stage | Checks | Reference |
|---|---|---|
| 30-regexp | std/regexp matches, submatches, replace, timings, RSS | Go's regexp |
| 31-brotli-image | brotli, png, jpeg, gif: decode, encode, bombs | andybalholm/brotli, Go's image |
| 32-grpc-proto | std/grpc in both roles, protobuf wire, `xo proto gen`, hostile peers | grpc-go 1.79, protobuf-go, protocompile |
| 33-encodings | toml, cbor, csv, xml, mime | go-toml v2, fxamacker/cbor, Go's std |
| 34-net-parse | url, netip, uuid, cookies and cookiejar, cron, backoff | Go's std, google/uuid, robfig/cron |
| 35-sql-more | std/sqlite, the MySQL driver, Postgres features, std/migrate | mattn/go-sqlite3, go-sql-driver, pgx v5, goose |
| 36-tls-crypto | std/tls's server and ECH, std/crypto, hpke, bcrypt, otp, x509 | Go's crypto/tls, crypto/x509, x/crypto, openssl s_client |
| 37-ui | std/ui against hostile clients (server fields never leave the server) | gorilla/websocket client |

The stages' `bugs/...` names refer to the owner's bug folder of that
round (kb/bugs.md there), not to files in this repository.

## Running it

On host 2, against a worktree's xo (offload-gate.sh builds it):

    OFFGATE_AGENT=NAME OFF_MAX_MIN=240 HEAVYD_STALL_MIN=60 ~/xo-lead/agents/offload-gate.sh WORKTREE releaseeval

Anywhere with the tools, against one xo:

    XO_CLI=/path/to/xo scripts/release-eval.sh [--out DIR] [30 36 ...]

scripts/release-eval.sh puts that xo first on PATH, runs each stage in
its own process group with a deadline (`RELEASE_EVAL_STAGE_MIN`, 45),
kills that group when the stage ends (servers a stage left behind; no
process is ever found by name), and prints one summary line per stage
with its FAIL and SKIP lines. Exit status: the number of failed stages.
gate.sh's `releaseeval` step runs it with the xo's default settings (the
gate's `XO_BACKEND_CACHE=off` and `XO_INLINE_STRICT=1` left out) and
keeps each stage's log in the gate's logs under `releaseeval/`.

Needs: go (1.26.11 on host 2; GOTOOLCHAIN fetches 1.27.4 for stage 36's
x509 part, and the references' modules come from the Go module proxy),
perl, python3, openssl, curl. Last verified: 2026-11-24 (host 2).

- **Stage 35's MySQL and Postgres parts** need MySQL 8.4 and Postgres 17
  containers: they run only with `XO_EVAL_SQL_PEERS=1` on a host with
  Docker, and otherwise print `SKIP  mysql: needs MySQL 8.4 and Postgres
  17 in Docker ...` (hosts 3/4, off since 2026-11-23). Its SQLite part
  and std/migrate on SQLite always run. The stage removes only the
  containers it started.
- **The Go backend variants** (`XOFLAGS=--backend=go`) run only with
  `XO_TEST_GO=1`: the Go backend and `use go` are being retired (0.56).

## Changes from the owner's scripts

- The owner's `scripts/run-all.sh` (every stage 01 to 37) is not copied:
  its EXIT trap and stage 02 stopped the server with `pkill -f
  "$WORK/server"`. scripts/release-eval.sh replaces it for 30 to 37 and
  kills only the process groups it started.
- Each stage put `~/.local/xo/current/bin` first on PATH, which would run
  an installed release instead of the candidate: it is appended now.
- `/usr/bin/time -l` and `xxd -r -p` (darwin) go through
  `test/release-eval/lib.sh` (`rtime`, `unhex`), which uses GNU time's
  `%e` and `%M` on Linux.
- Stage 35: the `XO_EVAL_SQL_PEERS` switch, its SKIP reason, and a
  cleanup that removes only containers this run started.
- Stage 34 builds its Go reference with `-gcflags=all=-d=fmahash=n`, so
  it computes floats unfused, as Xo does (decision 0287): on host 2, Go's
  arm64 fusion moved 13 of its 2000 backoff delays by one
  (gotchas/go-oracle-fma-arm64.md). The owner's round ran on amd64, where
  Go does not fuse. Only that build: set in GOFLAGS for every stage, the
  flag's "fmahash triggered" lines failed stage 36.
- Stage 31 asks curl for `Accept-Encoding: gzip, deflate` by name: a curl
  built with brotli (Debian's, on host 2) asks for br first with
  `--compressed`, and the check is about the gzip path.
- Stage 32's `interop.xo` is today's `xo proto gen` output: since task
  #869 (b72) a singular message field is `T?`, which the stage's
  committed stubs predated.
- Stage 32 counts two more lines KNOWN: an Xo server answers a
  handler's code 42 as Unknown (2), the closed enum of spec 68 that the
  stage already knew for an Xo client; and grpc-go's "proto: not found"
  may carry U+00A0 after "proto:" (Go's protobuf picks the space per
  binary, internal/detrand), which the Xo client shows as sent.
- Stage 37's soak (task #1655, 2026-12-07) runs 20 rounds and reads RSS
  from round 10 to 20 against the owner's 200 bytes per Msg: rounds 2 to
  6 are the heap's warm-up (about 350 bytes per Msg in a 40 round run on
  host 2, about 30 from round 20 to 40, the live heap flat), which 0.59.1
  failed and ae2cc05a45 met by raising the bar to 400. The 0.59.1 seed
  reads 106, 120 and 117 from round 10 on host 2. The heap keeps freed
  small-class pages (task #1669). Earlier, RSS growth from round 2 to 6
  (task #903):

  | host | bytes per Msg | RSS by round, KB |
  |---|---|---|
  | Mac, darwin/arm64 | 136 (pass) | 21248 22928 25072 26832 27520 28224 |
  | host 2, linux/arm64 | 212 | 17564 19984 22056 23696 25352 28276 |
  | host 2, linux/arm64 | 231 | 16196 20344 23364 25136 25888 29376 |
  | host 2, linux/arm64 | 260 | 18272 20392 25112 26712 27708 30540 |

  A fourth host 2 run (gate at 83bdbadc8f) passed under 200, so the
  growth varies by run. Task #903 tells a leak from RSS accounting
  (XO_HEAPSTATS=maps).
- Stage 33's big.py judges a case that flags superlinear on the median of
  three timed pairs, re-measured interleaved with Go, not on one sample
  (#1859): on loaded host 2 the v0.60.1 tag read Xo 0.12 s at n and 1.98 s
  at 4n for "xml flat elements (n=50000)" while Go's pair, 0.37 s and
  1.24 s, was normal. Seven clean rounds on host 2, one exclusive job,
  gave Xo medians 0.114 s and 0.443 s (growth 3.9 for 4x input, 2.5x
  faster than Go at 4n), with 4n samples spread 0.397 to 0.650 s (about
  60%) where Go stayed within 5%: the one-shot ratio is load sensitive,
  not a std/xml cost. The 1.98 s sample was 4.5x the clean median. A
  standing excess still fails: an injected 2.5 s of CPU on every 4n
  sample is caught by the medians.
- No keys or certificates are committed: the stages generate theirs at
  run time (the owner's throwaway keys were in stages 10 and 18 and
  bugs/, which are not copied).

## Not here yet

- The Windows std-diff (`tools/std-diff` of the owner's Windows round,
  windows-report.md: about 69,000 random cases over 22 std modules
  against Go 1.26) is not in the files the owner provided
  (~/xo-lead/notes/lead/eval-0551/src); it is added once the owner
  copies it.
- Stages 01 to 29 (earlier rounds) and the bug repro checks
  (`bugs/check.sh`) are not part of the release check; 0769 names 30 to
  37 and their successors.
