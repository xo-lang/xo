#!/bin/bash
# targets-smoke.sh XO OUTDIR: build a hello world with XO for every target
# and backend xo supports, and fail on any build that does not exit 0
# (task #911). gate.sh's selfbuild step runs it with the self built xo:
# 8dbc65a163's vec_loops change passed selfbuild and codegen, yet the xo
# it built crashed in compiler/wasm on every wasm-target build, because
# no gate step ran the new xo's other backends.
#
# Builds: --targets=all (linux, darwin and windows on amd64 and arm64,
# plus wasip1/wasm), freebsd/amd64 and freebsd/arm64, wasip2/wasm alone,
# and the LLVM backend for the host and, with a riscv64 sysroot in
# XO_LINUXSYSROOT, linux/riscv64 (decision 0571), when clang is on PATH.
# wasip3/wasm is left out: it builds only wasi:http components (XO1515).
# Prints one line per build and exits 1 on a failure, with the build's
# first error lines.
set -u
exec </dev/null
xo=${1:?usage: targets-smoke.sh XO OUTDIR}
out=${2:?usage: targets-smoke.sh XO OUTDIR}
mkdir -p "$out/app" || exit 2
cat >"$out/app/main.xo" <<'EOF'
fn main(os: Os) {
  var n = 0
  for i in 0..10 {
    n = n + i
  }
  os.stdio.println("hello ${n}")
}
EOF
failed=0
t0=$(date +%s)
one() {
  local name=$1; shift
  local log="$out/$name.txt" t1
  t1=$(date +%s)
  if XO_BIN_CACHE=off "$xo" build "$@" -o "$out/bin/$name" "$out/app" >"$log" 2>&1; then
    echo "targets smoke: $name ok ($(($(date +%s) - t1)) s)"
  else
    failed=1
    echo "targets smoke: $name FAIL (xo build $*; $log):"
    { grep -m3 -E 'fatal error|error|panic|^  [a-z_.]+ \(' "$log" || tail -3 "$log"; } | sed 's/^/  /'
  fi
}
mkdir -p "$out/bin"
one all --targets=all
one freebsd --targets=freebsd/amd64,freebsd/arm64
one wasip2 --targets=wasip2/wasm
if command -v clang >/dev/null 2>&1; then
  one llvm-host --backend=llvm
  if [ -n "${XO_LINUXSYSROOT:-}" ]; then
    one llvm-riscv64 --backend=llvm --targets=linux/riscv64
  else
    echo "targets smoke: llvm-riscv64 skipped (no XO_LINUXSYSROOT)"
  fi
else
  echo "targets smoke: llvm skipped (no clang on PATH)"
fi
echo "targets smoke: $(($(date +%s) - t0)) s"
exit $failed
