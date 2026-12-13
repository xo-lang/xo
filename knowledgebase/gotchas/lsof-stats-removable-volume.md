# lsof asks for removable-volume access on the Mac

Status: Observed 2026-12-13 (task #2138).

**Symptom.** macOS asked the owner several times a day: '"xw" would like
to access files on a removable volume', with an external SSD mounted under
/Volumes. Nothing in xw named the drive.

**Cause.** lsof without `-b` stat()s every mount point at startup, even
when `-p` and `-d` narrow what it lists, so it touches the external drive.
TCC asks on behalf of the responsible process: xw for its own lsof calls
and for the jobs its runner starts (hangcheck.sh). bin/xw is ad-hoc
signed, so its designated requirement is its cdhash, and each rebuild
looks like a new app: an answer never sticks.

**Fix.** Every lsof call passes `-b -w` (`-b` skips the kernel stats, `-w`
drops the warnings `-b` brings). internal/repotest TestLsofSkipsMounts
fails on a call in scripts/ or internal/xotool without `-b`; xw's
test/install_test.sh does the same for its `lsof_argv` helper. bin/xw
stays ad-hoc signed (owner, 2026-12-13, xw ask #872 closed: no signing),
so an Allow or Don't Allow does not survive an install; with `-b`
nothing asks.
