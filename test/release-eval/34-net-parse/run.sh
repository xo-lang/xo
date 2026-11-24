#!/usr/bin/env bash
# The small parsers that sit on security boundaries, against Go (compare/,
# go1.26.11 and the libraries Xo's ports name):
#   std/url (spec/std.md 20, 20.1)  net/url: Parse, ParseRequestURI, a
#        reference resolved against a base, every URL field and method,
#        escaping both ways, ParseQuery, Values add/set/del past 16 keys
#   std/netip (28)  net/netip ParseAddr (with ParseError's parts, 0.55.0),
#        ParsePrefix, Addr.Prefix, ParseAddrPort, the Is predicates,
#        Next/Prev/WithZone, Contains/Overlaps; net's SplitHostPort,
#        JoinHostPort and ParseMAC
#   std/uuid (24)  google/uuid v1.6.0 Parse (multi-byte text, 0.55.0),
#        FromBytes, NewMD5/NewSHA1 and the field readers
#   std/publicsuffix (83)  x/net/publicsuffix v0.60.0
#   std/httpproxy (82)  x/net/http/httpproxy: which proxy, NO_PROXY
#   std/cookiejar (59)  go1.26.11's net/http/cookiejar (compare/cookiejar,
#        copied for its time-taking setCookies/cookies), with and without
#        the public suffix list: which cookies go to which URL
#   std/cron (58)  robfig/cron v3.0.1: parse (six option sets) and the next
#        6 fire times from starts around daylight saving changes in 12 zones
#   std/rate (42)  x/time/rate v0.16.0 on a moved clock: Allow/Reserve/
#        Cancel/Tokens/SetLimit/SetBurst, the floats bit for bit
#   std/backoff (43)  cenkalti/backoff v4.3.0: delays for given random
#        floats, and Retry on a fake clock
# Seeded generated and mutated inputs; one Xo process per chunk of 2000
# cases (each case under task.isolate), a chunk that dies rerun case by
# case. Then large inputs timed against Go (SLOW: over 20x Go and 0.1 s;
# SUPERLINEAR: 10x the input taking over 30x the time).
# N= scales the case count (default 100: about 65k cases); XOFLAGS the
# backend. FAIL on a crash, a hang, or an answer that differs from Go's,
# except differences the spec documents (compare/ marks those fields) and
# filed bugs (compare/known.go, counted as KNOWN).
cd "$(dirname "$0")"
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
N=${N:-100}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:600}"; fi; }
# to SECS CMD...: CMD, killed (exit 142) after SECS (a Go backend binary
# ignores SIGALRM, so perl's alarm alone does not stop it)
to() { perl -e '$t = shift; $p = fork; if (!$p) { exec @ARGV } $SIG{ALRM} = sub { kill 9, $p; exit 142 }; alarm $t; waitpid $p, 0; exit($? & 127 ? 128 + ($? & 127) : $? >> 8)' "$@"; }
export -f to

# Go's reference computes floats unfused, like Xo (decision 0287): Go on
# arm64 fuses x*y+z, which moved 13 of the 2000 backoff delays by one on
# host 2 (task #875; gotchas/go-oracle-fma-arm64.md). Only this build: the
# flag makes go print "fmahash triggered" lines, which failed stage 36 when
# it was set for every stage
(cd compare && go build -gcflags=all=-d=fmahash=n -o "$W/go" . >"$W/go-build.log" 2>&1) || { echo "FAIL  go build"; tail -5 "$W/go-build.log"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . > "$W/build.log" 2>&1 || { echo "FAIL  xo build: $(tail -3 "$W/build.log")"; exit 1; }
export PSL_RULES="$(go -C compare list -m -f "{{.Dir}}" golang.org/x/net)/publicsuffix/table_test.go"
"$W/go" gen "$W" "$N"

# 1. the cases
lines=$(wc -l < "$W/cases.txt" | tr -d ' ')
mkdir "$W/chunks"
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 c=$2 d=$3 a=$4 b=$5
if to 120 "$xo" file "$c" "$a" "$b" > "$d/$a.out" 2> "$d/$a.err"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  out=$(to 10 "$xo" file "$c" "$i" "$i" 2>&1); rc=$?
  if [ $rc -eq 0 ]; then printf '%s\n' "$out" | sed '/^$/d' >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$(sed -n "${i}p" "$c" | cut -d' ' -f2) HANG" >> "$d/bad.$a"
  else echo "$(sed -n "${i}p" "$c" | cut -d' ' -f2) CRASH rc=$rc $(grep -m1 -i fault <<<"$out" | cut -c1-160)" >> "$d/bad.$a"; fi
done
O
chmod +x "$W/chunk.sh"
for ((a = 1; a <= lines; a += 2000)); do echo "$a $((a + 1999 > lines ? lines : a + 1999))"; done |
  xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$W/cases.txt" "$W/chunks"
cat "$W"/chunks/*.out > "$W/xo.txt"
cat "$W"/chunks/bad.* > "$W/bad" 2>/dev/null
"$W/go" check "$W" > "$W/check.txt"
fails=$((fails + $(grep -c '^FAIL' "$W/check.txt")))
cat "$W/check.txt"

# 2. large inputs: same digest as Go, no hang (60 s), time (best of 3
#    under 2 s)
tm() { # PROG NAME -> "seconds rc", the output in $W/t.out
  local best=999 rc=0 r
  for _ in 1 2 3; do
    /usr/bin/time -p bash -c 'to 60 "$1" time "$2"' _ "$1" "$2" > "$W/t.out" 2> "$W/t.err"
    rc=$(tail -1 "$W/t.out" | grep -q . && echo 0 || echo 1)
    grep -q '^real' "$W/t.err" || rc=1
    r=$(awk '/^real/{print $2}' "$W/t.err")
    best=$(awk -v a="$r" -v b="$best" 'BEGIN {print (a < b) ? a : b}')
    awk -v a="$r" 'BEGIN {exit !(a > 2)}' && break
  done
  echo "$best $rc"
}
tbad="" slow=""
printf '%-22s %9s %9s %7s\n' "operation" "go s" "xo s" "ratio"
for name in $("$W/go" time list); do
  read -r gs _ < <(tm "$W/go" "$name")
  want=$(cat "$W/t.out")
  read -r xs _ < <(tm "$W/xo" "$name")
  got=$(cat "$W/t.out")
  k=${name//[^a-zA-Z0-9]/_}
  eval "gt_$k=$gs xt_$k=$xs"
  ratio=$(awk -v a="$xs" -v b="$gs" 'BEGIN {printf "%.1f", a / (b < 0.01 ? 0.01 : b)}')
  printf '%-22s %9s %9s %7s\n' "$name" "$gs" "$xs" "${ratio}x"
  if [ "$got" != "$want" ]; then tbad="$tbad $name:go=[${want:0:80}],xo=[${got:0:80}]"; fi
  awk -v a="$xs" -v r="$ratio" 'BEGIN {exit !(r > 20 && a > 0.1)}' && slow="$slow $name(${ratio}x)"
done
# jar_cookies_s..jar_cookies_l: see bugs/b88-jar-quadratic (cookies()
# insertion-sorts a host's cookies; Go sorts in n log n)
t "large inputs: same results as Go, no hang" $([ -z "$tbad" ]; echo $?) "$tbad"
[ -n "$slow" ] && echo "SLOW  over 20x Go's time:$slow"
for p in $("$W/go" time pairs); do
  a=${p%%:*} b=${p##*:}
  eval "xa=\$xt_${a//[^a-zA-Z0-9]/_} xb=\$xt_${b//[^a-zA-Z0-9]/_} ga=\$gt_${a//[^a-zA-Z0-9]/_} gb=\$gt_${b//[^a-zA-Z0-9]/_}"
  awk -v xa="$xa" -v xb="$xb" -v ga="$ga" -v gb="$gb" -v n="$a..$b" 'BEGIN {
    xg = xb / (xa < 0.01 ? 0.01 : xa); gg = gb / (ga < 0.01 ? 0.01 : ga)
    if (xg > 30 && xg > 3 * gg && xb > 0.1) printf "SUPERLINEAR  %s: xo %.0fx for 10x the input (go %.0fx)\n", n, xg, gg }'
done
echo "net-parse: $lines cases ($(cut -d' ' -f1 "$W/cases.txt" | sort | uniq -c | tr -s ' \n' ' ')), $fails failed"
exit $fails
