kind: interop
module: yaml
result: pass
commit: a977dbc47
source: 410655bfc8a219a1c4f86f3eea02729bb9e9d80eaa01326611673c45c42b6c86
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" yaml
measure: gopkg.in/yaml.v3 v3.0.1 through internal/goref: 5,000 generated cases of each of 2 reference properties (std/yaml decodes generated YAML as yaml.v3 into an any (task #1395); std/yaml encodes generated YAML as yaml.v3's Marshal (task #1395)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/yaml/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: gopkg.in/yaml.v3 v3.0.1 through internal/goref: 5,000 generated cases of each of 2 reference properties (std/yaml decodes generated YAML as yaml.v3 into an any (task #1395); std/yaml encodes generated YAML as yaml.v3's Marshal (task #1395)), every answer matched
```
