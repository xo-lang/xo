# A crash bundle line follows a stress program's summary

Status: Observed 2026-12-01 (task #1072)

Symptom: `stdproven race dns` on the linux/amd64 host failed with
"stress under --race: exit status 1" though the stress summary read
"0 wrong answers ... FAIL (memory grew)", a memory-only result that
--race excuses (decision 0616 section 2a). The 2026-11-17 run of the same
module passed with "memory not judged under --race".

Cause: since native crash bundles (38e69ee63c, toolchain 11.2), a program whose
main returns an uncaught error prints `crash bundle: PATH` after its
`error: ...` line. stdproven's `summaryLine` skipped only `error: ` lines,
so it took the bundle path as the summary, and `raceMemOnly` (and the
stress kind's `memOnly`) never matched.

Fix: `summaryLine` skips `crash bundle: ` lines too
(scripts/stdproven TestSummaryLine has the dns output). A parser of a
program's last line must skip every line the runtime adds after main
ends, not only `error: `.
