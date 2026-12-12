kind: interop
module: smtp
result: pass
commit: ea2faf21d
source: ea93fa600fef1f5c47ab38d601c33cebc9db6335487d6e483dcac1ce069833c5
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" smtp
measure: Go's net/smtp go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/smtp answers as net/smtp (reference internal/goref/smtp)), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/smtp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/smtp go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/smtp answers as net/smtp (reference internal/goref/smtp)), every answer matched
```
