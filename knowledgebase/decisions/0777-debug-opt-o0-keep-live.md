# 0777: native --opt=O0 keeps named variables live for the debugger

Status: Accepted (owner, 2026-12-01, xw decision #571; Xo Lang 2, task #245). Stub: details follow with the change.

## Decision (as the owner gave it)

- `--opt=O0` on the native backends (arm64, x86_64) keeps each named
  variable's last binding live to the function's returns, and changes
  nothing else.
- Programs `xo debug` builds itself use O0 by default.
- A stop in a binary not built with O0 shows
  `<optimized out: last used at LINE>` for a variable past its last use.
