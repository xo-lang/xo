# A constant's clone put its caller's inlines on the callee's file

Status: Observed (2026-12-08, xo-lang-1, task #1817; TestSepcompStdNearCode
failed on main from 2b32604fac)

## Symptom

TestSepcompStdNearCode failed with "get_u32_be ^ 2: want a narrowed code
set with no facts change". With XO_SEPCOMP_CODE's reason printed under
`--phase-times`, the edit build said:

```
near code: the full code set (std/native/prelude.xo (native/prelude, in std's object) inlined std/amqptest.xo,std/binary.xo,...)
```

## Cause

2b32604fac added `binary.f64s_be` and friends, which call
`xs.map(fn(x) { x.to_bits() })`. specialize_args (decision 0368) clones
`prelude.list_map` (and the `list_map_sized` it calls) for that closure:
`prelude.list_map[Float, Int, Never]#spec...`, whose body inlines the
binary.xo closure. The clone keeps the callee's file, so the inline
record (arm64 inlcache.xo `inline_file_deps`, decision 0780) wrote it
under std/native/prelude.xo. Prelude is held in std's object and cannot
be rebuilt in a near build, so any edit of binary.xo (and of every other
std file that maps with a closure) took the full code set.

## Fix

`inline_file_deps` counts a `#spec` clone's inlines for the files of its
callers, following callers that are clones themselves (list_map's clone
calls list_map_sized's). A clone exists only for its callers' constant,
and a near build that rebuilds them makes it again. A diagnostic that
writes each (caller, callee) pair of one file's line found it; the
reason line in sepenv.xo now names the file and its inlined files.
