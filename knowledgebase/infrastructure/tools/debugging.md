# Debugging a wrong program or a fault

Part of the agent tool index, [agent-tools.md](../agent-tools.md).

## Debugging a wrong program or a fault

- Memory errors (decision 0638): `xo run --check=all .` or
  `xo test --check=all ./...` (arm64, amd64) runs the free check (use
  after free faults, write after free exits 70), guarded records (an
  overrun faults) and the failing leak check (blocks live when main
  returns: report, then status 1; a leaking test fails). Use the flag:
  an exported XO_LEAKCHECK also makes xo itself report. `xo build
  --check=leak` keeps the check in a binary run elsewhere
  (XO_LEAKCHECK=0 turns it off). LLVM and wasm take leak only.
- `xo debug` (decisions 0253, 0504; macOS arm64, Linux and Windows
  amd64): use it before adding println or guessing. Scripted: `xo debug
  --batch --timeout=30s -c 'break main.xo:18' -c run -c locals -c bt -c
  'print v.field' PROG [ARGS]` echoes each command and its output;
  `--json` prints one JSON line per command (spec 11.5); `--timeout`
  ends the program. A hung program: `xo debug -p PID --batch -c tasks -c
  'task 3 bt' PROG` attaches, lists every task and what it waits on, and
  detaches (on Linux, Yama's ptrace_scope 1, as on the offload amd64
  host's WSL, allows -p only on xo's own descendants). PROG is a native
  build with debug information (not -s or --release). On the Mac xo
  needs the debugger entitlement and Developer Mode (`xo debug -h`). Run
  it under heavy.sh like any repro.
- A native hardware fault (SIGSEGV, SIGILL, an access violation) prints
  a crash report (decision 0343): the first line, registers, `frames:`
  and a `traceback:` with files and lines. When the traceback is
  missing or the binary stripped, `xo dev symbolize PROG < REPORT` names
  the frames from the unstripped PROG.
- `XO_TRACEBACK=locals` (decision 0268): the fault report lists each
  frame's variables from the program's DWARF; `<unavailable>` means the
  frame no longer keeps the value. Off by default (toolchain.md).
- `XO_POISON_FRAMES=1` fills frame slots with a poison pattern, so a
  read before a write shows up at once. `XO_DCE=off|debug|list` controls
  and lists native dead function removal.
- `reduce-diff.py --crash` shrinks a failing program; property tests
  keep the failing program, print the build's output, the culprit pass,
  and the reduced program.

### Bisecting passes and lowerings

- `XO_PASSES=-name,...` turns optional passes off; `XO_PASSES=+name`
  turns on one a target leaves off (none today).
- `xo dev bisect-pass DIR` finds the first pass that changes the output
  (`--ref=go|off|want`: Go backend run, every pass off, or want.txt).
  When all passes on match and all off do not, it names the "first
  needed pass" (code relying on a pass); use `--ref=want` or `go` there,
  since `off` names an unrelated pass.
- A miscompile inside xo (only a natively built xo compiles DIR wrong):
  `xo dev bisect-pass --self=TOP DIR` builds TOP's compiler/xo with each
  pass prefix and has it build and run DIR (reference `off` or `want`).
  On the linux/amd64 host from the Mac: `amd64-run.sh REV NAME script
  scripts/bisect-pass-self.sh --ref=want DIR` (REV committed). A run
  takes several 45 minute amd64 leases: rerun the same command to resume
  from ~/xo-work/bisect-self/COMMIT-DIRNAME.
- LLVM: `xo dev bisect-pass --backend=llvm DIR` bisects xo's passes, and
  when all off still diverges, LLVM's own with clang's
  `-opt-bisect-limit` (a clang wrapper under --out; LTO off), naming the
  first from clang's BISECT line (e.g. `InstCombinePass on x.main`, a
  few minutes on the Mac). `--ref=off` is xo's passes off and clang at
  O0. `--prog-backend=B` builds DIR with another backend;
  `--prog-cache` builds it with backend and front end caches on in a
  directory emptied each attempt. An LLVM-built xo:
  `scripts/bisect-pass-self.sh --backend=llvm --prog-backend=arm64
  --prog-cache --ref=want DIR`.
- `XO_PASSES=+deadw,+deadw_poison` (decision 0624): +deadw skips
  writing a returned enum's words past its active variant; +deadw_poison
  writes 0xDEADBEEFDEADBEEF there, which faults as a pointer and shows
  in printed values. Use it when a fault may come from reading such a
  word.
- `XO_LOWER=-name,...` turns optional SSA builder lowerings off to
  bisect a builder change (compiler/ssa lowerings.xo: `eq_lower`, the
  `a.to_lower() == b.to_lower()` rewrite, and `user_cap_call`, decision
  0307's dispatch on user capabilities). A wrong name fails and lists
  them; the front end cache keys on it. A new lowering goes in
  lowerings() and is gated with `b.lowering_on("name")`
  (TestLoweringsListed checks). Compare `xo dev dump ssa --fn=NAME` with
  and without it.

### Dumping SSA and machine code

- `xo dev dump ssa --fn=NAME --stage=build|unwind|landings|cleanup|rc DIR`
  prints NAME's functions after that pass (unreached std functions are
  roots, so they work from any program directory); `--stage=rc` marks
  borrowed parameters (`borrow v1`). `xo dev dump asm --ssa=rc|inline
  --fn=NAME DIR` prints them after the passes or the native inliner (a
  fully inlined function is gone; `call sq` becomes its body).
- Tests: `xo dev dump ssa --test [--fn=test.N] [--stage=rc] DIR` and
  `xo dev dump asm --test --ssa=rc|inline --fn=test.N DIR` dump test
  blocks (`test.0`, `test.1`, file order) and the generated `main`;
  without `--test` a module with no `main` answers "no `main` function
  in the root module". Dumps read `XO_PASSES`. `xo dev dump asm
  --fn=test.N --test DIR` (and `xo asm --test --fn=test.N DIR`) print the
  build's code of a test block (not `xo test`'s fuzzed property tests).
  The whole `xo dev dump asm`, without `--fn`, runs the dump's own
  pipeline. For the code a test really ran, disassemble the test binary
  in `<user cache>/xo/testbin/run/` (set `XO_CACHE_HOME`, or `HOME` for
  an older xo): `nm -n BIN | grep test_2e1` gives `test.1`'s address,
  `objdump -d --start-address=..` its code; a crash report's `lr` names
  the call.
- One function's machine code: `xo asm --backend=arm64 --fn=NAME DIR`
  (`--fn` repeats; amd64 too, not llvm) from the build's own pipeline
  (packed byte lists, `XO_PASSES`, every pass), generating only NAME and
  what it reaches after whole-program inlining (decision 0750);
  `XO_ASM_FN_EMIT=off` generates everything and filters. `xo dev dump
  asm --fn=NAME DIR` without --ssa runs the same build.
- `--fn=NAME` matching (`ssa.named_in`, all three tools): a bare NAME or
  `Type.method` matches in every module (`main` is the program's main
  and std's `cabi_c.main`; `InStream.push` is `flate.InStream.push`);
  `pkg.NAME` names one module's function (`cabi_c.main`); `main.NAME`
  the program's own (`main.main`). Last verified: 2026-11-20.

### A failure seen on one host only

- Observe it read only on the failing host before reproducing it
  elsewhere: `strace -f -tt -e trace=network` (`-xx -s 400` for packet
  bytes), the service's journal, `ausearch -m avc` and `-m SECCOMP`.
  Container repros can pass while the host fails.
- A hosting-only host (the OCI host) gets read only checks from the
  lead; never restart its services yourself.
