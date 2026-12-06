kind: interop
module: sql
result: pass
commit: 0033d34e0
source: db1a955f81b711365fd655b91d00cdc589b24fdf289c729e7400f577a11e39da
date: 2026-12-06
host: darwin/arm64 (Docker)
command: go run ./scripts/stdproven interop -host "darwin/arm64 (Docker)" sql
measure: real PostgreSQL (17, 14, 17 with TLS) and MySQL (8.4, 8.0) servers in Docker, std/sql's driver against pgx v5.11.0 and go-sql-driver v1.10.1 on the same statements: 3 pg-diff and 2 mysql-diff passes, every output line equal, 30s

Interop evidence (decision 0769): std/evidence/sql/interop/run.sh, the last 40 lines of its output.

```
pg-diff postgres:17-alpine: ok (121 statements)
pg-diff postgres:14-alpine: ok (121 statements)
pg-diff TLS (postgres:17-alpine, ssl=on): ok (121 statements over verify-full, 9 sslmode outcomes)
mysql-diff mysql:8.4: ok (461 statements in 13 passes (tls=true interpolated, prepared, with parseTime and clientFoundRows, in loc=America/New_York, multiStatements, compressed (with timeTruncate); RSA full authentication over tls=false), 10 tls outcomes, the self signed hint, the key retrieval refusal)
mysql-diff mysql:8.0: ok (461 statements in 13 passes (tls=true interpolated, prepared, with parseTime and clientFoundRows, in loc=America/New_York, multiStatements, compressed (with timeTruncate); RSA full authentication over tls=false), 10 tls outcomes, the self signed hint, the key retrieval refusal)
measure: real PostgreSQL (17, 14, 17 with TLS) and MySQL (8.4, 8.0) servers in Docker, std/sql's driver against pgx v5.11.0 and go-sql-driver v1.10.1 on the same statements: 3 pg-diff and 2 mysql-diff passes, every output line equal
```
