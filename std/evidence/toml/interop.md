kind: interop
module: toml
result: pass
commit: 118ff65e6
source: 55aeeda4d64c4f9468662225f41d2f8772bfb1cd4e83f2ec2f4fcc69e25179fe
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" toml
measure: github.com/pelletier/go-toml/v2 v2.4.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/toml decodes generated TOML as go-toml into an any (task #1396); std/toml encodes generated JSON as go-toml's Marshal (task #1396); std/toml's strict decode reports go-toml's unknown field positions (task #1396)), every answer matched, 4s

Interop evidence (decision 0769): std/evidence/toml/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/pelletier/go-toml/v2 v2.4.3 through internal/goref: 5,000 generated cases of each of 3 reference properties (std/toml decodes generated TOML as go-toml into an any (task #1396); std/toml encodes generated JSON as go-toml's Marshal (task #1396); std/toml's strict decode reports go-toml's unknown field positions (task #1396)), every answer matched
```
