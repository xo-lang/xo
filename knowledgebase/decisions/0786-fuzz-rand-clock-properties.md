# 0786: `xo test --fuzz` runs properties that declare rand or clock, os.rand drawing from the case's generator

Status: Accepted (owner, 2026-12-04, xw decision #705; task #1428,
xo-lang-1). Extends [0764](0764-xo-test-fuzz.md) (property fuzzing,
corpus files) and [0120](0120-native-property-tests-and-real.md) (a property case
per process, the harness's choices and shrinking).

## Context

`xo test --fuzz` selected only property tests that declare no effects
(compiler/xo/test.xo `selected`), and a plain run skips any test with a
`uses` clause unless `--real` is given. std/backoff's `delay`, `retry` and
`retry_notify` declare `uses rand`, and ds-1 found no way to write a
`--fuzz` property over them that said so (xw ask #703).

A property without a `uses` clause could already call them with
`os.rand`: the test world's fakes need no declaration. But `os.rand` was
seeded from the test's seed (testworld.xo `reset_test`), so every case
drew the same words: the cases did not vary the randomness, and a
property over a random choice explored one value of it.

## Decision

- Under `xo test --fuzz`, a property test whose declared effects are
  only `rand` and `clock` is fuzzed like an effect free one, on the
  fakes, with or without `--real`. A property declaring any other effect
  (net, fs, proc, env, stdio) is not fuzzed; scripted servers and
  internal/stdtest differentials stay the pattern there. A plain
  `xo test` still skips a test with a `uses` clause unless `--real`.
- In every property case (generated, replayed from a corpus file, or a
  shrinking step), `os.rand`'s methods (`int`, `float`, `bool`,
  `bytes`) draw from the case's generator: each value (each byte of
  `bytes`) is a recorded choice like the inputs'. The values
  therefore differ by case seed, a failing case replays from its seed or
  its corpus file, and shrinking minimizes them with the inputs.
- The clock is the virtual one, at the test world's epoch when each case
  starts and moved only by the test (sleeps, timers, `advance`).
- A failing case with typed inputs (`for x: T`) whose body drew `os.rand`
  values reports its choices again at its end, with an input line
  `(os.rand drew N choices)` after its `name = value` lines; a testing.Gen
  case reports as before (`(N choices drawn)`).

Only os.rand's methods draw from the generator: the runtime's other
draws from the test world's seeded generator (temporary file names, the
per-thread random state, hash seeds) keep it. Routing every draw
through the case's generator made them choices too, and std/png's
properties failed in the gate (task #1428's first gate).

## Consequences

- An existing property that uses `os.rand` without declaring it now sees
  different words in each case instead of one fixed stream: such a
  property may find failures it could not before.
- A corpus file of such a property has os.rand's values among its
  choices; an older corpus file replays with choices of 0 past its last one
  (decision 0764's rule for draws past the recording).
- std/backoff's properties may declare `uses rand` and call `delay`
  with `os.rand`.

## Alternatives

- Seed `os.rand` from the case seed instead of drawing choices: a
  generated case would vary and replay from its seed, but a corpus file
  or a shrinking step has choices and no seed, so the words would change
  under replay and the shrunk input would not be the one that failed.
- Run rand and clock properties in plain runs too: changes what `uses
  clock` on a test means without `--fuzz` (today: the real clock under
  `--real`, else skipped); decision #705 names `--fuzz` only.
