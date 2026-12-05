# A reader that stops early fails a pipeline under pipefail

Status: Observed (2026-12-05, task #1510).

## Symptom

pushq's stdcoverage check did not run on fdbc30f8f1, which added four
public std/ui functions with no corpus caller; the next push touching
std/ui was refused for them. No log, no note: the check's condition was
simply false.

## Cause

`gate_adds_pub_std` piped `git diff` into an awk that ran `exit` at the
first `pub` line. pushq runs under `set -o pipefail`: once awk exits, git
writes into a closed pipe, dies of SIGPIPE (rc 141), and the pipeline
fails although awk found a match. It is a race on the diff's size and
timing: 4 of 5 runs on fdbc30f8f1's 26 KB diff failed. `grep -q` after a
producer that can fill the pipe has the same race.

## Fix

A reader after a pipe reads to the end: awk sets a flag instead of
`exit`, and `grep -c PATTERN >/dev/null` replaces `grep -q` (gatelib.sh,
#1510). scripts/lead/gatelib_test.sh runs gate_adds_pub_std 8 times under
pipefail on a large diff and lints gatelib.sh for an early reader after a
pipe (echo, printf, ls and here-strings are exempt: they write all at
once).

## Two more ways the same check read false (2026-12-05, #1510)

- macOS awk stops with rc 2 ("towc: multibyte conversion failure") at a
  byte that is not UTF-8 in its input. b2a4a2479e's diff had `\xff` in a
  csv test, so gate_adds_pub_std failed whatever the diff added. An awk
  over a git diff runs under `LC_ALL=C`.
- The check keyed on a literal `pub `, but an interface file (std/M.xo of
  a module not listed in std/merged.txt) makes every top-level `fn`
  public. It now counts those too.
