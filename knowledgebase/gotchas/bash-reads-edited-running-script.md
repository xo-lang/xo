# bash reads a running script from the file as it goes

Status: Observed (2026-10-20, 2026-11-10, 2026-12-06)

## Symptom

A long script fails partway with an error its text does not have:
`scripts/release-vs-go.sh: line 430: syntax error near unexpected token
'('` (2026-11-10, an HTTP section that had waited an hour for its host),
or it runs a step twice (2026-10-20, a lead gate script reran a gate).
`bash -n` on the file passes.

## Cause

bash does not read a script whole before it runs: it reads and runs it a
command at a time, keeping a byte offset into the file. An edit to the
file while the script runs (here a `git commit --amend` in the worktree
the script came from, which rewrote scripts/release-vs-go.sh with lines
added above the running part) leaves that offset in the middle of a
different line, so bash reads a fragment as the next command. The
script's own long waits (a host's lock, a load wait) make the window wide.

## Fix

Never edit, amend, check out or rebase a file a running script is
reading, including a script started from a worktree you keep working in.
Copy the script to a new name and edit the copy (the lead's rule for its
own scripts), or work in a second worktree until the run ends. To rerun
after it happened: the file on disk is right; start it again.

## Installing or editing a script that may be running (2026-12-06, #1631)

An in-place write keeps the file's inode, so a running bash sees the new
bytes: python's `open(p, "w").write(...)`, `sed -i`, `cat >`, `cp NEW
OLD` and an editor's save all do this. On 2026-12-06 at 4:57pm
xo-lang-2 added a lock to xo-publish-tools/publish.sh with a python
rewrite (same inode 601831227) while the scheduled mirrorsync's prepare
(pid 40021) was running it; when prepare's function returned, bash read
on from byte 20325 of the new file ("ult DEST.lock)...", command not
found) and then the new dispatch, which ran prepare a second time. No
bad push could follow (push --auto checks the summary), but the run was
wasted, and it was not ours to stop.

Install or edit a script that anything may be running (a lead tool, a
schedule job, xo-publish-tools, a host script) as a new file moved into
place: `cp OLD OLD.tmp`, edit OLD.tmp, `bash -n OLD.tmp`, then `mv -f
OLD.tmp OLD`. The rename gives the path a new inode; a running bash keeps
reading the old one to its end, and the next start reads the new file.
scripts/lead/install.sh already installs this way (`.NAME.sh.tmp`, then
`mv -f`); a hand edit of an untracked tool must too. Check first:
`lsof FILE` (or `ps -axo pid,command | grep -F FILE`, reading only, never
signalling) shows a running reader.
