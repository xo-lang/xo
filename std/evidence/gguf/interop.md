kind: interop
module: gguf
result: pass
commit: e96a8edd2
source: 770e3842f667d8162810dc8415e12e65c8f91fa30f50ffbbbb7d09cd414d0b85
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" gguf
measure: the GGUF format's reference reader go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/gguf loads a file as the format's rules say, and a hostile one without a fault), every answer matched, 3s

Interop evidence (decision 0769): std/evidence/gguf/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: the GGUF format's reference reader go1.26.11 through internal/goref: 2,000 generated cases of each of 1 reference properties (std/gguf loads a file as the format's rules say, and a hostile one without a fault), every answer matched
```
