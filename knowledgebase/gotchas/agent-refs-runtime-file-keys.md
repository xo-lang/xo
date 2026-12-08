# xo refs at a std/native position: "not a file of the checked program"

Status: Observed (2026-12-07, #1699; fixed 2026-12-08, task #1708).

## Symptom

`xo refs std/native/log.xo:202:4` from the checkout's root failed with
"not a file of the checked program", while `xo def` and `xo type` of the
same position answered. From any directory but the root (cmd/xo, a
test's working directory), `xo refs` and `xo def` of a position in
std/native/llrt failed the same way, though `xo refs pool.park_wait`
found it.

## Cause

Two things. A refs position under the root keeps the root as the
checked directory (so importing modules are searched), and the root's
check never loads std/native. And the session keys a runtime module's
files (native/..., not `is_std`) by their std path joined to the working
directory (compiler/cli/servers/lsp.xo check_view_excluding), so an
absolute path matched only when the working directory was the
checkout's root.

## Fix

compiler/cli/servers/agent.xo: a refs position in a std/native file
checks the file's own directory, as def and type do; a position in an
llrt file preloads its native/llrt module; at_position also tries the
file's std key and that key under the working directory. Test:
cmd/xo TestAgentRefsNativePosition.
