# xo test --race reported a race inside std/http's in memory server

Status: Observed (2026-12-26, TestGoldenRace/test_shutdown on a loaded Mac)

Symptom: `xo test --race` now and then reported a data race in std/http
itself: a read in `send_mem` (http.xo) against a "previous write" in
`serve_mem`, the router's heap block. The program had no race. With
`--backend=arm64`, 10 of 100 runs of test_shutdown, 20 at a time.

Cause: a request to an in memory listener gets the router through the
listener's record (`llrt/twrun.xo` mem_serve, mem_begin), under the test
world's lock. That lock is the runtime's, which ThreadSanitizer does not
see, and nothing told it of the hand off. Most runs hid this: the client
had synchronized with the server in some other way first.

Fix: mem_serve releases the listener's record and mem_begin acquires it;
mem_end releases it and mem_drain acquires it, so what a handler did comes
before the end of serve. Golden `test_serve_race` reported it in every run
before the fix.

The same gap was in the rest of the test world (found 2026-12-26 by running
every std test module and test golden under `--race`): the MemFs state
(`memfs_load` against `memfs_store`), its file locks (`memlock_*`), a
FakeNet handler set by one task and used by another, and `requests()` read
while requests arrive. testworld.xo's lock_at and unlock_at, and testing.xo's
memlock_in and memlock_out, now acquire and release the lock's word; a wait
that gives the lock up needs the pair around it too. Goldens
`test_world_race` and `test_fs_files` (8 of 8 runs reported before).

How to avoid: a runtime lock orders nothing for ThreadSanitizer. A value
that one task gives another through a runtime record needs
`sanhook.release` and `sanhook.acquire` on it (also
[race-runtime-records-false-reports.md](race-runtime-records-false-reports.md)).

To repeat a TestGoldenRace failure by hand, use its settings:
`--backend=arm64` and `XO_RACE_RUNTIME` set to clang's
libclang_rt.tsan_osx_dynamic.dylib. 2,700 runs without them passed and
said nothing about it.
