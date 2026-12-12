kind: interop
module: big
result: pass
commit: 4ab8eecd2
source: 80e2251d42670a3eeeff43a688fbc05b1284632030376c8990d393ff9530f3ef
date: 2026-12-12
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" big
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/big/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's math/big go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (std/big's BigInt is Go's math/big), every answer matched
```
