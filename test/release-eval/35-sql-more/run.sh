#!/usr/bin/env bash
# std/sql beyond tests/12-postgres, each part against Go's reference driver
# (compare/):
#  1. std/sqlite vs mattn/go-sqlite3 v1.14.53 (both SQLite 3.54.1): N
#     generated values (Int edges, Float NaN/Inf/-0, text with NUL and
#     invalid UTF-8, blobs, NULL, Bool, Time) in 11 declared column types
#     (BOOLEAN per 0.55.1, DATETIME, ...): what each driver stores, and
#     values() and every typed accessor on Go's file against spec 66's
#     rules applied to mattn's view; FTS5, math functions and percentile
#     aggregates (0.55.1) query by query; transactions, prepared
#     statements, concurrent writers (busy handling).
#  2. the MySQL driver written in Xo (spec 10.10, 10.11) vs go-sql-driver
#     v1.10.1 on MySQL 8.4 (container xo-mysql-35).
#  3. Postgres 0.55.0 features (COPY TO, large objects, ranges, composites,
#     arrays, sql.Numeric, named args) vs pgx v5 on Postgres 17 (xo-pg-35).
#  4. std/migrate vs pressly/goose v3.27.3 on SQLite and Postgres.
# Cases run in chunks, one process each; a chunk that faults or hangs is
# rerun line by line (alarm). The Xo drivers are native only (spec 66:
# XO1201 on the Go backend; 10.8, 10.10: the Go backend reports an unknown
# driver): with XOFLAGS=--backend=go the parts check that refusal and run
# what the Go backend can (std/migrate's parser and the in memory driver).
# N= scales the generated cases (default 2000). Parts 2, 3 and 4's Postgres
# half need MySQL 8.4 and Postgres 17 in Docker: they run only with
# XO_EVAL_SQL_PEERS=1 on a host with Docker (task #875: hosts 3/4, off since
# 2026-11-23) and SKIP with that reason otherwise. Exit status: the number of FAIL lines.
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
N=${N:-2000}
W=$(mktemp -d)
MY=xo-mysql-35 PG=xo-pg-35
docker_up=0
cleanup() {
  # only the containers this run started
  [ "$docker_up" = 1 ] && docker rm -f $MY $PG >/dev/null 2>&1
  [ -n "$KEEP" ] && echo "kept $W" || { chmod -R u+w "$W" 2>/dev/null; rm -rf "$W"; }
}
trap cleanup EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:700}"; fi; }
known() { echo "KNOWN $1"; }
gobackend=0
[[ " $XOFLAGS " == *" --backend=go "* ]] && gobackend=1

docker_up=0
peers_why="needs MySQL 8.4 and Postgres 17 in Docker: set XO_EVAL_SQL_PEERS=1 on a host with Docker (hosts 3/4, off)"
if [ "${XO_EVAL_SQL_PEERS:-0}" = 1 ] && ! docker info >/dev/null 2>&1; then
  peers_why="XO_EVAL_SQL_PEERS=1 but the docker daemon is not running"
fi
if [ $gobackend -eq 0 ] && [ "${XO_EVAL_SQL_PEERS:-0}" = 1 ] && docker info >/dev/null 2>&1; then
  docker_up=1
  docker rm -f $MY $PG >/dev/null 2>&1
  # start both servers now: they boot while part 1 runs
  docker run -d --name $MY -e MYSQL_ROOT_PASSWORD=root -e MYSQL_DATABASE=xo -e MYSQL_USER=xo -e MYSQL_PASSWORD=xo \
    -p 13306:3306 mysql:8.4 --mysql-native-password=ON --max-allowed-packet=8M >/dev/null || docker_up=0
  docker run -d --name $PG -e POSTGRES_PASSWORD=xo -e POSTGRES_USER=xo -e POSTGRES_DB=xo -p 15435:5432 \
    postgres:17-alpine >/dev/null || docker_up=0
fi

# mattn's amalgamation has the percentile aggregates only with this define
(cd compare && CGO_CFLAGS="-O2 -g -DSQLITE_ENABLE_PERCENTILE" go build -tags 'sqlite_fts5 sqlite_math_functions' -o "$W/go" . 2>&1 | grep -v 'duplicate libraries')
[ -x "$W/go" ] || { echo "FAIL  go build"; exit 1; }
build_out=$(xo build --release $XOFLAGS -o "$W/xo" . 2>&1); build_rc=$?

# chunks TAG LINES SIZE CMD...: runs "CMD FIRST LAST" in $W over ids
# 1..LINES in chunks of SIZE, 4 at a time; a chunk that fails (fault, exit
# status, alarm) is rerun one id at a time. Output: $W/TAG.out (all
# chunks), $W/TAG.bad (an id per line with HANG or CRASH).
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
d=$1 tag=$2 a=$3 b=$4
cd "$d" || exit 1
cmd=$(cat "$tag.cmd")
if eval "perl -e 'alarm 120; exec @ARGV' $cmd $a $b" > "$tag.c$a.out" 2> "$tag.c$a.err"; then exit 0; fi
: > "$tag.c$a.out"
for i in $(seq "$a" "$b"); do
  out=$(eval "perl -e 'alarm 20; exec @ARGV' $cmd $i $i" 2>&1); rc=$?
  if [ $rc -eq 0 ]; then printf '%s\n' "$out" >> "$tag.c$a.out"
  elif [ $rc -eq 142 ]; then echo "$i HANG" >> "$tag.bad"
  else echo "$i CRASH $(grep -m1 -E 'fault|panic' <<<"$out" | cut -c1-200)" >> "$tag.bad"; fi
done
O
chmod +x "$W/chunk.sh"
chunks() {
  local tag=$1 lines=$2 size=$3; shift 3
  printf '%q ' "$@" > "$W/$tag.cmd"
  : > "$W/$tag.bad"
  for ((a = 1; a <= lines; a += size)); do echo "$a $((a + size - 1 > lines ? lines : a + size - 1))"; done |
    xargs -P4 -n2 "$W/chunk.sh" "$W" "$tag"
  cat "$W/$tag".c*.out > "$W/$tag.out"
}

# diffcmp TAG GOFILE XOFILE: ids whose lines differ, less crashed ids
diffids() {
  comm -3 <(sort "$1") <(sort "$2") | sed 's/^\t//' | awk '{print $1}' | sort -un |
    grep -vxFf <({ echo "-"; cut -d' ' -f1 "$3"; }) 
}
example() { # IDS-FILE GOFILE XOFILE CASES: three differing ids, both sides
  local ex=""
  for id in $(head -3 "$1"); do
    ex="$ex [case $(awk -v i="$id" '$1 == i {print $2, $3, substr($4, 1, 40)}' "$4") go={$(awk -v i="$id" '$1 == i {$1=""; print}' "$2" | cut -c1-200)} xo={$(awk -v i="$id" '$1 == i {$1=""; print}' "$3" | cut -c1-200)}]"
  done
  echo "$ex"
}

# ---------------------------------------------------------------- 1. sqlite
if [ $gobackend -eq 1 ]; then
  # spec 66: std/sqlite is `use c`, impossible on the Go backend
  t "sqlite: the Go backend refuses std/sqlite (XO1201)" $(grep -q XO1201 <<<"$build_out"; echo $?) "$(head -3 <<<"$build_out")"
else
  [ $build_rc -eq 0 ] || { echo "FAIL  xo build: $build_out"; exit 1; }
  "$W/go" sqgen "$W" "$N"
  lines=$(grep -c '^[0-9]' "$W/sq_cases.txt")
  # 1a. storage: Xo writes the cases into its own files (one per chunk),
  # a Go dumper reads both sides' files the same way
  chunks sqw "$lines" 1000 "$W/xo" sqwrite sq_cases.txt xo_w.db
  "$W/go" sqdump "$W/sq_cases.txt" "$W/sq_go.db" > "$W/sq_go_dump.txt"
  "$W/go" sqdump "$W/sq_cases.txt" "$W/xo_w.db" > "$W/sq_xo_dump.txt"
  ins=$(grep -h '^#' "$W"/sqw.c*.out | head -3)
  t "sqlite: every case inserted (no insert error, no crash)" $([ -z "$ins" ] && [ ! -s "$W/sqw.bad" ]; echo $?) "$ins $(head -3 "$W/sqw.bad")"
  diffids "$W/sq_go_dump.txt" "$W/sq_xo_dump.txt" "$W/sqw.bad" > "$W/sqw.ids"
  t "sqlite: Xo stores what mattn stores ($lines values; times by instant, spec 66: At binds as RFC 3339)" \
    $([ ! -s "$W/sqw.ids" ]; echo $?) "$(grep -c . "$W/sqw.ids") differ:$(example "$W/sqw.ids" "$W/sq_go_dump.txt" "$W/sq_xo_dump.txt" "$W/sq_cases.txt")"
  # 1b. reading Go's file: values() and every accessor, against spec 66
  # applied to mattn's view (compare/sqlite.go sqRead)
  "$W/go" sqread "$W/sq_cases.txt" "$W/sq_go.db" > "$W/sqr_go.txt"
  chunks sqr "$lines" 250 "$W/xo" sqread sq_cases.txt sq_go.db
  # see bugs/b94-sqlite-time-int-overflow: Row.time of an INTEGER past
  # +-9223372036854 in a DATETIME column (milliseconds, as mattn), or
  # seconds past +-9223372036 up to 1e12, faults multiplying by 1e6 or 1e9 (mattn wraps; the model expects Mismatch)
  grep -E 'integer overflow: -?[0-9]+ \* 1000000(000)? does not fit Int at std/native/sql.xo' "$W/sqr.bad" > "$W/sqr.badknown"
  grep -vxFf <(cat "$W/sqr.badknown"; echo "-") "$W/sqr.bad" > "$W/sqr.badother"
  [ -s "$W/sqr.badknown" ] && known "sqlite-time-int-overflow $(grep -c . "$W/sqr.badknown") values (bugs/b94-sqlite-time-int-overflow)"
  t "sqlite: reading every value: no crash or hang" $([ ! -s "$W/sqr.badother" ]; echo $?) "$(grep -c . "$W/sqr.badother"): $(head -3 "$W/sqr.badother" | tr '\n' ' ')"
  diffids "$W/sqr_go.txt" "$W/sqr.out" "$W/sqr.bad" > "$W/sqr.ids"
  : > "$W/sqr.known"
  t "sqlite: values() and int/float/str/bool/bytes/time as spec 66 and mattn ($lines values)" \
    $([ ! -s "$W/sqr.ids" ]; echo $?) "$(grep -c . "$W/sqr.ids") differ:$(example "$W/sqr.ids" "$W/sqr_go.txt" "$W/sqr.out" "$W/sq_cases.txt")"
  # 1c. FTS5, math functions, percentile aggregates, core SQL: query by query
  "$W/go" sqfeat "$W" gen
  "$W/go" sqfeat "$W" run > "$W/sqf_go.txt"
  (cd "$W" && "$W/xo" sqfeat sq_feat_setup.sql sq_feat.sql > sqf_xo.txt 2> sqf_xo.err)
  d=$(diff "$W/sqf_go.txt" "$W/sqf_xo.txt" | grep '^<' | awk '{print $2}')
  ex=""; for i in $(head -3 <<<"$d"); do ex="$ex [$(sed -n "${i}p" "$W/sq_feat.sql" | cut -c1-120) go=$(sed -n "${i}p" "$W/sqf_go.txt" | cut -c1-80) xo=$(sed -n "${i}p" "$W/sqf_xo.txt" | cut -c1-80)]"; done
  t "sqlite: FTS5, math, percentile and core SQL as mattn ($(grep -c . "$W/sq_feat.sql") queries, $(grep -c ' err$' "$W/sqf_go.txt") errors on both)" \
    $([ -z "$d" ] && [ "$(grep -c . "$W/sqf_xo.txt")" = "$(grep -c . "$W/sqf_go.txt")" ]; echo $?) "$(grep -c . <<<"$d") differ:$ex $(head -2 "$W/sqf_xo.err")"
  # 1d. transactions, savepoints, prepared statements, typed scans, errors,
  # busy handling, concurrent writers (Go: the same writers through mattn)
  misc=$(cd "$W" && perl -e 'alarm 120; exec @ARGV' "$W/xo" sqmisc conc.db 2>&1)
  grep -E '^(PASS|FAIL)' <<<"$misc"
  fails=$((fails + $(grep -c '^FAIL' <<<"$misc")))
  goconc=$("$W/go" sqconc "$W/goconc.db")
  xoconc=$(grep '^conc ' <<<"$misc")
  t "sqlite: 8 concurrent writers, 50 transactions each, as mattn (go: $goconc)" $([ "$xoconc" = "$goconc" ]; echo $?) "xo: $xoconc $(grep -A1 '^conc' <<<"$misc" | tail -1) $(grep -E 'fault|^error' <<<"$misc" | head -2)"
fi

# ---------------------------------------------------------------- 2. mysql
myq() { docker exec $MY mysql -uroot -proot -h127.0.0.1 -e "$1" 2>&1 | grep -v 'Using a password'; }
if [ $gobackend -eq 1 ]; then
  echo "SKIP  mysql: native only (part 5 checks the Go backend's unknown driver)"
elif [ $docker_up -eq 0 ]; then
  echo "SKIP  mysql: $peers_why"
else
  ready=0
  for _ in $(seq 1 90); do
    docker exec $MY mysql -uxo -pxo -h127.0.0.1 -e 'SELECT 1' >/dev/null 2>&1 && { ready=1; break; }
    sleep 1
  done
  if [ $ready -eq 0 ]; then
    t "mysql: server up" 1 "$(docker logs $MY 2>&1 | tail -3)"
  else
    myq "GRANT ALL ON *.* TO 'xo'@'%';
      CREATE USER 'sha2'@'%' IDENTIFIED WITH caching_sha2_password BY 'pw2';
      CREATE USER 'sha2b'@'%' IDENTIFIED WITH caching_sha2_password BY 'pw2b';
      CREATE USER 'sha2c'@'%' IDENTIFIED WITH caching_sha2_password BY 'pw2c';
      CREATE USER 'native'@'%' IDENTIFIED WITH mysql_native_password BY 'pwn';
      CREATE USER 'sha256'@'%' IDENTIFIED WITH sha256_password BY 'pw256';
      GRANT ALL ON xo.* TO 'sha2'@'%', 'sha2b'@'%', 'sha2c'@'%', 'native'@'%', 'sha256'@'%';
      SET GLOBAL max_allowed_packet = 33554432; FLUSH PRIVILEGES;"
    docker exec $MY cat /var/lib/mysql/public_key.pem > "$W/my_pub.pem"
    docker exec $MY cat /var/lib/mysql/ca.pem > "$W/my_ca.pem"
    MYB='xo:xo@tcp(127.0.0.1:13306)/'
    # 2a. values: Go's run (database xg) gives the expected lines, Xo's
    # chunks run the same cases on database xx
    "$W/go" mygen "$W" "$((N / 2))"
    mylines=$(grep -c . "$W/my_cases.txt")
    "$W/go" myrun "$MYB" "$W/my_cases.txt" x > "$W/my_go.txt"
    chunks myr "$mylines" 250 "$W/xo" myrun "$MYB" my_cases.txt
    t "mysql: every value case: no crash or hang" $([ ! -s "$W/myr.bad" ]; echo $?) "$(grep -c . "$W/myr.bad"): $(head -3 "$W/myr.bad" | tr '\n' ' ')"
    "$W/go" mycmp "$W/my_cases.txt" "$W/my_go.txt" "$W/myr.out" > "$W/my_cmp.txt"
    "$W/go" mydump "$MYB" x xg > "$W/my_gs.txt"
    "$W/go" mydump "$MYB" x xx > "$W/my_xs.txt"
    "$W/go" mycmp "$W/my_cases.txt" "$W/my_gs.txt" "$W/my_xs.txt" > "$W/my_cmps.txt"
    grep '^diff' "$W/my_cmp.txt" | awk '{print $2}' | sort -un > "$W/my.ids"
    grep '^diff' "$W/my_cmps.txt" | awk '{print $2}' | sort -un > "$W/mys.ids"
    t "mysql: insert results and values read by text and binary protocol as go-sql-driver ($mylines cases, 5 DSN modes)" \
      $([ ! -s "$W/my.ids" ]; echo $?) "$(grep -c . "$W/my.ids") differ:$(example "$W/my.ids" "$W/my_go.txt" "$W/myr.out" "$W/my_cases.txt")"
    t "mysql: the server stores what go-sql-driver's arguments store" \
      $([ ! -s "$W/mys.ids" ]; echo $?) "$(grep -c . "$W/mys.ids") differ:$(example "$W/mys.ids" "$W/my_gs.txt" "$W/my_xs.txt" "$W/my_cases.txt")"
    k=$(cat "$W/my_cmp.txt" "$W/my_cmps.txt" | grep '^known' | sort -u -k2,3 | awk '{print $2}' | sort | uniq -c | tr -s ' \n' ' ')
    [ -n "$k" ] && known "mysql:$k"
    # 2b. result sets, batches, statements, cancellation, packets, TLS, auth
    "$W/go" mymisc "$MYB" > "$W/my_gomisc.txt" 2>&1
    misc=$(cd "$W" && perl -e 'alarm 240; exec @ARGV' "$W/xo" mymisc "$MYB" my_pub.pem my_ca.pem 2>&1)
    grep -E '^(PASS|FAIL)' <<<"$misc"
    fails=$((fails + $(grep -c '^FAIL' <<<"$misc")))
    grep -qE '^(PASS|FAIL)' <<<"$misc" || t "mysql: mymisc ran" 1 "$(tail -3 <<<"$misc")"
    for k in colt sets first; do
      d=$(diff <(grep "^info $k " "$W/my_gomisc.txt") <(grep "^info $k " <<<"$misc"))
      t "mysql: $k as go-sql-driver" $([ -z "$d" ]; echo $?) "$(tr '\n' ' ' <<<"$d")"
    done
    grep '^go ' "$W/my_gomisc.txt" | sed 's/^/INFO  /'
    grep '^info over' <<<"$misc" | sed 's/^info /INFO  xo /'
  fi
fi

# ---------------------------------------------------------------- 3. postgres
PGDSN="postgres://xo:xo@127.0.0.1:15435/xo?sslmode=disable"
pg_ready=0
if [ $docker_up -eq 1 ]; then
  for _ in $(seq 1 60); do
    docker exec $PG psql -U xo -h 127.0.0.1 -c 'SELECT 1' >/dev/null 2>&1 && { pg_ready=1; break; }
    sleep 1
  done
fi
if [ $gobackend -eq 1 ]; then
  echo "SKIP  postgres: native only (part 5 checks the Go backend's unknown driver)"
elif [ $docker_up -eq 0 ]; then
  echo "SKIP  postgres: $peers_why"
elif [ $pg_ready -eq 0 ]; then
  t "postgres: server up" 1 "$(docker logs $PG 2>&1 | tail -3)"
else
  # numeric, ranges (int4/int8/num/date/ts/tstz), arrays (text, int8,
  # numeric, date, bytea), composites, named args, large objects
  "$W/go" pggen "$W" "$((N / 2))"
  pglines=$(grep -c . "$W/pg_cases.txt")
  "$W/go" pgrun "$PGDSN" "$W/pg_cases.txt" > "$W/pg_go.txt"
  chunks pgr "$pglines" 250 "$W/xo" pgrun "$PGDSN" pg_cases.txt
  t "postgres: every case: no crash or hang" $([ ! -s "$W/pgr.bad" ]; echo $?) "$(grep -c . "$W/pgr.bad"): $(head -3 "$W/pgr.bad" | tr '\n' ' ')"
  diffids "$W/pg_go.txt" "$W/pgr.out" "$W/pgr.bad" > "$W/pg.ids"
  pgk=$(awk '{print $2}' "$W/pg_cases.txt" | sort | uniq -c | tr -s ' \n' ' ')
  t "postgres: numeric, ranges, arrays, composites, named args, large objects as pgx ($pglines cases:$pgk)" \
    $([ ! -s "$W/pg.ids" ]; echo $?) "$(grep -c . "$W/pg.ids") differ:$(example "$W/pg.ids" "$W/pg_go.txt" "$W/pgr.out" "$W/pg_cases.txt")"
  # COPY TO: text, csv, binary, a server error midway, a missing table
  "$W/go" pgfeat "$PGDSN" "$W/pg_copy.sql" > "$W/pgc_go.txt"
  (cd "$W" && perl -e 'alarm 120; exec @ARGV' "$W/xo" pgcopy "$PGDSN" pg_copy.sql > pgc_xo.txt 2>&1)
  d=$(diff "$W/pgc_go.txt" "$W/pgc_xo.txt")
  t "postgres: COPY TO gives pgconn's bytes ($(grep -c . "$W/pg_copy.sql") queries; text, csv, binary, errors)" $([ -z "$d" ]; echo $?) "$(cut -c1-300 <<<"$d" | tr '\n' ' ')"
fi

# ---------------------------------------------------------------- 4. migrate
if [ $gobackend -eq 0 ]; then
  "$W/go" mggen "$W" "$((N / 20))"
  nsc=$(ls "$W/mg" | grep -c .)
  "$W/go" mgrun sqlite3 "$W/go_sc%d.db" "$W" > "$W/mg_go.txt"
  (cd "$W" && perl -e 'alarm 240; exec @ARGV' "$W/xo" mgrun . > mg_xo.txt 2> mg_xo.err)
  "$W/go" mgcmp "$W/mg_go.txt" "$W/mg_xo.txt" > "$W/mg_cmp.txt"
  t "migrate: $nsc scenarios on SQLite as goose (up, up_to, up_by_one, status, has_pending, version; Missing, NoMigrations, failures, NO TRANSACTION)" \
    $(! grep -q '^diff' "$W/mg_cmp.txt"; echo $?) "$(grep '^diff' "$W/mg_cmp.txt" | head -3 | cut -c1-300 | tr '\n' ' ') $(head -2 "$W/mg_xo.err")"
  k=$(grep '^known' "$W/mg_cmp.txt" | awk '{print $2}' | sort | uniq -c | tr -s ' \n' ' ')
  [ -n "$k" ] && known "migrate sqlite scenarios:$k"
  if [ $pg_ready -eq 1 ]; then
    mkdir -p "$W/pgmg"
    "$W/go" mggen "$W/pgmg" 40
    s=""; for i in $(seq 1 40); do s="$s CREATE SCHEMA gsc$i; CREATE SCHEMA xsc$i;"; done
    docker exec $PG psql -qU xo -c "$s" >/dev/null
    "$W/go" mgrun pgx "$PGDSN&search_path=gsc%d" "$W/pgmg" > "$W/pgmg_go.txt"
    (cd "$W" && perl -e 'alarm 240; exec @ARGV' "$W/xo" mgrun pgmg "$PGDSN" > pgmg_xo.txt 2> pgmg_xo.err)
    "$W/go" mgcmp "$W/pgmg_go.txt" "$W/pgmg_xo.txt" > "$W/pgmg_cmp.txt"
    t "migrate: 40 scenarios on Postgres as goose" $(! grep -q '^diff' "$W/pgmg_cmp.txt"; echo $?) "$(grep '^diff' "$W/pgmg_cmp.txt" | head -3 | cut -c1-300 | tr '\n' ' ') $(head -2 "$W/pgmg_xo.err")"
    k=$(grep '^known' "$W/pgmg_cmp.txt" | awk '{print $2}' | sort | uniq -c | tr -s ' \n' ' ')
    [ -n "$k" ] && known "migrate postgres scenarios:$k"
  fi
else
  echo "SKIP  migrate scenarios: std/sqlite and the Postgres driver are native only (part 5 runs the parser)"
fi

# ---------------------------------------------------------------- 5. both backends
# std/migrate's parser against goose's (no ENVSUB variables on either
# side), sql.named and parse_numeric against pgx, and sql.open's drivers
if xo build --release $XOFLAGS -o "$W/xp" portable > "$W/xp.build" 2>&1; then
  [ -d "$W/mgparse" ] || "$W/go" mggen "$W" "$((N / 20))"
  [ -f "$W/pg_cases.txt" ] || "$W/go" pggen "$W" "$((N / 2))"
  ls "$W"/mgparse/*.sql "$W"/mg/*/*/*.sql > "$W/mg_list.txt"
  env -i "$W/go" mgparse "$W/mg_list.txt" > "$W/mgp_go.txt"
  (cd "$W" && perl -e 'alarm 120; exec @ARGV' "$W/xp" mgparse mg_list.txt > mgp_xo.txt 2>&1)
  d=$(diff "$W/mgp_go.txt" "$W/mgp_xo.txt" | grep '^[<>]' | head -4 | cut -c1-200)
  t "migrate: parse gives goose's statements, NO TRANSACTION and errors ($(grep -c . "$W/mg_list.txt") files)" $([ -z "$d" ]; echo $?) "$d"
  "$W/go" pgpure "$W/pg_cases.txt" > "$W/pgp_go.txt"
  (cd "$W" && "$W/xp" pgpure pg_cases.txt > pgp_xo.txt 2>&1)
  d=$(diff "$W/pgp_go.txt" "$W/pgp_xo.txt" | grep '^[<>]' | head -4 | cut -c1-200)
  t "sql: named (pgx NamedArgs/StrictNamedArgs) and parse_numeric (pgx Numeric) ($(grep -c . "$W/pgp_go.txt") cases)" $([ -z "$d" ]; echo $?) "$d"
  dr=$(cd "$W" && "$W/xp" drivers "$PGDSN" "${MYB:-xo:xo@tcp(127.0.0.1:13306)/}xo?tls=skip-verify" 2>&1)
  if [ $gobackend -eq 1 ]; then
    # spec 10.8, 10.10: the Go backend reports an unknown driver
    t "sql: the Go backend reports postgres and mysql as unknown drivers" \
      $(grep -q '^open postgres err Driver' <<<"$dr" && grep -q '^open mysql err Driver' <<<"$dr"; echo $?) "$(tr '\n' ' ' <<<"$dr")"
  elif [ $docker_up -eq 1 ]; then
    t "sql: native sql.open knows postgres and mysql" \
      $(grep -q '^open postgres ok' <<<"$dr" && grep -q '^open mysql ok' <<<"$dr"; echo $?) "$(tr '\n' ' ' <<<"$dr")"
  fi
  t "sql: an unknown driver name is Driver, memory works" $(grep -q '^open nope err Driver' <<<"$dr" && grep -q '^memory Ok' <<<"$dr"; echo $?) "$(tr '\n' ' ' <<<"$dr")"
else
  t "portable: xo build $XOFLAGS" 1 "$(head -3 "$W/xp.build")"
fi

echo "sql-more: $fails failed"
exit $fails
