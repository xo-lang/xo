# A pushq xostale rebuild can fail on its seeds and pass on a retry

Status: Observed 2026-12-05 (task #1450).

## Symptom

pushq, after rebasing a worktree, found bin/xo stale and rebuilt it with
xotool; the rebuild ended rc 1 and pushq refused the push:

```
pushq 01:38:43 ds-2-1450@87522 (before the lane): bin/xo is not built from the rebased tree (xoclicheck: XO_CLI=~/xo-wt/ds-2-1450/bin/xo is stale: it was built from sources with key 7e21bc4ee81a5610 (commit 2a9dca1b08d0075346b6f876234cf1e943ab3962), but ~/xo-wt/ds-2-1450 has key 415ba8f94e6d728f now (HEAD ddb500ebf2aa6d1237077ac3ffbf7f604fa02e4b): com): rebuilding it (go run ./scripts/xobuild)
pushq 01:40:22 ds-2-1450@87522 (before the lane): refused: bin/xo did not build from the rebased tree (~/xo-lead/agents/pushq-xobuild.87522.log)
```

xotool tried the newest earlier checkout build, then the release seed,
and both failed:

```
xotool: the newest earlier build ~/Library/Caches/xo/checkout/50ca18e0a50c0cf6/xo failed (exit status 1
	xo: `_xo_wasi_udp_open` is named in `netwasi.udp_open` but no function of the program defines it (the runtime call rt.wasi_udp_open: no backend lowers it, so call it through its std wrapper); 4 more); trying the next seed
xotool: the prebuilt seed of s3://xo-seeds-ACCOUNT_ID failed (the built xo cannot build a program: exit status 1
	xo: the inlined arm64 module does not verify (5 errors; the first: netconn.conn_new: b2: v22: Int = funcaddr @xo_x_nc_conn_free: funcaddr of a symbol that no C ABI export has, or not an Int); failing the build (XO_INLINE_STRICT=1)); trying the next seed
xobuild: xotool: no seed built xo ...
  the prebuilt seed of s3://xo-seeds-ACCOUNT_ID (.../Library/Caches/xo/seeds/0.58.0-59c8b0d5/darwin-arm64/tree/xo/bin/xo)
```

## Cause

Not the tree and not main. Pure origin/main 6e26dfbdd6 built
compiler/xo with the same 0.58.0 darwin seed, with the shared cache and
with a private XO_BACKEND_CACHE_DIR, and both results smoke-built a
hello under XO_INLINE_STRICT=1 (exit 0); main's compiler also built a
hello against the branch's std. The failures sat in the rebuild's seed
path (an older checkout xo 50ca18e0a50c0cf6 building newer std, then the
release seed's SmokeXo check) and did not reproduce: the retry after the
rebase onto 6e26dfbdd6 rebuilt bin/xo with the same shared cache and
passed xostale, the fast checks and the push. The release seed was the
same one, so the one observed difference was the seed choice order and
the cache state left by the failed attempt, not the sources.

## Fix or workaround

Rerun pushq once before investigating: a xostale rebuild that fails on
its seeds is not a verdict on the tree. If it fails a second time,
isolate the cache with a private XO_BACKEND_CACHE_DIR (pushq-env.sh
keeps XO_* variables, so exporting it reaches xobuild) and compare with
a pure origin/main build at the same seed. The job's log is
~/xo-lead/agents/pushq-xobuild.PID.log, and the
xotool output with the seed names is
~/xo-lead/agents/pushq-xobuild.PID-cmd.log.
