kind: interop
module: trace
result: pass
commit: 576da87ed
source: 94b11c9295d39ba1e586c1749baada5e3f2f4a1797ba44990dbbcf153f85226e
date: 2026-12-11
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" trace
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched, 13s

Interop evidence (decision 0769): std/evidence/trace/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched
```
