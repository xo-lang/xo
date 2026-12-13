# A gate step's named tests skipped with nothing said

Status: Observed (2026-12-13, task #2132), fixed

**Symptom.** An offload gate's arm64 step with `XO_GATE_ARM64_PART=own`
and `XO_GATE_ARM64_OWN` naming four tests (TestSepcompBackgroundBoth,
TestBackendCacheEditIdentity, TestProgramTypeNamedLikeRuntimeHandle,
TestBgChildDumpTree) passed in 9 s, and its GATE-TIME lines showed only
TestProgramTypeNamedLikeRuntimeHandle. Both variables had reached the
host (offload-gate.sh's "from the Mac's environment" line).

**Cause.** Three things, none of them printed:

- offload-gate-remote.sh exports `XO_TEST_SEPCOMP=0` for every gate, and
  internal/arm64's `skipWholeTier` skips the separate compile tests under
  it (TestSepcompBackgroundBoth).
- The own part also passed gate_skip's area `-skip`, and with a branch
  already on origin/main the diff is empty, so every scoped test was
  skipped (TestBackendCacheEditIdentity).
- GATE-TIME keeps only tests of 1 s or more, so a test that ran fast
  (TestBgChildDumpTree) looks like one that never ran.

**Fix.** gate.sh's `arm64_own` runs tests a caller names with no area
skip and with `XO_TEST_SEPCOMP=1`, and every `full` step prints its test
list (scripts/gatelib/test_list.py): counts, each skipped test with its
t.Skip reason, and each named test that never started, the whole list
in `NAME.tests.txt` (scripts/lead/gate_arm64_own_test.sh). To read why a
named test did not run, look for "named but not run" or "skipped:" in
the step's output, not at GATE-TIME.
