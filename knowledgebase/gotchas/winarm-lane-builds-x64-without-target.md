# The winarm lane built x64 goldens without --target

Status: Observed (2026-12-02, task #571, fixed by task #1148).

## Symptom

On the windows/arm64 VM (offload-winarm.env), goldens built by the lane
(agents/winarmsched.sh through offload-amd64.sh) passed, while the same
goldens built with `--targets=windows/arm64` failed
(http_timeout_handler, net_lookup_dial_timeout). The lane's programs were
x64 PE files (machine 0x8664) run under Windows' x64 emulation, so no
windows/arm64 code ran.

## Cause

The VM's xo is built by its seed, an x64 xo under emulation, so its host
target, and the default for `xo build` with no `--target`, is
windows/amd64. Task #1118's goldbackend switched the backend to the
native one on an arm64 Go but left the target to the host's default.

## Fix

offload-amd64.sh goldtarget passes `--target=windows/arm64` on an arm64
Go (XO_GOLDEN_TARGET, scripts/linux-goldens.sh), and archcheck fails the
run with one `NOTARCH NAME` line per golden whose PE machine is not
0xAA64; winarmsched.sh fails the lane on any NOTARCH line, even with an
exit status of 0. Tests: offload-amd64_test.sh (goldtarget, archcheck)
and winarmsched_test.sh (x64, x64rc0).

To check a windows/arm64 build by hand: the PE machine is the two bytes at
the `PE\0\0` signature plus 4 (`offload-amd64.sh --archcheck DIR
windows/arm64` over DIR/bin).
