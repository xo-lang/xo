# 0823: List.truncate and List.clear keep the list's capacity

Status: Accepted (owner, 2026-12-14, xw decision #901: the names and
receivers). Built by xo-lang-1 (task #2259).

## Context

A `List[T]` could grow (`push`) and shrink by one (`pop`), but had no way
to shorten itself to n elements or empty itself while keeping its array.
Go writes `s = s[:0]` or `s = s[:n]`; Rust has `Vec::truncate` and
`Vec::clear`. Xo code wrote `xs = []`, which drops the array, so the next
pushes allocate and grow it again from the minimum. ds-3's std/term row on
linux/amd64 (task #2254) found the line editor's output buffer did this on
every flush: `take_out` copied the bytes, then `s.out = []`, about 8.5% of
the row inclusive; a `BytesBuilder` in its place measured 2.6% worse.

## Decision

Two prelude methods on a var List:

- `xs.truncate(n)` keeps the first n elements and the array (capacity
  stays unobservable, decision 0170). n at or above `len()` changes
  nothing; n below 0 is a fault (`truncate(-1) of a List: the length must
  be 0 or more`), as Go's `s[:n]` panics.
- `xs.clear()` is `xs.truncate(0)`.

A list another binding shares is copied first (copy on write, as `push`
and `pop`), so the other holder keeps its elements.

Implementation: on the native backends, for an element type holding no
counted memory, the call is one new SSA op, `list.trunc(l, n)` (an update
like `list.set`: copy on write before it, the list returned), which
stores the smaller of n and the length; the n below 0 check is the native
prelude's `list_trunc_n`. Elsewhere (wasm, and elements holding counted
memory, each of which must be released) the native prelude's
`list_truncate` and `list_clear` pop past n.

## Consequences

- std/term's flush can keep its buffer (`s.out.clear()` after the copy).
- A new update op: the passes that list `list.set` and `list.push` as
  updates name `list.trunc` too (rc, uniqvar, llvm noalias, arm64 inlsum
  and fieldlicm).
- O(1) for scalar elements on native backends; O(removed elements) for
  counted ones, which must each be released anyway.

## Alternatives

- `xs = xs.slice(0, n)` or a view: a view shares the array, so pushes
  after it would copy (copy on write), the cost this removes.
- `List.reset()` or `truncate` alone: Rust and Go readers expect `clear`;
  the owner chose both names (#901).
- A `BytesBuilder` for the case: measured 2.6% worse in std/term (#2254),
  and the gap is general to every List.
