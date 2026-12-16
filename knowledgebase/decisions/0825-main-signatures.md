# 0825: A program's main has one of the entry's signatures (XO0610)

Status: Accepted (2026-12-16: the owner, xw decision #915, fix A of task
#2310).

## Context

`fn main(os: Os) -> Int` compiled, and the process exited 0 whatever
main returned (reported by the hxo session on darwin/arm64 with the
0.62.1 and 0.62.2 seeds; task #2310). `fn main(os: Os) -> Str` and
`fn main(os: Os, n: Int)` compiled the same way. Nothing reads another
result or another parameter: the entry passes `os` or nothing and reads
only whether main failed. spec core 2.6 names `fn main(os: Os) !` and the
examples use `fn main(os: Os)`; no decision allows any other form. A
program that meant to set its exit status got 0, with no warning.

The forms in use: `fn main(os: Os)` with or without `uses` (about 1,500
programs in the repository), `fn main(os: Os) !` and `-> () ! E` for a
named `E` (about 460), and `fn main()` (22, among them the llvm golden
`main_noos`). The only mains returning `Int` are std's C entry
(std/native/llrt/cabi_c.xo and entry.xo, decision 0234), which are not
programs.

## Decision

A program's `main` takes no parameters or one `Os`, has no type
parameters, and returns `()`, failing (`! E`, any `E`) or not. Any other
signature is error `XO0610` (checker), whose note names the two ways to
set the exit status: `os.proc.exit(code)` (it does not return; defer
blocks do not run) and failing with `!`, which exits 1.

The check runs on every module that is not std (std modules are not
programs). It is compiler/check `check_main_sig`, beside the unused
import check.

## Consequences

- A program whose `main` returned a value or took other parameters no
  longer compiles. It never worked: its status was always 0. The fix is
  `os.proc.exit(code)` for a status, or `!` for status 1.
- spec core 2.6 states the forms and the exit status; toolchain 10.6 and
  `xo explain XO0610` list the code.
- compiler/check/check_test.xo covers five rejected forms and six
  accepted ones.

## Alternatives

- Honor an `Int` result as the exit status (as C does). Rejected: it adds
  a second way to set the status beside `os.proc.exit`, and the entry,
  every backend's main stub and the wasm runtime would have to read a
  result they do not read today.
- A vet warning instead of an error. Rejected: a silent exit status of 0
  is a wrong program, not a style point.
