#!/bin/bash
# checkall_diff_test.sh: scripts/checkall-diff.sh (gate.sh prove_checkall's
# comparison of the merge base's and the change's checkall.sh OUTs) fails
# only on an error the change adds: a FILE and CODE reported more often
# than before. A message reworded at the same FILE and CODE is reported
# as reworded, not new (task #2383: #2377's citation fix, 'core 15
# operators' -> 'core 3 operators' in cmd/xo/testdata/habits/py-and and
# py-not, failed the checkall step with no error added).
set -u
here=$(cd "$(dirname "$0")" && pwd)
T=$(mktemp -d)
trap 'rm -rf "${T:?}"' EXIT
tab=$(printf '\t')
row() { printf '%s\t%s\t%s\n' "$1" "$2" "$3"; }
{
  row cmd/xo/testdata/habits/py-and/in.xo XO0177 '`and` is Python syntax; Xo writes `&&` (core 15 operators)'
  row test/run/a/main.xo XO0401 'mismatch'
  row test/run/b/main.xo XO0110 'one'
} | LC_ALL=C sort >"$T/base.txt"
{
  row cmd/xo/testdata/habits/py-and/in.xo XO0177 '`and` is Python syntax; Xo writes `&&` (core 3 operators)'
  row test/run/a/main.xo XO0401 'mismatch'
  row test/run/b/main.xo XO0110 'one'
  row test/run/b/main.xo XO0110 'two'
  row test/run/c/main.xo XO0601 'name `x` not found'
} | LC_ALL=C sort >"$T/head.txt"
fail=0
bash "$here/checkall-diff.sh" "$T/base.txt" "$T/head.txt" "$T/new.txt" "$T/reworded.txt" >/dev/null 2>&1
[ -f "$T/new.txt" ] || : >"$T/new.txt"
[ -f "$T/reworded.txt" ] || : >"$T/reworded.txt"
if grep -q "py-and" "$T/new.txt"; then
  echo "FAIL: a reworded message was listed as new:"; cat "$T/new.txt"; fail=1
fi
if ! grep -q "py-and/in.xo${tab}XO0177" "$T/reworded.txt"; then
  echo "FAIL: the reworded message was not listed as reworded:"; cat "$T/reworded.txt"; fail=1
fi
if ! grep -q "run/c/main.xo${tab}XO0601" "$T/new.txt"; then
  echo "FAIL: a new FILE and CODE was not listed as new:"; cat "$T/new.txt"; fail=1
fi
if [ "$(grep -c "run/b/main.xo${tab}XO0110" "$T/new.txt")" != 1 ]; then
  echo "FAIL: a second XO0110 in run/b is one new error:"; cat "$T/new.txt"; fail=1
fi
if grep -q "run/a" "$T/new.txt" "$T/reworded.txt"; then
  echo "FAIL: an unchanged error was listed"; fail=1
fi
[ $fail = 0 ] && echo "ok checkall_diff_test"
exit $fail
