#!/usr/bin/env bash
# progen-props.sh [--release] [--backend NAME] FIRST COUNT [KIND...]: internal/progen's generators with
# their own model of the output (aggregate, checked, text, float, flow, tasks,
# generics, collections, bytes, mixed, modules, edits, cleanup), COUNT seeds from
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
# The tests' own default (xotool.NativeBackend) is llvm on amd64, so without
# it a run there tested no amd64 code (2026-12-23).
set -u
while :; do
	case ${1:-} in
	--release) export XO_PROP_RELEASE=1; shift ;;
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
	;;
esac
logs=$(mktemp -d) || exit 2
rc=0
[ $# = 0 ] && set -- aggregate checked text float flow tasks generics collections bytes mixed modules edits cleanup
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
	*) echo "progen-props: no kind $kind"; exit 2 ;;
	esac
done
rm -rf "${logs:?}"
exit $rc
