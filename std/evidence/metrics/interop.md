kind: interop
module: metrics
result: pass
commit: 5bc100489
source: 43deccfbd5aefe042b470d8d10366733eaf93490d93a8760a55e5b1840392406
date: 2026-12-12
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" metrics
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/metrics/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/prometheus/client_golang v1.23.2 through internal/goref/metrics: 5,000 generated cases of the property test (generated registries in text, OpenMetrics and protobuf exposition), every answer matched
```
