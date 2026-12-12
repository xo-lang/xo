kind: fuzz
module: proctree
result: pass
commit: 5bc100489d2efded9aa088a2e5a7876f005b2744
source: 0ec21178f72227ffd8f0f95e774d4b471ca2cb5f8f5f53d5c95eae569f68764e
date: 2026-12-11
host: darwin/arm64 (macOS 27.2.0)
command: sh scripts/evidence-proctree.sh fuzz 2 21
measure: std/proctree_test.xo 5000 cases per seed on arm64,llvm, seeds 2 to 21, 0 mismatches

Long fuzz evidence (decision 0616): std/proctree_test.xo's argument and environment property, each case running /bin/sh with generated arguments and variables and comparing the bytes the child sees (od hex) with Go's os/exec through internal/goref/proctree.

- seed 2: 5000 cases on arm64,llvm, pass
- seed 3: 5000 cases on arm64,llvm, pass
- seed 4: 5000 cases on arm64,llvm, pass
- seed 5: 5000 cases on arm64,llvm, pass
- seed 6: 5000 cases on arm64,llvm, pass
- seed 7: 5000 cases on arm64,llvm, pass
- seed 8: 5000 cases on arm64,llvm, pass
- seed 9: 5000 cases on arm64,llvm, pass
- seed 10: 5000 cases on arm64,llvm, pass
- seed 11: 5000 cases on arm64,llvm, pass
- seed 12: 5000 cases on arm64,llvm, pass
- seed 13: 5000 cases on arm64,llvm, pass
- seed 14: 5000 cases on arm64,llvm, pass
- seed 15: 5000 cases on arm64,llvm, pass
- seed 16: 5000 cases on arm64,llvm, pass
- seed 17: 5000 cases on arm64,llvm, pass
- seed 18: 5000 cases on arm64,llvm, pass
- seed 19: 5000 cases on arm64,llvm, pass
- seed 20: 5000 cases on arm64,llvm, pass
- seed 21: 5000 cases on arm64,llvm, pass
