#!/bin/sh
# guard_test.sh: guard.sh's watchdog stops the model itself (task #952).
# A stand-in model (a link to /bin/sleep named q000mg, which ends by
# itself after 30 s) is run three ways:
#   1. through guard_run with a free-memory limit no Mac meets: the run
#      is stopped, the script ends with status 1, and no q000mg is alive
#      5 s later;
#   2. through guard_run with the default limits and a 2 s sleep: it ends
#      by itself, status 0;
#   3. the form that panicked the Mac on 2026-11-25 (the id of
#      /usr/bin/time taken for the model's, and killed): the stand-in is
#      STILL ALIVE 5 s later. This case shows the fault the first guards
#      against; it fails if that form ever stops leaving the process.
# Nothing here is killed by name: the leftover of case 3 ends by itself.
exec </dev/null
here=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d "${TMPDIR:-/tmp}/guard-test.XXXXXX") || exit 1
# (a link: a copy of a system binary is killed at exec, its signature no longer its own)
ln -s /bin/sleep "$T/q000mg" || exit 1
"$T/q000mg" 0 || { echo "FAIL the stand-in does not run"; exit 1; }
fail=0
count() { ps -axo comm | grep -c "^$T/q000mg\$"; }

# 1. a stopped run leaves nothing
(
  . "$here/guard.sh"
  GUARD_NAMES=q000mg GUARD_MIN_FREE_GB=100000 guard_run stopped "$T/out1.txt" 60 "$T/q000mg" 30
) > "$T/log1.txt" 2>&1
rc=$?
perl -e 'select(undef,undef,undef,5)'
n=$(count)
if [ "$rc" = 1 ] && [ "$n" = 0 ] && grep -q 'STOPPED: free memory' "$T/log1.txt" && grep -q 'its process is gone' "$T/log1.txt"; then
  echo "ok   a run the watchdog stops: status 1, no stand-in alive 5 s later"
else
  echo "FAIL a run the watchdog stops: status $rc, $n stand-ins alive 5 s later"; sed 's/^/     /' "$T/log1.txt"; fail=1
fi

# 2. a run that ends by itself
(
  . "$here/guard.sh"
  GUARD_NAMES=q000mg guard_run quiet "$T/out2.txt" 60 env GUARD_TEST=1 "$T/q000mg" 2
) > "$T/log2.txt" 2>&1
rc=$?
n=$(count)
if [ "$rc" = 0 ] && [ "$n" = 0 ] && ! grep -q STOPPED "$T/log2.txt"; then
  echo "ok   a run that ends by itself: status 0"
else
  echo "FAIL a run that ends by itself: status $rc, $n stand-ins alive"; sed 's/^/     /' "$T/log2.txt"; fail=1
fi

# 3. the old form: the wrapper is killed, the model runs on
/usr/bin/time -l perl -e 'alarm shift; exec @ARGV' 60 "$T/q000mg" 30 > "$T/out3.txt" 2>&1 &
wpid=$!
perl -e 'select(undef,undef,undef,2)'
kill $wpid 2>/dev/null
wait $wpid 2>/dev/null
perl -e 'select(undef,undef,undef,5)'
n=$(count)
if [ "$n" = 1 ]; then
  echo "ok   the old form (/usr/bin/time's id killed): the stand-in is still alive 5 s later, as on 2026-11-25"
else
  echo "FAIL the old form: $n stand-ins alive 5 s later (1 expected: the fault this test stands on)"; fail=1
fi
# (a guard_run now refuses to start while that leftover lives)
(
  . "$here/guard.sh"
  GUARD_NAMES=q000mg guard_run blocked "$T/out4.txt" 60 "$T/q000mg" 1
) > "$T/log4.txt" 2>&1
rc=$?
if [ "$rc" = 1 ] && grep -q 'alive before blocked: not starting' "$T/log4.txt"; then
  echo "ok   a run does not start while a model process is alive"
else
  echo "FAIL a run started beside a live model process (status $rc)"; sed 's/^/     /' "$T/log4.txt"; fail=1
fi
# 4. a model that goes on through TERM is stopped all the same (KILL after 3 s)
i=0
while [ "$(count)" != 0 ] && [ $i -lt 40 ]; do perl -e 'select(undef,undef,undef,1)'; i=$((i + 1)); done
ln -s /bin/dash "$T/q002mg" || exit 1
(
  . "$here/guard.sh"
  GUARD_NAMES='q00[02]mg' GUARD_MIN_FREE_GB=100000 guard_run deaf "$T/out5.txt" 60 "$T/q002mg" -c 'trap "" TERM; i=0; while [ $i -lt 4000000 ]; do i=$((i+1)); done'
) > "$T/log5.txt" 2>&1
rc=$?
n=$(ps -axo comm | grep -c "^$T/q002mg\$")
if [ "$rc" = 1 ] && [ "$n" = 0 ] && grep -q 'its process is gone' "$T/log5.txt"; then
  echo "ok   a run that goes on through TERM: stopped with KILL, none alive"
else
  echo "FAIL a run that goes on through TERM: status $rc, $n alive"; sed 's/^/     /' "$T/log5.txt"; fail=1
fi
# (a run's own `peak footprint N MB` line is on its row)
(
  . "$here/guard.sh"
  GUARD_NAMES='q00[02]mg' guard_run printed "$T/out7.txt" 60 "$T/q002mg" -c 'echo "peak footprint 3072 MB"'
) > "$T/log7.txt" 2>&1
if grep -q 'peak footprint 3.0 GiB, load [0-9.]*, others [0-9]*% CPU, TIMING VOID: peak rss is 0% of the footprint' "$T/log7.txt"; then
  echo "ok   a run's own peak footprint line is on its row, and its timing is void (rss far under it)"
else
  echo "FAIL a run's own peak footprint line and TIMING VOID are not on its row"; sed 's/^/     /' "$T/log7.txt"; fail=1
fi
# (the flag is by GUARD_MIN_RSS_PCT, and a run whose rss is about its footprint is not flagged)
(
  . "$here/guard.sh"
  GUARD_MIN_RSS_PCT=0
  GUARD_MAX_OTHER_CPU=100000
  GUARD_NAMES='q00[02]mg' guard_run printed "$T/out7b.txt" 60 "$T/q002mg" -c 'echo "peak footprint 3072 MB"'
) > "$T/log7b.txt" 2>&1
if grep -q 'peak footprint 3.0 GiB, load [0-9.]*, others [0-9]*% CPU)' "$T/log7b.txt" && ! grep -q 'TIMING VOID' "$T/log7b.txt"; then
  echo "ok   no TIMING VOID when the rss is over the limit asked"
else
  echo "FAIL TIMING VOID where none is due"; sed 's/^/     /' "$T/log7b.txt"; fail=1
fi
# (a run beside other work is no timing: by the other processes' CPU, or by another job's being there)
(
  . "$here/guard.sh"
  GUARD_MAX_OTHER_CPU=-1
  GUARD_NAMES='q00[02]mg' guard_run loaded "$T/out7c.txt" 60 "$T/q002mg" -c 'sleep 3'
  GUARD_MAX_OTHER_CPU=100000
  GUARD_JOBS='echo 2'
  GUARD_NAMES='q00[02]mg' guard_run beside "$T/out7c.txt" 60 "$T/q002mg" -c 'sleep 1'
) > "$T/log7c.txt" 2>&1
if grep -q '^loaded .*TIMING VOID: other processes at [0-9]*% CPU[ )]' "$T/log7c.txt" && grep -q '^beside .*TIMING VOID: other jobs ran (2 before, 2 after))' "$T/log7c.txt"; then
  echo "ok   a row beside busy processes or another job is marked TIMING VOID"
else
  echo "FAIL the load and other-job marks"; sed 's/^/     /' "$T/log7c.txt"; fail=1
fi
# (the pool by the machine's other jobs: the large one only when GUARD_JOBS says none)
p0=$(. "$here/guard.sh"; GUARD_JOBS='echo 0'; guard_pool 52000 34000)
p1=$(. "$here/guard.sh"; GUARD_JOBS='echo 1'; guard_pool 52000 34000)
p2=$(. "$here/guard.sh"; unset GUARD_JOBS; guard_pool 52000 34000)
p3=$(. "$here/guard.sh"; GUARD_JOBS='false'; guard_pool 52000 34000)
if [ "$p0" = 52000 ] && [ "$p1" = 34000 ] && [ "$p2" = 34000 ]; then
  echo "ok   guard_pool: the large pool on an empty machine, the small beside a job or with no count ($p3 when the count fails)"
else
  echo "FAIL guard_pool: $p0 $p1 $p2 $p3"; fail=1
fi
# 5. a run over its seconds is stopped
(
  . "$here/guard.sh"
  GUARD_NAMES=q000mg guard_run late "$T/out6.txt" 3 "$T/q000mg" 30
) > "$T/log6.txt" 2>&1
rc=$?
if [ "$rc" = 1 ] && [ "$(count)" = 0 ] && grep -q 'STOPPED: ran over 3 s' "$T/log6.txt"; then
  echo "ok   a run over its seconds is stopped"
else
  echo "FAIL a run over its seconds: status $rc, $(count) alive"; sed 's/^/     /' "$T/log6.txt"; fail=1
fi
# 6. a server (task #954): one that goes on through TERM is stopped when its client ends, and none is alive
DEAF='trap "" TERM; i=0; while [ $i -lt 6000000 ]; do i=$((i+1)); done'
(
  . "$here/guard.sh"
  GUARD_NAMES='q00[02]mg' GUARD_UP=true guard_serve served "$T/out8.txt" 60 http://127.0.0.1:1 "\"$T/q000mg\" 3" -- "$T/q002mg" -c "$DEAF"
  echo "client status $guard_client_rc"
) > "$T/log8.txt" 2>&1
rc=$?
n=$(ps -axo comm | grep -c "^$T/q00[02]mg\$")
if [ "$rc" = 0 ] && [ "$n" = 0 ] && grep -q '^served (lowest free' "$T/log8.txt" && grep -q 'client status 0' "$T/log8.txt" && ! grep -q STOPPED "$T/log8.txt"; then
  echo "ok   a server that goes on through TERM: stopped with KILL after its client ended, none alive"
else
  echo "FAIL a server that goes on through TERM: status $rc, $n alive"; sed 's/^/     /' "$T/log8.txt"; fail=1
fi
# 7. the watchdog stops a server and its client, and the script ends
(
  . "$here/guard.sh"
  GUARD_NAMES='q00[02]mg' GUARD_UP=true GUARD_MIN_FREE_GB=100000 guard_serve tripped "$T/out9.txt" 60 http://127.0.0.1:1 "\"$T/q000mg\" 30" -- "$T/q002mg" -c "$DEAF"
) > "$T/log9.txt" 2>&1
rc=$?
perl -e 'select(undef,undef,undef,5)'
n=$(ps -axo comm | grep -c "^$T/q00[02]mg\$")
if [ "$rc" = 1 ] && [ "$n" = 0 ] && grep -q 'STOPPED: free memory' "$T/log9.txt" && grep -q 'its process is gone' "$T/log9.txt"; then
  echo "ok   a server run the watchdog stops: server and client gone 5 s later, status 1"
else
  echo "FAIL a server run the watchdog stops: status $rc, $n alive 5 s later"; sed 's/^/     /' "$T/log9.txt"; fail=1
fi
# 8. a server that never answers is stopped
(
  . "$here/guard.sh"
  GUARD_NAMES='q00[02]mg' GUARD_UP=false GUARD_UP_SECONDS=3 guard_serve silent "$T/out10.txt" 60 http://127.0.0.1:1 "true" -- "$T/q002mg" -c "$DEAF"
) > "$T/log10.txt" 2>&1
rc=$?
n=$(ps -axo comm | grep -c "^$T/q00[02]mg\$")
if [ "$rc" = 1 ] && [ "$n" = 0 ] && grep -q 'STOPPED: the server did not answer' "$T/log10.txt"; then
  echo "ok   a server that never answers is stopped, status 1"
else
  echo "FAIL a server that never answers: status $rc, $n alive"; sed 's/^/     /' "$T/log10.txt"; fail=1
fi
# 9. the caller's own variables are as they were after a run (guard.sh is sourced: its names must be its own)
(
  . "$here/guard.sh"
  n=7; a=8; b=9; i=5
  GUARD_NAMES=q000mg guard_run names "$T/out11.txt" 60 "$T/q000mg" 1 > /dev/null 2>&1
  echo "$n $a $b $i"
) > "$T/log11.txt" 2>&1
if [ "$(cat "$T/log11.txt")" = "7 8 9 5" ]; then
  echo "ok   a caller's n, a, b and i are as they were after guard_run"
else
  echo "FAIL a caller's variables after guard_run: $(cat "$T/log11.txt") (7 8 9 5)"; fail=1
fi
# 10. a run that prints no footprint figure is marked, since its peak rss cannot be checked; not when the caller
# turns the check off; and the figure is found in the middle of a line (the last one counts)
(
  . "$here/guard.sh"
  GUARD_NAMES=q000mg guard_run nofp "$T/out12.txt" 60 "$T/q000mg" 1
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 guard_run nofp0 "$T/out13.txt" 60 "$T/q000mg" 1
  printf 'loaded 5 MB; peak footprint 1024 MB\nx\ngeneration: 3 tokens; peak footprint 2048 MB\n' > "$T/fp.txt"
  echo "fp $(guard_footprint "$T/fp.txt") none[$(guard_footprint "$T/out12.txt")]"
) > "$T/log12.txt" 2>&1
if grep -q '^nofp (.*TIMING VOID: no footprint figure' "$T/log12.txt" && grep '^nofp0 (' "$T/log12.txt" | grep -vq 'no footprint figure' && grep -q '^fp 2.0 none\[\]$' "$T/log12.txt"; then
  echo "ok   a run without a footprint figure is marked (not with the check off); a figure inside a line is found"
else
  echo "FAIL the footprint figure"; sed 's/^/     /' "$T/log12.txt"; fail=1
fi
# 11. the GPU buffers' residency from vmmap samples at the run's hold lines (GUARD_VMMAP_AT): fixed vmmap text;
# two good samples pass, a swapped second sample is void, one sample of two is void, none is void
printf 'REGION TYPE   SIZE\nIOAccelerator                         304K     304K     304K       0K       0K       0K       0K        7 \nIOAccelerator (graphics)             15.1G    15.1G    15.1G       0K       0K    15.1G       0K     1138 \nmapped file                         157.7M    2272K       0K       0K       0K       0K       0K        7 \n' > "$T/vm-ok.txt"
printf 'IOAccelerator (graphics)             15.1G    12.0G    12.0G     3.1G       0K    15.1G       0K     1138 \n' > "$T/vm-out.txt"
printf '#!/bin/sh\n# the first sample is good, later ones are FILE\nn=$(cat "%s/vmn" 2>/dev/null); n=$((${n:-0} + 1)); echo $n > "%s/vmn"\nif [ $n = 1 ]; then cat "%s/vm-ok.txt"; else cat "$1"; fi\n' "$T" "$T" "$T" > "$T/vmcmd.sh"
TWO='echo "hold: loaded"; sleep 3; echo "hold: done"; exec "$0" 4'
(
  . "$here/guard.sh"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd.sh $T/vm-ok.txt" guard_run vmok "$T/out14.txt" 60 sh -c "$TWO" "$T/q000mg"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd.sh $T/vm-out.txt" guard_run vmout "$T/out15.txt" 60 sh -c "$TWO" "$T/q000mg"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd.sh $T/vm-ok.txt" guard_run vmone "$T/out16.txt" 60 sh -c 'echo "hold: loaded"; exec "$0" 4' "$T/q000mg"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd.sh $T/vm-ok.txt" guard_run vmnone "$T/out17.txt" 60 "$T/q000mg" 3
  echo "share [$(guard_gpu_share "$T/vm-ok.txt")] [$(guard_gpu_share "$T/vm-out.txt")] [$(guard_gpu_share "$T/out17.txt")]"
) > "$T/log14.txt" 2>&1
if grep '^vmok (' "$T/log14.txt" | grep -vq 'TIMING VOID: \(GPU\|[0-9]\|vmmap\|no \|peak\)' && grep -q '^vmout (.*TIMING VOID: GPU buffers 3250585 KB swapped (sample 2)' "$T/log14.txt" && grep -q '^vmone (.*TIMING VOID: 1 of 2 vmmap samples' "$T/log14.txt" && grep -q '^vmnone (.*TIMING VOID: 0 of 2 vmmap samples' "$T/log14.txt" && grep -q '^share \[100 0 15833801\] \[79 3250585 12582912\] \[\]$' "$T/log14.txt"; then
  echo "ok   the GPU buffers' residency from vmmap samples: two resident samples pass; swapped, one of two, or none is void"
else
  echo "FAIL the vmmap residency check"; sed 's/^/     /' "$T/log14.txt"; fail=1
fi
# 12. the first sample against the weights the run printed: caches allocated and untouched pass (84% of the
# regions, the weights all resident), weights short of 95% fail
printf 'IOAccelerator (graphics)             18.0G    15.1G    15.1G       0K       0K    15.1G       0K     1138 \n' > "$T/vm-cache.txt"
printf 'IOAccelerator (graphics)             18.0G    13.0G    13.0G       0K       0K    13.0G       0K     1138 \n' > "$T/vm-short.txt"
printf '#!/bin/sh\n# sample 1 is FILE, later samples are good\nn=$(cat "%s/vmn" 2>/dev/null); n=$((${n:-0} + 1)); echo $n > "%s/vmn"\nif [ $n = 1 ]; then cat "$1"; else cat "%s/vm-ok.txt"; fi\n' "$T" "$T" "$T" > "$T/vmcmd1.sh"
LD='echo "loaded 15575 MB in 1197 ms"; echo "hold: loaded"; sleep 3; echo "hold: done"; exec "$0" 4'
(
  . "$here/guard.sh"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd1.sh $T/vm-cache.txt" guard_run w1ok "$T/out18.txt" 60 sh -c "$LD" "$T/q000mg"
  rm -f "$T/vmn"; GUARD_NAMES=q000mg GUARD_VMMAP_AT='^hold: ' GUARD_VMMAP_CMD="sh $T/vmcmd1.sh $T/vm-short.txt" guard_run w1short "$T/out19.txt" 60 sh -c "$LD" "$T/q000mg"
) > "$T/log18.txt" 2>&1
if grep '^w1ok (' "$T/log18.txt" | grep -vq 'TIMING VOID: \(GPU\|[0-9]\|vmmap\)' && grep -q '^w1short (.*TIMING VOID: GPU buffers resident 13312 MiB, under 95% of the weights. 14853 MiB (sample 1)' "$T/log18.txt"; then
  echo "ok   the first sample against the weights' size: untouched caches pass, weights short of 95% are void"
else
  echo "FAIL the first sample's weight test"; sed 's/^/     /' "$T/log18.txt"; fail=1
fi
# 13. a row over the other processes' line names the three busiest, pid and command name only
(
  . "$here/guard.sh"
  rm -f "$T/out20.txt.others"
  GUARD_NAMES=q000mg GUARD_MAX_OTHER_CPU=-1 GUARD_MIN_RSS_PCT=0 guard_run busy "$T/out20.txt" 60 "$T/q000mg" 3
) > "$T/log20.txt" 2>&1
if grep -q '^busy (.*TIMING VOID: other processes at [0-9]*% CPU (busiest: [^ ]*([0-9]*) [^ ]*([0-9]*) [^ ]*([0-9]*))' "$T/log20.txt" && [ "$(wc -l < "$T/out20.txt.others" | tr -d ' ')" = 1 ] && ! grep -q '/' "$T/out20.txt.others"; then
  echo "ok   a row over the other processes' line names its three busiest (name and pid, no path)"
else
  echo "FAIL the busiest others"; sed 's/^/     /' "$T/log20.txt"; cat "$T/out20.txt.others" 2>/dev/null; fail=1
fi
# 14. the sustained-load rule (xw decision #502): one sample of the other processes over the line among many
# is printed on the row and voids nothing; over the line in more than a tenth of the samples the row is void;
# a mean over the line is void. GUARD_OTHER_CMD stands in for ps: a script that prints 900 on its first call
# and 0 after, one that prints 900 on every second call, and one that prints 0 but for one call of 100000.
# And the short-run floor (the lead's ruling of 2026-11-27): in a run of under 20 samples one sample over the
# line (a script printing 400 once in a 12 second run) voids nothing, two do (400 on the first two calls).
cat > "$T/spike.sh" <<'EOS'
#!/bin/sh
n=$(cat "$1" 2>/dev/null || echo 0); n=$((n + 1)); echo $n > "$1"
case $2 in
  once) [ $n = 1 ] && echo 900 || echo 0 ;;
  half) [ $((n % 2)) = 1 ] && echo 900 || echo 0 ;;
  huge) [ $n = 1 ] && echo 100000 || echo 0 ;;
  two) [ $n -le 2 ] && echo 400 || echo 0 ;;
  one400) [ $n = 1 ] && echo 400 || echo 0 ;;
esac
EOS
(
  . "$here/guard.sh"
  rm -f "$T/n1" "$T/n2" "$T/n3" "$T/n4" "$T/n5"
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 GUARD_OTHER_CMD="sh $T/spike.sh $T/n1 once" guard_run spike "$T/out21.txt" 60 "$T/q000mg" 26
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 GUARD_OTHER_CMD="sh $T/spike.sh $T/n2 half" guard_run busyhalf "$T/out22.txt" 60 "$T/q000mg" 8
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 GUARD_OTHER_CMD="sh $T/spike.sh $T/n3 huge" guard_run mean "$T/out23.txt" 60 "$T/q000mg" 26
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 GUARD_OTHER_CMD="sh $T/spike.sh $T/n4 one400" guard_run short1 "$T/out24.txt" 60 "$T/q000mg" 12
  GUARD_NAMES=q000mg GUARD_MIN_RSS_PCT=0 GUARD_OTHER_CMD="sh $T/spike.sh $T/n5 two" guard_run short2 "$T/out25.txt" 60 "$T/q000mg" 12
) > "$T/log21.txt" 2>&1
if grep -q '^spike (.*others 900% CPU, over 200% in 1 of 1[0-9] samples, mean [0-9]*%' "$T/log21.txt" && ! grep '^spike ' "$T/log21.txt" | grep -q 'TIMING VOID' \
  && grep -q '^busyhalf (.*TIMING VOID: other processes at 900% CPU.*over the line in [0-9]* of [0-9]* samples, mean [0-9]*%' "$T/log21.txt" \
  && grep -q '^mean (.*TIMING VOID: other processes at 100000% CPU.*over the line in 1 of 1[0-9] samples, mean [0-9]*%' "$T/log21.txt" \
  && grep -q '^short1 (.*others 400% CPU, over 200% in 1 of [4-9] samples, mean [0-9]*%' "$T/log21.txt" && ! grep '^short1 ' "$T/log21.txt" | grep -q 'TIMING VOID' \
  && grep -q '^short2 (.*TIMING VOID: other processes at 400% CPU.*over the line in 2 of [4-9] samples, mean [0-9]*%' "$T/log21.txt"; then
  echo "ok   one spike of the other processes is printed and voids nothing; a tenth of the samples or the mean does"
else
  echo "FAIL the sustained-load rule"; sed 's/^/     /' "$T/log21.txt"; fail=1
fi
# the leftover ends by itself (30 s from its start)
i=0
while [ "$(count)" != 0 ] && [ $i -lt 40 ]; do perl -e 'select(undef,undef,undef,1)'; i=$((i + 1)); done
[ "$(count)" = 0 ] || { echo "FAIL the stand-in did not end by itself"; fail=1; }
rm -rf "$T"
[ $fail = 0 ] && echo "guard_test: passed"
exit $fail
