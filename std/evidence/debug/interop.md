kind: interop
module: debug
result: n/a
commit: f91c0035c
source: 0763e797bc7e00aff8b029335ccc610a8d12474d7e40e02d175ac9c23084878e
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -na "std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05)." debug
measure: std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05).

Interop evidence (decision 0769): not applicable. std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05).
