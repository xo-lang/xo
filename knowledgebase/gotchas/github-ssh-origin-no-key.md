# A GitHub SSH origin fails on the Mac: it has no GitHub SSH key

Status: Observed 2026-11-30 (task #1069, from #1056 row 37).

## Symptom

`scripts/lead/docs-check.sh` and `scripts/browser-memory.sh` never ran on
the Mac: `git fetch origin` in the website checkout stopped with
`git@github.com: Permission denied (publickey)`.

## Cause

The website checkout (and the new llm checkout) have an SSH origin
(`git@github.com:ORG/REPO.git`), but the Mac has no GitHub SSH key. The
xo checkouts use https with a credential helper, which answers for every
repository on the account.

## Fix

Both scripts fetch through `fetch_origin DIR`: a `git@github.com:` or
`ssh://git@github.com/` origin is fetched from the same repository over
https into `refs/remotes/origin/*`, and the checkout's origin URL is left
as it was. Tests: `scripts/lead/docs_check_beat_test.sh` and
`scripts/lead/browser_memory_test.sh` (ssh case, with `GIT_SSH_COMMAND=false`
and an `insteadOf` mapping of the https URL to a local repository). A new
script that fetches a GitHub repository does the same, or the checkout's
remote is set to https (`git remote set-url origin https://github.com/ORG/REPO.git`).
Adding an SSH key is the owner's call, never an agent's.
