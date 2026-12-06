kind: interop
module: brotli
result: pass
commit: a977dbc47
source: 38ce777c1599e3d11f0e78f5f62bc6b920db7217f6f4f2d107e2dde2d60defaf
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" brotli
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched, 9s

Interop evidence (decision 0769): std/evidence/brotli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched
```
