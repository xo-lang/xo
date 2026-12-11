kind: interop
module: amqp
result: pass
commit: 071d495a2
source: 583ede704059e3e76cd19ecd41bcf9886c29ea9e45d6c7481640187d1807157c
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" amqp
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched, 17s

Interop evidence (decision 0769): std/evidence/amqp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched
```
