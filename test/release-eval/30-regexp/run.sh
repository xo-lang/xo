#!/usr/bin/env bash
# std/regexp (spec/std.md 17: Go's regexp/syntax and matchers ported to Xo)
# against Go's regexp (compare/):
# 1. N= random patterns (default 20000, SEED= picks them) from a grammar
#    (literals with case-folding traps, Perl/POSIX/Unicode classes, flag
#    groups, anchors, \b, \Q..\E, every quantifier and counts near 1000,
#    captures, named groups, broken syntax), with patterns at the limits
#    (nesting depth 1000, repeat 1000, size, rune count) and fixed
#    leftmost-first/empty-match cases; each pattern's compile result and
#    error text, then on a subject from its own runes: is_match, find,
#    find_index, find_all(_index), captures(_index), captures_all(_index),
#    named, replace_all (a random $1/${name}/$$ template), replace_all_literal,
#    replace_all_with, split, quote; one process per chunk of 2000, a chunk
#    that faults or hangs rerun case by case.
# 2. every Unicode class name Go knows (\p, \P, (?i)) on each boundary of
#    Go's tables, the big classes on every code point, POSIX and Perl
#    classes, and (?i) of every case-folding rune and of every 256-code
#    point block, against the folding candidates.
# 3. must() on a good and a bad pattern.
# 4. pathological patterns and inputs timed against Go: same answers, no
#    hang (120 s), linear time (SUPERLINEAR: 10x the input taking over 30x
#    the time and 3x Go's growth; SLOW: over 20x Go, reported, not failed).
# XOFLAGS=--backend=go runs the Go backend (the same Xo engine since 0.49.1).
cd "$(dirname "$0")"
. ../lib.sh
export PATH="$PATH:$HOME/.local/xo/current/bin" # appended: the runner's xo comes first
export LC_ALL=C
N=${N:-20000}
SEED=${SEED:-1}
W=$(mktemp -d)
trap '[ -n "$KEEP" ] && echo "kept $W" || rm -rf "$W"' EXIT
fails=0
t() { if [ "$2" -eq 0 ]; then echo "PASS  $1"; else fails=$((fails + 1)); echo "FAIL  $1: ${3:0:700}"; fi; }

(cd compare && go build -o "$W/go" .) || { echo "FAIL  go build"; exit 1; }
xo build --release $XOFLAGS -o "$W/xo" . >/dev/null 2>&1 || { echo "FAIL  xo build"; exit 1; }
"$W/go" gen "$W" "$N" "$SEED" &
"$W/go" ucd "$W" &
wait

# chunk.sh XO MODE CASES OUTDIR FIRST LAST: run lines FIRST..LAST of CASES;
# on a fault or hang (kill -9 after 300 s: alarm does not stop a Go-backend
# binary) rerun each line alone (60 s), noting the bad ones
cat > "$W/chunk.sh" <<'O'
#!/usr/bin/env bash
xo=$1 mode=$2 c=$3 d=$4 a=$5 b=$6
to() { perl -e '$t = shift; $p = fork; if (!$p) { exec @ARGV } $SIG{ALRM} = sub { kill 9, $p; exit 142 }; alarm $t; waitpid $p, 0; exit($? & 127 ? 128 + ($? & 127) : $? >> 8)' "$@"; }
args=("$c")
[ "$mode" = ucd ] && args=("$c" "$(dirname "$c")")
if to 300 "$xo" "$mode" "${args[@]}" "$a" "$b" > "$d/$a.out" 2> "$d/$a.err"; then exit 0; fi
: > "$d/$a.out"
for i in $(seq "$a" "$b"); do
  out=$(to 60 "$xo" "$mode" "${args[@]}" "$i" "$i" 2>&1); rc=$?
  if [ $rc -eq 0 ]; then printf '%s\n' "$out" | sed '/^$/d' >> "$d/$a.out"
  elif [ $rc -eq 142 ]; then echo "$i HANG $(sed -n "${i}p" "$c" | cut -d' ' -f2 | cut -c1-120)" >> "$d/bad"
  else echo "$i CRASH $(sed -n "${i}p" "$c" | cut -d' ' -f2 | cut -c1-120) :: $(grep -m1 -i fault <<<"$out" | cut -c1-160)" >> "$d/bad"; fi
done
O
chmod +x "$W/chunk.sh"
# run MODE CASES SIZE OUT: all lines of CASES in chunks of SIZE, 4 at a time
run() {
  local lines d
  lines=$(wc -l < "$2" | tr -d ' ')
  d="$W/chunks-$1"
  mkdir "$d"
  touch "$d/bad"
  for ((a = 1; a <= lines; a += $3)); do echo "$a $((a + $3 - 1 > lines ? lines : a + $3 - 1))"; done |
    xargs -P4 -n2 "$W/chunk.sh" "$W/xo" "$1" "$2" "$d"
  cat "$d"/*.out | sort > "$4"
}
# pat ID: the case's pattern, for messages
pat() { awk -v i="$1" '$1 == i {print $2; exit}' "$W/cases.txt" | unhex | head -c 100 | tr '\n' ' '; }

# 1. random patterns
run file "$W/cases.txt" 2000 "$W/xo.txt"
cases=$(wc -l < "$W/cases.txt" | tr -d ' ')
bad=$(cat "$W/chunks-file/bad")
t "patterns: no crash or hang ($cases)" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad"): $(head -3 <<<"$bad" | tr '\n' ' ')"
sort "$W/expect.txt" > "$W/go.sorted"
# the Go answers Xo did not give, as id.fn, less the crashed cases
comm -23 "$W/go.sorted" "$W/xo.txt" | cut -d' ' -f1 | sort -u |
  grep -vf <({ echo "^-$"; cut -d' ' -f1 "$W/chunks-file/bad" | sed 's/.*/^&[.]/'; }) > "$W/diff.ids"
# known patterns (the rest fail): none yet
d=$(cat "$W/diff.ids")
summary=$(cut -d. -f2 <<<"$d" | sed '/^$/d' | sort | uniq -c | tr -s ' \n' ' ')
ex=""
for k in $(head -3 <<<"$d"); do
  ex="$ex [$k /$(pat "${k%%.*}")/ go=$(grep -m1 "^$k " "$W/expect.txt" | cut -d' ' -f2- | cut -c1-80) xo=$(grep -m1 "^$k " "$W/xo.txt" | cut -d' ' -f2- | cut -c1-80)]"
done
ok=$(grep -c '\.c OK' "$W/expect.txt")
t "patterns: same answers as Go ($cases patterns, $ok valid, $(grep -c '\.im 1' "$W/expect.txt") matching; $(wc -l < "$W/expect.txt" | tr -d ' ') answers)" \
  $([ -z "$d" ]; echo $?) "$(grep -c . <<<"$d") differ (by function:$summary):$ex"

# 2. Unicode classes and folding
run ucd "$W/ucd.txt" 400 "$W/ucd-xo.txt"
ucases=$(wc -l < "$W/ucd.txt" | tr -d ' ')
bad=$(cat "$W/chunks-ucd/bad")
t "unicode: no crash or hang ($ucases)" $([ -z "$bad" ]; echo $?) "$(grep -c . <<<"$bad"): $(head -3 <<<"$bad" | tr '\n' ' ')"
sort "$W/ucd-expect.txt" > "$W/ucd-go.sorted"
# see bugs/b66-regexp-script-underscore: \p{Old_Italic} (every script whose
# name has an underscore) is refused, as Go 1.25 and 1.26 do; Go 1.27
# accepts it, with the answer compare/ lists in later.txt. Known when Xo
# gives Go 1.25's error there; Go 1.27's answer passes.
awk -v kf="$W/ucd-known" '
  FILENAME == ARGV[1] { later[$1] = substr($0, length($1) + 2); next }
  FILENAME == ARGV[2] { goa[$1] = substr($0, length($1) + 2); next }
  FILENAME == ARGV[3] { xoa[$1] = substr($0, length($1) + 2); next }
  { id = $1
    if (id in later && xoa[id] == goa[id]) print id " script-underscore" > kf
    else if (id in later && xoa[id] == later[id]) {}
    else if (xoa[id] != goa[id]) print id " " $2 " go=" substr(goa[id], 1, 60) " xo=" substr(xoa[id], 1, 60) }
' "$W/later.txt" "$W/ucd-expect.txt" "$W/ucd-xo.txt" "$W/ucd.txt" > "$W/ucd-diff"
touch "$W/ucd-known"
ud=""
while read -r id ph rest; do ud="$ud [$(unhex <<<"$ph" | head -c 60) $rest]"; done < <(head -3 "$W/ucd-diff")
t "unicode: same classes and case folding as Go ($ucases patterns)" $([ -s "$W/ucd-diff" ]; echo $((1 - $?))) "$(grep -c . "$W/ucd-diff") differ:$ud"

# 3. must
m=$("$W/xo" must 2>&1)
want='ok [616263,62]
fault invalid regexp "(a": missing closing ): `(a`'
t "must: a match, and a fault on a bad pattern" $([ "$m" = "$want" ]; echo $?) "$m"

# 4. timings: same digest as Go, no hang, RSS; best of 3 under 2 s
tm() { # PROG NAME -> "seconds rss_mb rc" and the output in $W/t.out
  local best=999 rss=0 rc=0 r
  for _ in 1 2 3; do
    rtime perl -e '$t = shift; $p = fork; if (!$p) { exec @ARGV } $SIG{ALRM} = sub { kill 9, $p; exit 142 }; alarm $t; waitpid $p, 0; exit($? & 127 ? 128 + ($? & 127) : $? >> 8)' \
      120 "$1" time "$2" > "$W/t.out" 2> "$W/t.err"
    rc=$?
    r=$(awk '/ real /{print $1}' "$W/t.err")
    rss=$(awk '/maximum resident/{print int($1 / 1048576)}' "$W/t.err")
    best=$(awk -v a="$r" -v b="$best" 'BEGIN {print (a < b) ? a : b}')
    [ $rc -ne 0 ] && break
    awk -v a="$r" 'BEGIN {exit !(a > 2)}' && break
  done
  echo "$best $rss $rc"
}
tbad="" slow=""
printf '%-18s %9s %9s %7s %7s\n' "operation" "go s" "xo s" "ratio" "xo MB"
for name in prefix_20000 prefix_200000 nested_10000 nested_100000 altrep_100000 altrep_1000000 xplus_100000 xplus_1000000 caps_100000 caps_1000000 \
  dotstar_100000 dotstar_1000000 rep1000_10000 rep1000_100000 bigalt_10000 bigalt_100000 unicode_1000000 fold_1000000 \
  empty_1000000 replace_1000000 compile1m toolarge deep runes longpat_2000; do
  read -r gs _ _ < <(tm "$W/go" "$name")
  want=$(cat "$W/t.out")
  read -r xs xm xrc < <(tm "$W/xo" "$name")
  got=$(cat "$W/t.out")
  eval "gt_$name=$gs xt_$name=$xs"
  ratio=$(awk -v a="$xs" -v b="$gs" 'BEGIN {printf "%.1f", a / (b < 0.01 ? 0.01 : b)}')
  printf '%-18s %9s %9s %7s %7s\n' "$name" "$gs" "$xs" "${ratio}x" "$xm"
  if [ "$xrc" -ne 0 ]; then tbad="$tbad $name:rc=$xrc"
  elif [ "$got" != "$want" ]; then tbad="$tbad $name:go=[${want:0:60}],xo=[${got:0:60}]"
  elif [ "$xm" -gt 2048 ]; then tbad="$tbad $name:rss=${xm}MB"
  fi
  awk -v a="$xs" -v r="$ratio" 'BEGIN {exit !(r > 20 && a > 0.1)}' && slow="$slow $name(${ratio}x)"
done
t "pathological: same results as Go, no hang, under 2 GB" $([ -z "$tbad" ]; echo $?) "$tbad"
[ -n "$slow" ] && echo "SLOW  over 20x Go's time:$slow"
# prefix (and caps, bigalt, longpat, which have literal prefixes) on the Go
# backend: see bugs/b65-regexp-find-all-prefix-quadratic-go-backend (the
# prefix scan copies the rest of the input at every match)
for p in prefix nested altrep xplus caps dotstar rep1000 bigalt; do
  a=$(eval "echo \$xt_${p}_10000 \$xt_${p}_20000 \$xt_${p}_100000 \$xt_${p}_200000 \$xt_${p}_1000000")
  g=$(eval "echo \$gt_${p}_10000 \$gt_${p}_20000 \$gt_${p}_100000 \$gt_${p}_200000 \$gt_${p}_1000000")
  awk -v x="$a" -v g="$g" -v n="$p" 'BEGIN {
    split(x, xa, " "); split(g, ga, " ")
    xg = xa[2] / (xa[1] < 0.01 ? 0.01 : xa[1]); gg = ga[2] / (ga[1] < 0.01 ? 0.01 : ga[1])
    if (xg > 30 && xg > 3 * gg && xa[2] > 0.1) printf "SUPERLINEAR  %s: xo %.0fx for 10x the input (go %.0fx)\n", n, xg, gg }'
done
if [ -s "$W/ucd-known" ]; then
  echo "KNOWN $(awk '{print $2}' "$W/ucd-known" | sort | uniq -c | tr -s ' \n' ' ')"
fi
echo "regexp: $cases patterns, $ucases unicode patterns, $(grep -c . "$W/ucd-known") known, $fails failed"
exit $fails
