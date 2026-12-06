kind: interop
module: norm
result: pass
commit: a2769573f
source: 2bcf53a513f181d80ee492f3bbda04e23d9091a43a8ee5414aca65937bff9f63
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" norm
measure: golang.org/x/text/unicode/norm v0.43.0 through internal/goref/norm: 20,000 generated cases of the property test (NFC, NFD, NFKC and NFKD of generated text), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/norm/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/text/unicode/norm v0.43.0 through internal/goref/norm: 20,000 generated cases of the property test (NFC, NFD, NFKC and NFKD of generated text), every answer matched
```
