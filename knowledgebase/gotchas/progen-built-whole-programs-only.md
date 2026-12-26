# The generators' tests built whole programs only

Status: Observed and fixed 2026-12-26

Symptom: the linker bug of
[macho-duplicate-fde-shadowed-weak-copy.md](macho-duplicate-fde-shadowed-weak-copy.md)
(2026-12-26) was in every build after a std edit, and no generated program
found it.

Cause: internal/progen's property tests passed `NoGC: true`, `--no-gc`. The
Go backend is gone and the flag now only makes the build a whole program's
(sepenv.xo `std_code_changed`), so none of the programs was linked with std's
stored parts, which is what `xo build` does by default. A second thing hid
builds after a std edit: xotool stores the parts of the std it is given,
an edited one too, before a test process's first build.

Fix: the tests build as `xo build` does; `XO_PROP_WHOLE=1` builds whole
programs. `scripts/progen-props.sh --near FILE+` makes builds after a std
edit (xotool's `StdAsIs`) and prints the `cache std` line that shows it. With
the linker fix taken out, 27 of 40 `faults` programs fail there.

How to spot it: look for `cache std KEY ... reused` under `--phase-times`
before trusting a test of separately compiled builds.
