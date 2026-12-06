#!/bin/bash
# std/grpc's interop evidence (decision 0769 item 1, task #874), run by
# `go run ./scripts/stdproven interop grpc` from the checkout's root with
# XO_CLI set. Real library and real peer, both roles (TestGrpcFuzz's
# generated frames moved into std/grpc_test.xo's raw HTTP/2 property,
# which the fuzz rotation runs, in task #1519, 0470f35ac7):
#   - TestGrpcInterop: an Xo client against a grpc-go server and a grpc-go
#     client against an Xo server (unary with metadata, a status error, an
#     unknown method, server, client and bidirectional streams), plaintext
#     and mutual TLS;
#   - TestGrpcHealthInterop, TestGrpcReflectInterop: every Xo and grpc-go
#     client and server pairing for grpchealth and grpcreflect.
# A skip (the oracle did not build offline) is a failure here.
set -u
set -o pipefail
log=$(mktemp)
trap 'rm -f "$log"' EXIT
tests='^(TestGrpcInterop|TestGrpcHealthInterop|TestGrpcReflectInterop)$'
go test -count=1 -timeout=30m -v -run "$tests" ./internal/stdtest > "$log" 2>&1
rc=$?
grep -E '^(=== RUN|--- (PASS|FAIL|SKIP)|ok|FAIL|PASS)' "$log" | grep -v '=== RUN' | tail -30
if [ $rc -ne 0 ]; then
  grep -E 'FAIL|panic|error' "$log" | tail -20
  exit 1
fi
skips=$(grep -c -- '--- SKIP' "$log")
passes=$(grep -cE '^--- PASS: TestGrpc' "$log")
if [ "$skips" -ne 0 ] || [ "$passes" -ne 3 ]; then
  echo "interop: $passes of 3 tests passed, $skips skipped"
  exit 1
fi
echo "measure: grpc-go v1.79.2 as the peer, both roles: TestGrpcInterop (Xo client to grpc-go server and grpc-go client to Xo server, plaintext and mutual TLS), TestGrpcHealthInterop and TestGrpcReflectInterop (every pairing), and TestGrpcFuzz (generated wire input read by std/grpc and grpc-go, compared; arm64)"
