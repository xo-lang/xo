kind: interop
module: trace
result: pass
commit: 5490e2dd4
source: e74b3bbdf96e4e4c413cefd67d8150cab438eee0cb53d640060430d401a47b6c
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" trace
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched, 11s

Interop evidence (decision 0769): std/evidence/trace/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched
```
