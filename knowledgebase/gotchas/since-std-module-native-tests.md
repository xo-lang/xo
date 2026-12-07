# `xo test --since --std-module=std/M` failed on a change to std/native/M_test.xo

Status: Observed (2026-12-06, task #1652)

Symptom: the gate's stdfast step failed with `stdfast http: FAIL` and no
`--- FAIL` line; by hand, `xo test --since=BASE --std-module=std/http`
printed `running 2 test(s) a change reaches`, then `ok: 0 passed` and
`no tests in the std module std/http (--fail-empty)`, exit 1. The change
touched only std/native/http_test.xo.

Cause: compiler/xo/since.xo counted std/native/M_test.xo among module
std/M's files, so --since selected native/M's tests by name. The child
run of `--std-module=std/M` has none of them (those are module
native/M's tests, which stdfast runs in its own pass), ran zero tests,
and `--std-module` turns on `--fail-empty` (decision 0437).

Fix: since_std_candidates leaves std/native/M_test.xo out. A change there
is now outside what std/M tests, so every std/M test runs (std/http has
two); native/M's pass still selects by the change. Test:
compiler/xo/since_test.xo.
