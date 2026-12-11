# A host that sleeps mid-run returns a passing stress row with less work

Observed 2026-12-11 (task #1955, xo-lang-2; lead xw messages #229, #231).

## Symptom

`stdproven stress` on linux/arm64 host 2 (a laptop) came back `result:
pass` with all four 30 minute runs, 0 identities broken and memory flat,
although the host's battery ran out near 12:40am and the agent's ssh
dropped ("Host is down", "Broken pipe"). The row looked complete. Its
work counts were not: otp's arm64 run 2 did 68,504,360 keys against run
1's 105,416,825 (65%), while the two llvm runs, after the host was back,
agreed within 0.4% (60,349,964 and 60,577,651).

## Cause

The laptop slept rather than powered off (it came back with 39 days of
uptime). A stress run measures 30 minutes of wall clock, so a run paused
by sleep still ends on time and passes, with a third less work done, and
its memory marks (minutes 15 to 17, the last 3 minutes) may straddle the
pause. Nothing in the row says the host slept.

## Fix

- After a host outage, compare each run's work count (keys, operations)
  with the same backend's other run and with the module's previous row
  (`git show HEAD:std/evidence/MODULE/stress.md`); a clearly short run
  means rerunning the row on another host, not keeping it.
- Task #1964: stdproven's stress row flags a run whose work count is far
  below the same backend's other runs or the previous row's.
