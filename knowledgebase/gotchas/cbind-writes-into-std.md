# A `use c` binding of a std module is written into std

Status: Observed (2026-11-08, tier 60; again 2026-11-11, tier 69; 2026-12-06). Fixed at the cause by decision 0791.

Symptom: internal/arm64 TestSepcompDefault failed in the full tier with
"the default build did not ask the std cache: std variant: miss, the
whole program is built" and passed alone. Its `xo dev stdcache --conc=0`
had built over std's tree at 340 files; `--conc=1` and the default build
a minute later saw 341, the newest
`std/native/.xo/cbind/c_xo_sqlite_045d638a.xo`.

Cause: a binding's cache is `<module root>/.xo/cbind` unless
`XO_CBIND_DIR` is set (compiler/cli/bind cbind.xo cache_dir), and std's
module root is std itself. A parallel test that built std/sqlite (a std
variant build binds it too) wrote its binding there, and std's tree key
(stdcache.xo std_tree_lines) counts every `.xo` file under std, so the
key changed between the test's variant build and its own build. A
checkout's std (a seed's, a developer's) meets the same once: a first
std/sqlite build writes the binding into std, and the next default build
rebuilds std's variants. A release's std does not: release.sh ships the
binding in lib/xo/std/native/.xo/cbind (decision 0534 stage 2). Checked
2026-11-08 with the 0.44.0 darwin-arm64 archive and its std made
read-only: a std/sqlite program builds and runs, writes nothing under std,
and binds no header again.

Fix (tests): internal/xotool's init sets `XO_CBIND_DIR` to
`<user cache>/xo/test-cbind` when it is unset (bindings are named by their
content, so processes share it), and TestStdRecordBindRetry, which set it
empty, uses a directory of its own. A test that sets `XO_CBIND_DIR=""` on
purpose (the default location's tests) uses a copied std or its own
module.

Fix (the key, 2026-11-08): std_tree_lines keys std's C headers and no file
under a `.xo/` directory (stdcache.xo std_tree_file). A binding is made
from its header and link paths (bind.std_key), so the headers stand for
it, and writing it no longer changes the key.

Seen again (2026-11-11, tier 69, Xo Lang 2): cmd/xo TestWholeBuildWindowsPDB
failed with "unchanged: run cache hit false, want true", miss reason
"directory listing changed: .../std/native": std/native/.xo/cbind/
c_xo_sqlite_045d638a.{c,xo} appeared in the tier's fresh checkout mid test
(the run cache key covers std/native's listing, which std_tree_file's
`.xo/` exclusion does not reach). Some process ran without the tests'
XO_CBIND_DIR. It passed alone.

Fix (2026-11-11): internal/xotool writes the binding before any test, as a
release ships it (EnsureStdBinding, from Ensure and for XO_CLI: an `xo
build` of a std/sqlite program with XO_CBIND_DIR="" and no binary cache;
needs clang, else one line on stderr), so no later process writes it; and
cmd/xo's TestMain fails the package when its tests add any path under the
std tree, naming the paths.

Observed 2026-11-23 (task #829): a check that walks std/native with
`filepath.Glob("*.xo")` also matches the git-ignored `std/native/.xo`
cache directory (Go's `*` matches a dot name), so TestLLRTOwners failed
with "read ../../std/native/.xo: is a directory" in a gate's repo step.
Skip directories and dot names in any std/native walk.

Seen again (2026-12-06, the 0.59.1 cut's cmd recheck on host 2):
TestStdRecordKeepsCBinding's second build printed `cache stdx header
failed`: a build beside it wrote std/native/.xo/cbind, changing
std/native's mtime, one of the std record header's directory stamps.
Reproduced by touching std/native while the test runs.

Fix (the cause, decision 0791, task #1648): a std binding std does not
ship is written and read under `<user cache>/xo/cbind-std`, so no build
writes into std; sqlite-prebuilt.sh and EnsureStdBinding name std's
directory with XO_CBIND_DIR where they want it there. The header failure
now names its stamp (`header failed (dir .../std/native)`). Test: cmd/xo
TestStdModuleUseC.

Seen again (2026-12-06, the 0.59.1 recuts at an unpublished version commit, three Mac runs,
the last with a private XO_CBIND_DIR): `cache stdx header failed (dir
<XO_CBIND_DIR>)`. The std record's header stamped the directory of every
module it covers, std/sqlite's binding module included, whose directory is
the binding cache: any binding added there (a parallel test, another
build, another std's binding in the shared <user cache>/xo/cbind-std)
failed the header. Product-side too: a user's concurrent builds share that
cache.

Fix (task #1650): std_header (compiler/check export.xo) stamps a binding
module's one declaration file, not its directory. Test:
TestStdRecordKeepsCBinding, now hermetic (its own XO_CBIND_DIR, bound
before the first recorded build), adds another binding to the cache before
build 3 (fails at the base with the cut's message, passes).
