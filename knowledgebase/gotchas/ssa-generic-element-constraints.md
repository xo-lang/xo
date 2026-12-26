# SSA/backend generic element-type restrictions must be enforced in the checker

When a prelude or std generic type, method, or intrinsic lowered in
`compiler/ssa/` or `std/native/` restricts which element or type
arguments it accepts (for example:

- `Atomic[T]` -> `Int` and `Bool` only
- `View[T]` and `NumBuf[T]` -> `Packed` numeric types only
- `Range[T]` -> integer types and `Rune` only
- `Map[K, V]` and `Set[T]` -> comparable key/element types
- `List[T].contains` / `index_of` / `dedup` -> `Eq` (comparable)
- `List[T].sort` / `sort_in_place` / `binary_search` / `max` / `min` /
  `is_sorted` / `heap_*` -> `Ord`

), **never** rely on `compiler/ssa/` (`b.unsupported(...)` / `XO1201`) or
a backend error to reject invalid instantiations. That leaks internal
`std/native/` locations or backend ICEs to users who already passed
`xo check` (GitHub issue `xo-lang/xo#15`).

## Rule for future intrinsics and lowerings

In the **same commit** that adds or tightens any element-type assumption
in `compiler/ssa/` or `std/native/`:

1. Add the interface bound on the `struct`/`fn` declaration in
   `std/prelude.xo` (or `std/<mod>.xo`) where Xo syntax supports it
   (e.g. `struct View[T: Packed] {}`), and/or enforce the constraint in
   `compiler/check/` (`decl.xo` `resolve_named_type`, `comparable.xo`
   `check_key_types`, and `call.xo` for receiver-bound methods) so
   invalid uses fail with `XO0404` at the user's call/type site.
2. Add negative and positive `xo check` tests in
   `compiler/check/check_test.xo`.
3. Cover the new generic type or method in
   `cmd/xo/prelude_generics_matrix_test.go`
   (`TestPreludeGenericsCheckToBackendMatrix`) and
   `internal/progen/typeperturb.go` (`TestTypePerturbProperty`), which
   enforce the invariant `xo check == ok ==> xo build (native + llvm) != ICE`.
