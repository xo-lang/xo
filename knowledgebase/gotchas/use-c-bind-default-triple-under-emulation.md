# use c: a header read for the machine's triple, not xo's

Status: Observed and fixed 2026-12-02 (task #736, windows/arm64 VM)

## Symptom

TestUseCWin32 on the windows/arm64 VM failed compiling the adapter of
`use c "w.h"` (an umbrella of `<windows.h>`):

    cffi/cgc/xo_c_w_*.c: error: no member named 'Cpsr' in 'struct _CONTEXT'

The same test built on the windows/amd64 host.

## Cause

The VM's offload xo is an amd64 build (it runs under emulation; MSYS's
`uname -m` says x86_64), so its own target is windows/amd64, and the
adapter compile passes `--target=x86_64-pc-windows-msvc`. The binding,
though, ran clang with no `--target` for a build for the host
(cbind_cross_flags returned nothing when the target was the host), and
the machine's clang defaults to aarch64-pc-windows-msvc: windows.h was
read for arm64, so the generated accessors named arm64's CONTEXT fields.

## Fix

compiler/xo clang.xo cbind_cross_flags names the triple of a Windows
host's own build (x86_64-pc-windows-msvc or aarch64-pc-windows-msvc), so
the header is read for the same target the adapter is compiled for. Test:
compiler/xo cffi_test.xo "a windows build reads use c headers for its own
triple". Other hosts still read their headers with clang's default.
