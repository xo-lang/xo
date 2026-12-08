# std/protobuf changes

## 2026-12-08: test: proto.Size on a non-nil empty Any, 10 tests cited (task #1774)

- Kind: test
- Commit: this commit
- Found by: task #1774 (gotestparity: 16 of 27 named, 11 missing)
- Go reference: google.golang.org/protobuf v1.36.12 proto/size_test.go TestSizeAnyNonNilButEmpty and proto/. The cited ten are CloneOf, the three Legacy*Method tests, MarshalAppendAllocations, and the five Merge tests.
- Test: std/protobuf_test.xo's size row (TestAny with type_url 1 and value 2, size 5); the // go: block with ten reasons; gotestparity reports 27 of 27 named
- Shipped in: not yet released

## 2026-12-04: test: named Go rows for every field kind, packed repeated, maps, oneof and merge

- Kind: test
- Commit: this commit
- Found by: task #1329 (std test gaps)
- Go reference: google.golang.org/protobuf v1.36.12 (dynamicpb with deterministic marshal, a scratch go run)
- Test: std/native/protobuf_test.xo "proto3 scalar kinds: every FieldKind's tag and bytes, from Go", "a zero value writes nothing, and a plain message field is always written", "packed and unpacked repeated: Go's bytes in both directions", "oneof: the last member on the wire wins", "maps: Go's deterministic order sorts the keys", "merge_from: scalar replace, nested merge, list append, new map keys and unknown append, as Go", "malformed messages: a truncated varint, a bad wire type, a length past the end, a group mismatch"
- Shipped in: not yet released

The wire rows the random property test covered now have named cases with Go's
bytes: every FieldKind's tag and value, the zero omission, a plain nested struct
always written, packed and unpacked repeated read both ways, the oneof's last
member, deterministic map key order, and the four malformed inputs with their
kinds. A merge keeps dst's value for a map key in both where Go's proto.Merge
takes src's: recorded as xw ask #673, and that row is left out until answered.

## 2026-11-24: perf: unknown fields are kept in linear time

- Kind: perf
- Commit: this commit
- Found by: decision 0769 scaling evidence (std/evidence/protobuf/scaling, case unknown_keep; task #874)
- Go reference: protobuf-go v1.36.12 internal/impl (unknown fields appended to one buffer)
- Test: std/native/protobuf_test.xo "unknown fields are kept in linear time (scaling guard: unknown_keep)", failing before; "unknown fields keep their order and merge after the message's own"
- Shipped in: not yet released

`derive Proto`'s unmarshal rebuilt a message's `proto "unknown"` bytes for
each unknown field, so n unknown fields took n^2 time (3,000,000 ran past 9
minutes). They gather in one builder now: 1,500,000 take 15 ms and 10 times
as many 10.2 times as long. The bytes and their order are unchanged.

## 2026-11-24: fix: an enum field reads the varint's low 32 bits (b76)

- Kind: fix
- Commit: this commit
- Found by: the owner's v0.55.1 evaluation, bug b76 (task #871)
- Go reference: protobuf-go v1.36.12 internal/impl codec (an enum is int32(v))
- Test: internal/llvm golden proto_enum_int32 (protobuf-go's answers), failing before
- Shipped in: not yet released

`derive Proto` read an enum field's varint whole, so 2^33 + 1 was
`Other(v: 8589934593)` and marshaled back as that, where protobuf-go
reads `Red` (1). An enum is int32: the reader keeps the low 32 bits, as
it already did for an Int32 field; 2^32 - 1 is -1.

## 2026-11-17: feature: groups (`proto "N,group"`) and read_group

- Kind: feature
- Commit: this push
- Found by: task #109 (protocompile's groups behavior, decision 0530)
- Go reference: google.golang.org/protobuf v1.36.11 proto.Marshal and proto.Unmarshal of proto2 groups (dynamicpb), protowire.ConsumeGroup
- Test: golden proto_group (arm64, LLVM, wasm, Go parity): a group, a nested message in it, a repeated group and an Option group, bytes equal to protobuf-go's; an unknown group inside a group is skipped; an END_GROUP of another field and a missing end tag are errors; std/native/protobuf_test.xo ("read_group"); errorcheck proto_group
- Timing: none (the same writer and reader as a message field, with tags in place of the length)

`derive Proto`'s `group` option writes a message field as a proto2 group (editions' DELIMITED encoding): a START_GROUP tag, the fields, an END_GROUP tag of the same number, no length prefix. It applies to a message field alone, in an Option or in a List; a oneof or a map with it is `XO0422`. `protobuf.read_group(b, at, num)` is protowire's ConsumeGroup: the body as a view and the offset after the end tag.

## 2026-11-16: feature: message descriptors (descriptor, message_name)

- Kind: feature
- Commit: this push
- Found by: task #127 (decision 0683 item 2)
- Go reference: google.golang.org/protobuf v1.36.12 proto.MessageName, protoreflect.MessageDescriptor (FullName, Fields: Name, JSONName, Number, Kind, Cardinality, ContainingOneof, Message)
- Test: golden proto_descriptor (arm64, LLVM, wasm, Go parity): every kind derive Proto maps, zigzag and fixed, a list, a map, an enum, a oneof, a recursive field and a message list
- Timing: none (one small function per message, dropped when unused)

`protobuf.descriptor[T]()` returns a `MessageDesc`: the full name and each field's .proto name, protojson name, number, `FieldKind`, `Cardinality`, oneof and, for a message field, a function giving its descriptor. `protobuf.message_name[T]()` is proto.MessageName. The full name comes from `derive Proto(name: "pkg.Msg")`, else the module path and the type name. fieldmask's New, IsValid and Append, protojson's Any by name and prototext build on it (std's follow-ups).

## 2026-11-16: feature: unmarshal_with and UnmarshalOptions; fix: ProtoErr's text on the Go backend

- Kind: feature, fix
- Commit: this push
- Found by: task #127 (decision 0683 item 1); the Go backend's display found while gating it
- Go reference: google.golang.org/protobuf v1.36.12 proto.UnmarshalOptions (DiscardUnknown, RecursionLimit, AllowPartial)
- Test: golden proto_options (arm64, LLVM, wasm, Go parity): unknown fields kept, then dropped with discard_unknown; a 5 level message passes at limit 5 and fails at 4; the default options stop at 10001
- Timing: none (one more argument per nested message)

`protobuf.unmarshal_with[T](data, UnmarshalOptions{...})` is proto.UnmarshalOptions.Unmarshal: `recursion_limit` replaces the 10000 default, `discard_unknown` skips unknown fields instead of keeping them in the `proto "unknown"` field, and `allow_partial` has no effect (derive Proto has no proto2 required fields). On the Go backend a `ProtoErr` printed its variant's name (`Recursion`); it now prints protowire's text, as on the native backends.

## 2026-11-16: security: unmarshal stops at 10000 nested messages (protowire's RecursionLimit)

- Kind: security
- Commit: this push
- Found by: Xo Lang 3 (task #132): a message nested 8M deep (38 MB) overflowed the stack on arm64 and LLVM
- Go reference: google.golang.org/protobuf v1.36.12 encoding/protowire DefaultRecursionLimit, proto.UnmarshalOptions.RecursionLimit
- Test: golden proto_depth (arm64, LLVM): 10000 levels decode, 10001 and 100000 return ProtoErr.Recursion, and the same limit through a list field
- Timing: none (one compare per nested message)

derive Proto's decoder counts nested messages from 10000 down, as Go's
unmarshal does, and returns `ProtoErr.Recursion` ("proto: exceeded maximum
recursion depth") past the limit. Before, any peer could crash a program
that unmarshals untrusted protobuf by sending a deeply nested message.

## 2026-11-16: fix: valid_number accepts the reserved range, as protowire's Number.IsValid

- Kind: fix (behavior)
- Commit: this push
- Found by: TestStdAPICovered (the lead, 2026-11-16) asked for a corpus call; the new protoref case disagreed with Go on 19000, 19500 and 19999
- Go reference: google.golang.org/protobuf v1.36.12 encoding/protowire/wire.go, Number.IsValid (`MinValidNumber <= n && n <= MaxValidNumber`); the reserved range is protodesc's check for .proto declarations, not the wire's
- Test: corpus protobuf, validnum cases against internal/stdtest/protoref (failed 3 of 14 before, pass after); std/native/protobuf_test.xo's boundary table corrected
- Timing: none (two comparisons)

## 2026-11-16: feature: protobuf.size and protobuf.merge_from (proto.Size, proto.Merge)

- Kind: feature
- Commit: this push
- Found by: task #102 (std/protobuf features): stdaudit gaps proto.Size, MarshalOptions.Size, proto.Merge
- Go reference: google.golang.org/protobuf v1.36.12 proto/size.go, proto/merge.go
- Test: golden proto_size_merge (go, arm64, LLVM): size equals marshal's length; merge_from with scalars, a zero scalar, a nested message, a list and a map
- Timing: none (size is marshal's own sizes pass)

`protobuf.size(v)` is the length `marshal(v)` writes, from the derive's sizes
pass without writing bytes. `protobuf.merge_from(dst, src)` returns dst with
src's populated fields merged in by proto.Merge's rules.

## 2026-11-15: feature: field number range (protowire's MinValidNumber, MaxValidNumber, reserved range, Number.IsValid)

- Kind: feature
- Commit: this push
- Found by: scripts/stdaudit gaps protowire.MinValidNumber, MaxValidNumber, FirstReservedNumber, LastReservedNumber and Number.IsValid (decision 0655)
- Go reference: google.golang.org/protobuf v1.36.12 encoding/protowire wire.go (Copyright 2018 The Go Authors, BSD-style license)
- Test: std/native/protobuf_test.xo "valid_number" at every boundary (arm64, llvm; corpus protobuf on go)
- Shipped in: not yet released

`protobuf.valid_number(num)` and the four constants, as protowire declares them.

## 2026-11-15: feature: `ProtoErr` is an open enum (decision 0649)

- Kind: feature
- Commit: this commit
- Found by: decision 0649 (a new variant of a std error enum broke two SDKs, 0644's `ClientErr.Tls`)
- Go reference: none (Go's errors are values compared with errors.Is; Rust's `#[non_exhaustive]`)
- Test: compiler/check's open enum test; the open_enum golden; xo check over the programs that use the module

`ProtoErr` is declared `open`: a `match` on it outside std needs a `_` (or
binding) arm, warning XO0306 in 0.52 and an error after, so that std can
add a variant in a minor release without breaking a build. Matches that
already have `_` are unchanged.

## 2026-11-12: perf: derive Proto writes each field's key with its value

- Kind: perf, feature (put_key_varint, put_key_fixed32, put_key_bytes)
- Commit: this push
- Found by: XO_PROF=cpu of bench/perf/protobuf marshal on linux/arm64 host 1 after the word writers: the tag pushed alone, a byte at a time (cabi.obj_rs_push_byte 30% cumulative with obj.reserve)
- Go reference: protobuf-go's generated fast path appends a field's precomputed tag bytes and its value in one step
- Timing: bench/results/otlp-derive-2026-11-11.md sixth table: protobuf marshal 0.847, otlp traces 0.923, metrics 0.969 of main (linux/arm64 host 1, --ab)
- Test: protobuf corpus "the put_key_ forms write the tag then the value" (fields 1 to 536870911, wire 0, 2, 5, values each side of 2^49); the protobuf, protowkt, protojson, protodesc, protoparse, textproto and otlp corpora on go, arm64, llvm; goldens otlp_export, derive_empty_struct
- Shipped in: not yet released

`put_key_varint(out, key, v)`, `put_key_fixed32` and `put_key_bytes` take a field's key (`num << 3 | wire`) and
write it and the value (or the length prefix) together, as one `BytesBuilder.write_le` when the key is one byte and
the value fits beside it. The generated writers call them for every field, and a nested message's
`proto_kwrite__T` writes its key with its length, where each field pushed its tag alone. Output bytes are unchanged.

## 2026-11-12: perf: varints and fixed width values are written as one word

- Kind: perf
- Commit: this push
- Found by: XO_PROF=cpu of bench/perf/protobuf marshal on linux/arm64 host 1 (put_varint 43% cumulative, obj_rs_push_byte and obj.reserve per byte; the size pass only 12.7%)
- Go reference: protowire.AppendVarint and AppendFixed64 append each value with one append
- Timing: bench/results/otlp-derive-2026-11-11.md fifth table: protobuf marshal 0.856, otlp traces 0.972, metrics 0.916 of main (linux/arm64 host 1, --ab)
- Test: the protobuf (put_ forms against append_ forms, protowire's cases), protowkt, protojson, protodesc, protoparse, textproto and otlp corpora on go, arm64, llvm; goldens otlp_export, derive_empty_struct
- Shipped in: not yet released

`put_varint` gathers a varint of up to 8 bytes into one word and appends it with `BytesBuilder.write_le`
(a longer one writes its last bytes after); `put_fixed32` and `put_fixed64` are one `write_le` each. They pushed
a byte at a time. Output bytes are unchanged.

## 2026-11-11: perf: derive Proto computes each nested message's size once

- Kind: perf
- Commit: this push
- Found by: XO_PROF=cpu after the size pass (its size functions were about a third of otlp traces, recomputed per level)
- Go reference: google.golang.org/protobuf caches a message's size between Size and the append (XXX_sizecache)
- Timing: bench/results/otlp-derive-2026-11-11.md fourth table: protobuf marshal 0.851, otlp traces 0.856, metrics 0.897 of the size pass (linux/arm64 host 1, --ab)
- Test: the protobuf, protowkt, protojson and otlp corpora on go, arm64, llvm; derive goldens
- Shipped in: not yet released

The size pass records nested message sizes in order (`proto_sizes__T`) and the writer reads them back; output bytes
are unchanged.

## 2026-11-11: perf: derive Proto marshals in one buffer after a size pass

- Kind: perf
- Commit: this push
- Found by: decision 0549 item 3 (otlp metrics as derive structs measured 1.205 of the hand writer; the profile showed a Bytes per nested message)
- Go reference: google.golang.org/protobuf's marshal (Size, then one append buffer)
- Timing: bench/results/otlp-derive-2026-11-11.md third table: bench/perf/protobuf marshal 0.798, otlp traces 0.776 (linux/arm64 host 1, --ab)
- Test: the protobuf, protowkt, protojson and otlp corpora (protobuf-go's bytes) on go, arm64, llvm; derive goldens
- Shipped in: not yet released

The generated `proto_marshal__T` now computes the message size (`proto_size__T`) and writes every nested message,
packed list and map entry into one `BytesBuilder` of that capacity (`proto_write__T`), where each was built as a
`Bytes` of its own and copied into its parent. Output bytes are unchanged.

## 2026-11-06: feature: std/protobuf, the wire layer and derive Proto (decision 0530 Accepted)

- Kind: feature
- Commit: this commit
- Found by: owner queue (Xo Lead): protobuf, then gRPC, then OTLP
- Go reference: google.golang.org/protobuf (protowire, proto, dynamicpb) v1.36.12, the differential oracle
- Test: testdata/corpus/protobuf (wire layer cases, typed marshal and unmarshal cases for scalars, Option, List, nested messages, maps, enums, oneofs, scalar widths and unknown fields against dynamicpb), bench/perf/protobuf (timing against protoc-gen-go messages), std/native/protobuf_test.xo

New module. The wire layer (`append_varint`, `append_tag`, `append_fixed32`, `append_fixed64`, `append_bytes`, the
`read_*` functions, `skip_field`, zigzag) follows protowire, including its error cases and the group recursion limit.
`derive Proto` generates `protobuf.marshal` and `protobuf.unmarshal` for structs with a `proto "N"` field tag: proto3
implicit presence, `Option` for explicit presence, packed `List`, nested messages (merged like Go), `Map` (keys sorted
like a deterministic marshal), Int valued enums, oneofs, the scalar widths Int32, UInt32, UInt64 and Float32 (with `zigzag` and `fixed`), and unknown
fields kept in a `proto "unknown"` Bytes field. Not yet: proto2, the `.proto` generator, well known types.

## 2026-11-06 unknown field preservation

- feature: a `derive Proto` struct may mark one `Bytes` field `proto "unknown"`; the reader keeps the raw bytes of every field it does not know (or whose wire type does not match) in it, and the writer appends them after the known fields, as Go's protobuf keeps and rewrites unknown fields.
## 2026-11-06 perf: derive Proto marshal writes into one buffer

- Kind: perf
- Commit: this commit
- Found by: the host 2 twin row (bench/results/std-twin-protobuf-2026-11-06.md): marshal 4.41x Go
- Test: testdata/corpus/protobuf (unchanged, byte-identical output), bench/perf/protobuf --ab marshal

The generated writers threaded an immutable Bytes through `protobuf.append_*`, each of which copied the whole buffer
(quadratic over a message). They now write into one BytesBuilder with `protobuf.put_*` (new, builder forms of the
append functions) and freeze once. `append_*` is unchanged.
Row after (host 2, n=5, Xo at 5e770dcbb): marshal 18.1 ms against Go 19.22 ms is 1.06x (1.026-1.172), was 4.41x; unmarshal 0.46x of Go.

## 2026-11-06 test: fresh seed fuzz of the wire decoder and derive Proto

- Kind: test
- Commit: this commit
- Found by: decision 0461 (a parser of untrusted input is Early until fuzzed)
- Test: internal/stdtest TestProtobufFuzz (XO_PROTOFUZZ_SEED, XO_PROTOFUZZ_BACKENDS), testdata/corpus/protobuf (seed 0)

`TestProtobufFuzz` makes the corpus generator's cases (random wire fields with wide varints, truncations and changed
copies; typed messages against dynamicpb including unknown field preservation) with a fresh seed and runs them on
arm64 and LLVM. Result: seed 2 on arm64: 8,942 generated cases pass; the committed seed 0 corpus is unchanged.
