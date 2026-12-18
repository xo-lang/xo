kind: perf
module: http
result: pass
commit: 04265882f
source: befdfd36fa5f8a51803d1091ff91c1ab68f67704acd20d6ba326685691c7b167
date: 2026-12-18
host: linux/arm64 host 2
arch: linux/arm64
command: go run ./scripts/stdproven serverperf -reps 3 -host "linux/arm64 host 2" http
measure: 8 workload and backend figures, worst Xo / Go cost 0.944 (the worse of throughput and CPU or wall per figure; Proven at or under 1.05), 4m7s

Server performance against Go (decision 0616, Servers): bench/perf/http/proven.sh against Go twins on the native backends. A figure is the worst of its judged cost ratios (Go's rps over Xo's; Xo's CPU per request or wall over Go's); p99 is shown, not judged.

Figures: crud arm64 0.652, crud llvm 0.658, proxy arm64 0.846, proxy llvm 0.875, stream-stream arm64 0.944, stream-stream llvm 0.918, stream-send arm64 0.336, stream-send llvm 0.335

| workload | backend | metric | Go | Xo | cost Xo / Go |
|---|---|---|---|---|---|
| crud | arm64 | rps | 123823 | 190051 | 0.652 |
| crud | arm64 | cpu_us | 29.53 | 15.64 | 0.530 |
| crud | arm64 | p99_us (shown) | 1104 | 687 | 0.622 |
| crud | llvm | rps | 123823 | 188138 | 0.658 |
| crud | llvm | cpu_us | 29.53 | 15.7 | 0.532 |
| crud | llvm | p99_us (shown) | 1104 | 669 | 0.606 |
| proxy | arm64 | wall_s | 0.163937 | 0.138614 | 0.846 |
| proxy | llvm | wall_s | 0.163937 | 0.143374 | 0.875 |
| stream-stream | arm64 | wall_s | 0.141419 | 0.133496 | 0.944 |
| stream-stream | llvm | wall_s | 0.141419 | 0.129836 | 0.918 |
| stream-send | arm64 | wall_s | 0.528892 | 0.177863 | 0.336 |
| stream-send | llvm | wall_s | 0.528892 | 0.177405 | 0.335 |

Note (task #2431): on 2026-12-17 two serverperf runs on host 2 failed on
stream-stream only, from a faster Go twin client: worst 1.250 (-reps 1)
and 1.228 (-reps 3), Go 0.1051 s and 0.1068 s against Xo 0.124 to 0.131 s
(Go was 0.1400 s in the 12-12 pass). The fast Go mode did not recur in 30
runs since: 4 alternating runs of the 12-12 commit and main (best of 5
each) gave Go 0.140 to 0.141 s and Xo 0.112 to 0.134 s; 10 interleaved
rounds of single runs gave Go 0.137 to 0.157 s and Xo arm64 0.127 to
0.141 s. Pinned with taskset (3 rounds each), server and client on cores
0 and 1 or 0 and 17: Go 0.136 to 0.155 s, Xo 0.128 to 0.136 s; both on core
0: Go 0.156 to 0.162 s, Xo 0.161 to 0.169 s (Xo about 4% behind when the
two share one core, left for the next perf pass). Host 2 is an 18 vCPU VM
on Apple silicon, so the fast mode is taken as the host's vCPU placement,
outside the code, and does not count (the lead, 2026-12-17).
