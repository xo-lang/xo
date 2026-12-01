#!/bin/bash
# scripts/goldsel/trace.sh OUT [JOBS] (decision 0737 step 3, task #678):
# the golden trace of this checkout for scripts/gate.sh
# XO_GATE_GOLDEN_TRACE. Builds compiler/xo with the LLVM backend and
# SanitizerCoverage (one guard per function, cov.c), compiles every
# internal/llvm golden once per backend (llvm, arm64) with it, and writes
#   OUT/T                           this checkout's HEAD (the traced commit)
#   OUT/OS-ARCH-BACKEND/index.json  function -> goldens (goldidx.py)
# for this host's OS and architecture. The llvm backend's compile stops
# before clang (a clang that fails): the trace is of xo's own functions.
# Run from the checkout's root with bin/xo built (go run ./scripts/xobuild).
set -euo pipefail
out=${1:?usage: trace.sh OUT [JOBS]}; jobs=${2:-8}
root=$PWD; here=$root/scripts/goldsel
[ -x "$root/bin/xo" ] || { echo "trace.sh: no bin/xo (go run ./scripts/xobuild)" >&2; exit 2; }
os=$(uname -s | tr A-Z a-z)-$(uname -m)
cc=${XO_TRACE_CC:-${XO_CLANG:-$(command -v clang)}}
w=$(mktemp -d "${TMPDIR:-/tmp}/xo-trace.XXXXXX")
trap 'rm -rf "${w:?}"' EXIT
"$cc" -O1 -c -fPIC -o "$w/cov.o" "$here/cov.c"
# the clang wrapper: guards into every IR compile, cov.o into every link
cat >"$w/cc.sh" <<EOF
#!/bin/bash
ir=0; link=1
for a in "\$@"; do
  case "\$a" in *.ll|*.bc) ir=1 ;; -c|-S|-E|-emit-llvm|-M|-MM|--version|-v|-print-*|-###) link=0 ;; esac
done
extra=()
# a giant function noinline optnone (optnone.sh, task #1093): InstCombine
# on x.build_native alone held the build for 13 to 26 minutes
for a in "\$@"; do
  case "\$a" in *.ll) "$here/optnone.sh" "\$a" >>"$w/optnone.txt" || exit 1 ;; esac
done
[ \$ir = 1 ] && extra+=(-fsanitize-coverage=func,trace-pc-guard,pc-table)
[ \$link = 1 ] && [ \$# -gt 0 ] && extra+=("$w/cov.o")
exec "$cc" "\$@" "\${extra[@]}"
EOF
chmod +x "$w/cc.sh"
printf '#!/bin/sh\nexit 1\n' >"$w/noclang"; chmod +x "$w/noclang"
t0=$(date +%s)
# no LTO link: a full LTO link of compiler/xo was killed for memory on the
# 24 GB host 2 beside other leases (2026-11-23); the guards go in at each
# module's compile, before any LTO inlining, so the trace is the same
# XO_NOLIBC=0: cov.o calls the C library (fopen, dladdr, ftruncate); the
# default static -nostdlib Linux link of xo has none (host 1, 2026-11-23)
# XO_LLVM_JOBS: two clangs at a time (XO_TRACE_LLVM_JOBS): xo's default
# sizes its clang jobs to the whole host's memory, not to this lease's
# share, and on the 24 GB host 2 beside another lease its build was
# OOM-killed (rc 137, task #804, alert 161121). Two fit: the LLVM_JOBS=2
# trial at 2632891fc1 on host 2 (2026-11-23, an 8 GB lease share) built
# in 2101 s with a job tree RSS peak of 5918 MB and a host peak of 8239
# of 23993 MB (notes/xw-1/llvmjobs2-host2.log)
XO_NOLIBC=0 XO_LLVM_LTO=none XO_CLANG=$w/cc.sh XO_LLVM_JOBS=${XO_TRACE_LLVM_JOBS:-2} XO_BIN_CACHE=off XO_BACKEND_CACHE=off XO_BACKEND_CACHE_DIR=$w/bcache \
  "$root/bin/xo" build --backend=llvm -o "$w/xocov" ./compiler/xo
rm -rf "$w/bcache"
echo "trace: instrumented xo built in $(($(date +%s) - t0)) s; optnone: $(paste -sd' ' - <"$w/optnone.txt" 2>/dev/null)"
g0=$root/internal/llvm/testdata/golden
# a glob, not ls piped into head: under pipefail ls dies of SIGPIPE (141) once the
# list outgrows the pipe (866 goldens, xw1-678-trnew2 2026-11-23)
gs=("$g0"/*); first=${gs[0]}
# guard index -> PC offset, once, from one compile; named by nm
XO_COV_NAMES=$w/pcs.tsv XO_COV_OUT=$w/names.raw XO_BIN_CACHE=off XO_BACKEND_CACHE=off \
  "$w/xocov" build --backend=arm64 -o "$w/n.bin" "$first" >/dev/null 2>&1 || true
[ -s "$w/pcs.tsv" ] || { echo "trace.sh: no guard PCs from $first" >&2; exit 1; }
nm -n "$w/xocov" >"$w/nm.txt"
python3 -I "$here/names.py" "$w/pcs.tsv" "$w/nm.txt" >"$w/names.tsv"
# the new trace is built beside OUT and replaces it whole at the end, so
# a gate reading OUT sees the old trace or the new one, never a mix
new=$out.new; rm -rf "${new:?}"; mkdir -p "$new"
for b in llvm arm64; do
  d=$w/$b; mkdir -p "$d/raw" "$d/hits" "$d/bin"; cp "$w/names.tsv" "$d/names.tsv"
  t1=$(date +%s)
  ls -d "$g0"/* | TB=$b TD=$d TX=$w/xocov TN=$w/noclang xargs -P "$jobs" -n 1 bash -c '
    n=$(basename "$1"); raw=$TD/raw/$n
    XO_COV_OUT=$raw XO_BIN_CACHE=off XO_BACKEND_CACHE=off XO_CLANG=$TN \
      "$TX" build --backend="$TB" -o "$TD/bin/$n" "$1" >/dev/null 2>&1
    echo "$n $?" >>"$TD/rc.txt"
    python3 -I -c "
import sys
d = open(sys.argv[1], \"rb\").read()
open(sys.argv[2], \"w\").write(\" \".join(str(i) for i, b in enumerate(d) if b))" "$raw" "$TD/hits/$n" || rm -f "$TD/hits/$n"
    rm -f "$raw" "$TD/bin/$n"' _
  nh=$(ls "$d/hits" | wc -l | tr -d ' '); ng=$(ls -d "$g0"/* | wc -l | tr -d ' ')
  [ "$nh" = "$ng" ] || { echo "trace.sh: $b: hits for $nh of $ng goldens" >&2; exit 1; }
  python3 -I "$here/goldidx.py" "$d"
  mkdir -p "$new/$os-$b"; mv "$d/index.json" "$new/$os-$b/"
  rm -rf "${d:?}"
  echo "trace: $b: $ng goldens in $(($(date +%s) - t1)) s"
done
git rev-parse HEAD >"$new/T"
rm -rf "${out:?}.old"; [ -d "$out" ] && mv "$out" "$out.old"
mv "$new" "$out"; rm -rf "${out:?}.old"
echo "trace: $out at $(cat "$out/T")"
