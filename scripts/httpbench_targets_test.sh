#!/bin/bash
# httpbench_targets_test.sh: bench/perf/http/run.sh builds the arm64 and
# llvm servers for the OS and arch it runs on, not the compiler binary's
# own target: on an offload host (a Mac-built compiler) the server was a
# darwin binary and the host said "Exec format error" (task #1989).
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
T_out=$T
host_os=$(uname -s | tr '[:upper:]' '[:lower:]')
host_arch=$(uname -m)
case $host_arch in
aarch64 | arm64) host_arch=arm64 ;;
x86_64) host_arch=amd64 ;;
esac
port=$((21000 + $$ % 20000))
# the arm64 and llvm builds name the OS and arch this script runs on, not
# the compiler binary's own target: on an offload host the server was a
# darwin binary and the host said "Exec format error" (task #1989)
mkdir -p "$T_out/xo" "$T_out/out2"
cat >"$T_out/xo/stub" <<'EOF'
#!/bin/sh
echo "$@" >>"$STUBLOG"
prev=""
for a in "$@"; do
	if [ "$prev" = "-o" ]; then printf '#!/bin/sh\n' >"$a"; chmod +x "$a"; fi
	prev=$a
done
EOF
chmod +x "$T_out/xo/stub"
host_os=$(uname -s | tr '[:upper:]' '[:lower:]')
host_arch=$(uname -m)
case $host_arch in
aarch64 | arm64) host_arch=arm64 ;;
x86_64) host_arch=amd64 ;;
esac
STUBLOG=$T_out/stub.log XO=$T_out/xo/stub PERF_OUT=$T_out/out2 CONFIGS="xo-arm64 xo-llvm" REPS=1 \
	DURATION=1s WARMUP=0s CONC=1 PRELOAD=0 PORT=$((port + 1)) \
	sh "$root/bench/perf/http/run.sh" >"$T_out/o2" 2>"$T_out/e2" || true
if ! grep -q -- "--backend=arm64 --targets=$host_os/arm64" "$T_out/stub.log" 2>/dev/null; then
	echo "the arm64 build does not name $host_os/arm64"
	cat "$T_out/stub.log" 2>/dev/null
	exit 1
fi
if ! grep -q -- "--backend=llvm --targets=$host_os/$host_arch" "$T_out/stub.log" 2>/dev/null; then
	echo "the llvm build does not name $host_os/$host_arch"
	cat "$T_out/stub.log" 2>/dev/null
	exit 1
fi
echo "ok"
