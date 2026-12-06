kind: interop
module: jsonrpc
result: pass
commit: e96a8edd2
source: fca2a9b944062cdbaa639afb283a4869a9eae2f8b44609f9530833ca72432cdd
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" jsonrpc
measure: the MCP go-sdk's jsonrpc package v1.8.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/jsonrpc decodes as go-sdk's jsonrpc package (reference internal/goref/jsonrpc)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/jsonrpc/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: the MCP go-sdk's jsonrpc package v1.8.0 through internal/goref: 5,000 generated cases of each of 1 reference properties (std/jsonrpc decodes as go-sdk's jsonrpc package (reference internal/goref/jsonrpc)), every answer matched
```
