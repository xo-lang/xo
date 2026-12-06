kind: interop
module: amqptest
result: pass
commit: 2053a2c68
source: 33a1961b33b8da0688639d1ff51da98aab2a8027927cbc8e190a7bbffeaeb910
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" amqptest
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after, 8s

Interop evidence (decision 0769): std/evidence/amqptest/interop/run.sh, the last 40 lines of its output.

```
linux/arm64: /tmp/amqptest-interop.gPGIuN/broker
broker: 127.0.0.1:39481
seed 1: ok 2000 messages 6558672 bytes
seed 2: ok 2000 messages 7372731 bytes
seed 3: ok 2000 messages 7749899 bytes
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after
```
