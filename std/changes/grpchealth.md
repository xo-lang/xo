# std/grpchealth changes

## 2026-12-05: test: hostile health messages decode as protobuf-go's (task #1519)

- Kind: test (decision 0764 stage F)
- Commit: this push
- Found by: task #1519 (the grpchealth fuzz harness's cases, retired)
- Go reference: protobuf-go's unmarshal of grpc-go v1.83.2's HealthCheckResponse, HealthListResponse and HealthCheckRequest, internal/goref/grpchealth kinds response, list and request
- Test: std/grpchealth_test.xo "hostile health messages decode as protobuf-go's (task #1519)": 5000 cases on each of seeds 1 to 4 pass
- Timing: none
- Shipped in: not yet released

The property draws a status, a map entry or a service name and then
mutates the message (cut, a byte flipped or replaced, a byte added), and
compares what read_response, read_list and read_request read with what
protobuf-go reads from the same bytes: the status number, the sorted
NAME=N entries and the service the reference's fixed server would answer.
read_list is list's body, extracted so the property reads a message
without a server. TestGrpcHealthFuzz and its stdproven line are gone;
grpchealth's fuzz evidence runs this property instead.

## 2026-12-04: test: a Go-reference property against grpc-go v1.83.2's health.Server

- Kind: test
- Commit: this commit
- Found by: goref-gaps.md rank 21 (task #1449)
- Go reference: google.golang.org/grpc v1.83.2 health/server.go (Check, List, SetServingStatus, Shutdown, Resume), internal/goref/grpchealth
- Test: std/grpchealth_test.xo "a drawn sequence of health operations answers as grpc-go's server", `xo test --fuzz --ref --cases=5000` seeds 1 to 4
- Shipped in: not yet released

The property draws 1 to 31 operations on a fresh health server (set a
service's status, check, list, shutdown, resume) and compares every check
and list answer with the Go reference program's: the status numbers, the
sorted service list, and the not-found text. Tests only: no API or
behavior change.

## 2026-12-04: test: grpc-go's TestList status map as a module test

- Kind: test
- Commit: this commit
- Found by: task #1290 (test gaps; the module test had check/set/shutdown/resume and the list cap)
- Go reference: google.golang.org/grpc v1.83.2 health/server_internal_test.go TestList
- Test: std/grpchealth_test.xo "list shows the default service and each set status, as grpc-go's TestList"
- Shipped in: not yet released

List answers the default "" service as SERVING and each set name with its
status (UNKNOWN, SERVING, NOT_SERVING), four entries. server_test.go's
TestRegister has no API to port (the HTTP/2 test registers), and TestShutdown's
concurrent race is covered by the existing shutdown/resume test's ordering.

## 2026-11-18: fix: a canceled Watch is removed at once

- Kind: fix
- Commit: this push
- Found by: #152 grpchealth stress program (5 canceled watches stayed registered until the next status change)
- Go reference: grpc-go health/server.go Watch (returns on stream.Context().Done())
- Test: std/grpchealth_test.xo "check, list and watch over HTTP/2" (fails before: 5 watchers left, want 0)

## 2026-11-18: fix: list refuses a service name that is not UTF-8

- Kind: fix
- Commit: this push
- Found by: #152: the new grpchealth fuzz (TestGrpcHealthFuzz, seed 2) found list reading an invalid UTF-8 map key as ""
- Go reference: protobuf-go proto.Unmarshal (a proto3 string field must be valid UTF-8)
- Test: std/grpchealth_test.xo "list refuses a status whose name is not UTF-8" (fails before: read 1 statuses)
- Shipped in: not yet released

## 2026-11-17: fix: a field number over 536870911 fails to decode

- Kind: fix
- Commit: this push
- Found by: task #292: xo-4c's grpcreflect fuzz (TestGrpcReflectFuzz) found a field numbered 1,168,186,489 that
  protowire.walk reads, as protowire.ConsumeField does, and protobuf-go's proto.Unmarshal fails
- Go reference: protobuf-go internal/impl/decode.go (num > protowire.MaxValidNumber is errDecode)
- Test: std/grpchealth_test.xo (fails before: the bytes decoded)
- Shipped in: not yet released

the Check and List requests the server reads, and the responses the client reads fail with BadTag for a field numbered above 536870911 (protowire.MaxValidNumber), as protobuf-go's
proto.Unmarshal; before, the field was read (or kept as unknown). The messages are read with the new
std/protowire `fields`, walk with that check.

## 2026-11-17: feature: the gRPC health checking service (grpc.health.v1)

- Kind: feature
- Commit: this commit
- Found by: task #89 (std features line, grpc gaps in scripts/stdaudit/map.txt), decision 0546 item 5
- Go reference: google.golang.org/grpc v1.79.2 health/server.go and health/grpc_health_v1 (Apache 2.0)
- Test: std/grpchealth_test.xo (statuses, check, set, shutdown, resume, the 100 service list bound, Check, List and
  Watch over HTTP/2); internal/stdtest TestGrpcHealthInterop (Xo and grpc-go clients against Xo and grpc-go
  servers, all four pairings print the same lines)
- Shipped in: not yet released

New module: `new`, `set_serving_status`, `shutdown`, `resume`, `check`, `list` and `register` (Check, List and
Watch on a grpc.Server), and the client calls `check`, `list` and `watch`, with grpc-go's statuses, codes and texts.
