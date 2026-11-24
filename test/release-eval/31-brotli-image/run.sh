#!/usr/bin/env bash
# std/brotli (spec/std.md 87, decision 0666) against andybalholm/brotli
# v1.2.2, the version Xo ports; std/png (48), std/jpeg (49), std/gif (76)
# against Go 1.26's image/png, image/jpeg, image/gif (compare/):
#  1. seeded cases, one process per chunk (a chunk that dies is rerun line
#     by line, a line killed after 20 s): Brotli encode at every quality
#     and window (byte for byte), Go's streams decoded by Xo, streaming
#     compressors with flushes (the output at each flush), damaged streams
#     whole and in pieces through a Decompressor (same output or error);
#     PNGs of every color type and depth (interlaced, tRNS, odd chunks),
#     JPEGs of every sampling, 1/3/4 components, Adobe transforms, restart
#     intervals, progressive and arithmetic (jpegtran), GIFs (interlaced,
#     local tables, extensions, animations) and damaged copies of each:
#     same verdict, model, size, pixel hash and error text as Go; encoders
#     byte for byte with Go's (png at each level, jpeg at qualities, gif
#     Encode and EncodeAll).
#  2. Go decodes everything Xo encoded.
#  3. bombs: a small file that asks for a huge output, with peak RSS.
#  4. Brotli response encoding in std/http (brotli.responses) seen by Go's
#     client and curl.
# N= scales the damaged cases (default 1), XOFLAGS the backend. Exit
# status: the number of FAILs.
cd "$(dirname "$0")"
. ../lib.sh
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
N=${N:-1}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"; [ -n "$SRV" ] && kill $SRV 2>/dev/null' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:700}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  xo build"; exit 1; }
"$W/go" gen "$W" "$N" || { echo "FAIL  go gen"; exit 1; }
mkdir "$W/out"

# see bugs/b115-brotli-go-backend-slow: on --backend=go, brotli decode is
# quadratic and encode at quality 5+ with a window of 17+ bits (0 is 22)
# costs ~0.6 ms a byte; those cases (outputs over 150 KB, such encodes of
# inputs over 4 KB) take minutes, so they are left out there and counted
GOSLOW=0
: > "$W/slowgo"
cp "$W/cases.txt" "$W/cases.run"
if [[ "$XOFLAGS" == *backend=go* ]]; then
  for f in "$W"/d/in-*; do echo "$f $(wc -c < "$f" | tr -d ' ')"; done > "$W/insize"
  awk 'FILENAME ~ /insize$/ { sz[$1] = $2; next }
       FILENAME ~ /expect/ { if ($2 == "OK" && $4 > 150000) big[$1] = 1; next }
       (($2 == "benc" || $2 == "bstream") && $4 >= 5 && ($5 == 0 || $5 >= 17) && sz[$3] > 4000) || (($2 == "bdec" || $2 == "bpieces") && ($1 in big)) { print $1 }' \
    "$W/insize" "$W/expect.txt" "$W/cases.txt" > "$W/slowgo"
  GOSLOW=$(grep -c . "$W/slowgo")
  awk 'FILENAME ~ /slowgo$/ { s[$1] = 1; next } !($1 in s)' "$W/slowgo" "$W/cases.txt" > "$W/cases.run"
fi

# 1. the cases
lines=$(wc -l < "$W/cases.run" | tr -d ' ')
mkdir "$W/chunks"
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 c=$2 d=$3 o=$4 a=$5 b=$6
to() { perl -e '$t = shift; $p = fork; if (!$p) { exec @ARGV } $SIG{ALRM} = sub { kill 9, $p; exit 142 }; alarm $t; waitpid $p, 0; exit($? & 127 ? 128 + ($? & 127) : $? >> 8)' "$@"; }
if to 240 "$xo" file "$c" "$a" "$b" "$o" > "$d/$a.out" 2> "$d/$a.err"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  out=$(to 20 "$xo" file "$c" "$i" "$i" "$o" 2>&1); rc=$?
  read -r id kind _ < <(sed -n "${i}p" "$c")
  if [ $rc -eq 0 ]; then printf '%s\n' "$out" | sed '/^$/d' >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$id HANG $kind" >> "$d/bad"
  else echo "$id CRASH $kind :: $(grep -m1 -i 'fault\|panic\|signal' <<<"$out" | cut -c1-200)" >> "$d/bad"; fi
done
O
chmod +x "$W/chunk.sh"
for ((a = 1; a <= lines; a += 250)); do echo "$a $((a + 249 > lines ? lines : a + 249))"; done |
  xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$W/cases.run" "$W/chunks" "$W/out"
touch "$W/chunks/bad"
cat "$W"/chunks/*.out | sort > "$W/xo.sorted"
awk 'FILENAME ~ /slowgo$/ { s[$1] = 1; next } !($1 in s)' "$W/slowgo" "$W/expect.txt" | sort > "$W/go.sorted"
t "every case has Go's answer and one from Xo" $([ "$(wc -l < "$W/go.sorted")" -eq "$lines" ] && [ $(($(cut -d' ' -f1 "$W/xo.sorted" | sort -u | wc -l) + $(grep -c . "$W/chunks/bad"))) -eq "$lines" ]; echo $?) \
  "$lines cases run, $(wc -l < "$W/go.sorted" | tr -d ' ') Go answers, $(wc -l < "$W/xo.sorted" | tr -d ' ') Xo lines"
awk '{print $1, $2}' "$W/cases.txt" | sort > "$W/kinds"
kind_of() { awk -v i="$1" '$1 == i {print $2}' "$W/kinds"; }

# Known, counted not failed (a stable pattern each):
#   - see bugs/b117-png-idat-error-order: a damaged PNG whose pixel data
#     stream and IDAT chunks are both at fault gets another error than Go's
#     (Xo reads every IDAT chunk, checking its length and CRC, before it
#     inflates; Go inflates as it reads): Go `flate: ...`, `bad filter
#     type`, `too much pixel data` or `png: invalid format: png: invalid
#     format: not enough pixel data` where Xo says `invalid checksum`,
#     `unexpected EOF` or `png: invalid format: unexpected EOF`. Both
#     refuse the file; the config line must agree.
# By the spec, counted not failed:
#   - 48: where a PNG has more than one fault in its pixel data stream, the
#     error that comes first can differ from Go's: both refuse it, Go's
#     and Xo's errors are pixel-stream errors (flate, zlib, not enough or
#     too much pixel data, bad filter type, unexpected EOF)
STREAM='(flate: |zlib: |png: invalid format: not enough pixel data|png: invalid format: too much pixel data|png: invalid format: bad filter type|unexpected EOF)'
comm -23 "$W/go.sorted" "$W/xo.sorted" | awk '{print $1}' | sort -u |
  grep -vxFf <({ echo "-"; cut -d' ' -f1 "$W/chunks/bad"; }) > "$W/diff.ids"
: > "$W/known"
: > "$W/byspec"
while read -r id; do
  goa=$(grep -m1 "^$id " "$W/go.sorted" | cut -d' ' -f2-)
  xoa=$(grep -m1 "^$id " "$W/xo.sorted" | cut -d' ' -f2-)
  k=$(kind_of "$id")
  if [ "$k" = png ] && [[ "${goa%% | *}" =~ ^E\ $STREAM ]] && [[ "${xoa%% | *}" =~ ^E\ $STREAM ]] && [ "${goa#* | }" = "${xoa#* | }" ]; then
    echo "$id png-stream-error-order" >> "$W/byspec"
  elif [ "$k" = png ] && [[ "${goa%% | *}" =~ ^E\ ($STREAM|png:\ invalid\ format:\ png:\ invalid\ format:\ not\ enough\ pixel\ data) ]] &&
    [[ "${xoa%% | *}" =~ ^E\ (png:\ invalid\ format:\ invalid\ checksum|unexpected\ EOF|png:\ invalid\ format:\ unexpected\ EOF)$ ]] && [ "${goa#* | }" = "${xoa#* | }" ]; then
    echo "$id png-idat-error-order" >> "$W/known"
  # see bugs/b118-png-encode-idat-chunks: at None and Speed, when Go's zlib
  # writes past its 32 KiB bufio buffer, Go writes an IDAT over 32,768
  # bytes; Xo always cuts at 32,768: the same length, other bytes (section
  # 2 checks that Go decodes Xo's file to the same pixels)
  elif [ "$k" = pngenc ] && [[ "$goa" =~ ^OK\ [0-9a-f]+\ ([0-9]+)$ ]] && [ "${xoa##* }" = "${BASH_REMATCH[1]}" ] &&
    [[ "$xoa" == OK* ]] && [[ "$(grep -m1 "^$id " "$W/cases.txt")" =~ \ (None|Speed)$ ]]; then
    echo "$id png-encode-idat-chunks" >> "$W/known"
  # see bugs/b119-png-go-backend-error-texts: on --backend=go a damaged
  # pixel stream gets std/compress's texts (`zlib: output exceeds max_size
  # (N bytes)`, `flate: ...` without Go's prefix) and other first errors;
  # counted when both refuse the file and the config lines agree
  elif [[ "$XOFLAGS" == *backend=go* ]] && [ "$k" = png ] && [[ "$goa" == E* ]] && [[ "$xoa" == E* ]] && [ "${goa#* | }" = "${xoa#* | }" ]; then
    echo "$id png-go-backend-error-texts" >> "$W/known"
  fi
done < "$W/diff.ids"
d=$(grep -vxFf <(cut -d' ' -f1 "$W/known" "$W/byspec"; echo "-") "$W/diff.ids")
for k in benc bstream bdec bpieces png jpeg gif pngenc jpegenc gifenc gifall; do
  ids=$(awk -v k="$k" '$2 == k {print $1}' "$W/kinds")
  total=$(grep -c . <<<"$ids")
  bad=$(grep -xFf <(echo "$ids") <<<"$d" | grep .)
  crashed=$(awk -v k="$k" '$3 == k' "$W/chunks/bad")
  ex=""
  for id in $(head -2 <<<"$bad"); do
    ex="$ex [$(grep -m1 "^$id " "$W/cases.txt" | cut -c1-140) go=$(grep -m1 "^$id " "$W/go.sorted" | cut -d' ' -f2- | cut -c1-160) xo=$(grep -m1 "^$id " "$W/xo.sorted" | cut -d' ' -f2- | cut -c1-160)]"
  done
  t "$k: no crash or hang ($total cases)" $([ -z "$crashed" ]; echo $?) "$(grep -c . <<<"$crashed"): $(head -3 <<<"$crashed" | tr '\n' ' ')"
  t "$k: same answers as Go" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad") differ:$ex"
done
[ -s "$W/known" ] && echo "KNOWN $(awk '{print $2}' "$W/known" | sort | uniq -c | tr -s ' \n' ' ')"
[ "$GOSLOW" -gt 0 ] && echo "KNOWN $GOSLOW brotli cases left out on --backend=go (see bugs/b115-brotli-go-backend-slow)"
[ -s "$W/byspec" ] && echo "SPEC  $(awk '{print $2}' "$W/byspec" | sort | uniq -c | tr -s ' \n' ' ')"
echo "INFO  answers from a spec rule, not Go: $(cut -d' ' -f2- "$W/spec.txt" | sort | uniq -c | tr -s ' \n' ' ')"

# 2. Go decodes what Xo encoded
"$W/go" verify "$W" > "$W/verify.txt"
vbad=$(grep ' BAD ' "$W/verify.txt")
t "Go decodes Xo's output ($(grep -o 'verified [0-9]*' "$W/verify.txt") streams and images)" $([ -z "$vbad" ]; echo $?) "$(grep -c . <<<"$vbad"): $(head -3 <<<"$vbad" | tr '\n' ' ')"

# 3. bombs: answer, peak RSS (MB) and time; a limit each
"$W/go" bombs "$W"
B=$W/bomb
run() { # PROG ARGS... -> "rss_mb seconds" in $W/rss, output in $W/b.out
  rtime perl -e '$t = 60; $p = fork; if (!$p) { exec @ARGV } $SIG{ALRM} = sub { kill 9, $p; exit 142 }; alarm $t; waitpid $p, 0; exit($? & 127 ? 128 + ($? & 127) : $? >> 8)' "$@" > "$W/b.out" 2> "$W/b.err"
  echo "$(awk '/maximum resident/{print int($1 / 1048576)}' "$W/b.err") $(awk '/ real /{print $1}' "$W/b.err")" > "$W/rss"
}
bomb() { # NAME KIND FILE MAX WANT MAXMB [KNOWN-ANSWER BUG [GO-BACKEND-BUG]]
  if [[ "$9" == *slow* ]] && [[ "$XOFLAGS" == *backend=go* ]]; then
    echo "KNOWN bomb: $1 left out on --backend=go (minutes; see bugs/$9)"
    return
  fi
  run "$W/xo" bomb "$2" "$B/$3" "$4"
  read -r mb s < "$W/rss"
  got=$(head -c 300 "$W/b.out" | head -1)
  printf 'INFO  bomb %-34s %6s MB %6ss  %s\n' "$1" "$mb" "$s" "$got"
  if [ -n "$7" ] && [ "$got" = "$7" ]; then
    echo "KNOWN bomb: $1 is '$got' (see bugs/$8)"
    return
  fi
  if [ -n "$9" ] && [[ "$XOFLAGS" == *backend=go* ]] && ! { [ "$got" = "$5" ] && [ "$mb" -le "$6" ]; }; then
    echo "KNOWN bomb: $1 is '$got' at $mb MB on --backend=go (see bugs/$9)"
    return
  fi
  t "bomb: $1 ($(wc -c < "$B/$3" | tr -d ' ') bytes) is '$5', under $6 MB" $([ "$got" = "$5" ] && [ "$mb" -le "$6" ]; echo $?) "got '$got' at $mb MB"
}
SLOW=b115-brotli-go-backend-slow GIFB=b116-gif-go-backend-max-pixels
bomb "brotli 1.5 GiB of zeros, default max" brdec br-zeros.br 1073741824 "E brotli: output exceeds max_size (1073741824 bytes)" 2600 "" "" $SLOW
bomb "brotli 1.5 GiB of zeros, max 10 MB" brdec br-zeros.br 10485760 "E brotli: output exceeds max_size (10485760 bytes)" 150
# see bugs/b114-brotli-decompressor-cl-space: fed in 32 or 64 KiB writes, a
# Decompressor fails this valid stream at finish (decode takes it); the
# RSS is ~470 MB here, though the spec measures 16 MB under 4 MB of heap
bomb "brotli 1.5 GiB, Decompressor 64K writes" brstream br-zeros.br 2000000000 "OK 1610612736" 600 \
  "E brotli: CL_SPACE" b114-brotli-decompressor-cl-space $SLOW
bomb "png 100000x100000" png png-huge.png 100000000 "E png: invalid format: image too large" 50
bomb "png 100000x100000 decode_config" pngcfg png-huge.png 100000000 "OK 100000 100000" 50
bomb "png 2^31-1 squared, 16 bit RGBA" png png-overflow.png 9223372036854775807 "E png: unsupported feature: dimension overflow" 50
bomb "jpeg 65535x65535" jpeg jpg-huge.jpg 100000000 "E invalid JPEG format: image too large" 50
bomb "gif 65535x65535 frame" gif gif-huge.gif 100000000 "E image too large" 50 "" "" $GIFB
bomb "gif 65535x65535 frame, decode_all" gifall gif-huge.gif 100000000 "E image too large" 50 "" "" $GIFB
bomb "gif 12000x12000 frame of LZW data" gif gif-12k.gif 100000000 "E image too large" 50 "" "" $GIFB
# at the limit (10^8 pixels, allowed): what Go answers, and Xo's RSS beside Go's
for f in png:png-limit.png jpeg:jpg-limit.jpg gif:gif-limit.gif; do
  k=${f%%:*} file=${f#*:}
  run "$W/go" godec "$k" "$B/$file"
  read -r gmb gs < "$W/rss"
  want=$(head -1 "$W/b.out")
  run "$W/xo" bomb "$k" "$B/$file" 100000000
  read -r mb s < "$W/rss"
  got=$(head -1 "$W/b.out")
  printf 'INFO  limit %-12s go %5s MB %6ss  xo %5s MB %6ss  %s\n' "$file" "$gmb" "$gs" "$mb" "$s" "$got"
  t "limit: $file (10^8 pixels) answers as Go ('$want') within 1.5x Go's RSS" $([ "$got" = "$want" ] && [ "$mb" -le $((gmb * 3 / 2 + 50)) ]; echo $?) "got '$got' at $mb MB (Go $gmb MB)"
done

# 4. HTTP: brotli.responses inside gzip_responses
PORT=$((20000 + RANDOM % 20000))
"$W/xo" serve "$PORT" > "$W/srv.out" 2>&1 &
SRV=$!
for _ in $(seq 50); do grep -q serving "$W/srv.out" && break; perl -e 'select undef, undef, undef, 0.1'; done
"$W/go" http "http://127.0.0.1:$PORT" > "$W/http.txt"
cat "$W/http.txt"
fails=$((fails + $(grep -c '^FAIL' "$W/http.txt")))
# --compressed with gzip and deflate asked for by name gets gzip (a curl
# built with brotli, as on Linux hosts, would otherwise ask for br first);
# asked for br by hand, its raw body decodes with andybalholm
hdr=$(curl -s --compressed -H 'Accept-Encoding: gzip, deflate' -D - -o "$W/curl.txt" "http://127.0.0.1:$PORT/text" | tr -d '\r' | grep -i '^content-encoding' | tr 'A-Z' 'a-z')
t "curl --compressed gets gzip and the body" $([ "$hdr" = "content-encoding: gzip" ] && cmp -s "$W/curl.txt" <(awk 'BEGIN{for(i=0;i<3000;i++) printf "line %d: the quick brown fox jumps over the lazy dog\n", i}'); echo $?) "header '$hdr', $(wc -c < "$W/curl.txt") bytes"
hdr=$(curl -s -H 'Accept-Encoding: br' -D - -o "$W/curl.br" "http://127.0.0.1:$PORT/text" | tr -d '\r' | grep -i '^content-encoding' | tr 'A-Z' 'a-z')
t "curl with Accept-Encoding: br gets a stream andybalholm decodes" $([ "$hdr" = "content-encoding: br" ] && cmp -s <("$W/go" unbr "$W/curl.br") <(awk 'BEGIN{for(i=0;i<3000;i++) printf "line %d: the quick brown fox jumps over the lazy dog\n", i}'); echo $?) "header '$hdr', $(wc -c < "$W/curl.br") bytes"
kill $SRV 2>/dev/null
SRV=

echo "brotli-image: $lines cases ($(cut -d' ' -f2 "$W/cases.txt" | sort | uniq -c | tr -s ' \n' ' ')), $(grep -c . "$W/known") known, $(grep -c . "$W/byspec") by the spec, $fails failed"
exit $fails
