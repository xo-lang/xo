# Metal: storing a float into a `bfloat` needs an explicit cast, and the error shows only at run time

Status: Observed (2026-11-27, the Mac Studio, task #1045).

## Symptom

The Inkling engine's cache kernels were given a type macro (`IKKV`, `half` or `bfloat`) so the key and value
caches could be held as bfloat16. With `IKKV` as `half` everything compiled and passed. With `bfloat` two
unit tests failed with a count of -1 or a plain mismatch, and nothing said why: `mk_kernel` returned an error
the tests turned into a number, and `kcheck.sh` passed, because it compiles the source as it stands (`IKKV`
left as `half`).

## Cause

Metal converts `float` to `half` implicitly in an assignment but not `float` to `bfloat`:

    error: assigning to 'bfloat' from incompatible type 'float'
        kc[ko + at + i] = kr[at + i] * k;

Reading goes the other way without a cast (`float(x)` or arithmetic with a float both work), so only the
writers failed. A kernel compiled with a `#define` ahead of the source is compiled at run time only, so the
offline check never saw the error.

## Fix

- Write `IKKV(expr)` (or `bfloat(expr)`) wherever a float is stored into a bfloat.
- Compile the variant offline before running tests: take the source the program writes
  (`PROGRAM ksrc DIR`), put the define ahead of it, and run the Metal compiler on it
  (`DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer xcrun -sdk macosx -f metal`, then
  `metal -std=metal4.0 -c FILE -o OUT.air`). The first error names the line.
- A test helper that returns -1 when a kernel does not compile should be checked with `>= 0` first, so a
  compile failure reads as one and not as a wrong value.
