#!/usr/bin/env bash
# std/ui (0.55.0, decisions 0659, 0664, 0686, 0695, 0719) from outside, as a
# hostile client: main.xo is a small multi-user App (a shared counter and
# chat, a private note per user under redact, admin Msgs under allow, a
# confirmed seat booking, `server` fields that serve() writes on every Msg,
# a user state with a server field, and a 20 Hz room). client/ (Go,
# gorilla/websocket, x/net/html) speaks the page, sync, live and room
# protocols directly and scans every byte it receives for a server field
# value (all start with "ZQ").
#   selftest   Replica/predict/confirm in-process (main.xo selftest)
#   cf/        compile-time rules: server fields in view/update/redact/allow/
#              room view/with_user update/pub fns, a missing default
#   attack     auth (401), content types (415), ~60 malformed/forged/replayed/
#              out-of-order/oversized syncs, allow, client hijack (403),
#              redact on every route, live socket Origin/auth/size/wakeups,
#              XSS (15 texts, 20 hrefs; page, sync html, pushed view parsed
#              with x/net/html), confirm (7 Books of 3 seats)
#   user/open  with_user's state; a host without auth/redact (log entries, snapshots)
#   rawws      14 malformed websocket frames on raw TCP
#   room       step rate, acks, junk inputs, a 2 MB input, an input flood,
#              300 rooms opened and closed, snapshot on reopen
#   multi      two instances on one dir_store (polled): 24 writers x 60 Msgs
#              sent to random instances with resends; none lost or doubled,
#              same model, seats not oversold, a live page on B hears A
#   soak       20 x 10k Msgs from 20 writers with live sockets churning; RSS
#              from round 10 under 200 bytes per Msg (rounds before it are
#              the heap's warm-up, task #1655), and 10k new client ids
#              (their cost noted)
# Known bugs are counted (KNOWN), not failed. XOFLAGS sets the backend.
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
W=$(mktemp -d)
P=${P:-18701}
pids=()
trap 'for p in "${pids[@]}"; do kill -9 $p 2>/dev/null; done; [ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:3000}"; fi; }

# run_to SECS CMD...: CMD's output; killed (and counted as a hang) after SECS
run_to() {
  local secs=$1; shift
  "$@" > "$W/run.out" 2>&1 & local pid=$!
  ( sleep "$secs" & s=$!; trap 'kill $s 2>/dev/null; exit 0' TERM; wait $s; kill -9 $pid 2>/dev/null ) > /dev/null 2>&1 & local dog=$!
  wait $pid; local rc=$?
  kill $dog 2>/dev/null; wait $dog 2>/dev/null
  cat "$W/run.out"
  return $rc
}

# start PORT ARGS...: starts the app, waits for "listening"
start() {
  local port=$1; shift
  "$W/ui37" "$port" "$@" > "$W/srv-$port.log" 2>&1 &
  pids+=($!); disown $!
  last=$!
  for _ in $(seq 100); do grep -q listening "$W/srv-$port.log" && return 0; sleep 0.1; done
  echo "FAIL  start $port $*: $(tail -5 "$W/srv-$port.log")"; fails=$((fails + 1)); return 1
}

# client CMD ARGS...: counts its FAIL lines (exit status) into fails
client() {
  local secs=$1; shift
  out=$(run_to "$secs" "$W/client" "$@"); rc=$?
  echo "$out"
  if [ $rc -gt 0 ] && [ $rc -lt 120 ]; then fails=$((fails + rc)); elif [ $rc -ne 0 ]; then t "client $1 finished (killed or crashed: $rc)" 1 "$(tail -3 <<<"$out")"; fi
}

(cd client && go build -o "$W/client" .) || { echo "FAIL  go build"; exit 1; }
xo build $XOFLAGS -o "$W/ui37" . > "$W/build.log" 2>&1 || { echo "FAIL  xo build $XOFLAGS: $(tail -5 "$W/build.log")"; exit 1; }

# ---- in-process ----
out=$(run_to 60 "$W/ui37" selftest); echo "$out"
fails=$((fails + $(grep -c '^FAIL' <<<"$out")))
[ "$(grep -c '^PASS' <<<"$out")" -ge 11 ] || t "selftest ran" 1 "$out"

# ---- compile-time rules (decision 0719) ----
for d in cf/*/; do
  d=${d%/}
  want=$(grep -o 'EXPECT: [A-Z0-9]*' "$d/main.xo" | cut -d' ' -f2)
  got=$(xo check $XOFLAGS "$d" 2>&1)
  if [ "$want" = OK ]; then
    grep -q ' 0 error(s)' <<<"$got"; t "check $d compiles" $? "$got"
  else
    grep -q "error $want" <<<"$got"; t "check $d is $want" $? "$got"
  fi
done

# ---- one instance each: main, user, open ----
start $P main && client 300 attack $P
start $((P + 1)) user && client 60 user $((P + 1))
start $((P + 2)) open && client 60 open $((P + 2))
client 120 rawws $P
client 120 room $P
for port in $P $((P + 1)) $((P + 2)); do
  curl -s -o /dev/null -w '%{http_code}' "http://127.0.0.1:$port/stats" | grep -q 200
  t "instance $port still up" $? "$(tail -5 "$W/srv-$port.log")"
done

# ---- two instances on one directory store ----
mkdir "$W/store"
start $((P + 3)) dir "$W/store" && start $((P + 4)) dir "$W/store" && client 300 multi $((P + 3)) $((P + 4))
ls "$W/store"/*/*.batch > /dev/null 2>&1; t "the directory store holds batch files" $?

# ---- soak: a fresh instance, 200k Msgs, RSS ----
# XO_THP=off: on Linux the heap's default (XO_THP dense, decisions 0454
# and 0456) backs partly touched chunks with whole 2 MB pages, 3 to 4 MB
# of RSS by round 6 that is the kernel's rounding, not std/ui's memory
# (task #903: host 2 grew 240 to 254 bytes per Msg with huge pages, 116
# to 171 without; the heap stayed flat)
XO_THP=off start $((P + 5)) main && client 300 soak $((P + 5)) $last

for f in "$W"/srv-*.log; do
  if grep -q -E 'fault|panic|XO-F' "$f"; then t "no fault in $(basename "$f")" 1 "$(grep -m3 -E 'fault|panic|XO-F' "$f")"; fi
done
echo "ui: $fails failed"
exit $fails
