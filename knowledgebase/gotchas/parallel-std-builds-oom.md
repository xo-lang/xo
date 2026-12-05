# The arm64 suite's parallel std builds ran out of memory

Status: Observed (2026-11-06)

## Symptom

`go test ./internal/arm64` (full) on linux/arm64 host 2 failed tests of
the separate compilation and std record paths (TestSepcompStdxKeepsFrontCache,
TestStdRecordIdentity, TestStdTreesRebuild, TestStdRecordBindRetry,
TestSepcompDefault, TestTracebackSeparate sep=true) with `xo dev
stdcache: exit status 1` or `cache std ... failed (xo dev stdobj exit
137)`. Each passed run alone, and which ones failed changed from run to
run (main failed TestSepcompBackgroundBoth and
TestFirstEditAfterColdParts the same day).

## Cause

Exit 137 is SIGKILL: the container's memory cgroup (memory.max 22 GB)
reached its limit while the suite ran (memory.current 21.96 GB,
memory.events oom_kill rose by 5 in a run of main fdd0628a3 that
failed 5 such tests). About twenty parallel tests each
start `xo dev stdcache`, whose `xo dev stdobj` child compiles std
(1.39 GB peak each, cold, linux/arm64), beside the package's other builds, and nothing
limited how many ran at once. dmesg is not readable in the container;
/sys/fs/cgroup/memory.events is.

## Fix

stdslot_test.go's stdRun runs each explicit std build in one of a few
slots (half the memory limit over one build's peak; XO_TEST_STD_BUILDS
sets it). Background std builds a build starts itself
(XO_SEPCOMP_BG) are not counted. To check for an OOM kill on a Linux
host, read memory.events' oom_kill before and after a run.

## Again, 2026-12-05 (task #1532): the per-build figure went stale

The 0.59.0 ctier (62f08160ca, host 4, 54 GB) lost TestStdRecordJsonDefaults
and TestStdRecordJsonVia to `xo dev stdobj exit 137`. Nothing grew across
the failing window (stdobj alone: 3.33 GB at the last pass aa57895fd1,
3.32 GB at 62f08160ca, 2.92 GB at 55a9faf99e), but stdBuildPeak still held
the 2026-11-06 figure: 3 GiB a build for two compiles of 1.4 GB. A
`stdcache --conc=0` now peaks at 5.4 GB on linux/arm64 (two compiles of
2.7 to 2.9 GB at once; 3.3 GB each at 62f08160ca) and one compile at 3.3
GB on the Mac, so host 4's nine slots wanted about 59 GB. stdBuildPeak is
8 GiB now, and TestStdRecordJsonDefaults checks its one compile's peak
(wait4's rusage) against half of it (stdPeakCheck), so the next growth
fails that test with the figure instead of a kill.
