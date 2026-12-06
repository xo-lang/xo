kind: interop
module: cron
result: pass
commit: ffcffe825
source: 450a383be1c57801b9ae6b08cdbffae6682f9ff0fe6ede6f56af65b529443b92
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" cron
measure: github.com/robfig/cron/v3 v3.0.1 through internal/goref/cron: 20,000 generated cases of the property test (schedules parsed and their next times), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/cron/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/robfig/cron/v3 v3.0.1 through internal/goref/cron: 20,000 generated cases of the property test (schedules parsed and their next times), every answer matched
```
