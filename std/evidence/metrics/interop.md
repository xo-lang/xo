kind: interop
module: metrics
result: pass
commit: ffcffe825
source: e2665a78c75ccae565d75254ebe1ccd77a41d433be7308a3457e311a98ffab08
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" metrics
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/metrics/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched
```
