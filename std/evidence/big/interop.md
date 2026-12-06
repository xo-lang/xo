kind: interop
module: big
result: pass
commit: 948e8b2e4
source: 53cce6ffc8581a160d0479668562224e3d483d1e090f787ba8b3914cfce99905
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" big
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/big/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched
```
