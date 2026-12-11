# A scaling guard's fixed budget fails under --race and --check

Status: Observed 2026-12-10 (racelong runs 33 and 34; tasks #1910, #1928, #1929, #1971, #1976).

**Symptom.** std scaling guards ("a tar of many files reads in linear
time", "a long SEQUENCE parses in linear time", amqptest's deep queue)
failed under `stdproven race` on hosts 2 and 3: `expect(os.clock.now() -
start < 2s)` false, or `task.budget(cpu: 2s)` Exceeded. metrics' 100,000
counters failed its 2 s once under `--check=free,guard` on a gate host
(0.3 s locally).

**Cause.** A fixed budget fits one build on one host. ThreadSanitizer
and the checked allocator slow linear work 5 to 20 times, which a 2 s
budget around 0.3 s of work does not absorb; the `XO_RACE` escape of
task #1585 (30 s, no wall check) covered only the guards that had it,
and not `--check`.

**Fix.** Measure growth, not time: `testing.growth(n, f)` (spec/std.md
8.7) times f(n) against f(n / 8), so a slow build or a loaded host slows
both sizes alike; a guard expects it under 24 (linear about 8, quadratic
64). TestStdChecks refuses a new fixed budget in a std test unless the
budget is the test's point and says so with `// wall budget: REASON`.
Also see [fixed-time-bound-under-race.md](fixed-time-bound-under-race.md).
