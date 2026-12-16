# std/protodesc changes

## 2026-12-09: fix: MessageDesc and EnumDesc know visibility (task #1558)

- Kind: fix
- Commit: this push
- Found by: task #1558, the protodesc fuzz evidence (seed 348, case 639): a message's field 11 after unknown fields encoded in wire order, where protobuf-go writes it as a known field before the unknown ones
- Go reference: google.golang.org/protobuf v1.36.12 descriptorpb DescriptorProto.Visibility (varint,11,opt) and EnumDescriptorProto.Visibility (varint,6,opt), SymbolVisibility
- Test: std/protodesc_test.xo "visibility (DescriptorProto field 11, EnumDescriptorProto field 6) is a known field, as protobuf-go's descriptor reads it (task #1558: fuzz seed 348)" fails before the fix (28 passed, 1 failed) and passes
- Timing: none
- Shipped in: not yet released

MessageDesc and EnumDesc have `visibility` (edition 2024's `export` and
`local`; 0 unset, 1 local, 2 export). Any int32 read is kept, as protobuf-go
keeps it; `encode` writes it after `reserved_name` and before unknown fields.

## 2026-12-08: fix: FileDesc knows option_dependency, field 15 (task #1558)

- Kind: fix
- Commit: this push
- Found by: task #1558, the protodesc fuzz evidence (seed 237, case 3084): an unknown field 155 before a field 15 encoded in wire order, where protobuf-go writes field 15 as a known field before the unknown ones
- Go reference: google.golang.org/protobuf v1.36.10 descriptorpb FileDescriptorProto.OptionDependency (bytes,15,rep)
- Test: std/protodesc_test.xo "option_dependency (field 15) is a known field, written after edition as protobuf-go's Marshal writes it (task #1558: fuzz seed 237)" fails before the fix (no such field) and passes
- Timing: none
- Shipped in: not yet released

FileDesc has `option_dependency` (edition 2024's `import option` files,
field 15): decode reads it and encode writes it after `edition`, before
the unknown fields, as protobuf-go's deterministic Marshal does.

## 2026-12-05: fix: an option's value is of its field's kind (task #1544)

- Kind: fix
- Commit: this push
- Found by: task #1544 (protocompile refuses `option java_package = 5;`, `option deprecated = "x";`, and the like, which build kept)
- Go reference: bufbuild/protocompile v0.14.1 options.go, descriptorpb v1.36.10's options messages
- Test: std/protodesc_test.xo "an option's value is written as its type takes it: a string quoted, a bool or enum an identifier, a number a number (task #1544)" and "protoparse keeps how each option's value was written, parallel to options (task #1544)" fail before the fix and pass; the protocompile property passes 1500 cases on each of seeds 1 to 4
- Timing: none
- Shipped in: not yet released

build refuses an option of descriptor.proto's options messages whose value
is of another kind than its field: a bool or enum takes an identifier, a
string a string literal, a message a message literal, a number a number
(or a float's inf and nan), with protocompile's text `option NAME:
expecting KIND, got KIND`.

## 2026-12-05: fix: an option whose name is no field of its options message is an error (task #1544)

- Kind: fix
- Commit: this push
- Found by: task #1539's protoparse property with token mutations (protocompile refused `option stream = true;`, protodesc built it and left the option out)
- Go reference: bufbuild/protocompile, descriptorpb v1.36.10's options messages
- Test: std/protodesc_test.xo "an option's name is a field of its options message, an extension, or a field's default or json_name (task #1544)" fails before the fix and passes; protodesc's Go reference properties pass 2000 cases on each of seeds 1 to 4
- Timing: none
- Shipped in: not yet released

build refuses an option whose name (or its first part, before a `.`) is
not a field of the options message it sets, as protocompile does:
"option K: field K of google.protobuf.FileOptions does not exist". An
extension in parentheses, and a field's `default` and `json_name`, are
taken as before.

## 2026-12-05: fix: an option's bool value must be true or false, and an enum value one of its names, as protocompile

- Kind: fix
- Commit: this push
- Found by: task #1539 (porting the corpus fuzz's token mutation into the protoparse property: `[deprecated = true1]` built where protocompile refuses it)
- Go reference: bufbuild/protocompile (internal/goref/protoparse)
- Test: std/protodesc_test.xo "an option's bool value is the identifier true or false ..." (fails before, passes after); the protoparse property, now with map fields, proto2 groups and streaming rpcs, passes 3000 cases on each of seeds 1 to 4
- Timing: none
- Shipped in: not yet released

build read any bool option value other than `true` as false (`deprecated
= true1` was a false deprecated) and an enum option value that named no
value of its enum as 0; both are now an error, as protocompile gives one.
Two gaps the mutation also found are task #1544: an unknown option name
is still dropped, and a string option given a number is still taken.

## 2026-12-05: the corpus fuzz retired: the Go reference property covers it (task #1539)

- Kind: test
- Commit: this push
- Found by: task #1539 (decision 0764 stage F, the corpus fuzz harness retired)
- Go reference: protobuf-go's Unmarshal and deterministic Marshal (internal/goref/protodesc), unchanged
- Test: std/protodesc_test.xo's #1361 property, unchanged
- Timing: none
- Shipped in: not yet released

It already draws random descriptors and changed bytes. TestProtodescFuzz and its stdproven line are removed; TestProtoparseFuzz stays until task #1544; the committed corpus stays.

## 2026-12-04: fix: decode keeps unknown fields, zero values that were set, merged options and int32 values as protobuf-go

- Kind: fix
- Commit: this commit
- Found by: the Go-reference property of task #1361 (internal/goref/protodesc; task #1363)
- Go reference: protobuf-go v1.36.12 proto.Unmarshal and deterministic proto.Marshal of descriptorpb.FileDescriptorProto
- Test: std/protodesc_test.xo "decode then encode keeps what protobuf-go's Unmarshal and Marshal keep (task #1363)" (fails at the base: 4200 for 42000800), and the #1361 property with every mutation (seeds 1 to 7, 5000 cases each)
- Shipped in: not yet released

On wire forms protoc does not write, decode then encode differed from protobuf-go's Unmarshal then Marshal. Every descriptor message now keeps unknown fields and known fields with another wire type in `unknown` (only FieldDesc did), written after the known fields. A new `presence` bitmask on each keeps a proto2 field set to its zero value (written back) and an always written field that was absent (left out); it is 0 for what protoc writes, so such descriptors compare as before. A repeated options or source_code_info message is merged (its bytes joined) and must parse as wire fields. A packed weak_dependency is read. An int32 field keeps its varint's low 32 bits, sign extended.

## 2026-12-04: fix: build rejects a default on a message or group field

- Kind: fix
- Commit: this commit
- Found by: the #1354 review (task #1359)
- Go reference: protobuf-go v1.36.12 reflect/protodesc desc_resolve.go unmarshalDefault, internal/encoding/defval Unmarshal
- Test: std/protodesc_test.xo "build rejects a default on a message or group field, with NewFile's text (task #1359)" (fails at the base: accepted)
- Shipped in: not yet released

`[default = x]` on a message or group field (also a repeated one, or an extension) was accepted; protoc refuses it, and protodesc.NewFile says `message field "M.a" has invalid default: could not parse value for message: "x"` (it parses the default for the kind before its "cannot be specified on composite types" check, which these fields never reach). build now returns NewFile's text.

## 2026-12-04: fix: build rejects field number 0, defaults without presence, missing imports and non-message rpc types

- Kind: fix
- Commit: this push
- Found by: task #1348: ds-2's comparison of build with protoc 36.2 and protobuf-go v1.36.12's
  protodesc.NewFile (task #1354)
- Go reference: protobuf-go reflect/protodesc desc_validate.go (invalid number), desc_resolve.go (invalid
  default, cannot resolve input/output), desc.go (could not resolve import)
- Test: std/protodesc_test.xo "build rejects the files protoc and protodesc.NewFile reject" (fails before:
  all 9 error rows built)
- Shipped in: not yet released

`build` returns an error, with protodesc.NewFile's text, for: a field or extension numbered outside 1 to
536870911; a default on a field without presence (a proto3 scalar, an editions field whose
field_presence is IMPLICIT by its own, its message's or the file's features, a repeated field); an import
not among `deps`; an rpc whose request or response type is an enum. A default on a proto3 `optional`
field is an error too, as protoc ("explicit default values are not allowed in proto3"; NewFile accepts
that shape). Before, each built a descriptor. json_name conflicts and editions EXPLICIT defaults are
still accepted, as NewFile accepts them.
## 2026-12-04: test: protobuf-go's TestNewFile rows and proto_test.go round trips

- Kind: test
- Commit: this commit
- Found by: task #1348 (test gaps)
- Go reference: protobuf-go v1.36.12 reflect/protodesc file_test.go TestNewFile and proto_test.go (TestProto2Required, TestProto2Group, TestEditionsRequired, TestEditionsDelimited, TestEdition2024Attributes), verdicts rerun with protodesc.NewFile and protoc 36.2
- Test: std/protodesc_test.xo "descriptor rows Go's NewFile accepts build here", "descriptor rows Go's NewFile rejects are rejected here", "proto_test.go round trips"
- Shipped in: not yet released

The name resolution (relative, fully qualified, nested), json_name, editions
explicit default, map and enum alias rows build as Go's NewFile builds them,
and duplicate names, duplicate tags, reserved and extension range checks
and the enum rules are rejected with the same kind. The proto2 required and
group, editions required and delimited and edition 2024 descriptors encode
and decode back unchanged. Five shapes Go rejects and build accepts (field
number 0, proto3 and editions implicit defaults, a missing import, an rpc
input that is an enum) are left out and filed as bug #1354.

## 2026-11-17: fix: a field number over 536870911 fails to decode

- Kind: fix
- Commit: this push
- Found by: task #292: xo-4c's grpcreflect fuzz (TestGrpcReflectFuzz) found a field numbered 1,168,186,489 that
  protowire.walk reads, as protowire.ConsumeField does, and protobuf-go's proto.Unmarshal fails
- Go reference: protobuf-go internal/impl/decode.go (num > protowire.MaxValidNumber is errDecode)
- Test: std/protodesc_test.xo (fails before: the bytes decoded)
- Shipped in: not yet released

`decode` fail with BadTag for a field numbered above 536870911 (protowire.MaxValidNumber), as protobuf-go's
proto.Unmarshal; before, the field was read (or kept as unknown). The messages are read with the new
std/protowire `fields`, walk with that check.

## 2026-11-17: fix: a name declared twice is an error

- Kind: fix
- Commit: this push
- Found by: task #285: xo-4c's grpcreflect stress files (two `extend` blocks declaring `x4` in package p4) built
  without an error; protoc and protobuf-go's protodesc.NewFile reject them
- Go reference: protobuf-go reflect/protodesc/desc_init.go makeBase ("descriptor %q already declared")
- Test: std/protodesc_test.xo ("build: a name declared twice is an error, as protobuf-go's NewFile (desc_init.go
  makeBase)", fails before: build returned Ok)
- Shipped in: not yet released

`build` and `build_with_source_info` return an error (line 0) for a full name the file declares twice: two
extensions, a message and an enum value (enum values are in the enum's parent scope), two services, a field and a
nested message. The names are checked in protobuf-go's order (enums and values, messages with their fields,
oneofs, enums, nested messages and extensions, extensions, services and methods), so the first duplicate named is
the one protobuf-go names.

## 2026-11-17: fix: only a singular string field's last value has to be UTF-8

- Kind: fix
- Commit: this push
- Found by: task #217 (fuzz evidence for Proven): the protodesc corpus fuzz, seed 2, gave a descriptor protobuf-go
  accepts and `decode` rejected
- Go reference: protobuf-go's descriptorpb decoding (a repeated singular field keeps its last value)
- Test: std/protodesc_test.xo ("a singular string field's last value must be UTF-8, not an earlier one", "the fuzz
  input of seed 2 that protobuf-go accepts decodes", both fail before)
- Shipped in: not yet released

`decode` failed with `Utf8` when an earlier occurrence of a singular string field (a name, a package, a type name)
held bytes that are not UTF-8, though a later occurrence replaced it; it now checks only the value kept.

## 2026-11-16: fix: string literals whose escapes are not UTF-8 keep their bytes (breaking)

- Kind: fix
- Commit: this push
- Found by: owner decision #46 (task #109, protocompile's invalid_utf8_strings behavior)
- Go reference: protoc's tokenizer (ParseStringAppend keeps bytes), protocompile
- Test: std/protodesc_test.xo ("build: escapes giving invalid UTF-8 keep their bytes", fails before)
- Shipped in: not yet released

`build` writes a bytes default (`"\377"` as `\377`, protoc's CEscape) and a string or bytes option value,
built in or custom, with the literal's bytes; they were read through U+FFFD.

## 2026-11-16: fix: a proto3_optional written false is written back

- Kind: fix
- Commit: this push
- Found by: task #27 (fuzz evidence for Proven): the new fuzz part of the protodesc corpus (random FileDescriptorProtos
  from protobuf-go), seed 0, failed to round trip
- Go reference: google.golang.org/protobuf v1.36.12 (descriptorpb keeps a proto2 bool's presence)
- Test: std/protodesc_test.xo "proto3_optional written false is written back"; corpus protodesc's FUZZ and MUTATED
  rows (120 random descriptors and 120 changed ones, arm64, llvm and go); internal/stdtest TestProtodescFuzz
  (XO_PROTODESCFUZZ_SEED) for fresh seeds
- Timing: none (one more Bool per field)
- Shipped in: not yet released

`decode` keeps whether `proto3_optional` was on the wire (`FieldDesc.proto3_optional_set`), so `encode` writes back
a `proto3_optional: false` protobuf-go wrote, as it does `json_name`; before, those 3 bytes were dropped. A string
field that is not UTF-8 is still refused (an Xo `Str` is UTF-8), where protobuf-go accepts any bytes in
descriptor.proto's proto2 strings.

## 2026-11-16: feature: build_with_source_info's extra comments and extra option locations modes

- Kind: feature
- Commit: this push
- Found by: task #109, the stdaudit gaps protocompile.SourceInfoExtraComments and SourceInfoExtraOptionLocations
- Go reference: github.com/bufbuild/protocompile v0.14.1 sourceinfo (WithExtraComments, WithExtraOptionLocations)
- Test: std/protodesc_test.xo "build_with_source_info's extra modes give protocompile's SourceCodeInfo" (each mode
  and both, byte exact); by hand, protocompile's internal/testdata files and the protoc cases in every mode
- Shipped in: not yet released

`build_with_source_info(src, name, deps, extra_comments: true, extra_option_locations: true)`: with
`extra_comments` every location (not only a declaration's) takes the comments around it, and a comment on the line
of a closing symbol goes to the token before it; with `extra_option_locations` an option's message literal has a
location for each field it sets and each element of a list, with the path into the options message, as protocompile
writes them.

## 2026-11-16: fix: option values, number and bytes defaults, json_name, groups in extend blocks

- Kind: fix
- Commit: this push
- Found by: task #109, protocompile's internal/testdata files (desc_test_complex, desc_test_defaults, desc_test2,
  desc_test_proto3_optional) built and compared with protoc
- Go reference: protoc 36.2's descriptors of those files
- Test: std/protodesc_test.xo, the protoc case scripts/protocdesc/testdata/optvalues.proto (byte exact, with source
  info) and split.proto
- Shipped in: not yet released

`build` writes each option of a repeated message extension as its own element (they were merged), each `{ ... }` of a
repeated message field in an option value apart, an extension key in an option value (`[pkg.ext]`, and
`(ext).(pkg.ext)` names), and a map entry's unset key and value; number defaults as protoc writes them (`0x10` is
`16`, `.25` is `0.25`, a float with 6 significant digits); bytes defaults C escaped; `json_name` also when empty; an
extension's `proto3_optional` in a proto3 file; and a group declared in an `extend` block (its message and the
TYPE_GROUP field), which failed with an unknown type.

## 2026-11-16: feature: build_with_source_info; fix: custom options on oneofs and extension ranges

- Kind: feature, fix
- Commit: this push
- Found by: task #109 (protocompile.SourceInfoStandard)
- Go reference: protoc 36.2 --include_source_info; protocompile's sourceinfo (standard mode)
- Test: std/protodesc_test.xo, protoc's SourceCodeInfo for the 47 cases of scripts/protocdesc outside
  google/protobuf (byte exact; scripts/protocdesc/testdata/sci.proto and sci3.proto for comment placement, groups,
  extend, oneof options, ranges, streams); internal/stdtest/testdata/corpus/protodesc/sourceinfo_test.xo
- Shipped in: not yet released

`build_with_source_info(src, name, deps)` parses and builds a file with `source_code_info` as protoc writes it: the
locations of the file, its declarations and their parts, with leading, trailing and detached comments. `build` now
writes custom options set on a oneof or an extension range (protoc does; they were left out).

## 2026-11-16: feature: custom options

- Kind: feature
- Commit: this push
- Found by: task #109 (protocompile custom options)
- Go reference: protoc 36.2's FileDescriptorProto for a file with custom options
- Test: std/protodesc_test.xo, the protoc case scripts/protocdesc/testdata/customopts.proto (byte exact)
- Shipped in: not yet released

`build` writes custom options (`(ext)` and `(ext).a.b`, extensions of the options messages in the file or an import)
as protoc does: after the known options in extension number order, with every scalar kind, enum names, and message
values from aggregates or several options merged into one message.

## 2026-11-16: feature: editions descriptors

- Kind: feature
- Commit: this push
- Found by: task #109 (protocompile.IsEditionSupported)
- Go reference: protoc 36.2's FileDescriptorProto for an edition 2023 file
- Test: std/protodesc_test.xo, the protoc case scripts/protocdesc/testdata/editions2023.proto (byte exact)
- Shipped in: not yet released

`build` of an editions file writes syntax `editions`, the edition's number (EDITION_2023, 1000), and each
`features.NAME` option as a FeatureSet in the file's, message's, field's, enum's, value's, service's or method's
options, as protoc does.

## 2026-11-16: feature: build, descriptors from std/protoparse as protoc writes them

- Kind: feature
- Commit: this push
- Found by: task #109 (the partial Go row of std/protodesc: building them from protoparse)
- Go reference: protoc 36.2's descriptor builder (`--descriptor_set_out`); bufbuild/protocompile's shape
- Test: std/protodesc_test.xo, 47 files byte for byte against protoc (the protoparse corpus files protoc compiles, descriptor.proto and the well known types, proto2 and proto3 feature files; scripts/protocdesc), arm64 and LLVM
- Timing: none (one pass over the parsed file; a name lookup scans the symbols for a package prefix)

`build(f, name, deps)` gives the FileDescriptorProto protoc writes for a file std/protoparse parsed: names resolved by
protobuf's scoping, map entry messages, proto3 optional's synthetic oneofs, json_name, groups, defaults, extend blocks,
reserved and extension ranges, and descriptor.proto's own options (custom and source retention options left out).

## 2026-11-07: port: std/protodesc, descriptor.proto as Xo values

- Kind: port
- Commit: this push
- Found by: ADR 0546 (protobuf and gRPC to full coverage), items 1 and 2
- Go reference: google.golang.org/protobuf v1.36.12 (descriptorpb, protodesc, the known types)
- Test: see below
- Timing: not measured (a codec for reflection and ProtoJSON, not a hot path yet)
- Shipped in: not yet released

`protodesc.decode` and `encode` (spec/std.md 72). Hand written codec over std/protobuf (derive Proto does not expand in std, decision 0549). Test: internal/stdtest/testdata/corpus/protodesc (descriptor.proto, the well known types, grpc-go health, reflection and test descriptors: decode, counts, byte exact re-encode) on arm64, LLVM and the Go backend; `xo test --std-module=native/protodesc`.

## 2026-12-16: feature: build_report collects every error and the warnings

- Kind: feature
- Commit: this push
- Found by: task #2354 (stdaudit gap protocompile.Compiler.Reporter), decision #933
- Go reference: github.com/bufbuild/protocompile v0.14.1 (reporter, linker, options)
- Test: see below
- Timing: not measured (a compile-time report, not a hot path)
- Shipped in: not yet released

`protodesc.build_report(src, name, deps) -> Report{desc, errors, warnings}`, protocompile v0.14.1's Compiler with a Reporter that returns nil (decision #933): stage by stage (parser, linking, options, the linker's last checks), every error of the first stage that has one; the warnings protocompile gives (unused import, JSON name conflicts proto2 allows) when the last stage runs. Also the options stage's warning: a custom feature (`features.(ext).field`) whose field or enum value has `feature_support.edition_deprecated` at or before the file's edition. An enum value's `feature_support` option is now kept in its descriptor (it was dropped). Test: std/protodesc_test.xo, rows from protocompile's output on the same files; internal/stdtest/testdata/corpus/protodesc/report_test.xo.
