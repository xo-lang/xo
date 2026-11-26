# A native runtime message change breaks the wasm run of the same golden

Status: Observed (2026-11-25, task #937; the change was 9f51f06364, task
#842).

## Symptom

Main is red on wasm only: internal/selfhost `TestSelfhostWasm/NAME` and
`TestWasmCommandGoldens/goldens/NAME` fail for a golden whose native
runs (internal/llvm `TestGolden`, internal/arm64 `TestGoldenRun`) pass.
The diff is the fault or error text.

## Cause

The goldens under internal/llvm/testdata/golden are run by the wasm
tests too. Those read `want_wasm.txt` when the golden has one and
`want.txt` otherwise (internal/selfhost wasm_test.go, wasm_cmd_test.go).
The wasm runtime is its own code (compiler/wasm rt*.xo), so a message
changed in std/native/llrt alone leaves wasm printing the old text,
against a `want.txt` that now holds the new one. Task #842 made the
native deadlock fault (XO-F001) name where it happened and the blocked
tasks; the wasm runtime still prints one line, and deadlock_real had no
`want_wasm.txt`.

Not established: why the push did not see it. It changed std/native/llrt,
for which pushq asks the `wasm` step (a targeted `TestSelfhostWasm`);
whether that step ran this golden was not checked (unverified).

## Fix

- When a native runtime message changes, grep the goldens for the old
  text (`grep -rl OLD internal/*/testdata/golden`) and, for each one the
  wasm tests run, either make the same change in compiler/wasm or add a
  `want_wasm.txt` with the wasm form. Run `TestSelfhostWasm/NAME`.
- A note added to a golden's `main.xo` goes below its code when
  `want.txt` names source lines (deadlock_real names lines 8 and 9).
- `TestWasmCommandGoldens` needs wasm-tools and is skipped on the Mac;
  it runs on the host.
