# 0772: XO_CACHE_HOME, one variable for where xo's caches go

Status: Accepted (lead, 2026-11-26, the five-function shape and the name; owner 2026-11-26, xw decision #466:
the work may go ahead; task #1014). Built by Xo Lang 1, 2026-11-26.

## Context

xo keeps its caches under `<user cache>/xo`: the build directories, the back-end cache, test binaries and the
run cache, the Go backend's cache, the module cache, the C binding cache, `xo dev`'s, the LSP's copy of std, the
watch and serve state, and the rest of toolchain.md's cache table. `<user cache>` comes from the environment:
`$HOME/Library/Caches` on macOS, `$XDG_CACHE_HOME` or `$HOME/.cache` on Linux, `%LocalAppData%` on Windows.

Some caches have a variable of their own (`XO_BUILD_DIR`, `XO_BACKEND_CACHE_DIR`, `XO_BIN_CACHE`, `XO_GOCACHE`,
`XO_MODCACHE`, `XO_CBIND_DIR`); most do not, and none moves them all. Two things showed the gap on 2026-11-26:

- A sandbox (xo-lang/llm:bench/xo-multistep, task #1010) that allowed writes only inside its directory and set
  `XO_BACKEND_CACHE_DIR` there: `xo test` failed on `<user cache>/xo/build` (gotcha
  sandbox-xo-writes-under-user-cache.md). The way out was to give the sandboxed xo a `HOME` inside the sandbox,
  which moves every other program's files too.
- The rule for running an old xo ("with a private XO_BACKEND_CACHE_DIR deleted afterwards") moves the back-end
  cache only: the old xo's build directories and test binaries still land in the shared cache.

## Decision

`XO_CACHE_HOME=DIR`: when it names an absolute directory, DIR stands where the user cache directory stands,
for every cache of xo. The caches are then the directories below `DIR/xo`, with the names they have under
`<user cache>/xo` (`DIR/xo/build`, `DIR/xo/backend`, `DIR/xo/mod`, ...). It reads like `XDG_CACHE_HOME`: a home
for caches, not the xo directory itself.

- An empty or relative value is not used (the user cache directory stands); no error.
- The per-cache variables still win over it, each for its own cache.
- Unset, nothing changes.
- It is read where the user cache directory is worked out, not where a cache's path is built: the four
  functions in compiler/ that return that directory (compiler/hostpath `user_cache_dir`, compiler/xo tools.xo
  `user_cache_dir`, compiler/cli/servers `user_cache_dir`, compiler/cli/modules `ModCtx.user_cache_dir`) and
  the module cache's own lookup (`check.cache_base`, given to `set_mod_env` where `$XDG_CACHE_HOME` was). A
  cache added later is below it without knowing of it. The Go side (test drivers, scripts) asks
  `internal/cachehome.UserCacheDir` in place of `os.UserCacheDir`.
- It is not a code generation input: it says where files go, not what is in them
  (TestCodegenInputsClassified lists it as "none"). `xo test`'s result cache keys on every `XO_*` variable, so a
  run with it set does not reuse a result kept without it.

## Consequences

- A sandbox, a bisect step with an old xo, a cold timing run and two worktrees that must not share anything
  each need one variable. A sandbox that must also keep the C compiler's and linker's files inside still sets
  `HOME` (the gotcha says which is for what).
- `xo dev clean` and the pruning walk the root in effect, since both start from the same functions.
- Every site that built a path from the user cache directory was read for this change: each appends
  `xo/NAME`, so nothing that is not xo's moves with the variable. Four test files keep `os.UserCacheDir` (the
  Windows cross toolchain's download under `xo/winxc`, the REPL's config test, one test's `XO_BIN_CACHE`
  default): they place test fixtures, not xo's caches.
- An old xo (before this decision) ignores the variable: the old-xo rule keeps naming
  `XO_BACKEND_CACHE_DIR` beside it until the oldest xo in use reads `XO_CACHE_HOME`.

## Alternatives

- `XO_CACHE_DIR` standing where `<user cache>/xo` stands (the first proposal): about 40 sites build
  `"<user cache>/xo/NAME"`, each would change, and a site added later could miss it.
- Reading `XDG_CACHE_HOME` on macOS too: one line, but it moves every macOS user's caches the day they set that
  variable for another program.
- A variable for each cache that lacks one: more variables, and the next cache forgets its own.
- Only documenting `HOME` (the gotcha as it was): leaves the old-xo rule incomplete.
