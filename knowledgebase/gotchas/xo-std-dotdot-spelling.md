# XO_STD spelled with `..` broke a warm `xo test` about 1 run in 10

Observed and fixed 2026-12-06 (task #1626).

## Symptom

`xo bench --ab A B -- test DIR` reported `round 1: B: exit 1` (and, once
bench printed the failing run's stderr, `std/prelude.xo:1395:31: error
XO0601: module `task` has no type `Group``). The same `xo test` by hand
passed every time. On host 2, 10 warm edits each with
`XO_STD=BIN/../std` failed 1; with XO_STD absolute or unset, 0 of 10.

## Cause

`xo bench` stages A and B as copies and sets `XO_STD=<binary's
dir>/../std` for each (bench.xo `std_beside`). `check.std_dir` returned
XO_STD as given, while every path the checker joins under it is cleaned
(load.xo `join`), so the std directory and the paths of its files were
spelled two ways. Which comparison mixed a record's `task` module with
the source's prelude, and why only about 1 run in 10, was not traced:
the cleaned spelling removed it (0 of 30).

## Fix

`check.std_dir` cleans XO_STD, and `--std=` is cleaned the same way
(compiler/xo opts.xo). `xo bench` now prints a failed run's last stderr
lines (`fail_why`), where it printed only `exit N`.
Tests: compiler/check locate_test.xo (fails at the base), compiler/cli/bench
bench_test.xo.
