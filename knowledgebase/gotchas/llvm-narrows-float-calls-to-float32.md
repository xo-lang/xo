# A linux/amd64 LLVM program did not link: undefined reference to floorf

Observed and fixed 2026-12-23 (progen.Float seed 291 and three more of 300,
clang 18; `XO_PROPS_BACKEND=llvm scripts/progen-props.sh`).

## Symptom

`xo build --backend=llvm` on linux/amd64 ends in `undefined reference to
floorf` (or `ceilf`) for a program with `Float(x).floor()` of a Float32 x.

## Cause

clang narrows a rounding of a widened Float32 to the C library's Float32
function where the target has no instruction for it. A linux program links
no C library, and `std/native/llrt/cabi_libc.xo` exported only the Float
functions (trunc, floor, ceil, round, fmod). macOS and arm64 do not show it.

## Fix

The LLVM backend writes truncf, floorf, ceilf, roundf and fmodf next to the
Float exports (`compiler/llvm/gen.xo` exports). They cannot be functions of
`cabi_libc.xo`: an export's Float32 is passed as a double, C's as a float, so
the first try linked and gave wrong numbers. Golden: `f32_round_calls`, which
shows this only on linux/amd64 with `--backend=llvm`.
