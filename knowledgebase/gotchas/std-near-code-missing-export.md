# An llrt edit fails every build: "funcaddr @xo_x_nc_conn_free: funcaddr of a symbol that no C ABI export has" (near code)

Status: Observed (2026-12-11, Lang 1, task #2018)

## Symptom

After any edit of std/native/llrt/dns.xo (one comment was enough), a
program without the network failed to build on the Mac under
`XO_INLINE_STRICT=1` (every xo the Go tests run, and xotool's seed smoke,
so pushq refused with "bin/xo did not build from the rebased tree"):

    xo: the inlined native module does not verify (5 errors; the first:
    netconn.conn_new: b2: v22: Int = funcaddr @xo_x_nc_conn_free: funcaddr
    of a symbol that no C ABI export has, or not an Int)

An xo with a cold cache (no std variant yet), or `XO_STD_NEAR_CODE=0`,
built the same program.

## Cause

The edit takes the narrowed near build (decision 0780, darwin only):
`--phase-times` says `near code: 3 of 57 module(s) built from source:
native/dns native/llrt/dns native/llrt/netconn`. gen_module's
`arm64.drop_unreached_keep` kept every function of those modules as a
root, so netconn.conn_new, whose `rt.fn_addr("nc_conn_free")` names
cabi_net's export, stayed in a program that never builds cabi_net's
exports (ssa build.xo importer_built: only a program that uses the
network). The verifier refused it; the link would have left the symbol
undefined (the C runtime has no weak definition of it).

## Fix

compiler/arm64/reach.xo `cannot_run`: a code set function that names a
C ABI export the module does not build, or calls one that does, is no
keep root (that program never runs it). Test: reach_test.xo "a near
build keeps no code set function that names a C ABI export the program
does not build".

To check a near build by hand: `xo dev stdcache --conc=0` and
`--conc=1` with `XO_STD=` a clean std, then `xo build --phase-times`
against the edited std (the "near code:" line names the code set).

A second case (2026-12-14, #2163: cabi_c's `rt.sym_addr`) led to a wider
fix: a runtime module in the code set builds the full code set
([std-near-code-runtime-module.md](std-near-code-runtime-module.md)).
