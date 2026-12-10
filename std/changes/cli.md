# std/cli changes

## 2026-12-08: test: TestFlagSetParse named on the testParse rows, 10 tests cited (task #1775)

- Kind: test
- Commit: this commit
- Found by: task #1775 (gotestparity: 5 of 16 named, 11 missing)
- Go reference: Go 1.26.11 flag's TestFlagSetParse (its testParse rows) plus the Go API state tests (ChangingArgs, DefineAfterSet, IntFlagOverflow, SetOutput, Usage, UsageOutput, the UserDefined and Func tests)
- Test: std/cli_test.xo's "as Go's flag testParse" test now carries // go: TestFlagSetParse; the // go: block with ten reasons; gotestparity reports 17 of 17 named
- Shipped in: not yet released

## 2026-12-05: perf: parse is linear in repeated values and in declared flags (task #874)

- Kind: perf
- Commit: this push
- Found by: task #874's scaling evidence (decision 0769): the repeated_flag case never finished its 10n run on linux/arm64 host 2
- Go reference: flag.FlagSet (a map of formal flags; a repeated flag.Value appends)
- Test: std/cli_test.xo "a strs flag given 200,000 times parses in linear time (task #874)" and "200,000 declared flags, each given, parse in linear time (task #874)" (2 s CPU budgets) fail before the fix and pass
- Timing: the scaling program on the Mac: repeated_flag 200,000 values over 60 s before, 9.7 ms after (2,000,000: 95 ms); many_flags 5,000 to 50,000 flags 39 ms to 16 ms at the larger n
- Shipped in: not yet released

A strs flag given n times copied its list of values at each one (the
value was copied out of the parse state while the state still shared
it), so parse was quadratic in the repeats; it now takes the value out
first. Flag lookups by name and short name, and the declaration check
for a duplicate, use maps instead of a scan of every flag, so a command
with many flags parses in linear time. Fault messages are unchanged.

## 2026-12-04: test: the Go flag model's hand cases widened (task #1289)

- Kind: test
- Commit: this push
- Found by: task #1289 (std test gaps, DeepSeek trial)
- Go reference: flag/flag_test.go's canonical cases as std/cli supports them (go1.26.11)
- Test: std/cli_test.xo: 10 more hand cases for the Go model (bool `=true`/`=false`, the double dash form, `-count=-3`, a repeated flag keeping the last value, a value containing `=`, `-h`, stop_at_positional, an integer outside the pool), and a test that std/cli's answer matches the model's on every hand case; 3 tests pass on arm64 and llvm
- Shipped in: not yet released
- Timing: none

These extend the model the property test compares std/cli against, and the fixed cases now run through cli_answer too; no std source changed. A value outside the generator's pools is a usage error in the model, so only pooled values (and Go's answers for them) are asserted.

## 2026-11-15: perf: parse and the readers without copies of each flag

- Kind: perf
- Commit: this commit
- Found by: std Proven perf evidence (std/evidence/cli/perf.md: parse 1.718 of Go's flag on linux/arm64 host 1)
- Go reference: flag FlagSet.Parse and its lookups; go1.26.11
- Test: corpus cli and std module tests, native, go and llvm; the cli_* goldens on arm64 and llvm; xo bench --ab on linux/arm64 host 1, 3 rounds

The native parse read each declared flag by field instead of copying the whole 13 field Flag (one count per Str and List field) per argument, per definition check and per reader: the readers find the flag's index and read its value and default in place, a name lookup stops at the match, the root's flag list is shared until a subcommand adds flags, and single dash and stop at positional settings are kept as the path grows instead of rescanned per argument. No behavior change. bench/perf/cli parse 224.1 to 120.0 ms (0.536) on linux/arm64 host 1, about 0.92 of Go's flag from 1.718.

## 2026-11-15: feature: `CliErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`CliErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-07: feature: stop_at_positional, Go style flags end at the first argument

- Kind: feature
- Commit: this commit
- Found by: Xo Lang 2's port of goversioninfo (`goversioninfo v.json -64` ignores `-64` in Go; std cli read it as a flag)
- Go reference: flag (go1.26.1): FlagSet.Parse stops at the first non-flag argument; Args() keeps a later `--`
- Test: internal/llvm/testdata/golden/cli_stop_positional (Go parity): a flag after a positional, a lone `-`, `--` before and after the first positional, a subcommand under the option, the help note, and the same arguments without the option

`cli.command(..., stop_at_positional: true)`: the first positional
argument ends the flags (decision 0556), so a Go tool ported to Xo reads
its command lines as Go did. Off by default. No timing row: a command
line is parsed once a run.

## 2026-11-07: feature: single_dash_long, Go style -name long flags on an opt-in command

- Kind: feature
- Commit: this commit
- Found by: Xo Lang 2's port of goversioninfo (a Go tool; its users and the README call it as `goversioninfo -icon=x.ico -64`, which std cli read as the short flags -i and -6)
- Go reference: flag (go1.26.1): `-name`, `--name`, `-name=value`, `-name value`, bool `-name=false`
- Test: internal/llvm/testdata/golden/cli_single_dash (and internal/arm64's, and Go parity): the goversioninfo invocations, short clusters beside long names, `--`, a flag after a positional, `-help`, an unknown word with its suggestion, and the same arguments without the option; cli_single_dash_fault: a long name that reads as a short cluster faults at help (and parse); std/rt TestCliValidate's new cases

`cli.command(..., single_dash_long: true)` reads `-name` as `--name`
when name is a declared long flag (decision 0547), so a Go tool ported
to Xo keeps its users' command lines; short clusters apply otherwise,
and a long name that would also read as a cluster of declared shorts is
a fault at parse. Off by default: 0160's GNU reading is unchanged. No
timing row: a command line is parsed once a run.

## 2026-11-07: feature: bool_flag default

- Kind: feature
- Commit: this commit
- Found by: the goversioninfo port (its `-64` and `-arm` default to true on 64-bit and arm hosts; the port read `Parsed.is_set` to fake it)
- Go reference: flag.Bool's default value (go1.26.1)
- Test: internal/llvm/testdata/golden/cli_bool_default (and internal/arm64's): a flag defaulting to true not given, turned off with `=false` and `=0`, given as a short flag, and the help's `[default: true]`, the same text on the Go backend, arm64 and LLVM

`cli.bool_flag(..., default: Bool = false)`: `Parsed.bool` returns the
default when neither the flag nor its variable is given; the help shows
`[default: true]` for a flag that defaults to true (a false default, the
old behavior, shows nothing). No timing row: a flag is parsed once a run.

## 2026-10-29: feature: float_flag

- Kind: feature
- Commit: this commit
- Found by: the 2026-10-29 std survey, gap 16 (a CLI needed a floating point flag; knowledgebase/infrastructure/std-coverage.md)
- Go reference: flag.Float64 (strconv.ParseFloat) (go1.26.1)
- Test: internal/llvm/testdata/golden/cli_float (and internal/arm64's): a value, the default, the variable, exponents, inf, NaN, an underscore separated value, a value that is not a number from the command line and from the variable, a missing value, and the help line, the same text on the Go backend, arm64 and LLVM

`cli.float_flag(name, help, short, default, env, required)` and
`Parsed.float` and `float_opt`, as `int_flag` and its readers: the value
is `Float.parse`'s syntax (Go's strconv.ParseFloat: `1.5`, `2e-3`,
`1_000.5`, `inf`, `NaN`), a bad value is the usage error `expected a
number`, and the help shows `<float>` and a nonzero default. No timing
row: a flag is parsed once a run.

## 2026-12-09: perf: parse checks the declaration once, not every parse

- Kind: perf
- Commit: this commit
- Found by: task #1898, releaseeval 33-encodings' perf row: cli parse 1.45 of Go's flag on the linux/amd64 host (arm64 host 1's 0.924 is not comparable, task #1748)
- Test: std/cli_test.xo (11 passed with --real, 0 failed), including a new case where a subcommand's flags take the active count past the index's threshold; the fault messages and the parse call site are unchanged

`command` runs the declaration checks once, at construction, and keeps the
first mistake in an unexported `bad` field of `Command`; `parse` faults
that message at its own call site, where `validate` used to run on every
parse. `validate` remains for `help` and `completion`. The name and short
index is a `Map` only past eight active flags; a smaller command scans its
flags, since seven puts and a hash a lookup cost more than the scan
(task #1898).

Measured on the linux/amd64 host (the perf row, scripts/twincheck over
bench/perf/cli): parse 232.8 to 123.7 ms, 1.452 to 0.792 of Go's flag.
