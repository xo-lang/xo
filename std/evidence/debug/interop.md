kind: interop
module: debug
result: n/a
commit: 919091d5f
source: a89174d4d11113c74e71f783533fdbe8e5f113b919693e10bf9e4ed7f8043af2
date: 2026-12-06
host: darwin/arm64
command: go run ./scripts/stdproven interop -na "std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05)." debug
measure: std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05).

Interop evidence (decision 0769): not applicable. std/debug serves Xo's own profile container (application/x-xo-profile), not pprof: the toolchain's xo prof converts it to pprof files, so there is no pprof output of the module for Go's profile parser to read, and it speaks no other protocol (lead, 2026-12-05).
