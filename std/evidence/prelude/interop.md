kind: interop
module: prelude
result: pass
commit: 176c5818b
source: 5c26bd66b5a3b6d87645619f13202d9543aa8fce35f84f020c87e1387fdb715e
date: 2026-12-14
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" prelude
measure: Go's math and strconv go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (Float's math and parse give Go's bits, NaN payloads and signs included; Float.log, log2 and log1p answer Go's no-FMA math), every answer matched, 13s

Interop evidence (decision 0769): std/evidence/prelude/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math and strconv go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (Float's math and parse give Go's bits, NaN payloads and signs included; Float.log, log2 and log1p answer Go's no-FMA math), every answer matched
```
