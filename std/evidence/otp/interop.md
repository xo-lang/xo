kind: interop
module: otp
result: pass
commit: 393e88930
source: 0f7e4cfebd1f79735a5c95adfe569a83396961e4e64affd3124fc0b65a7c3071
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" otp
measure: github.com/pquerna/otp v1.5.0 through internal/goref/otp: 20,000 generated cases of the property test (TOTP and HOTP codes, validation and key URLs), every answer matched, 1m48s

Interop evidence (decision 0769): std/evidence/otp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/pquerna/otp v1.5.0 through internal/goref/otp: 20,000 generated cases of the property test (TOTP and HOTP codes, validation and key URLs), every answer matched
```
