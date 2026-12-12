kind: interop
module: safetensors
result: pass
commit: ea2faf21d
source: 98e501cbfa71f6838d925386629b05b325cc8a801b2ff0d2673840accfb88f0a
date: 2026-12-12
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" safetensors
measure: github.com/nlpodyssey/safetensors v0.0.0-20250209183917-bfb01cc25f7c through internal/goref/safetensors: 5,000 generated cases of the property test (generated and hostile safetensors files loaded), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/safetensors/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/nlpodyssey/safetensors v0.0.0-20250209183917-bfb01cc25f7c through internal/goref/safetensors: 5,000 generated cases of the property test (generated and hostile safetensors files loaded), every answer matched
```
