# A property generator loop that needs a nonzero draw runs away while shrinking

Status: Observed (2026-11-24, task #816, decision 0764 stage F).

Symptom: std/base64's property test passed 3,000 cases, but with a
planted bug in std/base64.xo the run never reported. It grew to 53 GB
in about a minute, and heavy.sh's memory guard stopped it (rc 143).

Cause: the test's byte generator filled `while b.len() < n` with
branches drawn from `g`, one of which pushed `g.int_in(0, 19)` copies of
a byte. Shrinking replays a failing case with its draws made smaller,
and a replay that runs past the recorded draws answers 0 for every draw
(std/native/llrt/testworld.xo `gen_draw`). So the loop picked that
branch, pushed nothing, and drew again forever, recording each draw.
A passing run never shrinks, so only a failing case shows it.

Fix: give every iteration of a generator loop progress when each draw
is its low bound (here `g.int_in(1, 19)`), or bound the loop by a
count instead of a draw. Since task #848 a shrinking replay stops at
the best case's draw count (it cannot be smaller) and a saved case's
replay fails 65,536 draws past its choices, so such a loop no longer
fills memory, but it still shrinks worse: write the loop to progress.
