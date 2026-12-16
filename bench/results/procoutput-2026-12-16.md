# procoutput: Cmd.output pipe draining, 2026-12-16 (task #2378)

`bench/perf/procoutput` runs a `python3` child that writes 2.6 MB in 40
64 KB chunks with a 2 ms pause between chunks while stderr stays open and
quiet; it compared Xo's `os.proc.cmd(...).output()` at two commits on
linux/arm64 (12 CPUs): A `22159a8649` (the benchmark fixture alone) and B
`4563134f96` (the fix: `collect` waits on every open pipe and watched
exit at once through `poll.pd_wait_any_read`, instead of only the first
pipe with a 10 ms step).

Command: `~/xo-lead/agents/ab-host.sh 22159a8649 4563134f96 ds1-2378
--rounds=4 -- bench/perf/procoutput output` (4 of 4 rounds used, load
0.97, quiet wait 96 s).

| metric | A median | B median | B / A | 95% interval | verdict |
|---|---:|---:|---:|---|---|
| wall_ms | 401.4 | 134.7 | 0.335 | 0.315 to 0.338 | better (n=4) |
| cpu_ms | 40.8 | 30.48 | 0.747 | 0.66 to 0.798 | too coarse (n=4) |
| max_rss_kb | 15404 | 15404 | 1.0 | 1.0 to 1.0 | within noise (n=4) |

`instructions`, `cycles` and `ipc` are n/a on Linux (`time -l` reports
them only on macOS).

Go comparison: `XO_CLI=bin/xo go run ./scripts/twincheck -time 3
bench/perf/procoutput` on the Mac (darwin/arm64):

| workload | Xo ms | Go ms | Xo / Go |
|---|---:|---:|---:|
| output | 122.6 | 124.4 | 0.984 |
| spawn | 4.1 | 5.6 | 0.739 |

Both sides print the same checksums (`output 2621440`, `spawn 1`);
`spawn` runs `true` through `output()` (one spawn; the report's 60 ms
sample was a cold outlier against the 4.1 ms here).
