# TestGoldenTasks runs every task golden at one thread, whatever its env.txt asks

Status: Observed (2026-12-09, task #1894)

## Symptom

file_op_hog (task #1876, env.txt `XO_THREADS=2`) passed TestGolden and the
native goldens, then failed internal/llvm TestGoldenTasks on public CI
(run 48426275189, llvm-4): `XO_THREADS=1`: "deferred work done within
300ms: false". Every run fails there: at one thread the wait is the hogs'
full 3 s (3,002 to 3,021 ms, llvm plain and --race, 15 of 15 each).

## Cause

TestGoldenTasks (internal/llvm/threads_test.go) builds each golden that
uses tasks with ThreadSanitizer and runs it at `XO_THREADS=1`, `2` and the
default, appended after the golden's env.txt, so its own count is
overridden. With one worker tasks run inline and a spawn runs its child
first, so a golden whose bound needs a second worker cannot keep it.

## Fix

List such a golden in `tsanTimingSkips` with why; TestGolden checks it
at its own count. TestTsanThreadPinnedGoldensSkipped fails for a golden
whose env.txt asks for `XO_THREADS` of 2 or more and is not listed.
