kind: interop
module: trace
result: pass
commit: e96a8edd2
source: c112c59366f659d8d7d5bd1b9f4cf004ad606af346bba77b029b5a682f873da2
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" trace
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched, 7s

Interop evidence (decision 0769): std/evidence/trace/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched
```
