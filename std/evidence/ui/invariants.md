kind: invariants
module: ui
result: pass
commit: 82e686afb
source: 20133c46d7bbc4209495c61530aaa0f504f0a73e1719d6f2da7fe1d9eaea367d
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven invariants -host "darwin/arm64" ui
measure: 3 runs, each 3696 responses (5423541 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs); each control (the secret in a plain field) was caught, 2s

Invariants evidence (decision 0769): std/evidence/ui/invariants/run.sh, the last 40 lines of its output.

```
darwin/arm64: /var/folders/4w/373n51710yz951mzh8rpfs980000gn/T/ui-invariants.l3SemH/inv
seed 1: 3755 responses (5413381 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
seed 2: 3711 responses (5436932 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
seed 3: 3696 responses (5423541 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
measure: 3 runs, each 3696 responses (5423541 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs); each control (the secret in a plain field) was caught
```
