# Xo Threat Model

This document states the safety and isolation properties that Xo guarantees for
safe Xo programs, the Trusted Computing Base (TCB) those guarantees rely on,
and the boundaries or escape hatches that lie outside or void those guarantees.

For reporting vulnerabilities in the compiler, runtime, or standard library,
see [SECURITY.md](SECURITY.md).

---

## 1. What Safe Xo Guarantees

For programs written in safe Xo (no `use c` FFI and no `std/native` internals),
the language, type checker, and runtime enforce four core guarantees:

### 1.1 Data-Race Freedom
- **Value semantics, no mutable aliases:** Xo has no pointers or mutable
  references, and no global mutable variables. Passing a `List`, `Map`,
  `Struct`, or `Bytes` across tasks never creates a shared mutable alias.
- **Explicit synchronization primitives:** Shared mutable state exists only
  inside `Mutex[T]`, `Atomic[T]`, and `Chan[T]`, passed explicitly as
  parameters. Closures capturing shared handles carry the `sync` effect.
- **Structured concurrency:** Tasks spawned inside `task.scope` cannot outlive
  their scope; cancellation and faults propagate cleanly to sibling tasks.

### 1.2 Effect & Capability Isolation
- **No ambient authority:** Only `fn main(os: Os)` receives the root `Os`
  capability. Libraries and helper functions cannot touch the filesystem,
  network, clock, environment, processes, stdio, or OS secret stores unless the
  caller passes the corresponding capability.
- **Static effect tracking:** `pub` functions and interface methods must
  declare their effects in a `uses` clause (`fs.read`, `fs.write`, `net.dial`,
  `net.listen`, `clock`, `rand`, `env`, `proc`, `stdio`, `secrets.read`,
  `secrets.write`, `ffi`, `log`, `sync`, `server`). Omitting `uses` means the
  function is pure. Performing an undeclared effect is a compile error
  (`XO0701`).
- **Supply-chain effect locks & vouches:** `xo.mod` / `xo.lock` record the
  effects each dependency is permitted to perform (`xo mod accept-effects`,
  `xo audit`). A dependency update that silently adds a new effect (such as
  `net` or `fs.write`) fails to build. Any dependency using `use c` requires an
  explicit, per-version `vouch` line in the consuming module's `xo.mod`
  (`XO1316`); dependencies cannot vouch for themselves.
- **Secret & server-field hygiene:** `Secret[T]` redacts itself in debug output
  (`<redacted>`), and `server` struct fields require `uses server` to access
  and are never serialized to clients.

### 1.3 Reference-Counted Memory Safety (No UB)
- **No garbage collector, no use-after-free in safe Xo:** Native builds free
  heap values deterministically via reference counting when the last reference
  drops. Request-scoped arenas (used by `std/http`) hold only allocations that
  provably cannot outlive the request.
- **No undefined behavior:** Array/list/byte indexing is bounds-checked,
  integer overflow and narrowing conversions fault on out-of-range values, and
  there is no `nil` (optionals use `T?`).
- **Identical debug and release semantics:** `xo build --release` preserves all
  safety checks and plain `requires`/`ensures` contracts. Only contracts
  explicitly annotated `requires(debug)` or `ensures(debug)` may be elided in
  release builds.
- **Built-in runtime verifiers for testing:** `--check=free,guard,leak`
  (`--check=all`) enables poison-on-free detection, heap guard pages, and
  leak reporting in `xo test`, `xo run`, and `xo build`.

### 1.4 Deterministic Scheduling & Reproducible Failures
- **Deterministic test scheduler:** `xo test` executes tasks on a seeded
  deterministic scheduler (`--seed=N`); `--explore=N` systematically searches
  task interleavings to expose logic-level concurrency bugs.
- **Deterministic pure functions:** A pure function value produces the same
  output for the same inputs (subject to IEEE-754 NaN payload rules in
  `spec/core.md`).
- **Clean fault unwinding & replay:** Language faults (bounds, overflow, failed
  contracts, `fault(...)`) unwind the task, release `Mutex` locks and RC
  references, can be caught at scope boundaries via `task.isolate`, and at
  `main` exit with status 70 and a crash bundle. `xo run --record` and
  `xo replay` reproduce recorded executions offline.

---

## 2. Trusted Computing Base (TCB)

Safe Xo's guarantees depend on the correctness of the following components:

1. **Compiler, checker, and backends (`compiler/`):** Lexer, parser, type and
   effect checker, contract lowering, SSA optimizer, native code generators
   (arm64, amd64), native assemblers/linkers, and optional backends
   (`--backend=llvm`, `--backend=wasm`, Go backend).
2. **Native runtime and intrinsics (`std/native/llrt`, `std/native/*`):**
   Reference counting, allocator, request arenas, task scheduler, unwinding,
   signal/crash reporting, and syscall wrappers.
3. **Standard library (`std/`):** Cryptographic primitives (`std/crypto`),
   TLS (`std/tls`), HTTP (`std/http`), serialization, and OS capability
   implementations.
4. **Host platform & toolchain environment:** Operating system kernel, libc /
   system shared libraries, CPU hardware, and module verification metadata
   (`xo.lock`, sumdb, `xo vuln`).

A bug in the TCB (for example, an RC refcount bug in `compiler/` or
`std/native/llrt`, or a memory error in a C library linked by the OS) can break
the guarantees in Section 1.

---

## 3. What Voids or Lies Outside Xo's Guarantees

The following escape hatches, failure modes, and external boundaries are **not**
covered by safe Xo's guarantees:

| Boundary / Escape Hatch | Impact on Guarantees | Mitigation / Notes |
|---|---|---|
| **C FFI (`use c`)** | **Voids memory safety, data-race freedom, and effect isolation** inside C code. C code can corrupt memory, race on shared state, invoke arbitrary syscalls, or trigger hardware faults (`SIGSEGV`/`SIGBUS`, which do **not** unwind). | Marked with the `ffi` effect. Third-party dependencies require a human-reviewed, per-version `vouch` line in the consumer's `xo.mod` (`XO1316`). |
| **`std/native` internals** | Operates below the safe Xo abstraction boundary (raw pointers, syscalls, runtime tables). Part of the TCB. | Restricted to the standard library; user modules cannot bypass safety without `use c`. |
| **OOM & stack overflow** | **Not recoverable** as a `Result` or `task.isolate` fault. Exhausting host memory or stack space terminates the process. | Enforce request/input size limits in application code and OS resource limits (`ulimit`, cgroups, containers/VMs). |
| **Reference cycles via shared handles** | Safe values cannot form cycles, **but** storing a closure inside a `Mutex`, `Atomic`, or std handle that captures the handle itself creates an uncollected cycle (memory leak, not memory corruption). | Break cycles explicitly before dropping owners; detect in CI with `xo test --check=leak`. |
| **External OS & physical state** | Xo cannot prevent filesystem TOCTOU races, other processes modifying files/env/sockets, wall-clock jumps, OS secret-store policy flaws, or network/hardware faults. | Validate external inputs at boundaries; use atomic file operations and OS sandboxing where defense-in-depth is required. |
| **Side channels** | Timing, cache, and power side channels are outside the language's general guarantee. | Use `std/crypto` constant-time primitives for secret comparisons and cryptographic operations. |
| **Explicit developer opt-outs** | `.ignore_err("reason")` discards errors; `requires(debug)`/`ensures(debug)` are elided in `--release`; passing full `Os` grants broad authority. | Review `.ignore_err` calls, keep security-critical checks as plain `requires`/`ensures`, and pass narrowest sub-capabilities (`Fs`, `Net`, `Clock`). |

---

## 4. Guarantee Summary Matrix

| Property | Safe Xo | With `use c` (FFI) | Notes |
|---|---|---|---|
| Data-race freedom | Guaranteed | Voided in C | Enforced via value semantics + `Mutex`/`Atomic`/`Chan` |
| Memory safety (no UAF/OOB/UB) | Guaranteed | Voided in C | RC + bounds/overflow checks; cycles via shared handles leak |
| Effect & capability isolation | Guaranteed | Consumer-vouched | Enforced via `Os` capabilities, `uses`, `xo.mod` locks & `vouch` |
| Deterministic scheduling | Guaranteed in `xo test` | Not guaranteed in C | `--seed=N` / `--explore=N`; real I/O is externally non-deterministic |
| Resource exhaustion (OOM / stack) | Process terminates | Process terminates | Outside language recovery; bound inputs and use OS limits |
