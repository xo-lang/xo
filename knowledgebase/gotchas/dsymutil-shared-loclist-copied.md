# dsymutil copies a shared location list once per reference

Status: Observed 2026-12-02 (task #299's bisect owner, the fix for 4e51980e9)

## Symptom

TestDebugLoclistsBudget/sep (internal/arm64) failed with
`__debug_loclists is 3460336 bytes, over its 3145728 byte budget`, while
the whole program build (/whole, no dsymutil) stayed at about 3.0 MB.
A bisect from 2026-11-22 found one jump: 4e51980e9 (task #245) took the
separately compiled build's dSYM from 2,133,616 to 3,423,802 bytes.

## Cause

4e51980e9 gave every inlined_subroutine entry of a split inlined call
the callee's variables, and the later entries pointed at the first
entry's location lists (one DW_FORM_loclistx index, several DIEs).
Valid DWARF, and the object file stayed small, but dsymutil links a
dSYM by cloning each DIE's attributes: every reference to a location
list writes its own copy of that list. A call split into many runs got
its variables' whole lists written once per run.

Turning the csave split of the same commit off saved only 76 KB; writing
the variables in the first entry only brought sep back to 2,205,265.

## Fix

Never share a location list between DIEs in a build that goes through
dsymutil. debug.xo now cuts each entry's lists to that entry's range
(cut_locs): the debug record carries an instruction position for each
row and each location entry (dwvars.xo DV_STUB_BASE for fault stubs,
DV_BODY_END, DV_FN_END), so the lists of all runs together are the size
of the one list they replace.

## How to check

`go test ./internal/arm64 -run 'TestDebugLoclistsBudget$' -v` on darwin
prints both sizes; the sep one is the dSYM's. Compare a change's sizes
against its parent with private XO_BACKEND_CACHE_DIR and XO_CACHE_HOME.
