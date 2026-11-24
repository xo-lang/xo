# An RSS bar on Linux counts huge pages, and a maps report raises RSS

Status: Observed (2026-11-24, xo-4c, host 2 linux/arm64, THP "always"; task #903)

## Symptom

The 37-ui soak (test/release-eval/37-ui, a bar of 200 bytes of RSS per
Msg from round 2 to 6) grew 212 to 260 bytes per Msg on host 2 where
the Mac grew 136 with the same xo. XO_HEAPSTATS=maps reports taken with
SIGQUIT after each round made it worse (455 bytes per Msg; 733 with one
report after round 2).

## Cause

Two, neither a leak (the heap's resident bytes in the maps report were
flat from round 3 to 6, 81.5 to 83.2 MiB, 149.9 MiB mapped):

- Under the Linux default XO_THP=dense (decisions 0454, 0456) partly
  touched heap chunks sit in whole 2 MB pages: AnonHugePages 4096 kB by
  round 6, about 3 to 4 MB of RSS. With huge pages 240, 254 and 253
  bytes per Msg; with prctl(PR_SET_THP_DISABLE) 147, 171 and 151; with
  XO_THP=off 167, 119 and 116.
- A maps report itself raises RSS: VmRSS went from 24112 to 65296 kB
  right after one SIGQUIT report (AnonHugePages 14336 kB), and stayed.

## Fix

Run a server under an RSS bar with XO_THP=off on Linux, so the bar
measures the program's memory, not the kernel's rounding (37-ui's
run.sh does since task #903). Take per-round RSS from /proc/PID/status
and smaps_rollup outside the process, and one maps report at the end,
never mid-series.
