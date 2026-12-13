kind: perf
module: http
result: pass
commit: 944414915
source: 1923fd814afd2e30346bf7ca68556004c87898e8bb0a689d1dc89abdb14f2403
date: 2026-12-13
host: linux/arm64 host 2
arch: linux/arm64
command: go run ./scripts/stdproven serverperf -reps 1 -host "linux/arm64 host 2" http
measure: 8 workload and backend figures, worst Xo / Go cost 0.943 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 2m40s

Server performance against Go (decision 0616, Servers): bench/perf/http/proven.sh against Go twins on the native backends. A figure is the worst of its judged cost ratios (Go's rps over Xo's; Xo's CPU per request or wall over Go's); p99 is shown, not judged.

Figures: crud arm64 0.653, crud llvm 0.661, proxy arm64 0.868, proxy llvm 0.852, stream-stream arm64 0.939, stream-stream llvm 0.943, stream-send arm64 0.292, stream-send llvm 0.292

| workload | backend | metric | Go | Xo | cost Xo / Go |
|---|---|---|---|---|---|
| crud | arm64 | rps | 128128 | 196163 | 0.653 |
| crud | arm64 | cpu_us | 28.15 | 14.81 | 0.526 |
| crud | arm64 | p99_us (shown) | 1057 | 659 | 0.623 |
| crud | llvm | rps | 128128 | 193859 | 0.661 |
| crud | llvm | cpu_us | 28.15 | 15.16 | 0.539 |
| crud | llvm | p99_us (shown) | 1057 | 662 | 0.626 |
| proxy | arm64 | wall_s | 0.160258 | 0.139123 | 0.868 |
| proxy | llvm | wall_s | 0.160258 | 0.136546 | 0.852 |
| stream-stream | arm64 | wall_s | 0.139955 | 0.131446 | 0.939 |
| stream-stream | llvm | wall_s | 0.139955 | 0.132034 | 0.943 |
| stream-send | arm64 | wall_s | 0.425197 | 0.123981 | 0.292 |
| stream-send | llvm | wall_s | 0.425197 | 0.124244 | 0.292 |
