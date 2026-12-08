# A std edit during a build gave old bodies the new std's front end key

Status: Observed and fixed (2026-12-08, task #1810)

Symptom: `xo run .` of golden grpc_connect failed with XO1510, "call of
log.error with 2 arguments for 3 parameters" in http.error_response[Never],
http.serve_conn_isolated and three more, after std/log's `uses caller`
(9adfa9869a) gave log.error a hidden third parameter. The tree had been
settled for minutes; the next two runs passed (not explained: the
poisoned entries persist in the stress repro below).

Cause: the front end cache keys a std body by std_tree_sum, a hash of
every std file's interface read from disk (decision 0271), plus the
body's own text. The sum was read after the checker had read std, so a
std file edited in between (a rebase or checkout under a running build)
paired bodies lowered against the old std with the new std's key, and
those entries replayed in every later build of the new std, in any
worktree (the key names std's files as `std/REL`, not by place). The
reverse order (the sum of the old std, the checker's new std) replayed
the old std's entries the same way. XO1510 (decision 0342) caught the
stale calls. Repro: ~/xo-lead/notes/xo-lang-1/t1810/flip.sh (std/log
flipped while 8 builds run on one cache): 2 of 24, 1 of 48, 2 of 64 and
4 of 64 builds failed XO1510; with XO_FE_CACHE=off 0 of 128; with the
fix 0 of 64.

Fix: std_sum_checked (compiler/xo bcache.xo) compares each std file the
checker read (SrcFile.iface) with the sum's hash of it and, on a
difference, keys std's bodies by the checker's interface closure for
that build (`cache fe: ... std changed during the build` under
--phase-times). Test: TestFeCacheStdEditDuringBuild (XO_FE_STD_SWAP
writes a std file between the check and the keys). Trap met on the
way: the checker names std's files "std/REL", not by the root path, so
a first version compared no file and passed every stress run but one.
