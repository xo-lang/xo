# An ADR status flip in decisions/README.md doubles its line on a rebase

Status: Observed (2026-11-07, decisions 0545, 0547, 0551 and 0552).

## Symptom

After a rebase (pushq's, or `git rebase`), knowledgebase/decisions/README.md
holds the same ADR twice, once Proposed and once Accepted, and
TestDecisionNumbersUnique fails in pushq's fast checks ("is linked 2
times in decisions/README.md, want 1"). The other side's flip of a
neighbouring line can come back doubled too.

## Cause

.gitattributes merges the knowledgebase READMEs with `merge=union`, so
appended lines never conflict. A line changed on both sides (Proposed to
Accepted on one, an untouched or other edit on the other) is not an
append: union keeps both versions.

## Fix

After any rebase of a change that edits an existing README line (a
status flip), check `grep -c NNNN- knowledgebase/decisions/README.md` for
the ADRs near it and keep the line main has plus your own change, then
amend. Running TestDecisionNumbersUnique before pushq catches it.

Repaired automatically since 2026-11-07 (Xo Lang 1 hit it again on
0554): pushq passes the README at the push's merge base to adr-dedup.py,
which keeps, of a decision's two lines, the one that differs from the
base (the side that changed it). Two lines that both changed still stop
the push for a hand fix.

Observed again 2026-11-23 (Xo Lang 1, 0757 in 6d2e365d81 and 0758 in
5792bbe466): both status flips reached main with the stub line still
beside the Accepted one, so main failed TestDecisionNumbersUnique until
a93cff8d41's follow-up removed them. After a status flip push, check
`git show origin/main:knowledgebase/decisions/README.md | grep -c NNNN-`
is 1.

Why pushq's repair missed it (task #815, 2026-11-24): adr-dedup.py only
matched `- [NNNN](...)` links, but most of the README (525 of 744 lines)
links `- [NNNN-slug.md](...)`, so a doubled slug-form line was never seen
and the push went through. adr-dedup.py now matches both forms;
adr-dedup_test.sh replays 0757's and 0758's lines from 5792bbe466 (4 FAIL
with the old pattern).
