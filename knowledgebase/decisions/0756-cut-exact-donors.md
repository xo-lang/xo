# 0756: The heap cuts donors an exact number of the class's blocks first

Status: Accepted (lead, 2026-11-23, xw decision #325; the exact-first rule
by the lead the same day after the variants below; task #763). Supersedes
decision 0383 (a) in part: the cut keeps its trigger and its CUT_BYTES, and
now takes for every class first the donors whose blocks are an exact number
of the class's, as decision 0506 does above 1 KiB, and any larger class only
when none of those has magazines.

## Context

`heapos.xo cut_for` (decision 0383 (a)) runs when a thread's chunk is used
up: it takes the magazines of the smallest larger class that has some on the
central lists and cuts each block into blocks of the class asked for,
`while off + stride <= dstride` (a stride is a block's size plus its 8 byte
prefix). The `dstride mod stride` bytes left at the end of a donor block go
on no list. 0383 meant the tail to be cut into smaller classes; the code
dropped it. Decision 0506 stopped this above 1 KiB, where tails were 282 MB of
the self build, by cutting only the classes 4, 8, ... after the one asked for.
The 16 byte classes (1 to 64) still took any larger class.

Task #763 (Linux heap residue after idle) found the cost. The idle sweep
(decision 0676) gives back a 4 KiB unit only when its listed free blocks
cover all of it, and a tail is never listed, so a unit holding one tail is
never given back. The XO_HEAPDBG census on host 2 (notes/xo-4c/t763) showed
class 6 blocks 120 bytes apart (class 7 cut to 6, a 16 B tail per block) and
class 2 blocks 72 apart (class 4 cut to 2, 32 B).

## Decision

`alloc.cut_next(c, d, max)` gives the next donor class after d whose stride is
a multiple of c's, and cut_for walks those donors first. For a 16 byte class
c the strides are 16c + 8, so the exact donors are 3c + 1, 5c + 2, ...
(class 6 takes 19, 32, 45); classes 22 to 64 (352 B to 1 KiB) and 73 to 76
have none. Above 1 KiB the exact donors are 0506's (4, 8, ... after c),
checked by the arithmetic rather than a step. When no exact donor has
magazines, cut_for takes the smallest larger class that has some, as before
(each step 1 up to class 64, 4 above, so 0506's classes are kept), and its
tails are left: that is the reuse the self build's peak needs.

## Consequences

- Variants, residue after idle (host 2, the #763 probe: 16 tasks on 16
  threads, 95 s, 5 runs, mean KiB) and self build max RSS against main
  60db40551e (host 1, `xo bench --ab --rounds=3 self`, ratio and interval):

  | variant | residue | self build peak |
  |---|---|---|
  | main (any donor, tails dropped) | 6995 | 1.000 |
  | exact donors only (8b4d10b821) | 4563 to 4753 | 1.043 (1.018 to 1.048) |
  | exact only for classes 1 to 21 and 65 up, any for 22 to 64 | 4724 | 1.051 (1.03 to 1.052) |
  | exact first, then any (this decision, c9ff9e4fb6) | 5460 | 1.004 (0.988 to 1.017) |
  | no cut (XO_CUT=0) | 4472 | 1 to 2% higher on the Mac |

  Exact first keeps 1535 of exact-only's 2432 KiB (63%) at no measurable
  peak cost; wall time was within noise in every run (the c9ff9e4fb6 run had
  3 of 4 rounds loaded).
- The rest of the residue grows with threads (with exact donors 1 thread
  leaves 68 KiB, 16 threads about 3.3 MB in 40 chunks against 5); task #763
  follows it as a separate change.
- obj_test.xo checks every class's donors are exact and that classes 1 to 21
  keep donors (it found 2696 inexact pairs before this change).

## Alternatives

- Exact donors only (the first form of this decision, gated as
  8b4d10b821): all of the residue gain, but the self build's peak 4.3%
  higher, above the 1 to 2% the lead accepted.
- Exact donors only where a class has some, any donor for 22 to 64: the
  same residue as exact-only and a 5.1% peak, so the peak cost is in classes
  1 to 21 refusing inexact donors.

- Cut the tail into smaller classes (0383's own design): strides are 16k + 8,
  so a tail that is a multiple of 16 always leaves 8 bytes on no list, which
  still pins its unit.
- Put tails on a list the sweep counts: a new list kind in the sweep and the
  age pass, for at most the reuse measured above.
- Turn the cut off (XO_CUT=0): the same residue, and the 1 to 2% peak.
