# The stdfast gate step skips std tests that need --real

Status: Observed 2026-11-22 (task #739); fixed by task #750.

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

Fixed by task #750 (2026-11-22): stdfast's runs moved to gatelib.sh
`gate_stdfast_tests`, which adds a `--real` run (and runs the
`--check=free,guard` pass with `--real`) whenever the plain run's
summary says it skipped `uses` tests (`gate_stdfast_real`;
`XO_GATE_STDFAST_REAL=0` turns it off). On the Mac the pty module then
reads `stdfast pty --real: ok: 21 passed`. stdproven race's
`usesReal` now matches any `uses` header (it matched only a
parenthesized list naming net, so `uses proc` tests ran without
--real). gatesteps_test.sh and TestRaceRunsRealNet hold both.

Fixed 2026-11-22 (task #752): a change to std/native or std/native/llrt
alone (#739's ptyos.xo) ran no module tests, since `gate_stdfast_mods`
skipped those files. It now maps std/native/NAME.xo to module NAME and an
llrt file X to the modules whose std/NAME.xo or std/native/NAME.xo says
`use native/llrt/X` (ptyos and proc give pty, netconn gives dns and udp).
An llrt file more than 4 modules use (raw, sysio, poll, pool;
`GATE_STDFAST_LLRT_MAX`), the shared runtime (rt*, sys_*, prelude) and a
closure module name none: the tier on main covers those, so prove a
change there with the using modules' `--real` tests by hand.
