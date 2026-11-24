# The owner's evaluation scripts use darwin-only tools

Status: Observed (2026-11-24, task #875).

**Symptom.** Stages 30 and 31 of the owner's evaluation, copied into
test/release-eval, would fail on a Linux offload host before checking
anything: `/usr/bin/time: invalid option -- 'l'` and `xxd: command not
found`. Each stage also put `~/.local/xo/current/bin` first on PATH, so
on a host with an installed release it would test that release, not the
candidate.

**Cause.** The owner wrote and ran the stages on macOS: BSD `time -l`
prints "maximum resident set size" in bytes, GNU time has no `-l`, and
host 2's Debian image has no xxd (vim's).

**Fix.** The stages call `rtime` and `unhex` from test/release-eval/lib.sh
(GNU time's `%e` and `%M` turned into BSD's two lines; perl's `pack`).
The installed xo's directory is appended to PATH, after the runner's xo.
When adding the next round's stages, check them on host 2 with
`scripts/release-eval.sh NN` before the release that needs them.
