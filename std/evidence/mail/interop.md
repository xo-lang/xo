kind: interop
module: mail
result: pass
commit: 391c8c3f4
source: 5b7650e8fbe37182e12adcde5852d27bdfa8e8b9b4552e6f71b83304e5aec9c0
date: 2026-12-11
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" mail
measure: Go's net/mail go1.26.11 through internal/goref/mail: 20,000 generated cases of the property test (addresses, address lists, messages and dates, malformed input), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/mail/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/mail go1.26.11 through internal/goref/mail: 20,000 generated cases of the property test (addresses, address lists, messages and dates, malformed input), every answer matched
```
