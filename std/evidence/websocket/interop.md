kind: interop
module: websocket
result: pass
commit: 5fe285ac6
source: 1d310087b654af9e09d332126802f47934bbcb7499c974fb98ddbfd4ba9bdf84
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" websocket
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the message gorilla's does from one hostile server (task #1519)), every answer matched, 13s

Interop evidence (decision 0769): std/evidence/websocket/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the message gorilla's does from one hostile server (task #1519)), every answer matched
```
