# A golden input key held each process's scratch paths and unreadable inputs

Status: Observed and fixed 2026-12-08 and 2026-12-09 (task #1836)

## Symptom

The first host 3 proof of input-keyed golden passes recorded 2,074
passes, then reran with nothing changed: 2,063 goldens skipped as
binary identical and 0 as cached. Every golden was still built, and the
input key never matched the recorded one.

## Cause

The input key held every `XO_*` variable of the test process.
internal/arm64's and internal/llvm's TestMain set `XO_BUILD_DIR` and
`XO_CRASH_DIR` to a new temporary directory in each process, so each
`go test` run got new keys. The unit test computed its keys in one
process and could not see it.

The second proof (after that fix) cached 985 of 1,037 arm64 goldens and 0
of 1,037 llvm goldens, for two more reasons:

- internal/llvm's clang cache sets `XO_CLANG` to a wrapper it builds in a
  new temporary directory in each process (`XO_CLANG_CACHED` names the
  clang the wrapper runs), and the key held that path both in the env
  and as the clang whose `--version` it records.
- `xo build --list-inputs` names a derive expansion `FILE.xo#derive`
  (and `#fails`), which is no file: hashing it failed, so every golden
  with a derive had no input key and always built.

The third proof cached 2,064 of 2,074 on a no-change rerun, but a std/toml
edit rebuilt 20 goldens besides its 4 users, for two more reasons the
key's walk of the golden's directory exposed:

- an `xo build` in a golden's directory writes `.xo/cbind/` there (the
  `use c` binding, naming the directory's absolute path), so the
  proof's own `--list-inputs` pass over every golden changed the key of
  all 19 `use_c_*` goldens;
- native_prof_rate runs in its source directory and left a `prof-*`
  temporary directory there on each run, a new key every time.

## Fix

`goldenInputEnvSkip` leaves out the scratch and output location
variables (`XO_BUILD_DIR`, `XO_CRASH_DIR`, `XO_BIN_CACHE`,
`XO_CBIND_DIR`, `XO_GOBIND_DIR`, `XO_DUMP_DIR`, `XO_FE_KEEP_DIR`).
With `XO_CLANG_CACHED` set, the key leaves `XO_CLANG` out and records
the cached clang; a `FILE#...` input hashes FILE. The walk skips a `.xo/` directory, and
native_prof_rate removes its temporary directory (`defer`). `TestGoldenInputEnvScratchPaths`
`TestGoldenInputKeyGeneratedFiles` and
`TestGoldenInputKeyScratchDir` cover them. A golden that writes into its
own directory (it runs there) must remove what it writes. A new variable a TestMain
points at a per-process directory goes in that list too. To check a
change to the key, run two rounds in two processes (record, then
`XO_GOLDEN_PASS_SKIP=1`) on two goldens and look for `cached pass:`
lines. A single process proves nothing.
