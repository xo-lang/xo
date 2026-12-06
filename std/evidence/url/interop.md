kind: interop
module: url
result: pass
commit: fce3884ec
source: 1a74f54a4f1d37df5cdbadda32892d03093566f4c452f9c8cdac9324d7e20650
date: 2026-12-06
host: linux/arm64 host 2
command: go run ./scripts/stdproven interop -host "linux/arm64 host 2" url
measure: Go's net/url go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (std/url escapes, unescapes, parses queries and edits Values as Go's net/url; std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url), every answer matched, 10s

Interop evidence (decision 0769): std/evidence/url/interop/run.sh, the last 40 lines of its output.

```
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
time.zone: note: time.zone with a name known only at run time embeds the whole zone database (398 KB); pass a constant name to embed only that zone, or build with --tzdata=system to read the host's database
ok: 1 passed, 0 failed, 0 skipped
measure: Go's net/url go1.26.11 through internal/goref: 20,000 generated cases of each of 2 reference properties (std/url escapes, unescapes, parses queries and edits Values as Go's net/url; std/url's parse, parse_request_uri, parse_ref and join_path answer as Go's net/url), every answer matched
```
