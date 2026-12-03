# A timed `xo dev goldens` run replays earlier passes unless forced

Status: Observed (2026-12-03, task #1207 A/B on linux/arm64 host 2; task #1239)

Symptom: an A/B of TestDevGoldensLLVM (cold sep=1, warm sep=1, sep=0)
reported every leg as "passes 1040 skips 0" in about 0.3 s, a 1 MB backend
cache, and a host memory peak equal to its baseline. A first run had two
legs at 0.3 s and one at 1,998 s, so the void legs looked like a host
problem at first.

Cause: `xo dev goldens` keeps a pass cache (decision 0209, lever 2;
compiler/cli/dev/key.xo): a program that passed is skipped while its key
is unchanged. The key holds the xo binary's bytes, the backend, flags,
host, std, the program's files and the build settings in BUILD_ENV
(XO_SEPCOMP, XO_SEPCOMP_LLVM, XO_BACKEND_CACHE), so a pass is never
reused across modes. It is reused across runs of the same mode: each leg
replayed passes recorded by an earlier run with the same xo and settings
(gate.sh is not an input of xo, so a measurement commit changing only
gate.sh keeps the key). The pass cache lives under the user cache
(`<user cache>/xo/dev/goldens`, else /tmp/xo-dev), not under
XO_BACKEND_CACHE_DIR, so making a fresh backend cache directory for a
"cold" leg does not clear it.

Fix: any run of `xo dev goldens` (or TestDevGoldens*) that measures time
or memory sets XO_DEV_FORCE=1 (the test passes it as --force), on every
leg of an A/B. Read each leg's pass count and time before trusting it: a
full LLVM run takes minutes, not a second. Gates keep the pass cache: it
is the point of lever 2 and is correct across modes.
