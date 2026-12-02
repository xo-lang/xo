#!/bin/bash
# spills.sh XO OUTDIR [J]: the spill report (task #392, `xo dev spills`)
# over std and bench on arm64. Writes OUTDIR/std-MODULE.s (each std
# module's test build, `xo test --std-module --asm`, no test run),
# OUTDIR/bench-NAME.s (`xo asm` of each bench/perf and bench/xo
# program), OUTDIR/failed.txt (inputs that did not build) and
# OUTDIR/report.txt (the 60 loops with the most stack accesses), J builds
# at a time (default 4). For one hot program, rank by its CPU profile
# instead: `xo dev spills --profile=xo-prof.cpu.txt OUTDIR/bench-NAME.s`.
set -u -o pipefail
xo=${1:?usage: spills.sh XO OUTDIR [J]}
out=${2:?usage: spills.sh XO OUTDIR [J]}
j=${3:-4}
repo=$(cd "$(dirname "$0")/.." && pwd)
mkdir -p "$out"
: > "$out/failed.txt"
cd "$repo" || exit 1
{
  for t in std/*_test.xo; do
    m=$(basename "$t" _test.xo)
    printf 'std\t%s\tstd/%s\n' "$m" "$m"
  done
  for d in bench/perf/*/ bench/xo/*/; do
    [ -f "$d/main.xo" ] || continue
    printf 'bench\t%s\t%s\n' "$(basename "$d")" "${d%/}"
  done
} > "$out/inputs.txt"
one() {
  kind=$1 name=$2 arg=$3
  if [ "$kind" = std ]; then
    # no test matches, so xo test exits 1 after writing the assembly
    "$XO" test --std-module="$arg" --run=xo-spills-no-test --asm="$OUT/std-$name.s" > /dev/null 2>&1
    [ -s "$OUT/std-$name.s" ]
  else
    "$XO" asm "$arg" > "$OUT/bench-$name.s" 2> /dev/null
  fi || { rm -f "$OUT/$kind-$name.s"; printf '%s\n' "$arg" >> "$OUT/failed.txt"; }
}
export -f one
export XO=$xo OUT=$out
tr '\t' ' ' < "$out/inputs.txt" | xargs -P "$j" -L 1 bash -c 'one "$0" "$1" "$2"'
n=$(find "$out" -name '*.s' | wc -l | tr -d ' ')
"$xo" dev spills --top=60 "$out"/*.s > "$out/report.txt" || exit 1
echo "spills.sh: $n assembly files, $(wc -l < "$out/failed.txt" | tr -d ' ') failed; $out/report.txt"
tail -1 "$out/report.txt"
