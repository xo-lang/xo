# A pointer before a length-named parameter binds as a buffer, not an out value

Status: Observed 2026-12-01 (task #736, decision 0748)

## Symptom

`void bump(_Bool *flag, uint16_t *count)` skipped `bump` with "a pointer
Xo cannot fill: an output parameter or a mutable buffer", while
`uint16_t *hits` in the same place bound as an in-out value.

## Cause

C headers carry no direction, so the binder reads `T *p` followed by an
integer (or a pointer to one) named like a length (`n`, `len`, `count`,
`size`, `cap`, ...) as a buffer and its length (decision 0748 part 2),
not as a pointer to one value. Only a pointer not followed by such a
parameter is in-out.

## Fix

In a header you write, name a single out value something other than a
length word; for a header you cannot change, bind a small C wrapper with
the parameter renamed. A buffer binds as a Bytes result sized by the
length (spec core 4.5).
