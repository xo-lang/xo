# Spec open questions

Appendix B of spec/core.md until decision 0830 moved it here: the
questions the first drafts left open, each now decided.

## Appendix B: open questions

Tracked in `knowledgebase/decisions/` once decided.

1. ~~Method syntax: Go style receivers or `impl` blocks.~~ Decided in
   0090: receivers.
2. ~~`Map` iteration order.~~ Decided in 0091: insertion order.
3. ~~Error frame capture cost in release builds.~~ Decided in 0092:
   frames on in every build, captured lazily (implemented on the Go
   backend; the native backends record them too, decision 0104).
4. ~~How `http` handler errors map to status codes.~~ Decided in 0019.
5. ~~FFI design and record/replay.~~ Decided in 0093: `use go` and
   native `use c`, foreign calls recorded at the boundary (`use go`
   recording implemented; `use c` is implemented (4.5, decision 0116)
   without recording, since native builds do not record yet).
6. ~~Interpolation syntax.~~ Decided in 0021: `${x}`.
