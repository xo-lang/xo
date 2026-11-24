# Goldens moved between runners carry the old runner's rules

Status: Observed (2026-11-24, task #821).

## Symptom

After internal/gen's goldens moved to internal/llvm/testdata/golden with
the Go backend's removal, TestSelfhostWasm failed 9 of them (error_frames,
main_custom_err, scope_failure and others): got and want differed only by
the `  at module.fn(args) main.xo:N` lines under the error. TestErrorTracesNative
asked for a frames.txt that none of them had, and the wasip2 run
(TestWasmCommandGoldens) failed the same 9 plus goldens that the old
runner never ran on wasm (processes, file modes, a generic interface
method).

## Cause

Each golden runner has its own rules for want.txt. internal/gen's want.txt
held the whole stderr, frames included; the native and wasm runners drop
indented stderr lines from the run and compare with want.txt as it is,
and keep the frames in a separate frames.txt. A golden moved as it was
brings the old runner's layout, and its new runners' lists (the WASI
limits, the native XO1201 skips) do not name it yet.

## Fix

When moving goldens to another runner, run every runner that will read
them before the push (internal/llvm TestGolden and TestErrorTracesNative,
internal/selfhost TestSelfhostWasm and TestWasmCommandGoldens with
XO_WASM_GOLDENS set to the moved names). For a golden with frames: the
full run goes to frames.txt and want.txt drops the indented stderr lines.
List a real WASI limit in internal/selfhost/testdata/wasm_unsupported.txt
with its area; a construct every native backend refuses (XO1201) goes
under the `native` area.
