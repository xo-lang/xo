# A script's executable bit dropped in a commit

Status: Observed (2026-12-07)

**Symptom.** `heavy.sh NAME scripts/seed-cut.sh ...` failed "permission
denied" during a seed cut; `bash scripts/seed-cut.sh` still worked.

**Cause.** afed777f6b (task #1654) rewrote scripts/seed-cut.sh and
committed it as 100644 (the file had been 100755). A rewrite through a
tool that writes a new file (a Python rewrite, a copy from a scratch
path) loses the mode, and `git add` records what is on disk.

**Fix.** `git update-index --chmod=+x scripts/seed-cut.sh` (restored by
the commit that added this file). `internal/repotest`
TestDirectScriptsExecutable now fails when a scripts/*.sh that a doc,
script or workflow runs directly (as a command, not through bash, sh or
`.`) is tracked 100644. After rewriting a script, check `git diff
--summary` for `mode change 100755 => 100644`.
