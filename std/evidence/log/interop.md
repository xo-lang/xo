kind: interop
module: log
result: pass
commit: 576da87ed
source: f5720aab29fa2ac6dc84e480153ddac0ff04db0fbf2d3e027717335181fdb36a
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" log
measure: Go's log/slog go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/log/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's log/slog go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366)), every answer matched
```
