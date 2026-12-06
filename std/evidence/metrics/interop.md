kind: interop
module: metrics
result: pass
commit: 948e8b2e4
source: 79d9bcdf8b7d9bb83803ae6a50f5ed89eccfa231d5467f7624162e002d08462d
date: 2026-12-06
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" metrics
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/metrics/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched
```
