#!/bin/bash
# scripts/ci/windows-trial.sh XO: the Windows trial job of
# .github/workflows/windows.yml (task #2002, owner 2026-12-11), run on a
# windows-2025 runner from the checkout with XO an xo.exe cross-built on
# Linux for windows/amd64 (bin/xo.exe beside the checkout's std/).
#
# 1. The std modules whose code meets the OS on network, file and process
#    paths, with their own tests under --real (loopback listeners,
#    datagram sockets, files, child processes): WINDOWS_TRIAL_MODULES.
# 2. Programs for the Windows bugs users reported, each built and run
#    through scripts/golden-run.sh (want_windows.txt over want.txt):
#    - internal/arm64/testdata/listentwice: GitHub xo-lang/xo#4, a second
#      listen on an address a listener holds must fail;
#    - internal/llvm/testdata/golden/inline_noreturn_landing: #10, the
#      inliner's verification of an inlined call that never returns;
#    - internal/llvm/testdata/windows/env_case: environment names match
#      without case on Windows;
#    - a module whose first network call in a `xo test --real` test is a
#      listen: #13 (WSANOTINITIALISED).
#
# $WINDOWS_TRIAL_OUT/summary.md gets a line per check (the job summary);
# each check's output goes to its own file there. Exit 1 when any failed.
set -uo pipefail
xo=${1:?usage: windows-trial.sh XO}
out=${WINDOWS_TRIAL_OUT:-$PWD/.tools/windows-trial}
mods=${WINDOWS_TRIAL_MODULES:-http dns udp proctree sqlite tls netip bufio}
np() { if command -v cygpath >/dev/null; then cygpath -w "$1"; else echo "$1"; fi; }
if command -v timeout >/dev/null; then tmo() { timeout -k 10 "${WINDOWS_TRIAL_TIMEOUT:-900}" "$@"; }; else tmo() { "$@"; }; fi
rm -rf "$out"
mkdir -p "$out/bin" "$out/gold"
sum=$out/summary.md
fails=0
{
	echo "## Windows trial"
	echo
	echo "xo: $("$xo" version 2>&1 | head -1)"
	echo
	echo "| check | result | time |"
	echo "|---|---|---|"
} > "$sum"
# row NAME RC SECONDS LOG
row() {
	local r=pass
	if [ "$2" != 0 ]; then
		r="FAIL (exit $2)"
		fails=$((fails + 1))
		echo "::error::windows trial: $1 failed (exit $2); its output: $4"
		tail -40 "$4"
	fi
	echo "| $1 | $r | $3 s |" >> "$sum"
	echo "$1: $r ($3 s)"
}
# check NAME LOG CMD...
check() {
	local name=$1 log=$2 t0 rc
	shift 2
	t0=$(date +%s)
	tmo "$@" > "$log" 2>&1
	rc=$?
	row "$name" "$rc" "$(($(date +%s) - t0))" "$log"
}

# A NAME with tests on both sides (http, sqlite, tls: std/NAME and
# native/NAME) runs both, each by its own name: the bare NAME is
# ambiguous to xo test (run 48899852407 exited 2 on all three).
# --timeout=5m: a test's real time on Windows' loopback is about 40
# times the Mac's (std/dns's 20,000 server pairs: 2 min 56 s on the
# Windows host, 4.4 s on the Mac; task #2016), past xo test's 1 minute.
for m in $mods; do
	n=0
	for arg in "std/$m" "native/$m"; do
		[ -f "std/${arg#std/}_test.xo" ] || continue
		n=$((n + 1))
		check "std $arg --real" "$out/std-${arg//\//-}.txt" "$xo" test --std-module="$arg" --real --timeout=5m
	done
	[ "$n" -gt 0 ] || check "std $m --real" "$out/std-$m.txt" "$xo" test --std-module="$m" --real --timeout=5m
done

# golden NAME DIR: build DIR, then run it as the golden tests do
golden() {
	local name=$1 dir=$2
	rm -rf "$out/gold/$name"
	cp -R "$dir" "$out/gold/$name"
	[ -f "$dir/want_windows.txt" ] && cp "$dir/want_windows.txt" "$out/gold/$name/want.txt"
	if [ ! -f "$out/gold/$name/want.txt" ]; then
		printf 'exit 0\n--- stdout\n--- stderr\n' > "$out/gold/$name/want.txt"
	fi
	check "build $name" "$out/build-$name.txt" "$xo" build -o "$(np "$out/bin/$name.exe")" "$dir" || return
	[ -f "$out/bin/$name.exe" ] || return
	check "run $name" "$out/run-$name.txt" sh scripts/golden-run.sh "$(np "$out/bin/$name.exe")" "$out/gold/$name"
}
# listentwice prints its error text (the OS's own words), so its check is
# the prefix, as TestListenTwiceFails reads it
listentwice() {
	local t0 rc
	t0=$(date +%s)
	"$xo" build -o "$(np "$out/bin/listentwice.exe")" internal/arm64/testdata/listentwice > "$out/listentwice.txt" 2>&1 &&
		tmo "$out/bin/listentwice.exe" >> "$out/listentwice.txt" 2>&1 &&
		grep -q '^second listen returned Err: ' "$out/listentwice.txt"
	rc=$?
	row "listen twice (xo-lang/xo#4)" "$rc" "$(($(date +%s) - t0))" "$out/listentwice.txt"
}
listentwice
# task #2432: Windows asynchronous preemption while rsp is in a fiber
# stack's guard page (XO_STACK_SHIFT puts the first frame near it; the
# program sweeps recursion depths with a large leaf frame, so some depth
# leaves rsp in the guard page while the task spins for preemption). Both
# windows/amd64 backends emit xo_async_stub from compiler/ssa budget.xo
# async_stub_amd64 and redirect through pool.xo win_kick: LLVM and the
# native amd64 backend.
preemptguard() {
	local t0 rc be exe log
	t0=$(date +%s)
	rc=0
	: > "$out/preempt-guard.txt"
	for be in llvm amd64; do
		exe="$out/bin/preempt_guard_$be.exe"
		log="$out/preempt-guard-$be.txt"
		echo "== backend $be" >> "$out/preempt-guard.txt"
		if "$xo" build --backend="$be" -o "$(np "$exe")" internal/llvm/testdata/windows/preempt_guard > "$log" 2>&1; then
			XO_THREADS=1 XO_STACK_SHIFT=62752 XO_RTSTATS=1 tmo "$exe" > "$log.out" 2>&1
			cat "$log.out" >> "$log"
			grep -q '^ok 121 ' "$log.out" && grep -Eq 'preempt=[1-9][0-9]*' "$log.out" || rc=1
		else
			rc=1
		fi
		cat "$log" >> "$out/preempt-guard.txt"
	done
	row "preempt into a fiber stack's guard page (task #2432)" "$rc" "$(($(date +%s) - t0))" "$out/preempt-guard.txt"
}
preemptguard
golden inline_noreturn_landing internal/llvm/testdata/golden/inline_noreturn_landing
golden env_case internal/llvm/testdata/windows/env_case

# xo-lang/xo#13: a --real test whose first network call is a listen
lf=$out/listenfirst
mkdir -p "$lf"
printf 'module example.org/listenfirst\nedition preview\n' > "$lf/xo.mod"
printf 'pub fn one() -> Int { 1 }\n' > "$lf/lib.xo"
cat > "$lf/lib_test.xo" <<'EOF'
test "real listen" uses net {
  let listener = os.net.listen("127.0.0.1:0")?
  defer { listener.close() }
  expect(listener.addr().starts_with("127.0.0.1:")) == true
}
EOF
check "test --real listen first (xo-lang/xo#13)" "$out/listenfirst.txt" "$xo" test --real --fail-empty --count=1 "$(np "$lf")"

echo >> "$sum"
echo "$fails failed" >> "$sum"
[ "$fails" = 0 ]
