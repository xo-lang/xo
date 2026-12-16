# std/term/vt changes

## 2026-12-16: new: the API of std/term/vt, a terminal emulator, as a stub (decision 0827, task #2324)

- Kind: new
- Commit: this commit
- Found by: task #2324 (owner split, 2026-12-16)
- Go reference: github.com/charmbracelet/x/vt v0.1.0
- Test: none yet (every function faults "not implemented"); the oracle test comes with checkpoint 1
- Shipped in: not yet released

std/term/vt has its proposed API (decision 0827, accepted): `new`, `write`, `replies`, `events`, `resize`, `text`, `render`, the cursor, the scrollback, `send` and `draw`. Every function faults until the port lands.
