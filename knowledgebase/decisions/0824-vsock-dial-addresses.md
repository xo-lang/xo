# 0824: Linux AF_VSOCK dial through `vsock:CID:PORT` addresses

Status: Accepted (2026-12-16: the owner, xw decision #913; proposed
2026-12-15 on branch `vsock-dial`; ships in 0.63, decision #911).

## Context

Visor (a VMM written in Xo) runs a guest agent in Linux VMs, built with
`xo build --targets=linux/arm64` as a static ELF with no C library
(decision 0243). The agent talks to the host over virtio-vsock (host CID
2, port 5500). Xo had no AF_VSOCK, so the agent spawned a python3
one-liner as a bridge, which fails on guests without python3. The other
routes are closed: `use c` cannot cross link from darwin and glibc's
dynamic linking breaks NixOS guests; `use go` is gone; std/native/llrt is
std internal and user code cannot import it.

The socket machinery is already in Xo: sock.xo's raw system calls,
netconn.xo's nonblocking connect plus poll wait (connect_wait), and its
connection handle, which `Conn` reads, writes, closes and sets deadlines
on. A vsock stream socket behaves as a TCP one on all of those paths.

## Decision

`Net.dial` and `Net.dial_timeout` accept an address `vsock:CID:PORT`,
both decimal 32 bit numbers (`vsock:2:5500` dials port 5500 of the host
from a guest). It is the pattern of `unix:PATH` (decision 0190): an
address prefix in the existing dial, no new type and no new function, and
the result is the same `Conn` a TCP dial returns.

- netconn.xo vsock_dial: socket(AF_VSOCK 40, SOCK_STREAM | SOCK_NONBLOCK
  | SOCK_CLOEXEC, 0), connect to a struct sockaddr_vm (sock.xo
  sockaddr_vm: 16 bytes little endian, u16 family 40, u16 0, u32 port,
  u32 cid, 4 zero bytes), EINPROGRESS waited for by connect_wait under
  the dial's limit, then conn_new.
- Outcomes: connected is `Ok(Conn)`; nothing listening is `Refused`
  (virtio-vsock reports the peer's reset, ECONNRESET, where TCP reports
  ECONNREFUSED; both map to Refused); the limit passing is `Timeout` for
  `dial_timeout` and `Io("dial vsock CID:PORT: i/o timeout")` for
  `dial`'s own 30 seconds, as TCP's (decision 0406); other errors are
  `Io("dial vsock CID:PORT: connect: TEXT")`; a malformed address is
  `Io("dial vsock ADDR: address ADDR: want vsock:CID:PORT, decimal 32 bit
  numbers")`.
- Off Linux (darwin, windows, freebsd, wasip2) the program compiles and
  the dial is `Io("dial vsock CID:PORT: AF_VSOCK is Linux only")`. The
  check is a match on `target.os`, so no target needs a stub and no new
  `rt.*` intrinsic exists (nothing to lower in the wasm runtime; netwasi.xo
  returns the same error).
- `Conn.local_addr` and `remote_addr` of a vsock connection are
  `vsock:CID:PORT`.
- `Net.only`: an entry `vsock:CID:PORT` admits exactly that address; host
  entries never admit a vsock address and vsock entries never admit a host
  (decision 0190's rule for `unix:`).
- `listen("vsock:...")` is `Io("listen vsock ...: vsock addresses are for
  dial only")`: the consumer needs a client only.
- FakeNet (`xo test` without `--real`) treats the address as any other:
  Refused without an in memory listener there.

## Consequences

- An Xo program cross built for linux/arm64 or linux/amd64 reaches a
  vsock service with `os.net.dial_timeout("vsock:2:5500", 5s)` and uses
  the `Conn` exactly as a TCP one. Verified end to end on linux/arm64 in
  Docker (vsock loopback, CID 1, a python listener; seccomp unconfined,
  see gotchas/docker-seccomp-blocks-af-vsock.md): connect, write, read,
  addresses, and Refused with no listener.
- `TCP_NODELAY` is still set on the socket by conn_new; vsock refuses it
  and the result is ignored, as for Unix sockets.
- CID names (`host`, `local`, `any`) and hex are not accepted; adding them
  later is compatible.

## Alternatives

- `os.net.dial_vsock(cid, port, timeout)`: typed numbers, but a second
  dial entry point beside `dial` and `dial_timeout`, a new prelude method
  with its native lowering, and no `Net.only` story without a new list
  kind. The address form reuses all of that, and the parse is strict.
- A `std/vsock` module: user code cannot reach netconn's handle without a
  new export, and the Conn would differ from TCP's.
- Keep the python3 bridge or a systemd proxy in the guest: the status quo
  the consumer wants to leave (no python3 on minimal guests).
- vsock listen: no consumer yet; the address form leaves room for it.
