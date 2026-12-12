#!/bin/bash
# httpbench_proven_test.sh: bench/perf/http/proven.sh asks run.sh for the
# native Xo config of the host's own arch (task #1989): on an amd64 host
# "go xo-amd64 xo-llvm" (xo-arm64's server cannot run there), on arm64
# "go xo-arm64 xo-llvm" as before.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
T=$(mktemp -d)
trap 'rm -rf "$T"' EXIT
mkdir -p "$T/bin"
cat >"$T/bin/uname" <<'EOF'
#!/bin/sh
case "$1" in
-m) echo "$FAKE_ARCH" ;;
*) echo Linux ;;
esac
EOF
chmod +x "$T/bin/uname"

check() {
	arch=$1
	want=$2
	out=$(FAKE_ARCH=$arch PATH="$T/bin:$PATH" PROVEN_CONFIGS_ONLY=1 XO=/bin/false REPS=1 OUT="$T/o-$arch" \
		sh "$root/bench/perf/http/proven.sh" 2>/dev/null || true)
	if [ "$out" != "$want" ]; then
		echo "on $arch proven.sh passes CONFIGS '$out', want '$want'"
		exit 1
	fi
}

check x86_64 "go xo-amd64 xo-llvm"
check aarch64 "go xo-arm64 xo-llvm"
echo "ok"
