# Xo in Claude Code

A Claude Code plugin marketplace with one plugin, `xo-lsp`, which
registers `xo lsp` as the language server for `.xo` files. With it
Claude Code gets Xo's diagnostics after each edit it makes, and its
`LSP` tool answers definition, references, hover types and symbols in
Xo code.

- `.claude-plugin/marketplace.json`: the marketplace (`xo-lang`), listing
  the plugin.
- `xo-lsp/.claude-plugin/plugin.json`: the plugin's manifest.
- `xo-lsp/.lsp.json`: the server: `xo-lsp/launch/xo-lsp` for `.xo` files
  (language id `xo`).
- `xo-lsp/launch/xo-lsp`: starts `xo lsp` with the first xo of
  `$XO_LSP_XO`, the project's `bin/xo` (an Xo checkout), the project's
  `.tools/bin/xo`, then `xo` on PATH (the VS Code extension's order).
  Claude Code sets `CLAUDE_PROJECT_DIR` to the project. It writes one
  line to stderr naming the xo it started (version and commit), and a
  warning when the project's `bin/xo` was built from a commit whose
  `compiler/` or `std/` differs from HEAD's.
- `launch_test.sh`: the launcher's choice and warning against a fake xo
  (`sh editors/claude-code/launch_test.sh`; TestClaudeCodeLauncher runs it).
- `smoke.py`: checks the launcher and server over stdio (initialize, a
  diagnostic, definition, hover, shutdown, nothing but LSP frames on
  stdout): `python3 editors/claude-code/smoke.py [PROJECT_DIR]`.

## Install

Claude Code 2.1.283 or later (`claude --version`). From a checkout of
this repository:

```sh
claude plugin marketplace add ./editors/claude-code
claude plugin install xo-lsp@xo-lang --scope user
```

or in a session: `/plugin marketplace add ./editors/claude-code`, then
`/plugin install xo-lsp@xo-lang`, then `/reload-plugins`. A marketplace
added from a local path loads the plugin in place, so an edit here takes
effect at the next session or `/reload-plugins`.

To try it for one session without installing:
`claude --plugin-dir ./editors/claude-code/xo-lsp`.

## Check that it runs

- `/plugin`: `xo-lsp` is listed under Installed, and its Errors tab is
  empty.
- Edit a `.xo` file so it has a type error: Claude Code shows `Found N
  new diagnostic issues`.
- `claude --debug` logs to `~/.claude/debug/<session-id>.txt`; a server
  that fails to start is logged as `LSP server xo failed to start`.
- `xo-lsp: no xo found` on the server's stderr: build `bin/xo` (`go run
  ./scripts/xobuild`), set `XO_LSP_XO`, or put an xo on PATH.
- `xo-lsp: warning: .../bin/xo was built at ...`: the checkout was pulled
  without a rebuild, so Claude Code talks to an old server. Rebuild
  `bin/xo`, or, for a checkout nobody rebuilds (agents working in
  worktrees of it), set `XO_LSP_XO` to an xo kept current elsewhere.

## What it gives

Claude Code's `LSP` tool is read-only: definition, references, type
information at a position, symbols in a file or the workspace,
implementations and call hierarchies; rename and completion are not
among its operations, though `xo lsp` serves both to editors. Diagnostics
come after each edit Claude Code makes to a `.xo` file. `xo def`,
`xo refs`, `xo type` and `xo doc` stay the command line equivalents
(knowledgebase/infrastructure/tools/code.md).
