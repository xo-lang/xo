# A gate of a stacked branch does not cover it after the rebase

Status: Observed (2026-12-11, task #2005)

## Symptom

A branch stacked on another unpushed commit (#2005 on #2007's) passed its
gate. After the lower commit landed and the branch was rebased onto
origin/main, `pushq.sh --gated` refused: "PUSHQ_RAN names wasm selfbuild
seedbuild targetbr, but no passing gate is recorded for this change (patch
id ...)". A second gate with the old step list was refused too:
"steps beyond pushq --needs: stdfast".

## Cause

A gate records the patch id of the worktree's whole change against
origin/main. Stacked, that change was both commits; rebased, it is the upper
commit alone, a new patch id with no gate. The rebase also changed what
`pushq --needs` asks for (the lower commit's std test change had brought in
`stdfast`), and offload-gate refuses steps beyond the needs.

## Fix

Gate a stacked branch after the commit under it has landed and the branch
is rebased, or gate it again then. Read `pushq.sh WORKTREE --needs` again
after the rebase and gate exactly those steps.
