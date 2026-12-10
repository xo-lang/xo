# xobuild's last error was an older seed's, not the cause

Status: Observed (2026-12-09, task #1915; fixed by task #1921).

Symptom: `go run ./scripts/xobuild` with `XO_SEED` set ended with a
page of `error XO0702: unknown effect caller` from "the newest earlier
build", and two diagnoses chased that error.

Cause: the seed itself had failed its smoke build first ("undefined
symbol GetConsoleOutputCP": a new static Windows import its PE table
lacked), and xobuild fell back to an older cached build, too old for
the sources. Its error came last in the output, where a reader (or
`tail`) looks.

Fix: the smoke failure's log line says xobuild falls back and that the
next seed's errors may come from its age; when more than one seed
failed, the error's last line is the first failure ("the first failure,
likely the cause"). Read that line first. Test: internal/xotool
TestFirstSeedFailureLast.
