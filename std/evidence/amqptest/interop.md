kind: interop
module: amqptest
result: pass
commit: 948e8b2e4
source: 190b114607a0ff7e5aeedaea169c489bb49591a9e2ef7ee6f0f3dc9d96d1ff8f
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" amqptest
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after, 9s

Interop evidence (decision 0769): std/evidence/amqptest/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/amqptest-interop.5CM9Z6/broker
broker: 127.0.0.1:41399
seed 1: ok 2000 messages 6558672 bytes
seed 2: ok 2000 messages 7372731 bytes
seed 3: ok 2000 messages 7749899 bytes
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after
```
