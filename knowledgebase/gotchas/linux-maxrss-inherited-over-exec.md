# Linux's peak resident set carries over execve

Observed 2026-12-15.

## Symptom

The golden mutbytes_alloc_lazy printed `after fill, at least 200 MiB
more: false` in every linux gate (hosts 2, 3 and 4) and passed on the
Mac and when its binary ran from a shell on the same linux hosts.

## Cause

`os.proc.usage().max_rss` is getrusage's ru_maxrss, a peak. On Linux
the peak of the process that called execve is kept for the new program
(the kernel's signal maxrss), so a program started by `go test` (a
parent of hundreds of MB) reports that parent's peak until its own
passes it. The golden's 256 MiB fill never did, so the peak never
moved. macOS starts the new program's peak from zero. Run from a python
holding 600 MB that then execs it, the binary failed on host 2 too.

## Fix

A program that measures its own peak growth does it in a child it
starts itself (`os.proc.run(os.env.program(), ["measure"])`): the
child inherits the small peak of its parent, a few MB. The golden now
does that (task #2218 follow-up). A check of the peak alone (`max_rss >
N`) holds either way; a check of its growth does not.
