# A new rt intrinsic in std/native needs the wasm runtime too

Status: Observed (2026-10-17)

## Symptom

After rt.mem_copy_block landed (ff426087), TestSelfhostWasm on main
passed 151 goldens against its floor of 167: 20 were "unsupported",
"the wasm backend does not support the call `rt.mem_copy_block` (stage
2), in libcstr.copy_words". The change's own checks (-short, goldens on
darwin/arm64, linux/arm64 with both backends, linux/amd64, darwin LLVM,
the fixed point) had all passed.

## Cause

The wasm backend compiles std/native/llrt too: libcstr.copy_words is
reachable from a wasm program. Grepping compiler/wasm for `libcstr`
finds nothing, which reads as "wasm never builds it"; the real list of
what wasm lowers is compiler/wasm/rt2.xo (the runtime functions, and the
direct list of names it calls). None of the native goldens runs wasm.

## Fix

Every new `rt.*` intrinsic declared in std/native/rt.xo gets a lowering
in each backend that can reach the caller: the arm64 (and amd64)
emitter, the LLVM emitter, and the wasm runtime (compiler/wasm/rt2.xo:
a function plus its name in the direct list; rt.mem_copy_block became
`memory.copy`, like $mem_copy). Before merging, run the wasm goldens
(TestSelfhostWasm, or `xo build --backend=wasm` of a golden that copies
a string) next to the native ones. internal/repotest
TestRuntimeIntrinsicsLowered (-short, 2026-10-17) catches it in a second:
every intrinsic needs a lowering in arm64, LLVM, and wasm, or a line with
its reason in internal/repotest/testdata/intrinsic_gaps.txt.

## Also: std code calling sysio.mono_ns (Observed 2026-10-20)

No new intrinsic is needed to hit it: std/sql's pool (decision 0278
stage B, 17d32a65) timed its connections' ages with `sysio.mono_ns`, whose
Linux and macOS clock calls (`rt.sys_words`, `rt.call_c2`) compiler/wasm
lowers to a fault, so the wasm golden `sql_driver` faulted ("the wasm
backend does not support the call `rt.sys_words` at sysio.mono_ns")
while every native backend passed; the 0.23.0 seed run found it. The wasm
runtime keeps the monotonic clock to itself (rt3.xo `$mono`). Fix: std
code that a wasm program reaches gates on `sysio.layer() == 0` and takes
`sysio.real_ns()` there (std/native/sql.xo `pool_now`), and its change
runs TestSelfhostWasm.

The Go backend has the same trap for the std modules it compiles from
their native implementation (std/go_compiled.txt, decision 0312): a call
of rt.NAME there needs std/rt's `func Rt_NAME`, or the Go backend build
fails `undefined rt.Rt_NAME` (netip's rt.rs_push_words, 2026-11-07).
internal/repotest TestStdRuntimeCallsHaveGoLowering checked it until
2026-11-22 (decision 0746 stage 1 lifted the rule; the test and its
gaps list are gone), with testdata/go_rt_gaps.txt for a module that never built on the Go backend
(2026-11-08).

## Also: an rt name the SSA builder emits (Observed 2026-12-16, task #2385)

std/term's tests stopped building for wasm ("the wasm backend does not
support the call `rt.tw_hold_input` (stage 2)") after compiler/ssa
testmode.xo lowered FakeStdio's set_tty, set_size and hold_input through
`llrt_or_rt` (task #2226): that helper calls the native prelude's
llrt_<name> on native targets only and emits `rt.<name>` in a WASI
module, and the wasm runtime has no rt.tw_*. TestRuntimeIntrinsicsLowered
did not see it: it checks the intrinsics std/native/rt.xo declares, not a
name the builder makes up. Pushq did not either: its wasm step runs only
new std test modules (changed-golden-or-std-test-skips-pushq-wasm.md),
and std/term_test.xo already existed when a173484f7e (task #2230) added
the first test calling hold_input. Fix: call the native prelude on every
target (testmode.xo's `tw_rt`, as set_input does); the prelude's llrt code
runs in a WASI module and its test world checks come first.
