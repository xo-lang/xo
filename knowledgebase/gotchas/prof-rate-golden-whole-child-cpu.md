# The profile rate golden counted CPU no sample covers (Observed)

Symptom (task #787, 2026-11-24): golden native_prof_rate failed on a
loaded linux/arm64 host (host 2's TestGoldenSplit, the golden-freecheck
tier): "rate 0.39: 16 samples for 408 ms of CPU", want 0.5 to 1.5.

Cause: not the sampler. On host 2, perf showed the child's 8 to 10
samples match its fib thread's CPU (87% of the child's, about 89 ms);
the rest is the runtime's start, the 1 ms sleeper's worker and poller,
and at exit the profile's own symbolizing (dwline, prof.elf_symbols),
which runs after the timer stops. The golden divided by the child's whole
rusage CPU, so that part counted against the rate. Under memory pressure
(36 processes each touching 128 MB) it grew from about 25 ms to about
75 ms a child (whole CPU 170 to 196 ms, profiled span 102 to 119 ms), and
the old golden failed 2 runs of 3 at 0.39. Busy loops alone did not
reproduce it (rate 0.58 or more): the cost is page and cache traffic, not
time slicing.

Fix: the profile records the process CPU from its start to its stop
(prof.xo R_CPU0 and R_CPU, CLOCK_PROCESS_CPUTIME_ID or GetProcessTimes)
and its line says "over N ms of CPU"; the golden compares the samples
with that span. Under the same load the new golden passed 3 runs of 3
(span rate 0.71 to 0.89).

Avoid: a rate check of a profiler compares samples with the CPU of the
span it sampled, never with a process's whole usage. Repro scripts:
~/xo-lead/notes/xw-1/787/load2.sh (outside the repository).
