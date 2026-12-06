kind: interop
module: x509
result: pass
commit: 21d27b811
source: 73e74c62a48843d2b86637d542156df4a7797e97a691d9e6630f80d5863d8066
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" x509
measure: Go's crypto/x509 and encoding/pem go1.26.11 through internal/goref: 2,000 generated cases of each of 3 reference properties (std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds; std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509); std/x509 answers as Go's crypto/x509 (reference internal/goref/x509)), every answer matched, 15s

Interop evidence (decision 0769): std/evidence/x509/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's crypto/x509 and encoding/pem go1.26.11 through internal/goref: 2,000 generated cases of each of 3 reference properties (std/x509 parse_pem finds the certificate blocks Go's encoding/pem finds; std/x509 parses mutated Go-made certificates as Go does (reference internal/goref/x509); std/x509 answers as Go's crypto/x509 (reference internal/goref/x509)), every answer matched
```
