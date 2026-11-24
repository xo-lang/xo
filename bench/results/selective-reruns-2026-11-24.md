# Selective reruns: changed binaries between full tiers (2026-11-24)

Task #609, decision 0737 step 1. How many golden and std test binaries
change between the commits of consecutive full tiers, and what a rerun of
only the changed ones would save.

## Method

- Commits: the 10 full tiers 918 to 928 (921 and 922 tested the same
  commit): fcb74a9509, 2bd6ca2fa0, e16a72414b, 2684f8e6ba, 18f919d9b6,
  926beac0a0, 7e1c1ce2e0, 1df67288a1, ea2410c5ba, 2522406b50. Seven of
  them are tier merge commits that are not on main; a local carrier
  commit brought them to the host.
- Host: the linux/amd64 host only, one job per commit (the lane's 45
  minute plain lease, #379). At each commit xo was built with the seed,
  every cache off and XO_SEPCOMP=0.
- Goldens: every golden of internal/llvm/testdata/golden (860) built for
  arm64 (linux/arm64, cross linked), llvm and amd64. The llvm backend
  builds only for its host without a sysroot, so the llvm column is the
  LLVM backend for linux/amd64, a proxy for the tier's linux/arm64 llvm
  step.
- Std: every std module's test binary (`xo test --std-module=std/M`, the
  binary hashed by an XO_TEST_EXEC wrapper instead of being run).
- Compare: SHA-256 of each binary with the build-info id masked (0657's
  rule, `(\{"id":"|, id )[0-9a-f]{24}` to zeros). A binary that failed to
  build on either side, or exists on one side only, counts as changed.
  Not measurements: 8 `use c` arm64 goldens (cannot be cross linked:
  native_sqlite, native_sqlite_file, use_c_add, use_c_bytes, use_c_enum,
  use_c_libc, use_c_names, use_c_stdio), std/sqlite (C), and dns and udp
  (every test skips without --real, so there is no binary).
- Scripts: scripts/sel609.sh and scripts/sel609std.sh on branch xw1-609
  (not on main); counts from ~/xo-lead/notes/xw-1/609-compare.py.

## Results

Changed binaries per pair (changed of compared; 609-compare.py):

| pair | arm64 | llvm | amd64 | std | all |
|---|---|---|---|---|---|
| fcb74a9509..2bd6ca2fa0 | 860/860 | 860/860 | 860/860 | 8/61 | 2588/2641 |
| 2bd6ca2fa0..e16a72414b | 136/860 | 132/860 | 128/860 | 7/61 | 403/2641 |
| e16a72414b..2684f8e6ba | 8/860 | 0/860 | 0/860 | 1/61 | 9/2641 |
| 2684f8e6ba..18f919d9b6 | 863/863 | 863/863 | 863/863 | 61/61 | 2650/2650 |
| 18f919d9b6..926beac0a0 | 9/863 | 863/863 | 9/863 | 1/61 | 882/2650 |
| 926beac0a0..7e1c1ce2e0 | 863/863 | 863/863 | 863/863 | 61/61 | 2650/2650 |
| 7e1c1ce2e0..1df67288a1 | 862/862 | 862/862 | 862/862 | 61/61 | 2647/2647 |
| 1df67288a1..ea2410c5ba | 866/866 | 866/866 | 866/866 | 61/61 | 2659/2659 |
| ea2410c5ba..2522406b50 | 866/866 | 866/866 | 866/866 | 61/61 | 2659/2659 |
| total | 5333/7763 | 6175/7763 | 5317/7763 | 322/549 | 17147/23838 |

72% of all compared binaries changed. 6 of 9 pairs changed every arm64 golden; the rest changed 0.9% to 15.8% of them.

Tier time a rerun of only the unchanged binaries' tests would save
(609-hours.py: each step's tier seconds times the unchanged share of the
binaries that drive it; cmd and stdcov counted at half):

| pair | llvm | selfhost | stdwasm | gen | cmd | stdcov | saved s/tier |
|---|---|---|---|---|---|---|---|
| fcb74a9509..2bd6ca2fa0 | 0 | 0 | 490 | 0 | 666 | 492 | 1648 |
| 2bd6ca2fa0..e16a72414b | 2871 | 1886 | 499 | 375 | 679 | 501 | 6812 |
| e16a72414b..2684f8e6ba | 3392 | 2219 | 555 | 442 | 754 | 557 | 7919 |
| 2684f8e6ba..18f919d9b6 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 18f919d9b6..926beac0a0 | 0 | 2217 | 555 | 441 | 754 | 557 | 4524 |
| 926beac0a0..7e1c1ce2e0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 7e1c1ce2e0..1df67288a1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 1df67288a1..ea2410c5ba | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| ea2410c5ba..2522406b50 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

Mean saved: 2323 s per tier, 1.29 h per day at 2 tiers a day.

