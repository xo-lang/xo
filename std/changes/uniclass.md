# std/uniclass changes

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
