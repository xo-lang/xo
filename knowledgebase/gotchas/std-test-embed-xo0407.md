# embed in a std test file failed as XO0407

Status: Observed (2026-11-24, task #816).

- **Symptom.** `const X: embed.Dir = embed("testdata/jpeg")` in
  std/jpeg_test.xo failed under `xo test --std-module=jpeg` with XO0407
  "`embed` is a module and cannot be called", while the same constant
  works in a user package's test (compiler/winres/winres_test.xo).
- **Cause.** Embed constants become literals in expand_embeds, which
  only the user module loader called; load_std, load_std_native and the
  llrt loader parsed a std module's test file but never expanded its
  embeds, so `embed(...)` reached the checker as a call of the std/embed
  module.
- **Fix.** load_std_tests expands the test file's embeds, and embed_dir
  resolves a std file's embeds under the std library directory (its path
  is `std/...` wherever the library is). std's sources still embed
  nothing (decision 0304 notes).
