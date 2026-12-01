# xo in a sandbox still writes under the user cache

Status: Observed (2026-11-26, xo-lang/llm:bench/xo-multistep's sandbox, task #1010)

## Symptom

`xo test .` (or `xo run .`) under `sandbox-exec` with writes allowed only
inside a sandbox directory, and `XO_BACKEND_CACHE_DIR` set to a directory
in it, ends with

```
xo: /Users/NAME/Library/Caches/xo/build/74b4d3d4130fb316: permission denied
```

`xo check .` in the same sandbox works, and so does `xo run .` when an
earlier run outside the sandbox left its build there (the cache is read,
not written), which hides the failure until a source changes.

## Cause

`XO_BACKEND_CACHE_DIR` moves one cache, the back-end cache. xo's other
writes each have their own root, by default under `<user cache>/xo`: the
build directory (`XO_BUILD_DIR`), the test binaries and run cache
(`XO_BIN_CACHE`), the Go backend's cache (`XO_GOCACHE`), the module cache
(`XO_MODCACHE`) and the rest of toolchain.md's cache table. No one
variable moves them all. `<user cache>` itself comes from the
environment (compiler/xo tools.xo `user_cache_dir`): `$HOME/Library/Caches`
on macOS (`XDG_CACHE_HOME` is not read there), `$XDG_CACHE_HOME` or
`$HOME/.cache` on Linux, `%LocalAppData%` on Windows.

## Fix

Since decision 0772 (2026-11-26) one variable moves all of xo's caches: `XO_CACHE_HOME=SANDBOX/.cache` puts
them below `SANDBOX/.cache/xo`. That is the fix when only xo's own writes are in the way (a private or cold
run, an old xo in a bisect). A sandbox that denies writes outside itself usually needs the next paragraph as
well, since the C compiler, the linker and other tools xo starts have caches of their own under `HOME`.

Give the sandboxed xo a home inside the sandbox: `HOME=SANDBOX/.home`
(and `XDG_CACHE_HOME=SANDBOX/.home/cache` for Linux), with `TMPDIR`
inside it too. Every default root then falls inside the sandbox, and a
variable added later does too. Keep that directory from one run to the
next when cold builds matter: xo-lang/llm:bench/xo-multistep's `fresh` leaves it, so
only a sandbox's first build is cold (its whole self-check takes 5 s).
Setting `XO_BUILD_DIR` alone moves the path in the message and the next
write fails instead.

A deny-by-default sandbox is how this was found: the denied path names
the cache. Test a sandbox with a source the outside has never built.
