# 0788: Map tables rebuilt past 5/8 full, not 3/4 (amends 0552)

Status: Accepted (the owner, 2026-12-06, xw ask #737: form B, the size
gated one; implemented by xo-lang-1, task #1581). Amends
[0552](0552-map-slot-hash-tags.md).

## Context

A Map's slot table (decision 0552: linear probing, each slot the key's
low 31 hash bits beside the entry index) is rebuilt when a put would
take it past 3/4 full, into a table of at least twice the live count.
The load factor a table runs at therefore swings between about 3/8 and
3/4 as a map grows.

xo-lang-2's scaling run (#874, 2026-12-05) found Xo's per-key time
growing 3.3x from 250k to 25M Str keys against Go's 1.6x. Task #1581's
probes on linux/arm64 host 1 (t1581 findings, ns per key, insert / get
in insertion order / get shuffled):

| keys | Xo (main 7739e399aa) | Go |
|---|---|---|
| 250k | 50 / 11 / 52 | 73 / 19 / 43 |
| 2.5M | 71 / 29 / 105 | 124 / 41 / 90 |
| 16M | 97 / 31 / 102 | 161 / 46 / 97 |
| 25M | 106 / 58 / 126 | 188 / 49 / 101 |

16M and 25M keys share one 2^25 slot table, at load 0.48 and 0.745:
lookups in insertion order take 31 and 58 ns. The lookup cost at large
sizes follows the load factor (longer clusters, more probes past the
cache line), not the key count.

Already landed for #1581: a rebuild with no removed entry keeps its
lists and builds only the table (2493bd631c; peak RSS 250k -15%, 2.5M
-9.5%, 25M -1.8%, no time change). The measurements below are against
that change (a8c8c47106 before its rebase).

## Decision

Rebuild a Map's table when a put would take it past 5/8 full, not 3/4
(compiler/ssa map.xo and mapcore.xo: the put's and rebuild's room tests
compare `count * 8` with `slots * 5`), in one of two forms:

- A, every table: the load factor swings between about 5/16 and 5/8;
- B, size gated: 5/8 only for tables of 2^22 (4,194,304) slots and up,
  3/4 below (`map_load_num`: 6 or 5 eighths); a table under 2^22 slots
  is built exactly as today.

The owner chose B (2026-12-06): the same gain at the sizes where the
cost is, and no change for the maps almost every program has. Form A
is not taken.

## Measurements

linux/arm64 host 1, `xo bench --ab` (B/A wall, 90% interval, verdict;
5 rounds), A the kept-lists change, peak RSS from /usr/bin/time; a
Map[Str, Int] of n keys put from empty then each got (ms N 1), and the
same with every third key removed before the gets (maplarge rN):

| case | 5/8 every table | 5/8 from 2^22 slots |
|---|---|---|
| 250k | 0.922, too short | 1.038, too short |
| 2.5M | 0.924 (0.814 to 1.12), within noise | 0.925 (0.848 to 1.015), within noise |
| 25M | 0.795 (0.767 to 0.796), better | 0.805 (0.693 to 0.864), better |
| 250k, removes | 1.023, too short | 1.023, too short |
| 2.5M, removes | 1.011 (1.003 to 1.022), worse | 0.997 (0.99 to 1.012), within noise |
| 25M, removes | 0.643 (0.637 to 0.656), better | 0.658 (0.646 to 0.666), better |

Peak RSS, kB (the kept-lists change, then each form):

| case | 3/4 | 5/8 every table | 5/8 from 2^22 |
|---|---|---|---|
| 250k | 49,436 | 49,568 | 49,376 |
| 2.5M | 402,536 | 399,088 | 402,536 |
| 25M | 3,851,700 | 4,359,828 (+13%) | 4,353,076 (+13%) |
| 250k, removes | 42,428 | 42,300 | 42,428 |
| 2.5M, removes | 346,028 | 339,320 | 346,028 |
| 25M, removes | 3,245,188 | 3,717,860 (+15%) | 3,687,184 (+14%) |

At 25M, per key (ns, insert / get in order / get shuffled): 3/4 107 /
60 / 131, 5/8 from 2^22 88 / 29 / 108. In the removes case at 25M the
gets of removed keys took 4,162,510 us under 3/4 and 1,193,092 us under
5/8 from 2^22.

The compiler's self build (`xo bench --ab` of a cold build of
compiler/xo by each side's stage 2, 5 rounds): 5/8 from 2^22 slots wall
1.002 (0.788 to 1.31), cpu 1.002 (0.926 to 1.06), within noise. 5/8
every table: wall 1.041 (0.836 to 1.279), cpu 0.989 (0.947 to 1.032),
too few rounds (2 of 5 usable; the first run printed no result), so
not resolved. Single self builds on host 1 do not
resolve 15%: main against a copy of itself ranged 39.7 to 53.0 s.

## Consequences

- A map of 25M entries looks up about 20% faster with no removes and
  about 35% faster when a third were removed, for 13 to 15% more peak
  memory (it reaches the next, twice as large, slot table sooner).
- B leaves every table under 2^22 slots as today: no change in speed
  or memory for maps under about 3M entries.
- One more compare in the put's room test (B: the table size against a
  constant, then 5 or 6 eighths); no change to the slot layout, the
  hash or the probe.

## Alternatives

- 3/4, unchanged: Xo stays faster than Go to 2.5M keys, equal at 25M
  shuffled, slower in insertion order at 25M (58 vs 49 ns).
- Group probing (4 slots, tag compare, ctz; prototyped behind
  XO_PASSES=+map_group, branch l1581g 353e497b2c): 25M `--ab` 1.132,
  worse at every size (more instructions per lookup leave fewer lookups
  in flight). Parked.
- NEON tag match: parked until a vector lowering exists for other
  reasons (the lead, 2026-12-06).
- A dead-slot mark on remove (l1581 80e79d46cf): the pass mixing hits
  and misses about 2.5x slower; dropped.
