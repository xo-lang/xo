kind: interop
module: timego
result: pass
commit: e96a8edd2
source: 2652b9b4187c094ee5a1913531ef19ee219ab74a92212a6b63ad9f044ae858d4
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" timego
measure: Go's time go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/timego formats and parses as Go's time package), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/timego/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's time go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/timego formats and parses as Go's time package), every answer matched
```
