# PUSHQ_RAN was taken on the pusher's word

Status: Observed 2026-12-06 (task #1629)

## Symptom

ds-2 pushed b90f5295f9 with `PUSHQ_RAN=stdfast` while the gate record for
that HEAD ran only precheck, repo, stdstore and stdmods. The push went
through: pushq.sh checked only that PUSHQ_RAN named every required check.

## Cause

`OFFGATE_EXTRA` is a reason, not a step: `OFFGATE_EXTRA=stdfast` was read
as adding the stdfast step, but offload-gate.sh's steps are positional, so
the gate ran without it. pushq.sh then accepted the word PUSHQ_RAN gave.

## Fix

pushq.sh --gated checks each required PUSHQ_RAN word against `pushq-ran`
(the patch id and the steps that passed) in the worktree's git dir, which
gate.sh and offload-gate.sh write when a gate passes; a check run outside
a gate is named with `PUSHQ_RAN_HAND="WORD: JOB OR LOG"`. offload-gate.sh
refuses OFFGATE_EXTRA when no step beyond pushq --needs is named. Test:
scripts/lead/pushq_ran_record_test.sh and offload_gate_test.sh's #1629
cases.
