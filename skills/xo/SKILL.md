---
name: xo
description: Write, check, fix, and test Xo applications using the xo CLI workflow, Go-to-Xo idioms, capability/effect plumbing, and contract verification.
---

# Writing Xo Applications

Use this skill when creating or editing `.xo` code. Prefer the compiler's structured diagnostics and machine fixes over guessing syntax or signatures.

## 1. The Agent Loop

Always iterate with `xo` in this order:

1. **Check (machine-readable):**
   ```sh
   xo check --json ./...
   ```
   Returns `{"modules":[...],"diagnostics":[...],"errors":N,"warnings":N}` with stable `XO####` codes, exact spans, notes, and machine fixes. Use `--wip` mid-edit to downgrade unused bindings/values (`XO0110`, `XO0209`) to warnings.
2. **Apply unambiguous fixes & format:**
   ```sh
   xo fix ./...          # applies check fixes round-by-round + runs xo fmt
   xo check --fix ./...  # fix, format, and report what remains in one step
   ```
   `xo fix` automatically propagates missing `uses` clauses (`XO0701`), imports, and mechanical rewrites. Use `xo explain XO####` for long-form error docs.
3. **Inspect types, defs, callers, and effects (LSP / CLI):**
   - In editors/IDEs: `xo lsp` (LSP 3.17: diagnostics, quick fixes, hover, def, refs, rename, symbols, formatting).
   - From the shell: `xo query type|def|callers|effects|api ...`, `xo doc <mod>`, `xo symbols <dir>`.
4. **Test (deterministic by default):**
   ```sh
   xo test ./...                  # deterministic scheduler, fake/mocked capabilities, auto-fuzzes contracts
   xo test --explore=20 ./...     # search 20 concurrency interleavings
   xo test --real ./...           # grant real OS capabilities to tests that declare effects
   xo test --check=all ./...      # native RC checks: use-after-free, heap guard pages, leak check
   ```
   Shrunk contract failures are saved to `regressions_test.xo`. Use `xo build --release` for optimized native binaries.

## 2. Top Go-to-Xo Mental Shifts

| Go habit | Xo rule |
|---|---|
| `nil` pointers / zero-value maps | **No `nil`.** Use optionals `T?` (`Some(x)` / `None`), `x ?? default`, or `match`. `m[k]` on `Map` is rejected; use `m.get(k) -> V?`. |
| `val, err := f()` (ignorable) | **No ignored errors.** Fallible return is `T ! E` (`Ok(v)` / `Err(e)`). Propagate with `?`, handle with `r ?? e => fallback`, or discard explicitly with `.ignore_err("reason")`. |
| Mutable slices/maps & pointers | **Value semantics + RC (no GC).** `let` is immutable, `var` is rebindable. `List[T]` and `Map[K, V]` are value types (`m.put(k, v)`, not `.set`). No `&x` pointers or shared mutable aliases. |
| Global vars + `sync.Mutex` | **No global mutable state.** Share mutable state only via `Mutex[T]`, `Atomic[T]`, or `Chan[T]` passed by parameter. Access `Mutex` inside `m.with(fn(var s) { ... })`. |
| `go f()` + `context.Context` | **Structured concurrency.** Spawn inside `task.scope(fn(sc) { ... })`; no task outlives its scope and cancellation flows down automatically. |
| `switch` (missing cases compile) | **Exhaustive `match`** over `enum` sum types (`match e { A(x) => ..., B => ... }`). |
| `t.Fatalf` / `assert` | **Tests use `test "name" { expect(cond) }`.** `assert` is not a builtin; use `expect(x == y)`. |
| `os.ReadFile(...)` anywhere | **No ambient authority.** Pass capabilities (`os.fs`, `os.net`, `os.clock`, ...) from `fn main(os: Os)`. |
| `:=`, `func`, `interface{}` | Use `let`/`var`, `fn`, generics `[T]`, and `Str` / `Int` / `Float` / `Bool` / `Bytes`. String interpolation is `"hi ${name}"`. |
| Build tags (`//go:build`) | All `match target.os` arms are type-checked for every target. |

## 3. Effect & Capability Plumbing

Every side effect is tracked in the type system:

- **Built-in effects:** `fs` (`fs.read`, `fs.write`), `net` (`net.dial`, `net.listen`), `clock`, `rand`, `env`, `proc`, `stdio`, `secrets` (`secrets.read`, `secrets.write`), `ffi`, `log`, `sync` (closures capturing `Mutex`/`Atomic`/`Chan`), `server`.
- **Declaration rule:**
  - `pub fn` and interface methods **must** declare `uses ...` (omitting `uses` means **pure**).
  - Private `fn` and closures have their effects **inferred**.
  - Let `xo fix` write or update `uses` clauses when `XO0701` fires.
- **Capability passing:** `fn main(os: Os) !` receives the root `Os` handle. Pass the narrowest sub-capability (`os.fs`, `os.net`, `os.clock`, `os.stdio`, `os.env`, `os.proc`, `os.rand`, `os.secrets`) into helper functions so unit tests can substitute fakes or run pure logic without `--real`.
- **Supply-chain ceilings:** Dependencies cannot silently gain new effects; `xo.mod` records effect locks (`xo mod accept-effects`) and requires explicit `vouch` lines for any dependency using `use c`.

## 4. Contract Idioms

Use contracts directly on function headers:

- **Domain validation (typed error):** returns `Err(e)` to callers instead of faulting:
  ```xo
  pub fn withdraw(bal: Int, amt: Int) -> Int ! BankErr
    requires amt > 0 else BankErr.InvalidAmount(amt: amt)
    requires amt <= bal else BankErr.InsufficientFunds(bal: bal, amt: amt)
    ensures |res| res >= 0
  {
    Ok(bal - amt)
  }
  ```
- **Invariant checks (fault on violation):** omit `else ...` when a violation is a programmer bug (`requires idx >= 0`, `ensures |r| r.len() == xs.len()`).
- **Debug-only expensive checks:** use `requires(debug)` / `ensures(debug)` if a check should be elided under `xo build --release`. Plain `requires`/`ensures` stay active in both debug and release builds.
- **Automatic fuzzing:** `xo test` fuzzes functions with contracts (`--cases=N`) and writes minimized counterexamples into `regressions_test.xo`.

## 5. Starter Template

Create a module with `xo init example.com/notes`, then add `main.xo` and `main_test.xo`:

```xo
// main.xo
use std/http

pub struct Note {
  pub id: Int
  pub body: Str
} derive Json

pub enum NoteErr {
  EmptyBody
  NotFound(id: Int)
}

fn (e: NoteErr) status() -> Int {
  match e {
    EmptyBody => 400
    NotFound(_) => 404
  }
}

fn (e: NoteErr) display() -> Str {
  match e {
    EmptyBody => "note body cannot be empty"
    NotFound(id) => "note ${id} not found"
  }
}

pub struct Store {
  notes: Mutex[Map[Int, Note]]
}

pub fn new_store() -> Store {
  Store{notes: Mutex.new({})}
}

pub fn (s: Store) add(id: Int, body: Str) -> Note ! NoteErr
  requires body.trim() != "" else NoteErr.EmptyBody
{
  let n = Note{id: id, body: body}
  s.notes.with(fn(var m) { m.put(id, n) })
  Ok(n)
}

pub fn (s: Store) get(id: Int) -> Note ! NoteErr {
  s.notes.with(fn(m) { m.get(id) }) ?? return Err(NoteErr.NotFound(id: id))
}

fn main(os: Os) ! {
  let store = new_store()
  let _ = store.add(1, "hello xo")?
  var r = http.router()
  r.handle("GET /notes/{id:Int}", fn(req) -> http.Response ! NoteErr {
    http.json(200, store.get(req.param_int("id"))?)
  })
  os.stdio.println("listening on :8080")
  http.server(os.net.listen(":8080")?, r).serve()?
}
```

```xo
// main_test.xo
test "store add and get" {
  let s = new_store()
  let n = s.add(1, "ship it") ?? _ => { expect(false); return }
  expect(n.body == "ship it")

  let got = s.get(1) ?? _ => { expect(false); return }
  expect(got.id == 1)

  expect(s.add(2, "   ").is_err())
  expect(s.get(99).is_err())
}
```

Verify with:

```sh
xo check --json . && xo test .
```

## 6. Common Diagnostics & Quick Fixes

| Code | Meaning | Fix |
|---|---|---|
| `XO0701` | Undeclared effect in `pub fn` or closure | Run `xo fix ./...` (auto-adds `uses ...` to declaration and callers) |
| `XO0110` / `XO0209` | Unused binding/import or unused value | Prefix with `_`, handle `Result`, or use `xo check --wip` mid-edit |
| `XO0406` | `??` mismatch between `Option` and `Result` | `Option` uses `x ?? default`; `Result` names the error `r ?? e => fallback` |
| `XO0601` | Missing method (e.g. `.set`, `assert`) | Xo uses `Map.put(k, v)` and `expect(cond)` in `test` blocks; run `xo doc <Type>` |
| `XO1316` | Unvouched `use c` in a dependency | Audit the dependency version and add a `vouch` line to your `xo.mod` |

For full language and stdlib details, run `xo doc <std/mod>` or `xo explain XO####`, or consult `spec/core.md` and `spec/std.md`.

