kind: interop
module: websocket
result: pass
commit: 15b4d979c
source: 11bd86ef6369cfecc5f0e9520948643d95590b685760b5a8af83751cc33b6059
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" websocket
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the messages gorilla's does from one hostile server (task #1603)), every answer matched, 1m2s

Interop evidence (decision 0769): std/evidence/websocket/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the messages gorilla's does from one hostile server (task #1603)), every answer matched
```
