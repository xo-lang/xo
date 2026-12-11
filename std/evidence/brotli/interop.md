kind: interop
module: brotli
result: pass
commit: 71626f09e
source: 9bb00b2e30deb3884b5cb859ec7172cf30c97cc28c63a0cf1f8d220ea87c9f85
date: 2026-12-11
host: darwin/arm64
command: go run ./scripts/stdproven interop -host "darwin/arm64" brotli
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched, 5s

Interop evidence (decision 0769): std/evidence/brotli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched
```
