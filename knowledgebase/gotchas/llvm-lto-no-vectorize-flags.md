# -fno-vectorize does not turn off the LLVM backend's vectorizers

Status: Observed 2026-11-23 (task #713, Xo Lang 1).

## Symptom

An `XO_CLANG` wrapper that appends `-fno-vectorize -fno-slp-vectorize`
gives an `--backend=llvm` binary with about the same NEON code as the
default build (veckern on the Mac: 502 vector instructions against 514)
and the same times, so a "LLVM without its vectorizers" column reads as
"the vectorizers do not help".

## Cause

The LLVM backend compiles with `-flto` and links with clang `-O2 -flto`:
the loop and SLP vectorizers run in the LTO link (the linker's LLVM),
where clang's compile-time `-fno-vectorize` does not reach. A fresh
backend cache does not change it (checked: one cache per build, same
counts).

## Fix

Pass the options to the link's LLVM as well:

    exec clang "$@" -fno-vectorize -fno-slp-vectorize -Wl,-mllvm,-vectorize-loops=false -Wl,-mllvm,-vectorize-slp=false

veckern then has 86 vector instructions (the hand written lane code),
and the vectorized kernels slow to native's time (sum_wrap 937 to 4042
us). Count the vector instructions of both binaries
(`otool -tV BIN | grep -cE '\.(2d|4s|16b|8h|8b|2s)\s'` on darwin,
`objdump -d` on Linux) before reading a no-vectorize comparison.
