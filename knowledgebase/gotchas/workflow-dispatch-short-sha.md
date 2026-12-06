# A short SHA in full.yml's sha input fails every job

Status: Observed (2026-12-06, run 47613419903 on xo-lang/xo).

Symptom: a full.yml run dispatched with `-f sha=0171c7bb9b` failed in all
11 unit jobs within 2 minutes: "A branch or tag with the name
'0171c7bb9b' could not be found".

Cause: actions/checkout's `ref` treats anything other than a full
40-character SHA as a branch or tag name. A short SHA is not resolved.

Fix: pass the full SHA (`git rev-parse`, or the `sha` field of `gh api
repos/xo-lang/xo/commits/...`). Since task #1563 (2026-12-06) full.yml's
`check` job refuses a sha input that is not empty or 40 lowercase hex
characters, before any unit job starts. mirrorsync.sh refuses to push or
dispatch when publish.sh's summary names a short main. Tests:
TestFullYmlShaCheck (internal/repotest) and mirrorsync_test.sh's "short
main sha" case.
