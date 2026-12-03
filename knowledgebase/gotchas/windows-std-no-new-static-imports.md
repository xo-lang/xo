# std must not add a static Windows import an older xo lacks

Status: Observed (2026-11-07)

## Symptom

On the Windows offload host, building xo from a branch failed with
`undefined symbol GetProcessHeap` from the seed xo and from the newest
earlier build, though the branch's own xo would have linked it.

## Cause

A Windows no-CRT build links with Xo's own PE linker, which resolves
imports only from the import table compiled into that xo
(compiler/macho/peimports.xo). xo on Windows is built by an older xo,
whose table predates the branch: a std/native file that declares a new
DLL function (here sys_windows.xo's HeapAlloc and GetProcessHeap for the
SQLite CRT shim) cannot link under it.

## Fix

Use functions an older table already has (the shim's malloc and free
went to libcmem, localtime to GetDynamicTimeZoneInformation), or add the
import to peimports.xo first and cut a seed before std uses it
(gotchas/seed-older-than-intrinsics.md is the same shape for runtime
intrinsics).

Or look the function up at run time, which needs no table entry and no
seed: std/native/llrt/winexport.xo's `win_proc(buf, "kernel32.dll",
NAME)` returns its address from the DLL's exports, called through
`rt.call_c2` or `rt.call_c4`, and five or six arguments go through
`call6_make()`'s trampoline (prof.xo for task #689; windows.xo's job
objects for std/proctree, task #740, observed 2026-12-02 when a static
AssignProcessToJobObject failed to link on the Windows host).
winexport.xo imports only raw, rt and sys_windows: llrt/windows.xo
reaching it through process.xo made an import cycle (XO0604).

compiler/macho/peimports.xo also holds entries added by hand that
scripts/win-import-table.py does not produce (crash.xo's
SetUnhandledExceptionFilter, IPHLPAPI.dll's GetAdaptersAddresses, whose
DLL name the SDK spells IPHLPAPI.DLL): regenerating the table drops them
and fails internal/repotest TestPEImportsCoverSysWindows. Since
2026-11-07 such imports are listed in scripts/win-imports-extra.txt, which
the generator reads, the generator writes `.dll` for any capitals, and
TestPEImportsMatchInputs fails when the table names anything its inputs
do not.
