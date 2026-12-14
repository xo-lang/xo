# `git ls-files -- DIR ':(exclude)*.md'` listed nothing

Status: Observed (2026-12-14, task #2204; ds-1, confirmed by the lead on git 2.54.0)

Symptom: scripts/stdproven moduleFiles left every evidence program out
of the landing-commit comparison: `git ls-files -- std/evidence/log
':(exclude)*.md'` printed nothing, where std/evidence/log holds 5 files
that are not .md.

Cause: with git 2.54.0 (Apple Git-157) an exclude pathspec that is not
below the include empties `git ls-files -- DIR`: `:(exclude)*.md`,
`:!*.md`, `:(exclude,glob)**/*.md` and even `:(exclude)std/nothing` gave
0 files, while `:(exclude)std/evidence/nothing` and
`:(exclude)std/evidence/log/*.md` gave the right lists. With `.` as the
include (gatelib.sh's gate-base `git log -- . ':(exclude)*.md' ...`) the
list is right (17345 of 21632 files, 4287 .md), and the `git status
--porcelain -- std ':(exclude)std/evidence' compiler` dirty checks in
stdproven report a std edit and leave std/evidence out (checked in a
scratch repository).

Fix: name the exclude below its include: `:(exclude)DIR/*.md` (in a
pathspec `*` also matches `/`, so nested .md files go too). stdproven
evidenceFiles does; TestEvidenceFiles fails on the old pathspec (an
empty list) and passes on the new one.
