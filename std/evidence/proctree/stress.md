kind: stress
module: proctree
result: pass
commit: 409a73f8649a581778559accebab61c9341fa1db
source: 3d331e41d79645336bf604dfcb14f97948bc5a63aac6575949444e07b702c59d
date: 2026-12-05
host: darwin/arm64 (macOS 27.2.0)
command: sh scripts/evidence-proctree.sh stress 30 8
measure: 8 tasks for 30 min on each of arm64,llvm, 0 faults, 0 leaked processes (the process listing is not sampled on this host: no /proc)

Stress evidence (decision 0616): std/evidence/proctree/stress, trees spawned on the loopback listener's tasks and stopped again, each stop's result checked by the program itself, for 30 minutes per backend.

- arm64: proctree stress: 4742 trees spawned and stopped by 8 tasks in 30 min, 0 faults, 0 leaked processes, peak rss 0 MB (not sampled), pass, 30m0s
- llvm: proctree stress: 4760 trees spawned and stopped by 8 tasks in 30 min, 0 faults, 0 leaked processes, peak rss 0 MB (not sampled), pass, 30m0s
