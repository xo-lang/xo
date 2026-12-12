#!/bin/sh
# Load benchmark of the task 01 users CRUD API (bench/perf/http): the
# plain Go solution (go/, a copy of bench/go/plain/01-crud-api) against the
# Xo solution (xo/, a copy of bench/xo/v0.4/01-crud-api whose Store.get and
# Store.list use Mutex.with_read since 2026-10-08; since 2026-10-21 both
# servers encode GET /users under the read lock, Store.list_json and
# Store.ListJSON, where before they copied and sorted first: bench/README.md
# "GET /users of the CRUD servers"), built with
# .tools/bin/xo (or $XO) with and without request scoped arenas (on by
# default since decision 0066: config xo builds with --no-arenas, xo-arenas
# with the default). Both copies listen on 127.0.0.1 only. Run from
# anywhere.
#
# Each server is started fresh with GODEBUG=gctrace=1, loaded by loadgen/
# for WARMUP then DURATION, and stopped with `kill <its own PID>`. Configs
# are interleaved REPS times (default 3) because laptop timing drifts.
# Prints one raw line per run and a Markdown table of the medians:
#   rps, p50/p99/p99.9 latency (measured window only), GC count, total STW
#   pause (sum of the two stop the world phases of every GC), peak heap
#   (largest heap at GC start, MB, from gctrace), GC CPU percent, peak RSS
#   (MB, sampled every 100 ms), GCs per 10k requests (whole run), and the
#   server's CPU time (user + system, ps) per request in the measured
#   window, in microseconds.
#
# Environment: REPS (3), DURATION (10s), WARMUP (2s), CONC (32), PRELOAD
# (64), PORT (18080), CONFIGS ("go xo xo-arenas"; "xo-base" builds the Xo
# server with the xo binary in $XO_BASE, for before and after runs, with
# that binary's default (no arenas before decision 0066), and
# "xo-base-arenas" the same with --arenas, "xo-base-llvm" with
# --backend=llvm and "xo-base-arm64" with --backend=arm64; "xo-arm64" and "xo-llvm" build
# the Xo server with the native backends, decision 0074, which have no GC
# so their GC columns are 0), XO,
# "rust" builds bench/perf/rust/http with cargo, "node", "python-asyncio" and
# "python-starlette" run bench/perf/{node,python} (their GC columns are 0),
# PERF_OUT (keep binaries and logs there), GOGC passed through to the
# servers. SCHEME=https serves the Xo configs over TLS (decision 0105) with
# a fresh self signed certificate (loadgen -gencert; the go config stays
# plain HTTP), and NEWCONN=1 opens a connection per request (with https: a
# full TLS handshake per request), and RESUME=1 with them keeps the
# client's TLS sessions so new connections resume (session tickets,
# decision 0117). H2=1 with SCHEME=https speaks HTTP/2 (decision 0121):
# the workers' requests are streams of one connection (loadgen -h2).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../../.." && pwd)
out=${PERF_OUT:-$(mktemp -d)}
mkdir -p "$out"
reps=${REPS:-3}
dur=${DURATION:-10s}
warm=${WARMUP:-2s}
conc=${CONC:-32}
preload=${PRELOAD:-64}
port=${PORT:-18080}
configs=${CONFIGS:-go xo xo-arenas}
xo=${XO:-$root/.tools/bin/xo}
# The target the arm64 and llvm servers are built for is the OS this
# script runs on, not the compiler binary's own: its default target is its
# host, and the offload hosts run a compiler built on the Mac, so the
# server was a darwin binary there and the host said "Exec format error"
# (task #1989).
host_os=$(uname -s | tr '[:upper:]' '[:lower:]')
host_arch=$(uname -m)
case $host_arch in
aarch64 | arm64) host_arch=arm64 ;;
x86_64) host_arch=amd64 ;;
esac

(cd "$here/loadgen" && go build -o "$out/loadgen" .)
scheme=${SCHEME:-http}
newconn=""
if [ "${NEWCONN:-0}" = 1 ]; then
	newconn="-newconn"
fi
if [ "${RESUME:-0}" = 1 ]; then
	newconn="$newconn -resume"
fi
if [ "${H2:-0}" = 1 ]; then
	newconn="$newconn -h2"
fi
if [ "$scheme" = https ]; then
	"$out/loadgen" -gencert "$out"
	TLS_CERT=$(cat "$out/cert.pem")
	TLS_KEY=$(cat "$out/key.pem")
	export TLS_CERT TLS_KEY
fi
for c in $configs; do
	# the arm64 backend's server runs only on an arm64 host; on the amd64
	# host the build succeeds (--targets names a linux/arm64 binary) and
	# the run says Exec format error (task #1989, ds-1 on the http perf
	# run of 2026-12-12)
	if [ "$host_arch" != arm64 ]; then
		case $c in
		xo-arm64 | xo-base-arm64)
			echo "run.sh: skipped $c: the arm64 backend needs an arm64 host (this one is $host_arch)" >&2
			continue
			;;
		esac
	fi
	case $c in
	go) (cd "$here/go" && go build -o "$out/srv-go" .) ;;
	xo) "$xo" build --no-arenas -o "$out/srv-xo" "$here/xo" >/dev/null ;;
	xo-arenas) "$xo" build --arenas -o "$out/srv-xo-arenas" "$here/xo" >/dev/null ;;
	xo-base) XO_BUILD_DIR="$out/build-base" "${XO_BASE:?set XO_BASE to an xo binary}" build -o "$out/srv-xo-base" "$here/xo" >/dev/null ;;
	xo-base-arenas) XO_BUILD_DIR="$out/build-base" "${XO_BASE:?set XO_BASE to an xo binary}" build --arenas -o "$out/srv-xo-base-arenas" "$here/xo" >/dev/null ;;
	xo-arm64) "$xo" build --backend=arm64 --targets="$host_os/arm64" -o "$out/srv-xo-arm64" "$here/xo" >/dev/null ;;
	xo-amd64) "$xo" build --backend=amd64 --targets="$host_os/amd64" -o "$out/srv-xo-amd64" "$here/xo" >/dev/null ;;
	xo-llvm) "$xo" build --backend=llvm --targets="$host_os/$host_arch" -o "$out/srv-xo-llvm" "$here/xo" >/dev/null ;;
	xo-base-llvm) XO_BUILD_DIR="$out/build-base" "${XO_BASE:?set XO_BASE to an xo binary}" build --backend=llvm --targets="$host_os/$host_arch" -o "$out/srv-xo-base-llvm" "$here/xo" >/dev/null ;;
	rust) # bench/perf/rust/http: axum on tokio with serde_json (Cargo.lock pins every crate)
		(cd "$here/../rust/http" && CARGO_TARGET_DIR="$out/rust-target" "${CARGO:-$(command -v cargo || echo "$HOME/.cargo/bin/cargo")}" build --release --locked -q) && cp "$out/rust-target/release/crudperf" "$out/srv-rust" ;;
	node) # bench/perf/node: node:http, one process (the store is in memory); npm ci and tsc first, or
		# on a host with node but no npm (the linux/arm64 timing host) the dist/ compiled before the run
		if command -v npm >/dev/null 2>&1; then
			(cd "$here/../node" && npm ci --no-audit --no-fund --silent && npx tsc -p .)
		else
			[ -f "$here/../node/dist/http/server.js" ] || { echo "run.sh: no npm here and no prebuilt bench/perf/node/dist/" >&2; exit 1; }
		fi && printf '#!/bin/sh\nexec node %s/../node/dist/http/server.js\n' "$here" > "$out/srv-node" && chmod +x "$out/srv-node" ;;
	python-asyncio) # bench/perf/python: asyncio.Protocol on the standard library, one process
		printf '#!/bin/sh\nexec %s/../python/.venv/bin/python %s/../python/http/server_asyncio.py\n' "$here" "$here" > "$out/srv-python-asyncio" && chmod +x "$out/srv-python-asyncio" ;;
	python-starlette) # Starlette on uvicorn (httptools, uvloop), one worker
		printf '#!/bin/sh\nexec %s/../python/.venv/bin/python %s/../python/http/server_starlette.py\n' "$here" "$here" > "$out/srv-python-starlette" && chmod +x "$out/srv-python-starlette" ;;
	xo-base-arm64) XO_BUILD_DIR="$out/build-base" "${XO_BASE:?set XO_BASE to an xo binary}" build --backend=arm64 --targets="$host_os/arm64" -o "$out/srv-xo-base-arm64" "$here/xo" >/dev/null ;;
	*) echo "unknown config $c" >&2; exit 2 ;;
	esac
done

# gcstats log -> "gcs pause_ms peak_heap_mb gc_cpu_pct"
gcstats() {
	awk '/^gc [0-9]+ @/ {
		n++
		for (i = 1; i <= NF; i++) {
			if ($(i+1) == "ms" && $(i+2) == "clock,") { split($i, a, "+"); p += a[1] + a[3] }
			if ($i ~ /^[0-9]+->[0-9]+->[0-9]+$/) { split($i, h, "->"); if (h[1] + 0 > m) m = h[1] + 0 }
			if ($i ~ /%:$/) { cpu = $i; sub(/%:/, "", cpu) }
		}
	} END { printf "%d %.3f %d %s\n", n, p, m, (cpu == "" ? 0 : cpu) }' "$1"
}

runone() { # config rep -> raw line
	bin="$out/srv-$1"
	log="$out/$1-$2.gctrace"
	PORT=$port GODEBUG=gctrace=1 "$bin" >/dev/null 2>"$log" &
	pid=$!
	res=$("$out/loadgen" -url "$scheme://127.0.0.1:$port" $newconn -c "$conc" -d "$dur" -warmup "$warm" -preload "$preload" -pid "$pid") || {
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
		echo "loadgen failed for $1 (port $port, pid $pid)" >&2
		# the server's own stderr says why it is not there: a bind
		# failure, a crash before listen (task #1989: a host-side run
		# said only that the server did not come up)
		if [ -s "$log" ]; then
			echo "--- $log ---" >&2
			cat "$log" >&2
		fi
		exit 1
	}
	kill "$pid" 2>/dev/null || true
	wait "$pid" 2>/dev/null || true
	set -- "$1" "$2" $(gcstats "$log")
	echo "$res" | awk -v cfg="$1" -v gcs="$3" -v pause="$4" -v heap="$5" -v cpu="$6" '{
		gsub(/[{}"]/, ""); n = split($0, kv, ",")
		for (i = 1; i <= n; i++) { split(kv[i], p, ":"); v[p[1]] = p[2] }
		printf "%s %.0f %.0f %.0f %.0f %d %d %.2f %d %s %.1f %.2f %.2f\n", cfg, v["rps"], v["p50_us"], v["p99_us"], v["p999_us"], v["errors"], gcs, pause, heap, cpu, v["peak_rss_kb"] / 1024, gcs * 10000 / v["all_requests"], v["cpu_us_per_req"]
	}'
}

raw="$out/raw.txt"
: >"$raw"
echo "# config rps p50_us p99_us p999_us errors gcs pause_ms peak_heap_mb gc_cpu_pct peak_rss_mb gcs_per_10k cpu_us_req"
i=1
while [ "$i" -le "$reps" ]; do
	for c in $configs; do
		line=$(runone "$c" "$i")
		echo "$line"
		echo "$line" >>"$raw"
		sleep 1
	done
	i=$((i + 1))
done

echo
echo "Medians of $reps runs, $conc workers, ${dur} measured after ${warm} warmup, loopback."
echo
echo "| Config | Req/s | p50 us | p99 us | p99.9 us | Errors | GCs | GC pause ms | Peak heap MB | GC CPU % | Peak RSS MB | GCs/10k req | CPU us/req |"
echo "|---|---|---|---|---|---|---|---|---|---|---|---|---|"
for c in $configs; do
	row="| $c"
	col=2
	while [ "$col" -le 13 ]; do
		med=$(awk -v c="$c" -v k="$col" '$1 == c { print $k }' "$raw" | sort -g | awk '{ a[NR] = $1 } END { print a[int((NR + 1) / 2)] }')
		row="$row | $med"
		col=$((col + 1))
	done
	echo "$row |"
done
