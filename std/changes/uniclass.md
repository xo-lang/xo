# std/uniclass changes

## 2026-12-03: test: the module's first test file (task #1328)

- Kind: test
- Commit: this push
- Found by: task #1328: std/uniclass had no _test.xo, so `xo test --std-module=uniclass` ran nothing
- Go reference: Go 1.26.11's unicode tables (Unicode 15.0.0) through internal/llvm/unicode_test.go's registry, and go/src/unicode/letter_test.go's upperTest, notupperTest, letterTest and notletterTest (BSD-3-Clause)
- Test: std/uniclass_test.xo: 4 tests, 0 skipped: 244 class names with their range count and CRC-32 (fold tables too), Go's letter_test code points read through Lu and L, and the first and last code point of the first and last range of 10 categories and 10 scripts with the code point just outside each
- Shipped in: not yet released

No behavior change. The case mapping and SimpleFold rows of Go's letter_test have no API here (class_of only names a table), so they are not ported.

## 2026-11-24: fix: a script is found by its canonical name, as Go 1.27 (b66)

- Kind: fix
- Commit: this push
- Found by: the owner's v0.55.1 evaluation, bug b66 (task #871)
- Go reference: Go 1.27 regexp/syntax unicodeTable (aliases.scripts)
- Test: std/regexp module tests "a script with an underscore is found by any spelling" and "Go's regexp on its Unicode classes" (fail before)
- Timing: none

The 45 Unicode scripts with an underscore in the name (`Old_Italic`,
`Linear_B`, ...) were missed by the name lookup, which drops underscores
before comparing, so regexp refused `\p{Old_Italic}` in every spelling.
std/uniclass now finds a script by its canonical name, as Go 1.27 does.

- Kind: fix
- Commit: this push
- Found by: #2203, from the #2181 oracle audit
- Go reference: Go 1.27 regexp/syntax unicodeTable (aliases.scripts)
- Test: std/uniclass "std/uniclass answers as Go's regexp class tables (reference internal/goref/uniclass)"
- Timing: none

Class names follow Go 1.27's regexp/syntax (aliases.scripts), which
resolves the 45 scripts with an underscore by canonical name. Go 1.26
rejects 46 of the names std/uniclass resolves (the 45 scripts plus
SignWriting), so the reference program resolves a script by canonical
name too: comparing against a 1.26 spelling would report Xo as inventing
names Go accepts.
