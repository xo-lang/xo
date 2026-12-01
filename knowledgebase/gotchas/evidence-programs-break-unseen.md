# Evidence programs break unseen between evidence runs

Status: Observed (2026-12-01, task #1072)

## Symptom

A stress run of a module whose evidence passed weeks ago fails before it
starts: `xo build` of `std/evidence/MOD/stress` reports XO0306 (a match on
a `pub open enum` with no `_` arm) or XO0401 (a tuple row of the wrong
arity), or the program reports a mismatch on a row whose wanted output
std changed on purpose.

## Cause

The std/evidence programs are not std modules and have no tests of their
own, so no gate built them. Three landed changes broke them unseen:
decision 0649 (an open enum matched outside std needs a `_` arm; the jpeg
and png stress programs), f2c5573a5f (a scripted error-text edit rewrote
four 4-field yaml NODE_CASES rows as 2-field decode rows) and fa7b33ffe8
(`yaml.to_json` escapes `>` as `>`, so a wanted row changed).

## Fix

`TestEvidenceProgramsBuild` (scripts/stdproven) builds every program with
a main.xo under std/evidence, about 30 s. A std change that changes output
on purpose should still grep std/evidence for the old text, since only a
run catches a wanted value.
