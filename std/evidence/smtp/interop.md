kind: interop
module: smtp
result: pass
commit: 5490e2dd4
source: d1c6c14d0c1dbb1742b63e39b4019fe771572dfa37a9034387be38592e000053
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" smtp
measure: Go's net/smtp go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/smtp answers as net/smtp (reference internal/goref/smtp)), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/smtp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/smtp go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/smtp answers as net/smtp (reference internal/goref/smtp)), every answer matched
```
