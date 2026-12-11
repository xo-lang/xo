kind: perf
module: http
result: pass
commit: 233e91faf
source: 7f2e478b3e5c81bbc428b7b79b5be8dc699ad0d31749311a78d7b274bf02520e
date: 2026-12-11
host: linux/arm64 host 2
arch: linux/arm64
replaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)
command: go run ./scripts/stdproven serverperf -reps 1 -host "linux/arm64 host 2" http
measure: 8 workload and backend figures, worst Xo / Go cost 0.939 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 2m40s

Server performance against Go (decision 0616, Servers): bench/perf/http/proven.sh against Go twins on the native backends. A figure is the worst of its judged cost ratios (Go's rps over Xo's; Xo's CPU per request or wall over Go's); p99 is shown, not judged.

Figures: crud arm64 0.657, crud llvm 0.779, proxy arm64 0.870, proxy llvm 0.860, stream-stream arm64 0.939, stream-stream llvm 0.924, stream-send arm64 0.224, stream-send llvm 0.226

| workload | backend | metric | Go | Xo | cost Xo / Go |
|---|---|---|---|---|---|
| crud | arm64 | rps | 122715 | 186911 | 0.657 |
| crud | arm64 | cpu_us | 29.88 | 15.53 | 0.520 |
| crud | arm64 | p99_us (shown) | 1130 | 706 | 0.625 |
| crud | llvm | rps | 122715 | 157480 | 0.779 |
| crud | llvm | cpu_us | 29.88 | 16.17 | 0.541 |
| crud | llvm | p99_us (shown) | 1130 | 1004 | 0.888 |
| proxy | arm64 | wall_s | 0.161847 | 0.140727 | 0.870 |
| proxy | llvm | wall_s | 0.161847 | 0.139183 | 0.860 |
| stream-stream | arm64 | wall_s | 0.139913 | 0.131348 | 0.939 |
| stream-stream | llvm | wall_s | 0.139913 | 0.129282 | 0.924 |
| stream-send | arm64 | wall_s | 0.745019 | 0.16708 | 0.224 |
| stream-send | llvm | wall_s | 0.745019 | 0.168208 | 0.226 |
