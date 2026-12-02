# A schedule job's xw task add is refused under the tools token

Status: Observed 2026-12-01 (task #1113, alert #349071).

## Symptom

fuzzrot's first scheduled runs found amqp failing at seed 321 and archive
at seed 202, and no bug task appeared: the log said `SCHED-TRAP: fuzzrot:
xw task add failed`. Separately, the archive failure itself was false:
`xo test: --std-module=archive is ambiguous: native/archive or std/archive`,
with no case run.

## Cause

1. xw schedule jobs run with the schedule's tools token, which only
   records events; `xw task add` under it fails with "the tools token only
   records events". leadduty.sh already called `XW_AS=lead "$XW" ...`;
   fuzzrot.sh and racelong.sh did not.
2. stdproven passed a bare module name to `xo test --std-module`. A module
   with tests both beside `std/NAME.xo` and in `std/native/NAME*` (archive)
   is ambiguous to xo test.

## Fix

- fuzzrot.sh and racelong.sh file their bug tasks with `XW_AS=lead`; their
  tests' stub xw refuses a task add without it, as the real token does.
- stdproven's `stdModuleArg` qualifies the module as `std/NAME` (when
  `std/NAME_test.xo` exists) or `native/NAME`;
  `TestHarnessModulesQualified` checks every harness.

A new schedule script that files tasks or decisions calls xw as
`XW_AS=lead`, and its test stub refuses the call otherwise.
