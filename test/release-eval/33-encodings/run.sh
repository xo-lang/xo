#!/usr/bin/env bash
# The data formats (0.55.0: std/toml, std/cbor, std/csv, std/xml with
# derive Xml, std/base64, std/base32, std/mime, std/multipart, std/mail,
# std/textproto) against the Go packages they port or name as their
# reference (compare/, Go 1.26.11 through its toolchain line;
# pelletier/go-toml/v2 v2.4.3, fxamacker/cbor/v2 v2.9.0), on gen.py's
# seeded corpus (N=, default 1000; about 50k cases): generated valid
# inputs plus deterministic mutations. Per case (tags; see main.xo):
#  B64 B32  decode in every encoding (+ Strict, custom alphabets), encode
#  CSV CSVF parse under 8 option sets (Comma, Comment, FieldsPerRecord,
#           LazyQuotes, TrimLeadingSpace), format of the records
#  CSVR     csv.reader on a file (FieldPos, InputOffset; invalid UTF-8,
#           the 0.55.0 fix), CSVW format of generated rows
#  MA MD MM mail addresses and lists (+ Address.String), dates, messages
#  TP       textproto header, continued lines, dot reader, replies, keys
#  MT MW QP SN  media types, RFC 2047 words, quoted-printable, sniffing
#  XT XN XR XP XD XE  xml tokens (strict, HTML mode, raw), parse+encode,
#           derive Xml decode+encode_value, EscapeText
#  TJ TD TS toml to_json, decode+encode (3 encoder settings), strict errors
#  CW CG CV CE CK CO CB CT  cbor well_formed, diagnose, decode, the
#           deterministic re-encoding, duplicate keys, 9 decode_with option
#           sets, to_big, to_time
#  MP MPF MPR  multipart parse (+ write), parse_form, the streaming Reader
# One Xo process per chunk of 300 cases (drive.py); a chunk that faults or
# hangs is rerun case by case and such a case tag by tag. compare.py
# applies the spec's documented differences (counted as skipped) and
# counts known bugs by pattern; then big.py times deep and large inputs at
# two sizes against Go. XOFLAGS=--backend=go for the Go backend.
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
# The Go oracle is Go 1.26.11 exactly, not "1.26 or newer": compare/go.mod's
# toolchain line is only a minimum, so a newer installed Go builds the
# oracle instead (the public runner's Go 1.26.12, 2026-12-18: its
# mime/multipart reads Content-Disposition through internal/mediatype, with
# different name and filename rules from 1.26.11, and MP/MPF/MPR differ on
# 57 results; task #2481). GOTOOLCHAIN names the toolchain go itself fetches
# and uses when it is not the local one.
export GOTOOLCHAIN=go1.26.11
N=${N:-1000}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:900}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  xo build"; exit 1; }
python3 -I gen.py "$W/corpus.txt" "$N"
lines=$(wc -l < "$W/corpus.txt" | tr -d ' ')
# Go's mail.ParseDate takes a zone name's offset from the local zone
TZ=UTC "$W/go" file "$W/corpus.txt" > "$W/go.txt" || { echo "FAIL  go oracle"; exit 1; }
python3 -I drive.py "$W/xo" "$W/corpus.txt" "$W" 300 4

python3 -I compare.py "$W" > "$W/report"
read -r _ nbad badtxt < <(grep '^BAD' "$W/report")
read -r _ nknown knowntxt < <(grep '^KNOWN' "$W/report")
read -r _ npanic panictxt < <(grep '^PANIC' "$W/report")
t "no crash or hang ($lines cases)" "$nbad" "$nbad: $badtxt"
t "the Go oracle did not panic" "$npanic" "$panictxt"
summary=""
total_same=0
total_diff=0
while read -r _ fam same differ skipped kn ex; do
  d=""
  if [ "$differ" -gt 0 ]; then
    d="$differ differ (first: $ex) $(python3 -I compare.py "$W" show | grep -A2 "^==== $fam" | head -3 | cut -c1-300 | tr '\n' ' ')"
  fi
  t "$fam: same as Go ($same equal, $kn known bugs, $skipped spec differences or reference limits skipped)" "$([ "$differ" -eq 0 ]; echo $?)" "$d"
  summary="$summary $fam=$same/$((same + differ + kn))"
  total_same=$((total_same + same))
  total_diff=$((total_diff + differ))
done < <(grep '^T ' "$W/report")
grep '^NOTE' "$W/report" | sed 's/^NOTE/      notes:/'

# deep and large inputs, timed against Go
python3 -I big.py "$W/xo" "$W/go" "$W" > "$W/big.out"
bigfails=$?
cat "$W/big.out"
fails=$((fails + bigfails))

echo "encodings: $lines cases, $total_same results equal, $total_diff different; known bugs: $nknown ($knowntxt); $fails failed"
exit $fails
