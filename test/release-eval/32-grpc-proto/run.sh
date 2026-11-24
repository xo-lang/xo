#!/usr/bin/env bash
# std/grpc, std/grpchealth, std/grpcreflect and `xo proto gen` (0.55.0;
# spec/std.md 68, 70, 89, 90) against grpc-go v1.79.2, and std/protobuf,
# protojson, prototext, protodesc (65, 72-74) against protobuf-go (compare/).
#
# 1. gRPC: proto/interop.proto's service (unary, server, client and bidi
#    streaming) served by an Xo server (stubs from `xo proto gen`) and a
#    grpc-go server, called by an Xo and a grpc-go client: all four pairings
#    over TCP (h2c), TLS and a Unix socket. Each client prints one line per
#    scenario (payloads up to and over 4 MiB, every status code with
#    details, deadlines and cancellation reaching the server, metadata,
#    gzip, interceptors, health, reflection, retries per service config,
#    keepalive pings, 64 concurrent calls); grpc-go to grpc-go is the
#    reference every other pairing must match.
# 2. Hostile peers: raw HTTP/2 requests with malformed gRPC framing against
#    both servers (bad and huge length prefixes, compression flags, a gzip
#    bomb, bad timeouts and paths): each must get a status (the same code as
#    grpc-go's), the server must keep serving and stay under 300 MB.
# 3. protobuf: seeded messages of every field kind (compare/ gen, N=) as
#    wire, protojson and prototext both ways, and mutated wire, JSON and
#    text: same bytes, same text (whitespace aside), same verdicts.
# XOFLAGS=--backend=go runs the Xo programs on the Go backend. Known bugs
# are counted by pattern (KNOWN), not failed; exit status = FAIL count.
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
export PROTO_DIR="$PWD/proto"
N=${N:-1000}
W=$(mktemp -d)
pids=()
cleanup() {
  for p in "${pids[@]}"; do kill -9 "$p" 2>/dev/null; done
  [ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"
}
trap cleanup EXIT
fails=0
known=""
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:900}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
xo build $XOFLAGS -o "$W/xo" . > "$W/build.log" 2>&1 || { echo "FAIL  xo build: $(tail -3 "$W/build.log")"; exit 1; }

# 0. `xo proto gen` writes the stubs this stage builds with (interop.xo is
#    its output after `xo fmt`)
mkdir "$W/gen"
xo proto gen --out="$W/gen" proto/interop.proto > "$W/gen.log" 2>&1
cp "$W/gen/interop.xo" "$W/gen/raw.xo" 2>/dev/null
xo fmt "$W/gen" > /dev/null 2>&1
t "proto gen: interop.xo is xo proto gen's output" $(cmp -s "$W/gen/interop.xo" interop.xo; echo $?) "$(diff "$W/gen/interop.xo" interop.xo | head -5)"
# see bugs/b77-proto-gen-not-fmt-clean: gen's output is not what xo fmt writes
if ! cmp -s "$W/gen/raw.xo" "$W/gen/interop.xo"; then known="$known proto-gen-not-fmt-clean"; fi

mkdir "$W/certs"
"$W/go" certs "$W/certs"
"$W/go" desc "$W"

# start SERVER(go|xo) NET ADDR -> the address in $W/NAME.addr; pid saved
start() {
  local who=$1 netw=$2 addr=$3 name=$4
  if [ "$who" = go ]; then
    "$W/go" serve "$netw" "$addr" "$W/certs" > "$W/$name.addr" 2> "$W/$name.err" &
  else
    "$W/xo" serve "$netw" "$addr" "$W/certs" "$W" > "$W/$name.addr" 2> "$W/$name.err" &
  fi
  pids+=($!)
  eval "pid_$name=$!"
  for _ in $(seq 100); do [ -s "$W/$name.addr" ] && return 0; sleep 0.1; done
  return 1
}

# run CLIENT(go|xo) NET ADDR TAG OUT: the scenarios, killed after 180 s
runc() {
  local who=$1 netw=$2 addr=$3 tag=$4 out=$5
  "$W/$who" client "$netw" "$addr" "$W/certs" "$tag" > "$out" 2> "$out.err" &
  local p=$!
  for _ in $(seq 1800); do kill -0 $p 2>/dev/null || break; sleep 0.1; done
  if kill -0 $p 2>/dev/null; then kill -9 $p; echo "HANG" >> "$out"; fi
  wait $p 2>/dev/null
  local rc=$?
  [ -s "$out.err" ] && grep -m1 -E "fault|panic" "$out.err" | sed 's/^/CRASH /' >> "$out"
  return $rc
}

# known: a line of pairing CLIENT->SERVER that differs from grpc-go's, by
# a stable pattern -> a name (empty: not known)
known_line() {
  local pair=$1 name=$2 want=$3 got=$4
  case "$pair:$name" in
  # spec 68: Code is a closed enum and code_from(42) is None, so an Xo
  # client reads a code grpc-go keeps (42) as Unknown
  # (an Xo server answers the handler's code 42 as Unknown for the same
  # reason: grpc-go sends 42 on; found on host 2, 2026-11-24, task #875)
  xo-*:status.unknown_code|go-xo:status.unknown_code) [[ "$got" == 'err 2 "code past the enum"'* ]] && echo "spec:code-enum-closed" && return ;;
  # Go's protobuf errors put U+0020 or U+00A0 after "proto:", picked per
  # binary (internal/detrand) so callers cannot match the text; the Xo
  # client shows grpc-go's message as sent, so only that byte may differ
  xo-go:reflect.missing) [ "${got//\\xc2\\xa0/ }" = "$want" ] && echo "go:detrand-space" && return ;;
  # Call.metadata is a Map[Str, Str]: several values of one key are joined
  # with ", " (HTTP's list form); grpc-go's server sees the list
  go-xo:md.multi) [ "$got" = 'info="x-multi=one, two"' ] && echo "doc:metadata-joined" && return ;;
  esac
  # see bugs/b67-grpc-trailers-only-two-frames: a call that ends with no
  # message after the handler (here the interceptor) set a trailer reads
  # as Unknown "" in grpc-go
  if [ "${pair}" = go-xo ] && [[ "$got" == *'err 2 "" details=-'* || "$got" == 'err 2 len=0 '* ]]; then echo "grpc-trailers-only-two-frames"; return; fi
  # see bugs/b71-grpc-client-rst-cancel-internal: an Xo client whose
  # deadline passes reads grpc-go's RST_STREAM(CANCEL) as Internal
  if [ "$pair" = xo-go ] && [[ "$name" == deadline.* ]] && [[ "$got" == 'err 13 "-"'* ]]; then
    echo "grpc-client-rst-cancel-internal"; return
  fi
}

for netw in ${NETS:-tcp tls unix}; do
  case $netw in
  unix) ga="$W/g.sock" xa="$W/x.sock" ;;
  *) ga=127.0.0.1:0 xa=127.0.0.1:0 ;;
  esac
  start go "$netw" "$ga" "gs_$netw" || { t "$netw: grpc-go server starts" 1 "$(cat "$W/gs_$netw.err")"; continue; }
  if ! start xo "$netw" "$xa" "xs_$netw"; then
    t "$netw: Xo server starts" 1 "$(head -3 "$W/xs_$netw.err")"
    continue
  fi
  GA=$(cat "$W/gs_$netw.addr") XA=$(cat "$W/xs_$netw.addr")
  runc go "$netw" "$GA" "gg$netw" "$W/gg_$netw.txt"
  # a deadline's message varies in grpc-go itself ("context deadline
  # exceeded" or "stream terminated by RST_STREAM with error code: CANCEL"):
  # deadline lines compare by code
  norm() { sed -E '/^deadline\./s/^(.*err [0-9]+) "[^"]*"/\1 "-"/' "$1" > "$1.n" && mv "$1.n" "$1"; }
  norm "$W/gg_$netw.txt"
  for pair in go-xo xo-go xo-xo; do
    c=${pair%-*} s=${pair#*-}
    a=$GA; [ "$s" = xo ] && a=$XA
    runc "$c" "$netw" "$a" "$pair$netw" "$W/${pair}_$netw.txt"
    norm "$W/${pair}_$netw.txt"
    bad="" kn=""
    while IFS= read -r line; do
      name=${line%%: *}
      want=$(grep -m1 -F "$name: " "$W/gg_$netw.txt" | cut -d' ' -f2-)
      got=${line#*: }
      [ "$line" = "$name: $want" ] && continue
      k=$(known_line "$pair" "$name" "$want" "$got")
      if [ -n "$k" ]; then kn="$kn $k"; continue; fi
      bad="$bad [$name: go=${want:0:140} | ${pair}=${got:0:140}]"
    done < <(diff <(sort "$W/gg_$netw.txt") <(sort "$W/${pair}_$netw.txt") | sed -n 's/^> //p')
    missing=$(diff <(cut -d: -f1 "$W/gg_$netw.txt" | sort) <(cut -d: -f1 "$W/${pair}_$netw.txt" | sort) | sed -n 's/^< //p' | tr '\n' ' ')
    [ -n "$missing" ] && bad="$bad missing: $missing"
    t "grpc $netw ${pair/-/ client -> } server: $(grep -c . "$W/gg_$netw.txt") scenarios as grpc-go's" $([ -z "$bad" ]; echo $?) "$bad"
    [ -n "$kn" ] && known="$known$kn"
  done
  # hostile peers (h2c only)
  if [ "$netw" = tcp ]; then
    eval "xp=\$pid_xs_$netw"
    rss0=$(ps -o rss= -p "$xp" | tr -d ' ')
    "$W/go" hostile "$GA" > "$W/hostile_go.txt" 2>&1
    "$W/go" hostile "$XA" > "$W/hostile_xo.txt" 2>&1
    rss1=$(ps -o rss= -p "$xp" | tr -d ' ')
    hbad=""
    while IFS= read -r line; do
      name=${line%%: *}
      want=$(grep -m1 -F "$name: " "$W/hostile_go.txt" | cut -d' ' -f2-)
      got=${line#*: }
      gs() { sed -n 's/.*grpc-status=\([0-9]*\).*/\1/p' <<<"$1" | head -1; }
      hs() { sed -n 's/.*:status=\([0-9]*\).*/\1/p' <<<"$1" | head -1; }
      # the same grpc-status (or, without one, the same HTTP status or reset)
      if [ -n "$(gs "$want")" ] && [ "$(gs "$want")" = "$(gs "$got")" ]; then continue; fi
      # grpc-go sometimes closes the connection on the cases whose body it
      # refuses before reading it all (a race with the writer); a status
      # from Xo is then the better answer
      if [ "$want" = conn-closed ] && [ -n "$(gs "$got")" ]; then continue; fi
      case "$name" in
      # documented: a stream cut inside a message is Internal (spec 68);
      # grpc-go says Unknown "unexpected EOF"
      truncated_prefix | truncated_body) [ "$(gs "$got")" = 13 ] && { known="$known spec:cut-message-internal"; continue; } ;;
      # a zero grpc-timeout: grpc-go's deadline timer races the handler and
      # wins; Xo's handler, with no blocking call, finishes first. Both are
      # right (the deadline only cancels at the next blocking call, spec 68)
      timeout_zero) [ "$(gs "$got")" = 0 ] && continue ;;
      # grpc-go waits forever for a unary request with no message (no-end);
      # Xo answers Internal at once
      no_message) [ "$want" = no-end ] && [ "$(gs "$got")" = 13 ] && continue ;;
      # grpc-go accepts a :path without its leading slash; Xo resets the
      # stream (RFC 9113 8.3.1 requires the slash)
      path_relative) [ "$got" = "rst=PROTOCOL_ERROR" ] && continue ;;
      # grpc-go answers 415 with a grpc-status; Xo a bare 415 (spec 68)
      content_type_text) [ "$(hs "$got")" = 415 ] && continue ;;
      # grpc-go refuses a -bin value that is not base64 (Internal); Xo
      # keeps it (bin_decode gives None, spec 68)
      bin_header_bad_base64) [ "$(gs "$got")" = 0 ] && { known="$known doc:bin-metadata-not-checked"; continue; } ;;
      # see bugs/b70-grpc-timeout-overflow-fault
      # (the handler's fault gives a 500 or, at times, a GOAWAY)
      timeout_huge_hours) [[ "$(hs "$got")" = 500 || "$got" == goaway=* ]] && { known="$known grpc-timeout-overflow-fault"; continue; } ;;
      # see bugs/b75-grpc-unknown-encoding-internal
      encoding_zstd) [ "$(gs "$got")" = 13 ] && { known="$known grpc-unknown-encoding-internal"; continue; } ;;
      esac
      hbad="$hbad [$name: go=${want:0:160} | xo=${got:0:160}]"
    done < "$W/hostile_xo.txt"
    alive=$(grep -c '^after: .*grpc-status=0' "$W/hostile_xo.txt")
    [ "$alive" = 1 ] || hbad="$hbad [not serving after the cases]"
    [ "${rss1:-0}" -lt 307200 ] || hbad="$hbad [rss ${rss0} -> ${rss1} KB]"
    t "hostile peers: $(grep -c . "$W/hostile_go.txt") malformed requests answered as grpc-go does, server alive (rss ${rss0}->${rss1} KB)" \
      $([ -z "$hbad" ]; echo $?) "$hbad"
  fi
  eval "kill -9 \$pid_gs_$netw \$pid_xs_$netw; wait \$pid_gs_$netw \$pid_xs_$netw" 2>/dev/null
  fault=$(grep -h -m3 -E "fault|panic" "$W/xs_$netw.err" | grep -v "timeout_huge\|99999999 \* 3600000000000" | head -3)
  t "grpc $netw: Xo server logged no fault" $([ -z "$fault" ]; echo $?) "$fault"
done

# 3. protobuf (proto.xo, compare/proto.go)
[ -z "$NO_PROTO" ] && . ./proto.sh

if [ -n "$known" ]; then
  echo "KNOWN $(tr ' ' '\n' <<<"$known" | sed '/^$/d' | sort | uniq -c | tr -s ' \n' ' ')"
fi
echo "grpc-proto: $fails failed"
exit $fails
