kind: interop
module: compress
result: pass
commit: 02975987d
source: 27ff7c58afdefec5fd7c26661c49891a27aa93fb30ed822fdeb33dc6b0e17b91
date: 2026-12-11
host: linux/arm64 host 3
command: go run ./scripts/stdproven interop -host "linux/arm64 host 3" compress
measure: Go's compress/gzip, compress/flate and compress/zlib go1.26.11 through internal/goref/compress: 5,000 generated cases of the property test (gzip, DEFLATE and zlib streams read (written and mutated) and written at each level), every answer matched, 8s

Interop evidence (decision 0769): std/evidence/compress/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's compress/gzip, compress/flate and compress/zlib go1.26.11 through internal/goref/compress: 5,000 generated cases of the property test (gzip, DEFLATE and zlib streams read (written and mutated) and written at each level), every answer matched
```
