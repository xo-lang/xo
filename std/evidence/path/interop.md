kind: interop
module: path
result: pass
commit: ffcffe825
source: ce2f3e38e58e62eddd6bc3738cf0504b8b3ac4361a0e251b4fc9a9e6c9f9716e
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" path
measure: Go's path go1.26.11 through internal/goref/path: 20,000 generated cases of the property test (Clean, Join, Split, Base, Dir, Ext, IsAbs and Match of drawn paths), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/path/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: Go's path go1.26.11 through internal/goref/path: 20,000 generated cases of the property test (Clean, Join, Split, Base, Dir, Ext, IsAbs and Match of drawn paths), every answer matched
```
