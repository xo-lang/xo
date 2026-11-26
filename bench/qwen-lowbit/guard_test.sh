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
if grep -q 'peak footprint 3.0 GiB)' "$T/log7.txt"; then
  echo "ok   a run's own peak footprint line is on its row"
else
  echo "FAIL a run's own peak footprint line is not on its row"; sed 's/^/     /' "$T/log7.txt"; fail=1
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
# the leftover ends by itself (30 s from its start)
i=0
while [ "$(count)" != 0 ] && [ $i -lt 40 ]; do perl -e 'select(undef,undef,undef,1)'; i=$((i + 1)); done
[ "$(count)" = 0 ] || { echo "FAIL the stand-in did not end by itself"; fail=1; }
rm -rf "$T"
[ $fail = 0 ] && echo "guard_test: passed"
exit $fail
