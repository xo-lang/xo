# release-verify fails on a dry run's own setup

Status: Observed 2026-12-02 (lead, task #1169).

## Symptom

`scripts/release-verify.sh` on a darwin-arm64 archive from a trial
`scripts/release.sh` run fails `cmdxo-gate` with two tests:

- `TestAgentRootStdUseC`: `xo def --dir=REPO ...` exits 1 with "holds
  more than 6000 .xo files or 60000 entries".
- `TestBuildCCLinkOSOPaths`: a C file fails with `'stdlib.h' file not
  found`, compiled by the Windows cross clang.

## Cause

1. release.sh leaves `dist/` in the repository with each archive
   unpacked beside it. Six unpacked trees, each with a copy of std, push
   the repository past `xo def`'s entry guard, so the cmd/xo tests that
   look up std from the repository root fail.
2. The trial script sourced the Windows signing environment
   (`release-win.env`), which exports `XO_CLANG` for the Windows cross
   build. The verify step inherited it, and darwin builds then compiled C
   with a clang that has no macOS SDK.

## Fix

Run release-verify with `dist/` moved outside the repository (the
0.56.0 release kept its dist under the release notes directory), and
with `XO_CLANG`, `XO_WINSYSROOT` and `XO_WIN_CLANG` unset
(`env -u XO_CLANG -u XO_WINSYSROOT -u XO_WIN_CLANG ...`). With both, every
check passed except signing and notarizing, which an unsigned trial
fails by design.
