kind: interop
module: websocket
result: pass
commit: bd45cebe9
source: 287ff5aa514c9a7fbfe1f44a5bce6f0288f9d94850c2dfde1ef7b4051f717fbb
date: 2026-12-17
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" websocket
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the messages gorilla's does from one hostile server (task #1603)), every answer matched, 1m0s

Interop evidence (decision 0769): std/evidence/websocket/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/gorilla/websocket v1.5.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/websocket reads frames as gorilla's ReadMessage (task #1407); std/websocket writes frames as gorilla's WriteMessage (task #1407); std/websocket's client reads the messages gorilla's does from one hostile server (task #1603)), every answer matched
```
