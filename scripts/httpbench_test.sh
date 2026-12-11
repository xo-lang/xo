#!/bin/bash
# httpbench_test.sh: bench/perf/http/run.sh prints the port it tried and
# the server's own stderr when loadgen cannot reach the server, so a
# host-side failure says why (task #1989: serverperf on two offload hosts
# stopped at "loadgen: server did not come up" with nothing about the
# server). The case: a listener already holds the port, so the Go server's
# bind fails and its stderr reaches run.sh's message.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
T=$(mktemp -d)
lpid=""
cleanup() {
	[ -n "$lpid" ] && kill "$lpid" 2>/dev/null
	rm -rf "$T"
}
trap cleanup EXIT

command -v python3 >/dev/null 2>&1 || { echo "skip: no python3"; exit 0; }
command -v go >/dev/null 2>&1 || { echo "skip: no go"; exit 0; }

port=$((20000 + $$ % 20000))
python3 - "$port" <<'EOF' &
import socket, sys, time
s = socket.socket()
s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(("127.0.0.1", int(sys.argv[1])))
s.listen(16)
time.sleep(120)
EOF
lpid=$!

# wait for the listener (bounded)
tries=0
while [ $tries -lt 50 ]; do
	python3 - "$port" <<'EOF' && break
import socket, sys
s = socket.socket()
s.settimeout(0.2)
try:
    s.connect(("127.0.0.1", int(sys.argv[1])))
except OSError:
    sys.exit(1)
EOF
	tries=$((tries + 1))
done

PERF_OUT=$T/out CONFIGS=go REPS=1 DURATION=1s WARMUP=0s CONC=1 PRELOAD=0 PORT=$port \
	sh "$root/bench/perf/http/run.sh" >"$T/o" 2>"$T/e"
rc=$?
if [ $rc -eq 0 ]; then
	echo "run.sh passed with its port already held"
	cat "$T/e"
	exit 1
fi
if ! grep -q "port $port" "$T/e"; then
	echo "the failure message does not name the port it tried"
	cat "$T/e"
	exit 1
fi
if ! grep -qi "address already in use" "$T/e"; then
	echo "the failure message does not carry the server's stderr"
	cat "$T/e"
	exit 1
fi

echo "ok"
