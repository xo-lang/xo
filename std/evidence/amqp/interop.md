kind: interop
module: amqp
result: pass
commit: 76ad5ee8b
source: a5bc9dd429911497e31e35f42a659f33b4139c4ac979259f287607eafa470969
date: 2026-12-10
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" amqp
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/amqp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched
```
