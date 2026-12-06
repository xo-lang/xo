kind: interop
module: mail
result: pass
commit: 393e88930
source: 2200035688096e51a3247c30b1bc2f033261d79951834bd4b66077e972e12224
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" mail
measure: Go's net/mail go1.26.11 through internal/goref/mail: 20,000 generated cases of the property test (addresses, address lists, messages and dates, malformed input), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/mail/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/mail go1.26.11 through internal/goref/mail: 20,000 generated cases of the property test (addresses, address lists, messages and dates, malformed input), every answer matched
```
