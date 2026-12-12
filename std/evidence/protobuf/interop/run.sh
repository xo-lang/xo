#!/bin/bash
# std/protobuf's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop protobuf` from the checkout's root
# with XO_CLI set. The real library: std/native/protobuf_test.xo's property
# test sends generated wire input (varints, tags, fixed values, bytes,
# fields, messages cut or mutated) and derive Proto messages to
# internal/goref/protobuf, which answers with google.golang.org/protobuf's
# protowire and dynamicpb; every answer must match. Protocol Buffers is an
# encoding, not a protocol: there is no peer to run in two roles.
set -u
set -o pipefail
out=$("$XO_CLI" test --std-module=std/protobuf --fuzz='google.golang.org/protobuf' --cases=20000 --ref 2>&1)
rc=$?
echo "$out" | tail -20
if [ $rc -ne 0 ] || ! echo "$out" | grep -qE '^ok: [1-9]'; then
  exit 1
fi
v=$(grep -oE 'google.golang.org/protobuf v[0-9][0-9.]*' internal/goref/protobuf/go.mod | head -1 | awk '{print $2}')
[ -n "$v" ] || { echo "interop: no google.golang.org/protobuf version in internal/goref/protobuf/go.mod"; exit 1; }
echo "measure: google.golang.org/protobuf ${v} through internal/goref/protobuf: 20,000 generated cases of the property test (wire reads and writes, unmarshal and marshal of derive Proto messages), every answer matched"
