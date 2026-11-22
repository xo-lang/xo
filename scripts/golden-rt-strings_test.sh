#!/bin/bash
# golden-rt-strings_test.sh: scripts/golden-rt-strings.py on a small tree
# (task #552: #540's std/rt fault text change selected no golden)
set -u
here=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d)
trap 'rm -rf "${T:?}"' EXIT
mk() { mkdir -p "$(dirname "$T/$1")"; printf '%b' "$2" >"$T/$1"; }
mk put_fault/want.txt "exit 2\\nstdout:\\nstderr:\\nfault: BytesBuilder.put: 3..5 outside the builder's 4 bytes\\n"
mk put_go/want.txt "exit 0\\n"
mk put_go/want_go.txt "fault: BytesBuilder.put: 9..12 outside the builder's 1 bytes\\n"
mk hello/want.txt "exit 0\\nstdout:\\nhello, world\\n"
mk other/want.txt "fault: List.get: index 4 outside the list\\n"
fails=0
t() {
  local want=$1 why=$2 diff=$3
  got=$(printf '%b' "$diff" | python3 "$here/golden-rt-strings.py" "$T")
  if [ "$got" = "$want" ]; then echo "PASS $why"; else echo "FAIL $why: got '$got', want '$want'"; fails=$((fails + 1)); fi
}
# #540's diff (671edf90b), the added line's format split at its verbs
t put_fault,put_go "a Sprintf format's pieces, want.txt and want_go.txt" \
  '--- a/std/rt/list.go\n+++ b/std/rt/list.go\n-\t\tFaultHere("BytesBuilder.put: the range is outside the builder")\n+\t\tFaultHere(fmt.Sprintf("BytesBuilder.put: %d..%d outside the builder'"'"'s %d bytes", at, n, len(b.b)))\n'
t other "a removed literal a golden still holds" \
  '-\tFaultHere("List.get: index %d outside the list")\n'
t "" "pieces under 8 characters select nothing" \
  '+\tx := fmt.Sprintf("%d: %s, %v", a, b, c)\n'
t "" "a change with no string" \
  '+\tn := len(b.b) + 1\n'
t "" "context lines are not read (diff -U0 has none; a space line is skipped)" \
  ' \tFaultHere("hello, world and more")\n'
t hello "a raw string literal" \
  '+\tprint(`hello, world`)\n'
# gate.sh no longer calls this script (decision 0746 stage 1, task #732:
# the gate runs no Go parity goldens); it goes at stage 4.
if [ "$fails" -gt 0 ]; then echo "golden-rt-strings_test: $fails failed"; exit 1; fi
echo "golden-rt-strings_test: ok"
