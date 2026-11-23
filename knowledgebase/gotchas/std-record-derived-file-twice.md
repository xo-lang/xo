# A std record's derived file came back as a second file

Status: Observed (2026-11-23, task #782)

Symptom: on the hourly linux/amd64 golden run at 9526c2a7e, 37 goldens
(proc_group, proc_read_deadline, websocket_stop, ...) that do not use
std/otlp failed to build with `internal: the trees of
proto_zero__AnyValueMsg are not where std's record says
(std/native/otlp.xo#derive)`. A rerun at the same revision passed all
863: the fault needs a std record declared by a program that uses
otlp (another golden of the same run) and a later build that takes the
`std_trees_rebuild` fallback (lower's `c.join_all_trees()`).

Cause: std's record lists every file of a module, the generated
`FILE.xo#derive` too, and load_std_record makes each one an unloaded
file the record's objects point at. ensure_tree parses `FILE.xo` and
add_derived_file pushed the expansion as a new file of the same path:
the record's copy stayed unloaded with no tree (it cannot be read from
disk), so joining any derived function faulted. A build that only
joined trees of files on disk never noticed.

Fix: add_derived_file fills the record's unloaded file of that path in
place. Test: internal/arm64 TestStdTreesRebuildDerived (a record
declared with otlp, then a build with XO_STD_TREES_TEST=1).
