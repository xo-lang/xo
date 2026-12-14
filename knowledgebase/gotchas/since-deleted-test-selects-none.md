# `xo test --since` ran no test for a change that only deleted a test

Status: Observed (2026-12-14, task #2198; ds-1's push 176c5818b0)

Symptom: a push whose only change deleted a test from
std/float16_test.xo passed its gate with the gate's stdfast step running
no float16 test: `xo test --since=BASE --std-module=float16` selected 0.

Cause: --since (compiler/xo/since.xo, decision 0701) runs a test when it
is new or edited or names a changed declaration. A deleted test is a
changed declaration, but no test names it (tests do not name tests), so
nothing reached a survivor and the selection was empty, the same as a
change to no source.

Fix: since_selection runs every test when a changed `_test.xo` file
selects none (why_all `F changed and selects no test`). Pinned by
cmd/xo TestXoTestSince's "a deleted test" case, which fails on an xo
before the fix ("ok: 0 passed" where every remaining test should run).
