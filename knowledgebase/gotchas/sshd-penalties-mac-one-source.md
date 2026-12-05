# OpenSSH 10 PerSourcePenalties: behind Docker's port forward the Mac is one source

Status: Observed 2026-12-04 (task #1409).

## Symptom

offload.sh calls to host 3 failed one after another with "offload.sh:
sshd was down in container xo-host3: started it" and "no exit status
from the host (unreachable?)", exit 4, while sshd was running. A minute
later its banner answered again.

## Cause

OpenSSH 9.8 and later (host 3 runs 10.0p2) turn PerSourcePenalties on by
default: `crash:90 authfail:5 noauth:1 ... min:15`. Every connection
that does not log in (a `nc` probe, a banner read, each connection of an
`ssh-keyscan`, which opens one per key type) adds a second of penalty to
its source address. Once a source's penalty passes 15 s, sshd refuses
it until the penalty runs out. Docker Desktop's port forward makes every
connection from the Mac come from one address, so all agents share a
single penalty count. #1409's first resolver made about six such
connections per offload.sh call (nc, a keyscan of every type, plus the
old banner read), and offload_test.sh's back-to-back calls got the Mac
refused. The banner check took that for "sshd down".

## Fix

- offload-resolve.sh trusts an address it verified for OFF_RESOLVE_TTL_S
  (900 s) with no probe; ssh still checks the pinned key on every
  connection. A probe is one `ssh-keyscan -t TYPE` (one connection).
- The banner read before each call is gone. A container host's sshd is
  started through `docker exec` only when the key probe fails.
- scripts/lead/offload_probe_test.sh counts the probe connections per
  call with fake tools: one per host per TTL.
- Resolver tests run against fakes or a scratch sshd, never live host 3
  (lead, 2026-12-04).

Check a host's settings with `sshd -T | grep -i persourcepenalt` inside
it.
