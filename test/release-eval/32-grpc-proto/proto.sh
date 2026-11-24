# Sourced by run.sh (section 3): the protobuf cases of compare/proto.go, in
# chunks of 1000 lines, one Xo process each; a chunk that faults or hangs
# is rerun line by line, and such a line is a crash or a hang.

# std/protodesc builds interop.proto as protoc does (compare/ desc writes
# protocompile's descriptor, which matches protoc's)
"$W/xo" proto-desc "$W" > "$W/desc.txt" 2>&1
t "protodesc.build(interop.proto) is protoc's descriptor byte for byte; decode/encode keeps the imports" \
  $([ "$(cat "$W/desc.txt")" = "build same; wkt same" ]; echo $?) "$(head -c 400 "$W/desc.txt")"

SEED=${SEED:-32}
"$W/go" gen "$W" "$N" "$SEED" 2> "$W/gen.err"
[ -s "$W/gen.err" ] && echo "NOTE  protobuf-go panicked on $(grep -c . "$W/gen.err") mutated inputs (not compared; gen.err)"
lines=$(wc -l < "$W/cases.txt" | tr -d ' ')
mkdir "$W/chunks"
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 c=$2 w=$3 d=$4 a=$5 b=$6
# the Go backend's binary ignores SIGALRM: kill it from here
run() { # timeout args...
  local to=$1; shift
  "$@" & local p=$!
  for _ in $(seq $((to * 10))); do kill -0 $p 2>/dev/null || break; sleep 0.1; done
  if kill -0 $p 2>/dev/null; then kill -9 $p; wait $p 2>/dev/null; return 142; fi
  wait $p
}
if run 120 "$xo" proto "$c" "$w" "$a" "$b" > "$d/$a.out" 2> "$d/$a.err"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  run 20 "$xo" proto "$c" "$w" "$i" "$i" > "$d/line.$a" 2>&1; rc=$?
  if [ $rc -eq 0 ]; then cat "$d/line.$a" >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$i HANG $(sed -n "${i}p" "$c" | cut -c1-120)" >> "$d/bad"
  else echo "$i CRASH $(sed -n "${i}p" "$c" | cut -c1-120) :: $(grep -m1 -E "fault|fatal error" "$d/line.$a" | cut -c1-200)" >> "$d/bad"; fi
done
O
chmod +x "$W/chunk.sh"
for ((a = 1; a <= lines; a += 1000)); do echo "$a $((a + 999 > lines ? lines : a + 999))"; done |
  xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$W/cases.txt" "$W" "$W/chunks"
touch "$W/chunks/bad"
cat "$W"/chunks/*.out > "$W/xo.txt"
# see bugs/b69-protojson-marshal-no-recursion-limit: on the Go backend
# protojson.marshal of the 100,000 level message overflows the stack
so=$(grep -c "mwire All 0 8a01.* :: fatal error: stack overflow" "$W/chunks/bad")
[ "$so" -gt 0 ] && known="$known $(yes protojson-marshal-no-recursion-limit-crash | head -n "$so" | tr '\n' ' ')"
bad=$(grep -v "mwire All 0 8a01.* :: fatal error: stack overflow" "$W/chunks/bad")
t "protobuf: $lines cases, no crash or hang" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad"): $(head -3 <<<"$bad" | tr '\n' ' ')"
"$W/go" cmp "$W/cases.txt" "$W/expect.txt" "$W/xo.txt" > "$W/cmp.txt"
what_of() {
  case $1 in
  rt) echo "unmarshal[All] then marshal (derive Proto from xo proto gen): Go's bytes" ;;
  json) echo "protojson.marshal of wire: protobuf-go's JSON and verdict" ;;
  text) echo "prototext.marshal of wire: protobuf-go's text and verdict" ;;
  jin) echo "protojson.unmarshal (Go's JSON, mutated and hand written): Go's bytes and verdict" ;;
  tin) echo "prototext.unmarshal (Go's text, mutated and hand written): Go's bytes and verdict" ;;
  walk) echo "read_tag/skip_field over mutated wire: protowire's fields and error" ;;
  esac
}
for check in rt json text jin tin walk; do
  read -r _ _ total nbad < <(grep "^SUMMARY $check " "$W/cmp.txt")
  what=$(what_of "$check")
  ex=$(grep "^DIFF [0-9]*\.$check " "$W/cmp.txt" | head -3 | cut -c1-500 | tr '\n' ' ')
  t "protobuf $check: ${total:-0} answers, $what" $([ "${nbad:-1}" = 0 ]; echo $?) "${nbad:-?} differ: $ex"
done
known="$known $(awk '/^KNOWN/ {print $2}' "$W/cmp.txt" | tr '\n' ' ')"
