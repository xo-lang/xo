# A model's GPU weights are not kept resident when free pages run short: the same run is 10 to 20 times slower

Status: Observed (2026-11-26, tasks #970 / #975)

## Symptom

`metal ds41` on DeepSeek-V4.1-Flash with a 37,000 MB expert pool made 13.8 to 14.1 tok/s, and an hour later the
same binary, prompt and pool made 2.9, 1.3 and 0.6 tok/s, with identical tokens. One part of a layer on the GPU
went from 154 to 7,127 microseconds a run. No guard line was crossed: lowest free memory 21 GB, swap growth 0 to
13 MB. The slow runs' peak rss was 35 GiB against a footprint of 47 GiB. With a 25,000 MB pool the run was normal
again (142 microseconds, peak rss 35.2 GiB, footprint 35.4 GiB). Milder forms: prompts of 10 to 77 s where 2 to 4 s
were usual, in runs started right after another large run.

## Cause

A Metal buffer with shared storage is ordinary process memory until the GPU uses it. When truly free pages are
short the system does not keep such buffers resident (`sysctl iogpu`: the wired collector is on), and the dense
weights, which only the GPU reads, are paged back in at each use. guard.sh's free-memory figure did not show it:
it counts inactive and file-backed pages as free.

What ate the free pages was the engine's own reading. Its files are opened with F_NOCACHE, but that keeps a
read out of the file cache only when the file offset, the length and the memory are all page aligned, and an
expert's tensor starts where its file's header ends. Measured: one DeepSeek run took free memory from 92.0 to
57.2 GB and the file-backed pages from 2.9 to 38.0 GB (2.15 million pages paged in); a test of 200 unaligned
reads with the flag left about 40% of their bytes in the cache. Two or three runs in a row and the free pages
were gone. (The cache had also been serving some of the pool's re-reads.) The peak rss well under the footprint
is the sign: the missing part is the weights.

## Fix

- xo-lang/llm:engine/metal/xometal.m (`fr_read`) reads an unaligned range as the page aligned span around it into an
  aligned buffer and copies it: a run then leaves the file cache as it was (2.8 GB before and after, 5,055 pages
  paged in where 2.16 million were), with the same tokens.
- `xo-lang/llm:bench/qwen-lowbit/guard.sh` prints `TIMING VOID: peak rss is N% of the footprint` on a run's row when the peak
  rss is under 95% of the footprint (`GUARD_MIN_RSS_PCT`; 85 at first, which let a slow run at 88% pass). It is a flag, not a stop: the run's tokens are right,
  only its speed is not the engine's. guard_test.sh has the case.
- A timing row counts only without that flag. Take it again with a pool at which rss stays at the footprint
  (DeepSeek: 25,000 MB on this Mac that day), or after the file cache has drained.
- Not done, the owner's to decide: wiring the weights.
- A run of a few seconds can be flagged by the guard's 2 s sampling alone; judge it by a longer run.
- A second cause of the same halving, found the same day: other work on the machine. With the CPU busy (load 8 to 9,
  another agent's gate) the host side between a token's 43 GPU runs slows, the GPU clocks down between them, and
  the same kernels took 1,020 to 1,500 microseconds a run where 620 were measured quiet (a dense matrix: 72
  against 29). guard.sh prints the load and the other processes' CPU on every row and marks it TIMING VOID when
  the other processes (everything but the run and the guard's own shell) were over 200% of a CPU at a sample
  (`GUARD_MAX_OTHER_CPU`) or when `GUARD_JOBS` (a command that counts the machine's other heavy jobs) is not 0
  before or after the run. The load average was the first test and was dropped: a run's own disk threads
  lift it over any line (2.9 to 5.2 over four runs with nothing else running).
