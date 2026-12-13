# Front end cache replay: unwinding checks kept the recorder's closure names

Status: Observed (2026-12-13), fixed (tasks #1992, #2080).

## Symptom

`internal/arm64 TestFrontCacheAcrossPrograms` failed now and then on GitHub's arm64 runners (run 49076476652:
4 of 20 copies, all native_sql): native_sql built through the shared cache differed from its cache-off build
in `sql.date_time` alone (3812 bytes warm, 3796 cold), in its landing pad chain. Each failing build was
deterministic; self replays, serial pairs, speculation and verify builds all gave the cold bytes.

## Cause

A closure is named `NAME.fnN` with N from the builder's count, so `sql.date_time`'s closures are fn16 and fn17
when sql_conv records the body's entry and fn10 and fn11 in native_sql. fe_replay decoded the entry's unwinding
checks and renamed their callees before the closure events had added the body's closures to `renames`, so a
check kept `sql.date_time.fn16`, which names no function in native_sql. prune_unwind took that callee for one that
cannot fault and dropped the landing after the call; the pads moved and chain_pads chained them otherwise.
Which program's entry native_sql read depended on who wrote it last into the shared cache (four versions among the
27 programs that use std/sql), hence the flake. Beyond the bytes, a dropped landing skips its cleanup when the
closure faults, and a stale name that names another closure takes that closure's fault bit.

verify did not see it: it lowers fresh, and `fe_same_numbered` numbers the checks with the body's closures
(fe-cache-verify-check-closure-names.md), so an entry from another program compares equal.

## Fix

fe_replay renames each check's callee at the commit, with the complete map. Test:
`internal/arm64 TestFrontCacheReplayRenamesCheckCallees` (sql_conv, then native_sql into one cache, against
native_sql cache-off). How it was found: compare the entries each program stores under one key in its own cache
(a key with two contents across programs), then build one program into a copy of another's cache.
