kind: interop
module: gguf
result: pass
commit: c39bf2e3b
source: 093807e1187b6f004c80ff2a8164305a3710f106c4293d90591c68d3011ef4b1
date: 2026-12-10
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" gguf
measure: the GGUF format's reference reader go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/gguf loads a file as the format's rules say, and a hostile one without a fault), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/gguf/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: the GGUF format's reference reader go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/gguf loads a file as the format's rules say, and a hostile one without a fault), every answer matched
```
