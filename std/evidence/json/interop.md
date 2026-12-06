kind: interop
module: json
result: pass
commit: fce3884ec
source: 702d410806e574e7bea32e24e0a44231f9e23d993d7f9f0808c7014fab329254
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" json
measure: Go's encoding/json go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/json decodes, compacts and decodes typed records as Go's encoding/json), every answer matched, 7s

Interop evidence (decision 0769): std/evidence/json/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's encoding/json go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/json decodes, compacts and decodes typed records as Go's encoding/json), every answer matched
```
