kind: interop
module: compress
result: pass
commit: 906460de9
source: 1344062f50b32b2eee230c356bcee0b7c9494c0ea3fe4b89f58bd691f63d89ba
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" compress
measure: Go's compress/gzip, compress/flate and compress/zlib go1.26.11 through internal/goref/compress: 5,000 generated cases of the property test (gzip, DEFLATE and zlib streams read (written and mutated) and written at each level), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/compress/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's compress/gzip, compress/flate and compress/zlib go1.26.11 through internal/goref/compress: 5,000 generated cases of the property test (gzip, DEFLATE and zlib streams read (written and mutated) and written at each level), every answer matched
```
