kind: interop
module: publicsuffix
result: pass
commit: e96a8edd2
source: 3a4e2637f0372ca0dd50cc81405643905ee7e911f9c33270153c037ba4d81fa2
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" publicsuffix
measure: golang.org/x/net/publicsuffix v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (as golang.org/x/net/publicsuffix: PublicSuffix and EffectiveTLDPlusOne (task #1418)), every answer matched, 2s

Interop evidence (decision 0769): std/evidence/publicsuffix/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: golang.org/x/net/publicsuffix v0.62.0 through internal/goref: 20,000 generated cases of each of 1 reference properties (as golang.org/x/net/publicsuffix: PublicSuffix and EffectiveTLDPlusOne (task #1418)), every answer matched
```
