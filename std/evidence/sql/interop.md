kind: interop
module: sql
result: pass
commit: 919091d5f
source: 41dd1048d3e778b31fec5cc01a370d05614894f44938beb2dae1feefbb24857d
date: 2026-12-06
host: darwin/arm64 (Docker)
reach: std/native/llrt/alloc.xo, std/native/llrt/bigmod.xo, std/native/llrt/budget.xo, std/native/llrt/cabi.xo, std/native/llrt/chan.xo, std/native/llrt/consts.xo, std/native/llrt/cpu.xo, std/native/llrt/crash.xo, std/native/llrt/crashbundle.xo, std/native/llrt/ctx.xo, std/native/llrt/darwin.xo, std/native/llrt/dns.xo, std/native/llrt/dump.xo, std/native/llrt/dwline.xo, std/native/llrt/entry.xo, std/native/llrt/fault.xo, std/native/llrt/fsops.xo, std/native/llrt/fspath.xo, std/native/llrt/gomath.xo, std/native/llrt/heapblk.xo, std/native/llrt/heapos.xo, std/native/llrt/heapprof.xo, std/native/llrt/jsontext.xo, std/native/llrt/libcmem.xo, std/native/llrt/libcstr.xo, std/native/llrt/mapsreport.xo, std/native/llrt/maptab.xo, std/native/llrt/membudget.xo, std/native/llrt/mutex.xo, std/native/llrt/netconn.xo, std/native/llrt/netpolicy.xo, std/native/llrt/num.xo, std/native/llrt/obj.xo, std/native/llrt/poll.xo, std/native/llrt/pool.xo, std/native/llrt/poolsetup.xo, std/native/llrt/process.xo, std/native/llrt/prof.xo, std/native/llrt/raw.xo, std/native/llrt/rc.xo, std/native/llrt/report.xo, std/native/llrt/rtstats.xo, std/native/llrt/sanhook.xo, std/native/llrt/scan.xo, std/native/llrt/sched.xo, std/native/llrt/selects.xo, std/native/llrt/show.xo, std/native/llrt/sigsub.xo, std/native/llrt/sock.xo, std/native/llrt/spawnchild.xo, std/native/llrt/stdio.xo, std/native/llrt/stop.xo, std/native/llrt/strings.xo, std/native/llrt/sysio.xo, std/native/llrt/tasks.xo, std/native/llrt/testworld.xo, std/native/llrt/text.xo, std/native/llrt/tlsname.xo, std/native/llrt/trace.xo, std/native/llrt/tracerec.xo, std/native/llrt/twflags.xo, std/native/llrt/twrun.xo, std/native/llrt/unicode.xo, std/native/llrt/unwind.xo, std/native/llrt/windows.xo
command: go run ./scripts/stdproven interop -host "darwin/arm64 (Docker)" sql
measure: real PostgreSQL (17, 14, 17 with TLS) and MySQL (8.4, 8.0) servers in Docker, std/sql's driver against pgx v5.11.0 and go-sql-driver v1.10.1 on the same statements: 3 pg-diff and 2 mysql-diff passes, every output line equal, 45s

Interop evidence (decision 0769): std/evidence/sql/interop/run.sh, the last 40 lines of its output.

```
pg-diff postgres:17-alpine: ok (121 statements)
pg-diff postgres:14-alpine: ok (121 statements)
pg-diff TLS (postgres:17-alpine, ssl=on): ok (121 statements over verify-full, 9 sslmode outcomes)
mysql-diff mysql:8.4: ok (461 statements in 13 passes (tls=true interpolated, prepared, with parseTime and clientFoundRows, in loc=America/New_York, multiStatements, compressed (with timeTruncate); RSA full authentication over tls=false), 10 tls outcomes, the self signed hint, the key retrieval refusal)
mysql-diff mysql:8.0: ok (461 statements in 13 passes (tls=true interpolated, prepared, with parseTime and clientFoundRows, in loc=America/New_York, multiStatements, compressed (with timeTruncate); RSA full authentication over tls=false), 10 tls outcomes, the self signed hint, the key retrieval refusal)
measure: real PostgreSQL (17, 14, 17 with TLS) and MySQL (8.4, 8.0) servers in Docker, std/sql's driver against pgx v5.11.0 and go-sql-driver v1.10.1 on the same statements: 3 pg-diff and 2 mysql-diff passes, every output line equal
```
