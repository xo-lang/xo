kind: interop
module: amqptest
result: pass
commit: 71626f09e
source: 145eea68c508a7282c044603b4d7136c7a7dbf5857763eed5c77a75953fdf1bc
date: 2026-12-11
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" amqptest
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after, 8s

Interop evidence (decision 0769): std/evidence/amqptest/interop/run.sh, the last 40 lines of its output.

```
darwin/arm64: /var/folders/4w/373n51710yz951mzh8rpfs980000gn/T/amqptest-interop.QJVqDK/broker
broker: 127.0.0.1:64283
seed 1: ok 2000 messages 6558672 bytes
seed 2: ok 2000 messages 7372731 bytes
seed 3: ok 2000 messages 7749899 bytes
measure: github.com/Azure/go-amqp v1.7.0's client against std/amqptest's broker on loopback: 6000 messages over 3 seeds (21681302 body bytes, 0 to 70,000 a message), each sent, received, accepted and matched by body, property and ID, the queue empty after
```
