# "No other use after it" misses the same use on the next trip of a loop

Observed 2026-12-23 (compiler/ssa/uniqvar.xo owned_at, since decision
0322, 2026-10-21).

**Symptom.** A valid program printed a wrong list element or crashed with
SIGSEGV at an address made of text, on every backend that counts
references, with every optional pass off. `XO_FREE_CHECK=1` (at build and
at run) reported a freed block written after its free, freed by a
`List.push` in a function that takes the list as a `var` parameter.

**Cause.** The proof that a value is held once asked of each use "can any
other use run after this one", and skipped the use it was judging. When
the value is defined outside a loop and its only use is in the loop, that
use runs again on the next trip with the same value.

**Fix.** Ask the question of the use itself too: can it reach itself
without passing the block that defines the value. An analysis that says
"the last use" or "the only use" has to say what a loop does to it; test
it with a value from outside the loop whose only use is inside, and an
assignment to the variable after the loop (a read there hides the bug: it
is another use).
