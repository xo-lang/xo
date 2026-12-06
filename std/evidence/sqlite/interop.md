kind: interop
module: sqlite
result: pass
commit: 919091d5f
source: cb2a610d3f131bde66b5d6f64768af74f6ef2f008f7f70c3a2a368a3bfe9491b
date: 2026-12-06
host: darwin/arm64
reach: std/native/llrt/alloc.xo, std/native/llrt/budget.xo, std/native/llrt/cabi.xo, std/native/llrt/chan.xo, std/native/llrt/consts.xo, std/native/llrt/cpu.xo, std/native/llrt/crash.xo, std/native/llrt/crashbundle.xo, std/native/llrt/ctx.xo, std/native/llrt/darwin.xo, std/native/llrt/dns.xo, std/native/llrt/dump.xo, std/native/llrt/dwline.xo, std/native/llrt/entry.xo, std/native/llrt/fault.xo, std/native/llrt/fsops.xo, std/native/llrt/fspath.xo, std/native/llrt/ftoa.xo, std/native/llrt/heapblk.xo, std/native/llrt/heapos.xo, std/native/llrt/heapprof.xo, std/native/llrt/ints.xo, std/native/llrt/jsontext.xo, std/native/llrt/libcmem.xo, std/native/llrt/libcstr.xo, std/native/llrt/mapsreport.xo, std/native/llrt/maptab.xo, std/native/llrt/membudget.xo, std/native/llrt/mutex.xo, std/native/llrt/netconn.xo, std/native/llrt/netpolicy.xo, std/native/llrt/num.xo, std/native/llrt/obj.xo, std/native/llrt/poll.xo, std/native/llrt/pool.xo, std/native/llrt/poolsetup.xo, std/native/llrt/process.xo, std/native/llrt/prof.xo, std/native/llrt/raw.xo, std/native/llrt/rc.xo, std/native/llrt/report.xo, std/native/llrt/rtstats.xo, std/native/llrt/sanhook.xo, std/native/llrt/scan.xo, std/native/llrt/sched.xo, std/native/llrt/selects.xo, std/native/llrt/show.xo, std/native/llrt/sigsub.xo, std/native/llrt/sock.xo, std/native/llrt/spawnchild.xo, std/native/llrt/stdio.xo, std/native/llrt/stop.xo, std/native/llrt/strings.xo, std/native/llrt/sysio.xo, std/native/llrt/tasks.xo, std/native/llrt/testworld.xo, std/native/llrt/text.xo, std/native/llrt/tlsname.xo, std/native/llrt/trace.xo, std/native/llrt/tracerec.xo, std/native/llrt/twflags.xo, std/native/llrt/twrun.xo, std/native/llrt/unicode.xo, std/native/llrt/unwind.xo, std/native/llrt/windows.xo
command: go run ./scripts/stdproven interop -host "darwin/arm64" sqlite
measure: the sqlite3 shell 3.54.0 as the peer of std/sqlite (SQLite 3.54.1), both roles on files: 2000 rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering, 15s

Interop evidence (decision 0769): std/evidence/sqlite/interop/run.sh, the last 40 lines of its output.

```
write: 2000 rows, sqlite 3.54.1
write: 2000 rows, sqlite 3.54.1
sqlite3: xo.db: integrity ok, 2000 rows equal to the shell's own
sqlite3: xowal.db: integrity ok, 2000 rows equal to the shell's own
check: 2000 rows match
check: 2000 rows match
measure: the sqlite3 shell 3.54.0 as the peer of std/sqlite (SQLite 3.54.1), both roles on files: 2000 rows of every storage class (64-bit integer ends, multi-byte text, NULL, real, empty, small and 1 MB blobs) written by Xo in rollback and WAL mode pass the shell's integrity_check and dump equal to the shell's own; the shell's WAL database reads back equal in Xo, its index answering
```
