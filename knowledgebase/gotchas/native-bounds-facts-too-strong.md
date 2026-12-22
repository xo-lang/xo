# A fact that is almost true removes a check that can fail

Observed 2026-12-22, fixed the same day (native backends; LLVM and wasm
were right). Found by progen.Checked: 33 of its first 3,000 programs.

Symptom: at the ends of the integer types a fault did not come, and the
program went on with a wrapped value.

Causes, each a fact recorded a little too strong:

- A clipped bound read as strict (arm64/opt.xo narrow). `b + 9 > i` gives
  `b > i - 9`. Where i - 9 is below the Int range the bound was clipped to
  the smallest Int, and `b > MIN` then said that b is not MIN. So `-b` and
  `b - 1` lost their checks. `<` and `!=` had the same fault. Now a clipped
  bound is not strict, and `!=` gives nothing.
- An offset of a wrapping add (arm64/lsr.xo offset_facts). x >= 0 gave
  `x + 5 >= 5` for a UInt64's add too, whose word wraps to a negative one,
  so `Int(x + 5)` lost its range check. Now only where the add fits.
- A value typed before its check (ssa/expr.xo shift_count). A shift's count
  was converted to the shifted value's type first, and a UInt8 "is not
  negative", so under `c <= 3` the check of the count went. Now the count
  keeps its own type.

The range pass also added two distances without a check and faulted in the
compiler (ssa/range.xo proves_rel_le).

How to avoid: for each rule that derives a bound, ask what it says where
the arithmetic leaves the Int range, and whether it holds before the check
that makes it true has run. Run `go test ./internal/progen -run
TestCheckedProperty` with a few thousand seeds after a change to these
files. Goldens: `check_bound_clip`, `check_wrap_offset`,
`check_shift_count`, `range_delta_overflow`.
