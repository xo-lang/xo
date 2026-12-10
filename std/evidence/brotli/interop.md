kind: interop
module: brotli
result: pass
commit: 5490e2dd4
source: 04384879cc95e62bb7af7ccf2bc7f3d833d6a5c57c9ab8285fb01a0b71b83a29
date: 2026-12-10
host: linux/arm64
command: go run ./scripts/stdproven interop -host "linux/arm64" brotli
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched, 6s

Interop evidence (decision 0769): std/evidence/brotli/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/andybalholm/brotli v1.2.2 through internal/goref: 300 generated cases of each of 4 reference properties (encode is andybalholm/brotli's Writer at every quality and window (task #1361); decode gives andybalholm/brotli's Reader bytes or error text on changed streams (task #1361); a Compressor with flushes between writes is andybalholm/brotli's Writer with Flush (task #1539); a Decompressor fed a step ...), every answer matched
```
