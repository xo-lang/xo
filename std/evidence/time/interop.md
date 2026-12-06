kind: interop
module: time
result: pass
commit: 21d27b811
source: 8d4e5b742e506c7622ca1f3b41b3b10d12dfa3920b1873345eff2b46ff9b3018
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" time
measure: Go's time go1.26.11 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/time formats, parses, adds and rounds as Go's time package (task #1431); std/time prints and parses durations as Go's time package (task #1431); std/time truncates and rounds as Go's time package (task #1431)), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/time/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's time go1.26.11 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/time formats, parses, adds and rounds as Go's time package (task #1431); std/time prints and parses durations as Go's time package (task #1431); std/time truncates and rounds as Go's time package (task #1431)), every answer matched
```
