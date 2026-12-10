kind: fuzz
module: brotli
result: fail
commit: 87c6aca75a
source: 451927d049dfa76a14070938b2be9455d8b8ca7d21c827ca4a644bdfdd8f8913
date: 2026-12-09
host: linux/arm64 host 3
command: go run ./scripts/stdproven fuzz -from 204 -cases 5000 -minutes 20 -host "linux/arm64 host 3" brotli
measure: 1 mismatch at seed 204, case 4485, 0 of 5000 cases clean; a fuzz run that finds a mismatch writes no evidence row (stdproven returns the failure), so this row records that failure by hand with the command that reproduces it

Long fuzz evidence (decision 0616): every harness that names std/brotli, against Go's package, with fresh seeds of 5000 cases each.

Property: std/brotli_test.xo "a Decompressor fed a step at a time gives andybalholm/brotli's Reader bytes or error text (task #1539)".

The stream 1b160000444f96ea272b6826059b094a362156858c448138b334e4286128c3fae213
is answered by std/brotli with "err brotli: BLOCK_LENGTH_1" and by
andybalholm/brotli v1.2.2 with "err brotli: BLOCK_LENGTH_2". The shrunk case
is 861e8c925325546a (kept in the notes until the fix lands, since a corpus
that fails cannot sit in std/testdata/fuzz while the tree is green).

Filed as #1902: match Go's state order, so the metablock-done check is
reached before the ring-buffer flush's remaining<0 check. This row stays
fail until #1902 lands and the same seed passes.
