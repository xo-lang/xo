#!/bin/bash
# darwin-step.sh WORKTREE [BASE]: the gate's darwin step (task #2164), the
# checks of a runtime change that only the Mac can run; on the Mac only,
# under heavy.sh (HEAVY_CLASS=gate, under 10 minutes):
#
#   1. a darwin xobuild of the tree (bin/xo; xotool smokes the xo it
#      builds);
#   2. the near build smoke: with private caches, the built xo stores std
#      variants of BASE's std (xo dev stdcache, both concurrency
#      settings), then builds a program against the tree's std in the same
#      directory, so an edit of std since BASE takes decision 0780's near
#      build. #2163: after f1537a0c10's heapos.xo edit every Mac build of
#      main failed there ("_xo_thread_exit is named in cabi_c.xo_init but
#      no function of the program defines it") while every linux gate
#      passed; a private cache with no variant never takes the near build;
#   3. cmd/xo's darwin memory and peak tests (scripts/lead/
#      darwin-cmd-tests.txt; #2161: TestGunzipPeakMemory peaked at 371 MB
#      for a 256 MB max_size on darwin only, from 8479eb1c73).
#
# BASE defaults to the merge base with origin/main. Exit 0 when all pass,
# 1 when one fails, 2 off darwin or on a usage error. The last line names
# the result: "darwin-step: pass" or "darwin-step: FAIL (STEP)".
set -u
exec </dev/null
wt=${1:-}
if [ -z "$wt" ] || [ ! -d "$wt" ]; then
  echo "usage: darwin-step.sh WORKTREE [BASE]"
  exit 2
fi
if [ "$(uname -s)" != Darwin ]; then
  echo "darwin-step: runs on the Mac only (this host is $(uname -s))"
  exit 2
fi
here=$(cd "$(dirname "$0")" && pwd)
list=$here/../lead/darwin-cmd-tests.txt
wt=$(cd "$wt" && pwd)
base=${2:-$(git -C "$wt" merge-base HEAD origin/main)}
if [ -z "$base" ] || ! git -C "$wt" rev-parse -q --verify "$base^{commit}" >/dev/null; then
  echo "darwin-step: no base commit (${base:-none})"
  exit 2
fi
work=$(mktemp -d "${TMPDIR:-/tmp}/xo-darwin-step.XXXXXX") || exit 2
trap 'rm -rf "$work"' EXIT
t0=$SECONDS
fail() {
  echo "darwin-step: FAIL ($1) after $((SECONDS - t0)) s"
  exit 1
}
cd "$wt" || exit 2

echo "darwin-step: 1. xobuild of $(git rev-parse --short HEAD)"
if ! go run ./scripts/xobuild > "$work/xobuild.txt" 2>&1; then
  tail -20 "$work/xobuild.txt"
  fail xobuild
fi
xo=$wt/bin/xo
[ -x "$xo" ] || fail "xobuild: no bin/xo"

echo "darwin-step: 2. near build smoke against $(git rev-parse --short "$base")'s std"
mkdir -p "$work/p" "$work/home" || exit 2
printf 'fn main(os: Os) { os.stdio.println("near smoke") }\n' > "$work/p/main.xo"
git archive "$base" std | tar -x -C "$work" || fail "near: git archive $base"
near_env=(XO_STD="$work/std" XO_CACHE_HOME="$work/home" XO_BACKEND_CACHE=on XO_BACKEND_CACHE_DIR="$work/cache" XO_BIN_CACHE="$work/bin" XO_SEPCOMP_BG=0)
for c in 0 1; do
  if ! env "${near_env[@]}" "$xo" dev stdcache --conc=$c > "$work/stdcache$c.txt" 2>&1; then
    tail -10 "$work/stdcache$c.txt"
    fail "near: xo dev stdcache --conc=$c"
  fi
done
rm -rf "$work/std"
cp -R "$wt/std" "$work/std" || exit 2
if ! (cd "$work/p" && env "${near_env[@]}" "$xo" build --backend=arm64 --phase-times -o "$work/near" .) > "$work/near.txt" 2>&1; then
  grep -E '^xo:|near code' "$work/near.txt" | head -10
  fail "near build"
fi
grep -E 'near code: [0-9]+ of|near code: the full code set|module\(s\) from source' "$work/near.txt" | head -3
[ "$("$work/near")" = "near smoke" ] || fail "near build: the program's output"

echo "darwin-step: 3. cmd/xo darwin memory tests"
pat=$(grep -vE '^\s*(#|$)' "$list" | paste -sd'|' -)
[ -n "$pat" ] || fail "no tests in $list"
if ! XO_CLI=$xo go test -count=1 -run "^($pat)\$" ./cmd/xo > "$work/cmd.txt" 2>&1; then
  grep -E -- '--- FAIL|_test.go:[0-9]+:' "$work/cmd.txt" | head -20
  fail "cmd/xo memory tests"
fi
tail -1 "$work/cmd.txt"
echo "darwin-step: pass in $((SECONDS - t0)) s"
