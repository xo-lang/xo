#!/usr/bin/env bash
# std/crypto (spec/std.md 11), std/hpke (84), std/bcrypt (53) and std/otp
# (57) against Go 1.26 (compare/): crypto/*, crypto/hpke, x/crypto (blake2b,
# legacy Keccak, XChaCha20-Poly1305, bcrypt) and pquerna/otp. Seeded cases:
# every Hash (digest, HMAC, streaming in random pieces), BLAKE2b of any
# size and key, BLAKE2Xb, SHAKE/cSHAKE, every Aead (seal equals Go's,
# opens Go's, a tampered message fails), PBKDF2, HKDF, Ed25519/ph/ctx,
# RSA PKCS #1 v1.5 / PSS / OAEP, ECDSA P-224..P-521 (DER and raw), ECDH
# (hostile keys too), ML-KEM, HPKE (every KEM x KDF x AEAD both ways),
# bcrypt both ways, HOTP/TOTP; plus RFC known answers. Outputs Xo makes
# with randomness (signatures, encryptions, HPKE seals, bcrypt hashes)
# are verified by Go. N= sets the size (default 400), XOFLAGS the backend.
# FAIL on a crash, a hang, or an answer Go does not give (compare/spec.go
# lists the differences the spec documents).
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export GOTOOLCHAIN=go1.26.11
export LC_ALL=C
N=${N:-400}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:600}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  xo build"; exit 1; }
"$W/go" gen "$W" "$N" | sed 's/^/INFO  /'

# the cases, in chunks of 1500; a chunk that faults or hangs is rerun line
# by line (each case also runs under task.isolate, so a fault is an "F"
# answer, not a lost chunk)
lines=$(wc -l < "$W/cases.txt" | tr -d ' ')
mkdir "$W/chunks"
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 c=$2 d=$3 a=$4 b=$5
if perl -e 'alarm 120; exec @ARGV' "$xo" file "$c" "$a" "$b" > "$d/$a.out" 2> "$d/$a.err"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  out=$(perl -e 'alarm 20; exec @ARGV' "$xo" file "$c" "$i" "$i" 2>&1); rc=$?
  if [ $rc -eq 0 ]; then printf '%s\n' "$out" | sed '/^$/d' >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$i HANG $(sed -n "${i}p" "$c" | cut -c1-100)" >> "$d/bad"
  else echo "$i CRASH $(sed -n "${i}p" "$c" | cut -c1-100) :: $(grep -m1 -i fault <<<"$out" | cut -c1-160)" >> "$d/bad"; fi
done
O
chmod +x "$W/chunk.sh"
for ((a = 1; a <= lines; a += 1500)); do echo "$a $((a + 1499 > lines ? lines : a + 1499))"; done |
  xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$W/cases.txt" "$W/chunks"
touch "$W/chunks/bad"
cat "$W"/chunks/*.out > "$W/xo.txt"
bad=$(cat "$W/chunks/bad")
t "cases: no crash or hang ($lines cases)" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad"): $(head -3 <<<"$bad" | tr '\n' ' ')"

# answers against Go's, and Go's verdict on Xo's random outputs
out=$("$W/go" check "$W")
echo "$out" | grep -v '^FAIL'
while IFS= read -r l; do
  t "${l#FAIL  }" 1 ""
done < <(echo "$out" | grep '^FAIL')
[ -n "$KEEP" ] && cp "$W/diffs.txt" "$W/diffs.keep" 2>/dev/null
echo "crypto: $lines cases, $fails failed"
exit $fails
