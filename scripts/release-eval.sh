#!/usr/bin/env bash
# scripts/release-eval.sh [--out DIR] [STAGE...]: the owner's release
# evaluation stages (decision 0769 item 3, task #875) against one xo: each
# stage under test/release-eval compares Xo with the real library or peer
# (Go's std, grpc-go, protobuf-go, pgx, go-sql-driver, openssl, hostile
# clients) and prints PASS, FAIL, KNOWN and SKIP lines; its exit status is
# its FAIL count.
#
#   XO_CLI=/path/to/xo scripts/release-eval.sh            every stage
#   scripts/release-eval.sh 30 36                         stages by number
#
# xo is $XO_CLI, else the checkout's bin/xo. Each stage's log is
# DIR/NN-name.log (DIR: --out, else a new directory under $TMPDIR); the
# summary at the end has one line per stage, its FAIL and SKIP lines, and
# the exit status is the number of stages that failed. A stage runs in its
# own process group, stopped (TERM, then KILL) after
# RELEASE_EVAL_STAGE_MIN minutes (default 45), and that group is killed
# when the stage ends, so a server a stage left behind goes with it; no
# process is found by name.
#
# The Go backend variants (XOFLAGS=--backend=go) run only with
# XO_TEST_GO=1: the Go backend and `use go` are being retired (0.56).
# Stage 35's MySQL and Postgres parts need XO_EVAL_SQL_PEERS=1 and Docker
# (see knowledgebase/infrastructure/release-eval.md). Needs go (the
# references; GOTOOLCHAIN fetches Go 1.26.11 and 1.27.4), perl, python3,
# openssl and curl.
set -uo pipefail
root=$(cd "$(dirname "$0")/.." && pwd)
evdir=${RELEASE_EVAL_DIR:-$root/test/release-eval} # another directory: release_eval_test.sh
out=""
want=()
while [ $# -gt 0 ]; do
  case $1 in
  --out) out=$2; shift 2 ;;
  -h | --help) sed -n '2,26p' "$0"; exit 0 ;;
  -*) echo "release-eval: unknown flag $1" >&2; exit 2 ;;
  *) want+=("$1"); shift ;;
  esac
done
xo=${XO_CLI:-$root/bin/xo}
[ -x "$xo" ] || { echo "release-eval: no xo at $xo (set XO_CLI or build bin/xo)" >&2; exit 2; }
for t in go perl python3 openssl curl; do
  command -v "$t" >/dev/null || { echo "release-eval: $t is not on PATH" >&2; exit 2; }
done
[ -n "$out" ] || out=$(mktemp -d "${TMPDIR:-/tmp}/xo-release-eval.XXXXXX")
mkdir -p "$out"
bin=$(mktemp -d "${TMPDIR:-/tmp}/xo-release-eval-bin.XXXXXX")
ln -s "$xo" "$bin/xo"
export PATH="$bin:$PATH"
trap 'rm -rf "$bin"' EXIT

stages=()
for d in "$evdir"/[0-9][0-9]-*/; do
  s=$(basename "$d")
  if [ ${#want[@]} -gt 0 ]; then
    hit=0
    for w in "${want[@]}"; do [ "$w" = "$s" ] || [ "$w" = "${s%%-*}" ] && hit=1; done
    [ $hit = 1 ] || continue
  fi
  stages+=("$s")
done
[ ${#stages[@]} -gt 0 ] || { echo "release-eval: no stage matches ${want[*]}" >&2; exit 2; }

echo "release-eval: $(xo version) on $(uname -sm); $(go version | cut -d' ' -f3-)"
echo "release-eval: logs in $out"
limit=${RELEASE_EVAL_STAGE_SEC:-$((${RELEASE_EVAL_STAGE_MIN:-45} * 60))}
variants=("")
[ "${XO_TEST_GO:-0}" = 1 ] && variants+=("--backend=go")
summary=()
failed=0
set -m # each stage is its own process group, its leader the PID below
for s in "${stages[@]}"; do
  for v in "${variants[@]}"; do
    name=$s${v:+-go}
    log=$out/$name.log
    t0=$SECONDS
    echo "== $name"
    XOFLAGS=$v bash "$evdir/$s/run.sh" >"$log" 2>&1 </dev/null &
    pid=$!
    perl -e 'sleep $ARGV[0]; kill "TERM", -$ARGV[1]; sleep 10; kill "KILL", -$ARGV[1]' "$limit" "$pid" >/dev/null 2>&1 &
    dog=$!
    wait "$pid"
    rc=$?
    kill "$dog" 2>/dev/null
    wait "$dog" 2>/dev/null
    kill -KILL -- "-$pid" 2>/dev/null # what the stage left in its group
    secs=$((SECONDS - t0))
    nf=$(grep -c '^FAIL' "$log")
    nk=$(grep -c '^KNOWN' "$log")
    ns=$(grep -c '^SKIP' "$log")
    if [ "$secs" -ge "$limit" ]; then
      st=TIMEOUT
    elif [ "$rc" -ge 126 ]; then
      st="FAIL(rc $rc)"
    elif [ "$rc" -ne 0 ] || [ "$nf" -gt 0 ]; then
      st=FAIL
    else
      st=PASS
    fi
    [ "$st" = PASS ] || failed=$((failed + 1))
    line=$(printf '%-22s %-12s %3s FAIL %3s KNOWN %3s SKIP %5s s' "$name" "$st" "$nf" "$nk" "$ns" "$secs")
    echo "$line"
    summary+=("$line")
    while IFS= read -r l; do summary+=("    $l"); done < <(grep -E '^(FAIL|SKIP)' "$log" | cut -c1-300 | head -20)
  done
done
set +m

echo
echo "release-eval: summary ($(xo version))"
printf '%s\n' "${summary[@]}"
echo "release-eval: $failed of $((${#stages[@]} * ${#variants[@]})) stage runs failed; logs in $out"
[ $failed -gt 125 ] && failed=125
exit $failed
