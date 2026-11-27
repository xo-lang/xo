# macOS top -l costs about a core for 0.2 s, whatever it is asked for

Status: Observed 2026-11-26 (lead, task #1024).

Symptom: during model timing windows the guard's busiest list showed heavyd
and `top` near the top, and the owner asked whether a single `top` was
using 200% of the CPU (2026-11-26). The 200% void line was the sum of every
other process, not top alone, but top was a real cost.

Cause: `top -l 1` walks the whole process table and reads every process's
memory, so one sample costs about 0.20 s of CPU in 0.21 s of wall (nearly
all sys time), and `top -l 1 -pid P` for one process costs the same 0.19 s.
heavyd ran `top -l 1 -stats pid,mem` every 5 s for its memory cap
(compressed pages counted, which ps's RSS misses) and `top -l 2 -n 0 -s 2`
every 10 s for the CPU busy percent (0.31 s a sample): about 7% of a core on
average (0.21 s in 5 s plus 0.31 s in 12.3 s), in bursts of a whole core. `ps -Ao pid,ppid,time,rss` costs 0.01 s
and `iostat -n 0 -c 2 -w 1` under 0.01 s
(~/xo-lead/notes/lead/topcost2.log, topalt1.log).

Fix (scripts/lead/heavyd probe.go, daemon.go): the CPU busy percent comes
from `iostat -n 0 -c 2 -w 2`'s idle column; process sizes come from ps's
RSS every 5 s, with top's MEM laid over them from a top that runs at most
once a minute, or at once (at most every 5 s) while a running tree is at
half its memory cap or more (nearCap). Tests: TestProcsTopAtMostOnceAMinute,
TestNearCap, TestParseIostatCPU. Any new periodic probe on the Mac measures
its own CPU with `/usr/bin/time -p` first.
