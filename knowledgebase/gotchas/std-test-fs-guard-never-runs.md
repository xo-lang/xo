# A std test guarded on the real file system passes without running

Status: Observed (2026-12-10, task #1883)

## Symptom

An llrt test that maps or reads a real file behind a guard such as
`if (l == 1 || l == 2) && !twflags.fake(1) && sysio.can_map() { ... }`
reported "passed" under `xo test --real --std-module` while its body never
ran. heapos' mapped_obj test had passed this way since it was written;
once it ran it failed (its obj_of helper is the object only for a view at
offset 0, and a mapped file's view is not). Two new header slot tests
passed vacuously for a day the same way.

## Cause

The test world fakes the file system for any test that does not declare
`uses fs`, even under `--real`. The runtime calls these tests make
(twflags.fake, sysio.layer, sysio.can_map, sysio.fs_*) carry no fs effect
the checker could see, so nothing asks for the declaration: the guard is
false and the test passes empty.

## Fix

Declare `uses fs` on such a test. internal/repotest
TestStdTestFsGuardsDeclareFs fails for a std test that calls one of them
without it. To check a guarded test really runs, put a failing `expect`
inside its guard once and see it fail.
