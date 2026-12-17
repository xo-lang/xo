kind: interop
module: term/vt
result: pass
commit: b601d78ec
source: 2f4137067303a5f1aa25725da88462eccb771f3a507bb3759960523712f8b9c3
date: 2026-12-17
host: linux/arm64 host 4
command: go run ./scripts/stdproven interop -host "linux/arm64 host 4" term/vt
measure: github.com/charmbracelet/x/vt v0.1.0 through internal/goref/termvt: 20,000 generated sessions of the property test (every snapshot's text, render, cursor, cell widths and links, every scrollback line, the replies and the events), every answer matched, 25s

Interop evidence (decision 0769): std/evidence/term/vt/interop/run.sh, the last 40 lines of its output.

```
ok: 1 passed, 0 failed, 0 skipped
measure: github.com/charmbracelet/x/vt v0.1.0 through internal/goref/termvt: 20,000 generated sessions of the property test (every snapshot's text, render, cursor, cell widths and links, every scrollback line, the replies and the events), every answer matched
```
