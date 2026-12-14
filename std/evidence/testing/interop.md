kind: interop
module: testing
result: pass
commit: 7cf1d245d
source: 8d61a8f543b452a845a475faeeffce141a5f775e1ee7b10c70ae766df1314a08
date: 2026-12-14
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" testing
measure: Go's net/http ServeMux go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539)), every answer matched, 11s

Interop evidence (decision 0769): std/evidence/testing/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/http ServeMux go1.26.11 through internal/goref: 20,000 generated cases of each of 1 reference properties (FakeNet picks the pattern net/http's ServeMux picks, with its wildcards (task #1539)), every answer matched
```
