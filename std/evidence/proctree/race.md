kind: race
module: proctree
result: pass
commit: 409a73f8649a581778559accebab61c9341fa1db
source: 3d331e41d79645336bf604dfcb14f97948bc5a63aac6575949444e07b702c59d
date: 2026-12-05
host: darwin/arm64 (macOS 27.2.0)
race runtime: xo's --race on this host (not the Linux runtime of scripts/race-runtime.sh)
command: sh scripts/evidence-proctree.sh race
measure: std/proctree_test.xo under --race on llvm, 9 tests, 0 data races, 0 failures; the stress program under --race for 5 min, 339 trees, 0 faults, 0 leaked processes

Race evidence (decision 0616): std/proctree_test.xo under --race (ThreadSanitizer), then std/evidence/proctree/stress under --race. The stress program's resident set is not sampled on this host (no /proc).

- tests under --race, llvm: ok: 9 passed, 0 failed, 0 skipped
- stress program under --race, 4 tasks: proctree stress: 339 trees spawned and stopped by 4 tasks in 5 min, 0 faults, 0 leaked processes, pass
