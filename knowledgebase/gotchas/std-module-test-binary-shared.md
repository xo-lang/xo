# Parallel `xo test --std-module` runs overwrote each other's binary

Status: Observed (2026-10-20)

Symptom: `xo test --std-module=M` for several std modules at once, from
the same directory, failed at random: tests reported "no test with this
index" or a property failed on case 1. Each module passed alone. Seen
when TestFrontCacheAcrossPrograms first ran the std modules' tests eight
at a time; it failed the same way with XO_BACKEND_CACHE=off and on
main's xo, so it was not the front end cache.

Cause: the native build directory (compiler/xo cache.xo build_dir) is
keyed by the program's directories, the mode and variants. A
`--std-module` test names no directory, so every std module's test
binary in one working directory went to the same build directory and
name, and one run executed another module's binary.

Fix: build_native passes `std-module=M` as a build directory variant.
TestFrontCacheAcrossPrograms runs the std modules' tests in parallel and
covers it.

## Two trees, one module (Observed 2026-12-04, task #1337)

Symptom: a gate on host 2 failed `xo test --real --std-module=std/grpc`
with "no test with this index" on its last 5 tests: the binary it ran
had 41 tests (grpc_test.xo as of 2026-11-24) where the tree had 46. The
run cache entry that build stored held the right binary (the same
SHA-256 as the passing rerun's), and a rerun passed.

Cause: the variant named the module but not the std tree, and a
`--std-module` build names no directory, so every checkout on a host
(each gate's tree under /work) testing one std module linked
`<user cache>/xo/build/<hash>/bin/xoprog.test`. Another tree's build
replaced it between this build's link and its run.

Fix: main.xo std_module_variant adds the absolute std root to the
variant (native and wasm test builds). Test: compiler/xo
builddir_test.xo (fails with the module-only variant).
