# use c: clang spells Windows header paths with backslashes

Status: Observed (2026-12-01, task #736)

Symptom: on native Windows, a local umbrella header (`w.h` of
`#include <windows.h>`) bound no functions: every `in` clause failed
with XO1110 "w.h declares no function CreateProcessW", and the module
had no members. The same program cross-built from the Mac (xwin
sysroot) bound fine.

Cause: clang for a Windows target names files in its JSON AST dump as
`C:\\Program Files (x86)\\Windows Kits\\...\\um\\winbase.h`. The bind
generator's dir_of splits only on `/`, so every such file had the
directory ".", the C library's directory set held ".", and
umbrella_files dropped every Windows SDK file.

Fix: umbrella_files and clib_dirs use decl_dir (compiler/cli/bind/
cbind.xo), which splits on `/` and `\`. Any new code comparing paths
from clang's dump must split on both separators; a test on the Mac
with `/` paths does not catch it (gen_test.xo "umbrella_files:
backslash paths").
