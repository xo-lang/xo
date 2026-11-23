# The stdfast gate step skips std tests that need --real

Status: Observed 2026-11-22 (task #739).

## Symptom

An offload gate for a std/pty change passed with the pty module's tests
not run: host 2 gate x4ptyblk-aff300fe58 printed `stdfast pty: ok: 0
passed, 0 failed, 21 skipped (21 uses clock, proc: run with --real)`.
The same change failed "close ends a read waiting in another task" 3
of 3 when run by hand with `--real` on linux/arm64 host 2.

## Cause

scripts/gate.sh's stdfast step runs `xo test --std-module=M` (lines
1941 and 1951 on 2026-11-22) without `--real`. A test that uses
`os.clock` or `proc` is skipped without `--real`, so std modules built
on them (pty, proc, signal, and others) get no test run in the gate on
Linux. `stdproven race` skipped them too in the same run.

## Fix

Until the step passes `--real` on the pass/fail host, run the module's
tests yourself there with a cross-built xo and say so in the report:
`xo build --target=linux/arm64 -o XO ./compiler/xo`, stage it with
`offload.sh --put`, and run `./xo test --real --count=1
--std-module=M` from a `git archive` of the tree (a host script that
starts with `exec </dev/null`). Proposed tool fix: stdfast adds
`--real` (or a second `--real` run) on the pass/fail host.
