kind: interop
module: amqp
result: pass
commit: 68f3361fc
source: f72ba138e02d85bde21430d259ab903e5ff7f44d913170c82062081923a5ffb6
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" amqp
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/amqp/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/Azure/go-amqp v1.7.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (decode_message then encode_message give what go-amqp's UnmarshalBinary and MarshalBinary give (task #1366)), every answer matched
```
