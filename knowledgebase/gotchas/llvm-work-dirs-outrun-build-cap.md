# A failed or killed LLVM build leaves its work directory, and churn kept them out of the prune's reach

Status: Observed (host 2, 2026-12-04, task #1300)

Symptom: host 2's `~/.cache/xo/build` held 24 GB under a 1 GB cap
(`OFF_PRUNE_CAPS build:1`) and /work fell to 6.7 GB free; ds-2's #1298
gate failed with rc 6. The prune ran before every job and logged no
build removals.

Cause: xo writes an LLVM build's IR into `build/KEY/llvm...-w-HEX`
(one directory per build) and removes it after the link, but not when
clang or the link fails or the build is killed (main.xo leaves it "for
the prune"). 991 such directories, each an 80 MB `prog.ll`, were all
under an hour old: the cap's lru keeps everything inside its 60 minute
floor (and a whole entry where anything changed within it, #809), and
new ones arrived faster than old ones aged out.

Fix: offload-prune.sh `work_dirs` removes `llvm*-w-HEX` directories
(and their `-modules`/`-imports` siblings) on every walk once nothing in
one changed or was read for `OFF_PRUNE_WORK_MIN` (15) minutes and no
process works in its entry. A running build's clang holds its module
open, so live_entries protects it. Test: offload-prune_test.sh case 8.
