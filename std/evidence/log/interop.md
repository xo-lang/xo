kind: interop
module: log
result: pass
commit: 5490e2dd4
source: 023a94048850c20939166c1228f22b0477074a229dd4fbbd16b95f22d18013c4
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" log
measure: Go's log/slog go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366)), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/log/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's log/slog go1.26.11 through internal/goref: 5,000 generated cases of each of 1 reference properties (a generated record through std/log's text_handler and json_handler is log/slog's TextHandler and JSONHandler output (task #1366)), every answer matched
```
