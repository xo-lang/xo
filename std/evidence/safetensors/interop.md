kind: interop
module: safetensors
result: pass
commit: 662b55b4d
source: 8b5542ab2be2a65a8772d3332f9359c2f7027e6c96c6df23d76154ba678d47cb
date: 2026-12-06
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" safetensors
measure: github.com/nlpodyssey/safetensors v0.0.0-20250209183917-bfb01cc25f7c through internal/goref/safetensors: 5,000 generated cases of the property test (generated and hostile safetensors files loaded), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/safetensors/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/nlpodyssey/safetensors v0.0.0-20250209183917-bfb01cc25f7c through internal/goref/safetensors: 5,000 generated cases of the property test (generated and hostile safetensors files loaded), every answer matched
```
