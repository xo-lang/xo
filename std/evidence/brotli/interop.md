kind: interop
module: brotli
result: pass
commit: 291e31842
source: c1578ac72ad9cc8e7105ddd6fe2020aa1c93cda03c0ecf9e24c22217c051f497
date: 2026-12-12
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" brotli
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/brotli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched
```
