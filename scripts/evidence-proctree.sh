#!/bin/sh
# Evidence runs for std/proctree (decision 0616, task #1479), meant for a
# Linux runner: sh scripts/evidence-proctree.sh race|stress MINUTES TASKS|fuzz FIRST LAST
# Every tree the stress program starts is stopped by that program itself.
set -e
case "$1" in
  race)
    bin/xo test --std-module=proctree --real --race --backend=llvm
    bin/xo run --race std/evidence/proctree/stress/main.xo 5 4
    ;;
  stress)
    for b in arm64 llvm; do
      echo "== stress $b"
      bin/xo run --backend="$b" std/evidence/proctree/stress/main.xo "${2:-30}" "${3:-8}"
    done
    ;;
  fuzz)
    first=${2:-2}; last=${3:-21}
    s=$first
    while [ "$s" -le "$last" ]; do
      for b in arm64 llvm; do
        echo "seed $s $b"
        bin/xo test --std-module=proctree --real --cases=5000 --seed="$s" --backend="$b" --run='spawn carries'
      done
      s=$((s + 1))
    done
    ;;
  *)
    echo "usage: $0 race|stress MINUTES TASKS|fuzz FIRST LAST" >&2
    exit 2
    ;;
esac
