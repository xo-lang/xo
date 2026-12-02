# An installed lead script finds nothing beside it

Observed 2026-12-02 (Xo Lang 2, task #1120). Status: Observed.

**Symptom.** The first scheduled freebsdsched run (xw alert #351390)
ended "freebsd/arm64 at bf9ec76a0: rc 127 in 7 s" and the same for
amd64: no golden ran, and no line said why.

**Cause.** The script ran `$here/freebsd-tier.sh`, where `$here` is its
own directory. In the checkout that is scripts/lead, where the tier and
its freebsd-vm-remote.sh sit; installed, it is ~/xo-lead/agents, where
install.sh copies only the scripts on its list. freebsdsched_test.sh ran
the checkout copy and passed it the tier by a variable, so it never saw
the installed layout.

**Fix.** A scheduled script that runs a rev takes its helpers from the
worktree at that rev (freebsdsched.sh: `$wt/scripts/lead/freebsd-tier.sh`),
which also tests the helpers as of that rev, and traps with a message
when one is missing. Its test runs a copy placed as install.sh places it,
with no helper variables.
