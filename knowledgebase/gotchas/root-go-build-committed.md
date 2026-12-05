# A `go build` at the repo root gets committed

Status: Observed (2026-12-05)

- Symptom: a 4.8 MB arm64 Mach-O named `stdproven` sat at the repository
  root on main (877d13a1c4, task #1495), and every clone fetched it.
- Cause: `go build ./scripts/stdproven` (no `-o`) writes the binary into
  the current directory, and the commit used `git add -A`.
- Fix: build Go tools with `go run`, or `go build -o` a path outside the
  worktree; check `git status --short` before `git add -A`.
  internal/repotest TestNoTrackedBinaries (task #1539) now fails on a
  tracked Mach-O, ELF or PE file outside testdata. Two older build
  outputs, bench/perf/llvm/go/llperfgo (2026-10-08) and
  scripts/lead/heavyd/heavyd (2026-11-13, install.sh builds it from
  source), were removed in the same task; .gitignore lists all three.
