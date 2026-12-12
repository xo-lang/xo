kind: interop
module: amqp
result: pass
commit: 291e31842
source: efe55953d8b6c45c52d6efa66be5e2689551fa4adb4566dca8e1aeae2ef14c5f
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" amqp
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/amqp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched
```
