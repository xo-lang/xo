# Mutex.with copies a large Bytes on every call when the closure can fail or wait

Status: Observed 2026-12-12 (task #2102; visor's 64 MiB UEFI flash under
`Mutex[MachineBus]`, about 1,500 writes a second at 94% CPU).

## Symptom

Small writes (`put`, `put_le`, an index store, a push) to a large Bytes,
List or Map inside `m.with(fn(var st) { ... })` cost as much as copying the
whole collection, on every call. 4000 calls of one `put_le` on a 1 MiB
Bytes field, darwin/arm64:

| closure | time |
|---|---|
| writes only | 0.00 s |
| can return `Err` | 0.34 s |
| does a blocking `ch.send` inside | 0.49 s |

## Cause

Core 5.4: a `with` closure that returns `Err`, or whose task is canceled at
a wait inside it (a channel send or receive, a sleep, an await, another
lock), leaves the protected value unchanged. The closure keeps the value it
was given to hand back (compiler/ssa pack_orig, decision 0482), so the
value stays shared for the whole call and the first in-place write copies
the collection. A fault no longer needs the copy (it poisons, 0482), and a
closure that can neither fail nor wait writes in place.

## Fix

`xo vet --cost` notes it as `XO0930`. Do the waits and the work that can
fail outside `with`, and keep the closure free of `Err` (return the outcome
as the closure's value and apply `?` after it, as for XO0540):

```
m.with(fn(var d) { d.mem.put_le(off, v, 4) })
ch.send(off)
```

Partitioning the buffer (visor's 4 KiB pages in a Map) caps each copy but
keeps paying it.
