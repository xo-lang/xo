# The thin LTO link of xo ran one backend a core and was OOM-killed at 21 GB

Status: Observed (2026-12-01, task #1100)

Symptom: `xo build --backend=llvm ./compiler/xo` (split modules, thin
LTO) was OOM-killed at the link on host 2 (24 GB) at every revision
(#1096), at about 21 GB, while every module's clang stayed under 0.9 GB.
On host 3 (20 cores) the same link peaked at 23.8 GB and took 143 s.

Cause: with `-flto=thin` each module's clang writes bitcode and the link
does all the code generation, one ThinLTO backend a core by default.
xo's `XO_LLVM_JOBS` bound (default_jobs, sized at 3.5 GB a clang) applied
to the compiles only; nothing bounded the link's backends, about 1.4 GB
each for xo.

Fix: the split link passes `-Wl,-plugin-opt=jobs=N` (ELF) or
`-Wl,/opt:lldltojobs=N` (lld-link): N is `XO_LLVM_JOBS` when set, else
link_jobs (compiler/xo/split.xo): three quarters of memory, less what xo
holds at the link, at 2 GB a backend, at most the cores. What
dominates is the backend count, about 1.4 GB each: the link of xo at
336b6cd2e8 on host 3 by `-plugin-opt=jobs=N` (notes/xo-lang-2/l1100-link1.log):

| jobs | link | peak |
|---|---|---|
| 1 | 888 s | 2,570 MB |
| 2 | 479 s | 3,880 MB |
| 4 | 270 s | 6,946 MB |
| 8 | 164 s | 12,566 MB |

Bounding the link by the compile bound (1 job on host 2) built xo there
in 1,170 s, the link 895 s at 2.6 GB (notes/xo-lang-2/l1100-host2.log):
fits, but slow, hence the separate count. With the default count (XO_LLVM_JOBS
unset, host 2 alone, d0fdf9952b) xo built in 313 s, the link 185 s at
11.4 GB (notes/xo-lang-2/l1100-host2d.log). ld64 (darwin) keeps its default. Tests: cmd/xo
TestLTOLinkJobs (the flag on the link; failed at 336b6cd2e8) and the
compiler/xo unit test "the thin LTO link's backends fit the memory left".
