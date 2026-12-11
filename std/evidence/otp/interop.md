kind: interop
module: otp
result: pass
commit: 22a93ffa1
source: 754b03a8af8720f1a783707782d9bcd35c4e7f543e1f98a092cc0f01cfad5eec
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" otp
measure: github.com/pquerna/otp v1.5.0 through internal/goref/otp: 20,000 generated cases of the property test (TOTP and HOTP codes, validation and key URLs), every answer matched, 1m48s

Interop evidence (decision 0769): std/evidence/otp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/pquerna/otp v1.5.0 through internal/goref/otp: 20,000 generated cases of the property test (TOTP and HOTP codes, validation and key URLs), every answer matched
```
