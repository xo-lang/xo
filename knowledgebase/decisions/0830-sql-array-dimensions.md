# 0830: Postgres arrays keep their dimensions and lower bounds (std/sql)

Status: Accepted 2026-12-16 (owner, xw decision #934; ds-1, task #2356).
Supersedes 0679 in its array representation (0679's other typed
readers stay as accepted).

## Context

Decision 0679 recorded `SqlValue.Array(items: List[SqlValue])` as a one
dimensional array. Task #1776 later made a multi-dimensional literal
nested `Array`s, one per sub-array, and a literal with explicit bounds
(`[1:2]={1,2}`) stayed `Text`. pgx's `pgtype.Array[T]` instead keeps a
flat row-major `Elements` with `Dims []ArrayDimension` (`Length`,
`LowerBound`), so `{{1,2},{3,4}}` has four elements and two dimensions of
length 2, and `[0:1]={1,2}` keeps lower bound 0. `Row.elements` also
refused several dimensions or explicit bounds with `Mismatch`.

## Decision

1. `SqlValue.Array(items: List[SqlValue], dims: List[ArrayDimension])`:
   `items` in row-major order, one level (pgx's `Array.Elements`), and
   `dims` the dimensions outermost first (pgx's `Array.Dims`), each
   `ArrayDimension{length, lower_bound}` (pgx's `ArrayDimension.Length`
   and `ArrayDimension.LowerBound`). An empty array has no dimensions.
   This changes the variant's shape, so matches and constructors of
   `SqlValue.Array` update; `sql.array(items)` builds a one dimensional
   array with lower bound 1 and `sql.array_dims(items, dims)` an array
   with explicit dimensions.
2. The Postgres text decoder is a port of pgtype's
   `parseUntypedTextArray`: an optional `[lower:upper]...=` prefix keeps
   its bounds, otherwise each dimension's lower bound is 1; braces nest
   to any depth; a literal whose cardinality differs from its elements,
   or that pgtype refuses, stays `Text`. The text encoder writes the
   explicit bounds prefix when any lower bound is not 1, then braces
   nested per dimension (pgtype's array codec).
3. `Row.items` gives the flat elements; `Row.dims` and `Row.dims_opt`
   give the dimensions; `Row.elements` flattens any number of dimensions
   and lower bounds in row-major order, as pgx's `FlatArray` scans them.
   The in memory driver, SQLite and MySQL keep their array behavior
   (the in memory driver carries the dimensions through `coerce`).

## Consequences

- Multi-dimensional arrays and explicit bounds round trip through the
  Postgres driver and compare equal to pgtype's decoding; the
  `pgtype.Array.Dims` and `pgtype.ArrayDimension.LowerBound` rows map.
- Breaking for code that matches or builds `SqlValue.Array` directly
  (CHANGELOG Breaking entry).
- The committed PG_ARRAY table (scripts/pgarraytests) no longer maps
  explicit bounds to `none`; the reference's answers are the expected
  values.

## Alternatives

- Keep nested sub-arrays and add a side dimension field: nested values
  disagree with pgx's flat `Elements`, and explicit bounds still need a
  place to live.
- A new variant beside `Array`: breaks every exhaustive match on
  `SqlValue` and leaves two array representations.
