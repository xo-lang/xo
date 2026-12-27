#!/usr/bin/env bash
# progen-props.sh [--release] [--race] [--whole] [--near FILE[+],...] [--backend NAME] FIRST COUNT [KIND...]: internal/progen's generators with
# their own model of the output (aggregate, checked, text, float, flow, tasks,
# generics, collections, bytes, mixed, modules, edits, cleanup, faults, ifaces), COUNT seeds from
# FIRST of each kind, and COUNT from 1000000+FIRST for the kinds
# that have a second program shape there. For an offload host's script mode:
#
#   ~/xo-lead/agents/amd64-run.sh REV NAME script scripts/progen-props.sh 1 300
#
# One line per run, then each failing seed's first lines. Exit 1 when a seed
# failed. Failing seeds are not reduced here (XO_PROP_TRIAGE=off).
#
# XO_PROPS_BACKEND names the backend; the default is Xo's own for the machine.
# riscv64 (Xo's own) and llvm-riscv64 build linux/riscv64 programs and run them
# under qemu, on an offload host with scripts/riscv64-toolchain.sh's directory
# (XO_RISCV64_TOOLS, default /work/riscv64). --backend NAME sets it too, for a
# host's script mode, which passes no environment.
# --release (XO_PROP_RELEASE=1) builds the programs with --release.
# --race (XO_PROP_RACE=1) builds them with --race and runs each 5 times: none
# has a data race, so a report is a bug of Xo's. On a Mac set XO_RACE_RUNTIME.
# The programs link std's stored parts, as a default build does (decision
# 0388); they are stored first when the cache does not hold them, and a line
# says whether a build used them. --whole (XO_PROP_WHOLE=1) builds each whole
# program instead (--no-gc), which was all these tests did until 2026-12-26.
# --near FILE,... (paths in std, such as native/llrt/fault.xo) builds them as
# the first builds after an edit of those files do (decision 0780, macOS): a
# private cache holds the parts of a copy of std, then a comment goes into each
# file, so every program links the edited modules, built from source, over the
# stored ones. A comment leaves the code as long as the stored code: FILE+ (a
# file of native/llrt) also puts rt.spin_hint() calls, which do nothing, at the
# start of each function, so its code, its frame's place and what is inlined
# where are not the stored ones. One build's --phase-times line shows that the
# stored parts were used.
# The tests' own default (xotool.NativeBackend) is llvm on amd64, so without
# it a run there tested no amd64 code (2026-12-23).
set -u
near=
while :; do
	case ${1:-} in
	--release) export XO_PROP_RELEASE=1; shift ;;
	--race) export XO_PROP_RACE=1; shift ;;
	--whole) export XO_PROP_WHOLE=1; shift ;;
	--near) near=${2:?--near FILE[+],...}; shift 2 ;;
	--backend) XO_PROPS_BACKEND=${2:?--backend NAME}; shift 2 ;;
	*) break ;;
	esac
done
first=${1:?usage: progen-props.sh FIRST COUNT [KIND...]}
count=${2:?usage: progen-props.sh FIRST COUNT [KIND...]}
shift 2
: "${XO_CLI:?progen-props.sh: set XO_CLI to a built xo}"
cd "$(dirname "$0")/.." || exit 2
export XO_PROP_TRIAGE=${XO_PROP_TRIAGE:-off}
case $(uname -m) in
arm64 | aarch64) be=arm64 ;;
x86_64) be=amd64 ;;
*) be= ;;
esac
be=${XO_PROPS_BACKEND:-$be}
[ -n "$be" ] || { echo "progen-props: no backend for $(uname -m): set XO_PROPS_BACKEND"; exit 2; }
case $be in
*riscv64)
	rv=${XO_RISCV64_TOOLS:-/work/riscv64}
	[ -x "$rv/qemu/usr/bin/qemu-riscv64" ] && [ -d "$rv/sysroot" ] || { echo "progen-props: no riscv64 toolchain in $rv (scripts/riscv64-toolchain.sh)"; exit 2; }
	export XO_LINUXSYSROOT=$rv/sysroot
	# a cross build is whole: std's stored parts serve the host alone
	[ -z "$near" ] || { echo "progen-props: --near: a riscv64 build does not link std's stored parts"; exit 2; }
	export XO_PROP_WHOLE=1
	;;
esac
[ $# = 0 ] && set -- aggregate checked text float flow tasks generics collections bytes mixed modules edits cleanup faults ifaces
kinds=("$@")
logs=$(mktemp -d) || exit 2
rc=0
nd=$logs/near
mkdir -p "$nd/p" || exit 2
if [ -n "$near" ]; then
	for f in ${near//,/ }; do
		[ -f "std/${f%+}" ] || { echo "progen-props: --near: no std/$f"; exit 2; }
	done
	cp -R std "$nd/std" || exit 2
	export XO_STD=$nd/std XO_CACHE_HOME=$nd/home XO_BACKEND_CACHE=on XO_BACKEND_CACHE_DIR=$nd/cache XO_BIN_CACHE=off XO_CLI_STALE_OK=1
	# else xotool stores the edited std's parts before its first build
	export XO_PROP_NEAR=1
fi
if [ "${XO_PROP_WHOLE:-}" != 1 ]; then
	export XO_SEPCOMP_BG=0
	flags=()
	case $be in llvm*) flags+=(--llvm) ;; esac
	own=
	# over 500 programs: a back end cache of the run's own, capped, that goes
	# with it. In the shared one each program leaves its functions and, on
	# linux and windows, 11 MB of std's half for a next link that never comes
	# (2026-12-27: 126,000 programs filled the amd64 host's disk)
	[ -n "$near" ] || [ "${XO_PROPS_SHARED_CACHE:-}" = 1 ] || [ $((count * ${#kinds[@]})) -le 500 ] || own=$nd/cache
	for c in 0 1; do
		"$XO_CLI" dev stdcache --conc=$c ${flags[@]+"${flags[@]}"} >"$nd/stdcache.txt" 2>&1 || { echo "progen-props: xo dev stdcache --conc=$c failed"; tail -3 "$nd/stdcache.txt" | cut -c1-300; [ -z "$near" ] || exit 2; }
		if [ -n "$own" ]; then
			# std's stored parts, the files named by the key it prints
			k=$(grep -oE '[^ ]*[/\\]std[/\\][0-9a-f]{64}' "$nd/stdcache.txt" | tail -1)
			mkdir -p "$own/std" && [ -n "$k" ] && cp -R "$k"* "$own/std/" || { echo "progen-props: std's stored parts not copied: this run uses the shared cache"; own=; }
		fi
	done
	[ -z "$own" ] || export XO_BACKEND_CACHE_DIR=$own XO_BACKEND_CACHE_MAX=4294967296
	for f in ${near//,/ }; do
		if [ "${f%+}" != "$f" ]; then
			# 1 to 16 calls, another number for the next function
			awk '/^(pub )?fn .*\{( |$)/ && match($0, /\) (-> [^{]*)?\{/) {
				n++; at = RSTART + RLENGTH - 1; rest = substr($0, at + 1)
				print substr($0, 1, at)
				for (i = 0; i <= n * 7 % 16; i++) print "  rt.spin_hint()"
				if (rest != "") print rest
				next
			} { print }' "std/${f%+}" >"$nd/std/${f%+}"
		else
			printf '\n// edited\n' >>"$nd/std/$f"
		fi
	done
	printf 'fn main(os: Os) { os.stdio.println("near") }\n' >"$nd/p/main.xo"
	flags=(--backend="$be")
	[ "${XO_PROP_RELEASE:-}" != 1 ] || flags+=(--release)
	[ "${XO_PROP_RACE:-}" != 1 ] || flags+=(--race)
	XO_BIN_CACHE=off "$XO_CLI" build "${flags[@]}" --phase-times -o "$nd/near" "$nd/p" >"$nd/near.txt" 2>&1
	want='cache std .* reused'
	[ -z "$near" ] || want='cache std .*from source'
	if ! grep -m1 -E "$want" "$nd/near.txt"; then
		echo "progen-props: a build does not link std's stored parts"
		grep -E 'std variant|error' "$nd/near.txt" | head -3 | cut -c1-200
		[ -z "$near" ] || exit 2
	fi
fi
echo "progen-props: $(uname -s) $(uname -m), $("$XO_CLI" version)"
go test -c -o "$logs/progen.test" ./internal/progen || exit 2
# run KIND TEST ENV FIRST
run() {
	local log="$logs/$1-$4.txt" t pass fail
	t=$(date +%s)
	(cd internal/progen && env "$3BACKENDS=$be" "$3FIRST=$4" "$3SEEDS=$count" "$logs/progen.test" -test.run "^$2\$" -test.v -test.timeout 40m) >"$log" 2>&1 || rc=1
	pass=$(grep -cE "^ +--- PASS: $2/$be/" "$log")
	fail=$(grep -cE "^ +--- FAIL: $2/$be/" "$log")
	# a run that stopped early is a failure, not a pass
	[ $((pass + fail)) = "$count" ] || { rc=1; echo "progen-props: $1 from $4 ran $((pass + fail)) of $count seeds"; tail -5 "$log"; }
	echo "progen-props: $be $1 from $4: $pass pass, $fail fail, $(($(date +%s) - t)) s"
	grep -E -A6 '^ +[a-z_]+_test.go:[0-9]+: seed' "$log" | cut -c1-300 | head -60
}
for kind in "$@"; do
	case $kind in
	aggregate) run aggregate TestAggregateProperty XO_AGG_ "$first"; run aggregate TestAggregateProperty XO_AGG_ $((1000000 + first)) ;;
	checked) run checked TestCheckedProperty XO_CHK_ "$first"; run checked TestCheckedProperty XO_CHK_ $((1000000 + first)) ;;
	text) run text TestTextProperty XO_TXT_ "$first" ;;
	float) run float TestFloatProperty XO_FLT_ "$first"; run float TestFloatProperty XO_FLT_ $((1000000 + first)) ;;
	flow) run flow TestFlowProperty XO_FLW_ "$first" ;;
	tasks) run tasks TestTasksProperty XO_TSK_ "$first" ;;
	generics) run generics TestGenericsProperty XO_GNR_ "$first" ;;
	collections) run collections TestCollectionsProperty XO_COL_ "$first" ;;
	bytes) run bytes TestBytesProperty XO_BYT_ "$first" ;;
	mixed) run mixed TestMixedProperty XO_MIX_ "$first" ;;
	modules) run modules TestModulesProperty XO_MOD_ "$first"; run modules TestModulesProperty XO_MOD_ $((1000000 + first)) ;;
	edits) run edits TestEditsProperty XO_EDT_ "$first"; run edits TestEditsProperty XO_EDT_ $((1000000 + first)) ;;
	cleanup) run cleanup TestCleanupProperty XO_CLE_ "$first"; run cleanup TestCleanupProperty XO_CLE_ $((1000000 + first)); run cleanup TestCleanupProperty XO_CLE_ $((2000000 + first)) ;;
	faults) run faults TestFaultsProperty XO_FAU_ "$first" ;;
	ifaces) run ifaces TestIfacesProperty XO_IFC_ "$first" ;;
	*) echo "progen-props: no kind $kind"; exit 2 ;;
	esac
done
if [ -n "$near" ] && ! "$XO_CLI" build --backend="$be" --phase-times -o "$nd/near" "$nd/p" 2>&1 | grep -qE 'cache std .*from source'; then
	echo "progen-props: --near: the edited std's own parts were stored during the run, so its builds were not near builds"
	rc=1
fi
rm -rf "${logs:?}"
exit $rc
