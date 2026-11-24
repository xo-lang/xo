#!/usr/bin/env bash
# std/x509 (spec/std.md 41) against Go's crypto/x509 (compare/, Go
# 1.27.4, the version std/x509's tests follow): certificates, requests
# and CRLs Go makes (every key and signature kind, SANs of every type and odd names, key usages, basic
# constraints, AIA, CRL distribution points, policies and their
# constraints, name constraints, unknown critical extensions, v1, odd
# serials and times) and N random mutations of each, parsed by both with
# the fields compared; ParseCertificates and PEM; the signature checks;
# chain verification over random PKIs (name constraints, EKU nesting,
# path lengths, validity, cross-signing, a wrong signer, policies, host
# names, key usages); OIDs; the key encodings and their mutations; and
# create_certificate, create_request and create_revocation_list from
# random templates, checked against Go's own documents for the template.
# N= sets the mutations per document (default 100), SEED= the seed,
# XOFLAGS the backend. FAIL on a crash, a hang, or an answer that differs
# from Go's (compare/cmp.go lists what the spec documents as different).
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export GOTOOLCHAIN=go1.27.4
export LC_ALL=C
N=${N:-100}
SEED=${SEED:-$(date +%s)}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:600}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
# the Xo program builds with the host's Go (--backend=go compiles std/x509
# as Go's crypto/x509 of that Go: GOTOOLCHAIN would change what is tested)
env -u GOTOOLCHAIN xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  xo build"; exit 1; }
"$W/go" gen "$W" "$N" "$SEED" || { echo "FAIL  go gen"; exit 1; }

# the cases, in chunks of 500; a chunk that faults or hangs is rerun line
# by line. The binary is killed on a timeout (perl's alarm does not stop a
# --backend=go binary, kb/xo-notes.md).
lines=$(wc -l < "$W/cases.txt" | tr -d ' ')
mkdir "$W/chunks"
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 c=$2 d=$3 a=$4 b=$5
run() { # SECONDS FIRST LAST OUT -> rc (142 on a timeout)
  "$xo" file "$c" "$2" "$3" > "$4" 2> "$4.err" & local p=$!
  perl -e 'sleep $ARGV[0]; kill 9, $ARGV[1]' "$1" $p >/dev/null 2>&1 & local k=$!
  wait $p; local rc=$?
  kill $k 2>/dev/null; wait $k 2>/dev/null
  [ $rc -eq 137 ] && rc=142
  return $rc
}
if run 120 "$a" "$b" "$d/$a.out"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  run 20 "$i" "$i" "$d/one.$a"; rc=$?
  if [ $rc -eq 0 ]; then cat "$d/one.$a" >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$(sed -n "${i}p" "$c" | cut -d' ' -f2) HANG $(sed -n "${i}p" "$c" | cut -c1-80)" >> "$d/bad"
  else echo "$(sed -n "${i}p" "$c" | cut -d' ' -f2) CRASH $(sed -n "${i}p" "$c" | cut -c1-80) :: $(grep -m1 -i fault "$d/one.$a.err" | cut -c1-200)" >> "$d/bad"; fi
done
O
chmod +x "$W/chunk.sh"
for ((a = 1; a <= lines; a += 500)); do echo "$a $((a + 499 > lines ? lines : a + 499))"; done |
  xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$W/cases.txt" "$W/chunks"
touch "$W/chunks/bad"
cat "$W"/chunks/*.out > "$W/xo.txt"
cp "$W/chunks/bad" "$W/bad"
bad=$(cat "$W/bad")
t "no crash or hang ($lines cases)" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad"): $(head -3 <<<"$bad" | tr '\n' ' ')"
# a fault inside a case (task.isolate caught it) is an answer `F:msg`
# (a certificate Go parsed and Xo refuses for a name value's type is the
# fault `xo cannot parse a certificate Go parsed`: see
# bugs/b105-x509-names-follow-go126, counted by compare/cmp.go)
faults=$(grep ' F' "$W/xo.txt" | grep -E '^[0-9]+ F(:|$)' | grep -v 'unsupported string type')
t "no fault in a case" $([ -z "$faults" ]; echo $?) "$(grep -c . <<<"$faults"): $(head -3 <<<"$faults" | cut -c1-200 | tr '\n' ' ')"

# the answers against Go's
gb=""
[[ "$XOFLAGS" == *backend=go* ]] && gb=1
GOBACKEND=$gb "$W/go" cmp "$W" > "$W/cmp.out"
cat "$W/cmp.out" | grep -v '^   '
[ -n "$ALLDIFF" ] && grep '^   ' "$W/cmp.out"
fails=$((fails + $(grep -c '^FAIL' "$W/cmp.out")))
echo "x509: $lines cases ($(cut -d' ' -f1 "$W/cases.txt" | sort | uniq -c | tr -s ' \n' ' ')), seed $SEED, $fails failed"
exit $fails
