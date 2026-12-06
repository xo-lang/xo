kind: invariants
module: ui
result: pass
commit: 919091d5f
source: 0ee5380bf3ed65300a575612e6034df796e468d46fc90d9cdb1950866e4acef8
date: 2026-12-06
host: darwin/arm64
reach: std/native/llrt/alloc.xo, std/native/llrt/bigmod.xo, std/native/llrt/budget.xo, std/native/llrt/cabi.xo, std/native/llrt/chan.xo, std/native/llrt/consts.xo, std/native/llrt/cpu.xo, std/native/llrt/crash.xo, std/native/llrt/crashbundle.xo, std/native/llrt/ct.xo, std/native/llrt/ctx.xo, std/native/llrt/darwin.xo, std/native/llrt/det.xo, std/native/llrt/dns.xo, std/native/llrt/dump.xo, std/native/llrt/dwline.xo, std/native/llrt/entry.xo, std/native/llrt/fault.xo, std/native/llrt/freebsd.xo, std/native/llrt/fsops.xo, std/native/llrt/fspath.xo, std/native/llrt/fxrec.xo, std/native/llrt/fxtrace.xo, std/native/llrt/glob.xo, std/native/llrt/gomath.xo, std/native/llrt/heapblk.xo, std/native/llrt/heapos.xo, std/native/llrt/heapprof.xo, std/native/llrt/ints.xo, std/native/llrt/jsontext.xo, std/native/llrt/libcmem.xo, std/native/llrt/libcstr.xo, std/native/llrt/linux.xo, std/native/llrt/mapsreport.xo, std/native/llrt/maptab.xo, std/native/llrt/membudget.xo, std/native/llrt/mutex.xo, std/native/llrt/netconn.xo, std/native/llrt/netpolicy.xo, std/native/llrt/num.xo, std/native/llrt/obj.xo, std/native/llrt/poll.xo, std/native/llrt/pool.xo, std/native/llrt/poolsetup.xo, std/native/llrt/process.xo, std/native/llrt/prof.xo, std/native/llrt/rand.xo, std/native/llrt/raw.xo, std/native/llrt/rc.xo, std/native/llrt/report.xo, std/native/llrt/rtstats.xo, std/native/llrt/sanhook.xo, std/native/llrt/scan.xo, std/native/llrt/sched.xo, std/native/llrt/selects.xo, std/native/llrt/show.xo, std/native/llrt/sigsub.xo, std/native/llrt/sock.xo, std/native/llrt/spawnchild.xo, std/native/llrt/stdio.xo, std/native/llrt/stop.xo, std/native/llrt/strings.xo, std/native/llrt/sysio.xo, std/native/llrt/tasks.xo, std/native/llrt/testworld.xo, std/native/llrt/text.xo, std/native/llrt/tlsname.xo, std/native/llrt/trace.xo, std/native/llrt/tracerec.xo, std/native/llrt/twflags.xo, std/native/llrt/twrun.xo, std/native/llrt/unicode.xo, std/native/llrt/unwind.xo, std/native/llrt/windows.xo
command: go run ./scripts/stdproven invariants -host "darwin/arm64" ui
measure: 3 runs, each 3671 responses (5430136 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs); each control (the secret in a plain field) was caught, 3s

Invariants evidence (decision 0769): std/evidence/ui/invariants/run.sh, the last 40 lines of its output.

```
darwin/arm64: /var/folders/4w/373n51710yz951mzh8rpfs980000gn/T/ui-invariants.h82JiI/inv
seed 1: 3740 responses (5417788 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
seed 2: 3666 responses (5422985 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
seed 3: 3671 responses (5430136 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs)
measure: 3 runs, each 3671 responses (5430136 bytes) from 8 clients x 200 syncs, page, deep page, ui.js and 2 live sockets: 0 held a server field's value; the server kept them (4022 handler runs); each control (the secret in a plain field) was caught
```
