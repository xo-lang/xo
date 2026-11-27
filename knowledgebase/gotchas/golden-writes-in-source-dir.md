# A golden program that writes files by fixed names races with itself

Status: Observed 2026-11-27 (lead, alert #217574).

Symptom: the 06:05 main check failed TestWarmBuildSequence on
native_sqlite_file with `disk I/O error (SQLSTATE
SQLITE_IOERR_DELETE_NOENT)`; it passed alone. Two `.db` files were tracked
in its golden directory (since 49ff4003b4).

Cause: golden binaries run with their source directory as the working
directory (internal/llvm runBinary, internal/arm64 TestGoldenRun and
TestWarmBuildSequence), and packages run in parallel, so the same program
can run twice at once in one directory. A program that creates files by
fixed relative names shares them with the other run: one removed the
other's journal. An interrupted run leaves its files behind, where `git add
-A` picks them up.

Fix: a golden that writes files makes its own directory with
`create_temp_dir(cwd, ".", "PREFIX-")` and removes it in a `defer`
(native_sqlite_file, create_temp_dir). Test: internal/arm64
TestGoldenFilesNotShared runs 6 copies at once 3 times.
