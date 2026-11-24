# xo asm --fn found no amd64 function, so every amd64 codegen pattern failed

Status: Observed (2026-11-24, task #841)

## Symptom

`xo dev codegen --backend=amd64 test/codegen/accrange` failed with `no
amd64 code for function "int_step"` on a tree where the function was
plainly emitted, and `xo asm --backend=amd64 --fn=ld32 test/codegen/ldcomb`
printed only `== no function matches ld32`. Every amd64 pattern in
test/codegen failed the same way. No gate noticed, because the gate's
codegen step and the push rules run `--backend=arm64,llvm`.

## Cause

Since task #753, xo dev codegen passes `--fn=NAME` to xo asm.
compiler/arm64/asmfn.xo's `func_sections` then cuts out the named
functions, but it only looked for arm64's `// func NAME` marker. amd64's
AT&T text marks functions with `# func NAME` and comments with `# `, so no
section ever started.

## Fix

`func_sections` now reads both markers and ends a section at a `# `
comment as well (test "func_sections reads amd64's # func markers",
asmfn_test.xo). To check the amd64 patterns, run `xo dev codegen
--backend=amd64 test/codegen` (Mac, cross emitted). It takes seconds, so
run it with any x86 codegen change.
