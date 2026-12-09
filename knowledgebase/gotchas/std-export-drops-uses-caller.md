# std's export dropped a function's `uses caller` flag

Status: Observed (2026-12-08, xo-lang-1, task #1822; public full run
48169871027)

## Symptom

An edit build of a program using std/http (TestCompilerEditNoTreesRebuild
building compiler/xo, TestFeCacheStdEditXo) failed with:

```
error XO1510: a function disagrees with this build's definitions (...):
http.error_response[Never]: ... call of log.error with 2 arguments for 3 parameters
```

## Cause

`uses caller` (decision 0800, 321e327495) is an object flag
(`ObjFlags.track_caller`) set while resolving a signature. std's export
record (compiler/check/export.xo) writes each object's flags one by one
and had no line for the new one. A build that read std from the record
saw `log.error` as an ordinary function and lowered its calls without the
hidden call-site argument, while `log.error`'s body, lowered from source,
takes it.

## Fix

The record writes and reads `track_caller` (export v20). A test in
compiler/check/export_test.xo checks the flag comes back. A new
`ObjFlags` bit, or any object field, needs its line in both
`ExW.obj` and `ExR.obj` of export.xo, and an `EXPORT_VERSION` bump;
see also std-export-drops-object-fields.md and
std-record-drops-module-flag.md.
