# Docker's default seccomp profile blocks AF_VSOCK sockets

Status: Observed (2026-12-15)

## Symptom

A linux/arm64 program dialing `vsock:1:5500` in `docker run` (Docker
Desktop on the Mac) failed with `dial vsock 1:5500: socket: Operation not
permitted`, though the kernel has vsock and vsock_loopback.

## Cause

Docker's default seccomp profile allows socket(2) only for listed address
families; AF_VSOCK (40) is not one, so socket returns EPERM. With the
profile off, a dial to CID 2 (the host) still fails with EPERM at connect
in Docker Desktop's VM, while CID 1 (loopback) works.

## Fix

Test vsock in Docker with `--security-opt seccomp=unconfined` and CID 1:
a listener in the same container (python3's `socket.AF_VSOCK` bound to
`VMADDR_CID_ANY`, port 5500) and the program dialing `vsock:1:5500`.
A dial to CID 2 needs a real VM whose VMM serves vsock (decision 0824).
