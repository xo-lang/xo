kind: interop
module: trace
result: pass
commit: b1a1fb574
source: 9139c5a5f124552724b89dace795803f169d0331ec4b7923c475a3256bbc4561
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" trace
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched, 17s

Interop evidence (decision 0769): std/evidence/trace/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched
```
