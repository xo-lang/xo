kind: interop
module: image
result: pass
commit: a977dbc47
source: 73a3bacf07e6417fb98431a9fcf6999c4b3436a6f53ffb13b636304c1e519c8b
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" image
measure: Go's image, image/color, image/draw and golang.org/x/image/draw go1.26.11 through internal/goref: 1,000 generated cases of each of 2 reference properties (std/image's colors, models, images and draws are Go's image, image/color and image/draw; Image.scale is golang.org/x/image/draw's Scale), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/image/interop/run.sh, the last 40 lines of its output.

```
std/image_test.xo:236:7: warning XO0305: this arm hides `S422`, `S420` of `Subsample`, declared in this module
  note: list the variants so that adding one later is a compile error (core 3.5)
std/image_test.xo:242:7: warning XO0305: this arm hides `S444`, `S422`, `S411` of `Subsample`, declared in this module
  note: list the variants so that adding one later is a compile error (core 3.5)
ok: 1 passed, 0 failed, 0 skipped
std/image_test.xo:236:7: warning XO0305: this arm hides `S422`, `S420` of `Subsample`, declared in this module
  note: list the variants so that adding one later is a compile error (core 3.5)
std/image_test.xo:242:7: warning XO0305: this arm hides `S444`, `S422`, `S411` of `Subsample`, declared in this module
  note: list the variants so that adding one later is a compile error (core 3.5)
ok: 1 passed, 0 failed, 0 skipped
measure: Go's image, image/color, image/draw and golang.org/x/image/draw go1.26.11 through internal/goref: 1,000 generated cases of each of 2 reference properties (std/image's colors, models, images and draws are Go's image, image/color and image/draw; Image.scale is golang.org/x/image/draw's Scale), every answer matched
```
