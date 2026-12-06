kind: interop
module: prelude
result: pass
commit: f91c0035c
source: eb8d974c825de489ea42a66f14814dda7a123a61f761dd4f33e8fa5d219fc357
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" prelude
measure: Go's math and strconv go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (Float's math and parse give Go's bits, NaN payloads and signs included; Float.log, log2 and log1p answer Go's no-FMA math), every answer matched, 11s

Interop evidence (decision 0769): std/evidence/prelude/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math and strconv go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (Float's math and parse give Go's bits, NaN payloads and signs included; Float.log, log2 and log1p answer Go's no-FMA math), every answer matched
```
