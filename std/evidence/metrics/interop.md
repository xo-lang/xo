kind: interop
module: metrics
result: pass
commit: 391c8c3f4
source: d89db2b9c026c6e6e94fe4e1c52cf3e3d7a8024d67c07b19994738a0b0b01dcf
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" metrics
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched, 14s

Interop evidence (decision 0769): std/evidence/metrics/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched
```
