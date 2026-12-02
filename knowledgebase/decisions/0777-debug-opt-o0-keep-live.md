# 0777: native --opt=O0 keeps named variables live for the debugger

Status: Accepted (owner, 2026-12-01, xw decision #571; Xo Lang 2, task #245)

## Context

The v0.51.1 Windows evaluation of `xo debug` (task #245) stopped after a
loop and found `sum`, `count` and a value used once (`t`) shown as
`<optimized out>`. The DWARF was honest: the native register allocator
(compiler/arm64 regalloc.xo) ends a register's range at its last use and
gives the register to the next value, so the variable has no location
past that point. lldb and gdb read the same DWARF and show the same.

Showing such a variable needs its value kept, which costs registers and
spills. That cannot ride on `--debug-info`: compiler/arm64 promises that
debug information never changes the code (emit.xo stub_saves), so a
build with and without DWARF is the same machine code. `--opt` was a
usage error on arm64 and amd64 (decision 0354: the LLVM backend's levels
only).

## Decision (as the owner gave it)

- `--opt=O0` on the native backends (arm64, x86_64) keeps each named
  variable's last binding live to the function's returns, and changes
  nothing else.
- Programs `xo debug` builds itself use O0 by default.
- A stop in a binary not built with O0 shows
  `<optimized out: last used at LINE>` for a variable past its last use.

## How it is built

- The driver sets `ssa.Module.keep_live` for `--opt=O0` (compiler/xo
  main.xo); the fn and part cache keys carry ` keep=1`. `--opt=O1` to
  `O3` with arm64 or amd64 remain a usage error ("takes only
  --opt=O0"). `--opt` already marks std's code as changed (sepenv.xo
  std_code_changed), so std is compiled with the setting too.
- compiler/arm64 keeplive.xo, run at the start of each `regalloc()`:
  the bindings (ssa `Func.dbinds`) of a type the debugger reads, whose
  value has registers (a literal is described as a constant and needs
  none), of the function's variables and of the calls inlined into it
  (a stop in an inlined call is in the caller's code). A forward
  analysis gives the registers defined on every path to each block; at
  each `K_RET` the registers of each variable's last such binding (the
  one the others were all defined before) are added to the return's
  `us`. Liveness reads `us`, so the allocator keeps them to the return;
  no instruction reads them, so the only cost is registers and spills.
  Only registers defined on all paths: a register live into the entry
  fails the build ("reads virtual register ... before it is written").
- compiler/debug session.xo `vval`: a variable with no location at the
  pc whose latest range ended at or before it reads `<optimized out:
  last used at LINE>`, the line of that range's last instruction (in
  the pc's file). The `--json` `error` and `text` carry the same.
- `xo debug PROG`: PROG a directory or a `.xo` file is built with
  `xo build --opt=O0 -o TMP/prog` (the running xo) into a new temporary
  directory, removed when the session ends. An executable PROG is run
  as before.

## Consequences

- An O0 program is slower and larger only by the spills the kept values
  cause; its results are the same.
- A tail call or a call that does not return ends the function without
  a `K_RET`, so variables are not kept to it.
- A variable whose binding is not defined on every path to a return
  (assigned in one branch only) is not kept to that return.
- Test: cmd/xo TestDebugKeepLive (base b65e03975a: plain
  `<optimized out>` and `--opt=O0` refused; after: `t = 12` and
  `sum = 54` past their last use with `--opt=O0` and with `xo debug
  DIR`, and `last used at` in a default build).

## Alternatives

- `--debug-keep` or an `XO_*` switch: a new name for what `--opt=O0`
  says; the owner chose `--opt=O0`.
- Keep values to the end of their lexical scope instead of the return:
  needs scope ends in the machine IR, which it does not carry; the
  return covers every stop within the function.
- Only report `<optimized out: last used at LINE>`: cheap, kept for
  builds without O0, but never shows the value.
