kind: interop
module: trace
result: pass
commit: 15b4d979c
source: 15537c8ed26fc8eedfd0dfd386faf9ed2d0634ede6634b6e15861f3787df860f
date: 2026-12-12
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" trace
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched, 10s

Interop evidence (decision 0769): std/evidence/trace/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: OpenTelemetry Go's propagation v1.47.0 through internal/goref: 20,000 generated cases of each of 3 reference properties (std/trace parses traceparent as OpenTelemetry Go's TraceContext does (task #1474); std/trace formats traceparent as OpenTelemetry Go's TraceContext.Inject does (task #1474); std/trace parses tracestate as OpenTelemetry Go's ParseTraceState does (task #1474)), every answer matched
```
