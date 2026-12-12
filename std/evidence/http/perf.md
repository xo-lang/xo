kind: perf
module: http
result: pass
commit: 96b00d4f8
source: 9a0c4008c612e96922115ceabb7a5773bcb1a01e4eb642ca25291ece1f40e28d
date: 2026-12-12
host: linux/arm64 host 2
arch: linux/arm64
command: go run ./scripts/stdproven serverperf -reps 1 -host "linux/arm64 host 2" http
measure: 8 workload and backend figures, worst Xo / Go cost 0.933 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 2m43s

Server performance against Go (decision 0616, Servers): bench/perf/http/proven.sh against Go twins on the native backends. A figure is the worst of its judged cost ratios (Go's rps over Xo's; Xo's CPU per request or wall over Go's); p99 is shown, not judged.

Figures: crud arm64 0.647, crud llvm 0.645, proxy arm64 0.867, proxy llvm 0.854, stream-stream arm64 0.933, stream-stream llvm 0.907, stream-send arm64 0.407, stream-send llvm 0.405

| workload | backend | metric | Go | Xo | cost Xo / Go |
|---|---|---|---|---|---|
| crud | arm64 | rps | 124674 | 192811 | 0.647 |
| crud | arm64 | cpu_us | 29.3 | 15.05 | 0.514 |
| crud | arm64 | p99_us (shown) | 1095 | 662 | 0.605 |
| crud | llvm | rps | 124674 | 193287 | 0.645 |
| crud | llvm | cpu_us | 29.3 | 15.05 | 0.514 |
| crud | llvm | p99_us (shown) | 1095 | 693 | 0.633 |
| proxy | arm64 | wall_s | 0.161197 | 0.139798 | 0.867 |
| proxy | llvm | wall_s | 0.161197 | 0.137735 | 0.854 |
| stream-stream | arm64 | wall_s | 0.140926 | 0.131421 | 0.933 |
| stream-stream | llvm | wall_s | 0.140926 | 0.127776 | 0.907 |
| stream-send | arm64 | wall_s | 0.46617 | 0.189726 | 0.407 |
| stream-send | llvm | wall_s | 0.46617 | 0.188676 | 0.405 |
