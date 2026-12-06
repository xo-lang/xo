kind: interop
module: big
result: pass
commit: 21d27b811
source: 1f4ba901feacf0b223df7c21448373796a1aa783183040b8ae8cad2b5f3f9ada
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" big
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/big/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched
```
