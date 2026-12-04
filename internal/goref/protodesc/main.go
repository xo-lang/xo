// Command protodesc is std/protodesc's reference program (decision 0764
// item 7, task #1361): each `ID KIND HEX` line in, protobuf-go v1.36.12's
// answer out as `ID ANSWER`, the answer the hex of its text. The input is
// a FileDescriptorProto's wire bytes; KIND is
//
//   - dec: proto.Unmarshal into FileDescriptorProto (fdType), "ok" or
//     "err" (the error's text differs by design: Xo's ProtoErr);
//   - rt: the same, then proto.MarshalOptions{Deterministic: true}.Marshal,
//     "ok " and the hex of the bytes, or "err".
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

// fdType is descriptor.proto's FileDescriptorProto with each *Options
// message and SourceCodeInfo replaced by Opaque, a message with no fields:
// std/protodesc keeps those as their wire bytes (decision 0546), so the
// reference reads them as a message of unknown fields, which checks their
// wire form and merges repeats as protobuf-go does, and writes them back as
// they came.
var fdType = func() protoreflect.MessageDescriptor {
	fdp := protodesc.ToFileDescriptorProto(descriptorpb.File_google_protobuf_descriptor_proto)
	fdp.Name = proto.String("xo/opaque_descriptor.proto")
	fdp.Options = nil
	var walk func(ms []*descriptorpb.DescriptorProto)
	walk = func(ms []*descriptorpb.DescriptorProto) {
		for _, m := range ms {
			for _, f := range m.Field {
				t := f.GetTypeName()
				if strings.HasSuffix(t, "Options") || t == ".google.protobuf.SourceCodeInfo" {
					f.TypeName = proto.String(".google.protobuf.Opaque")
				}
			}
			walk(m.NestedType)
		}
	}
	walk(fdp.MessageType)
	fdp.MessageType = append(fdp.MessageType, &descriptorpb.DescriptorProto{Name: proto.String("Opaque")})
	fd, err := protodesc.NewFile(fdp, new(protoregistry.Files))
	if err != nil {
		panic(err)
	}
	return fd.Messages().ByName("FileDescriptorProto")
}()

func answer(kind string, in []byte) (string, bool) {
	fd := dynamicpb.NewMessage(fdType)
	err := proto.Unmarshal(in, fd)
	switch kind {
	case "dec":
		if err != nil {
			return "err", true
		}
		return "ok", true
	case "rt":
		if err != nil {
			return "err", true
		}
		b, err := proto.MarshalOptions{Deterministic: true}.Marshal(fd)
		if err != nil {
			return "err marshal " + err.Error(), true
		}
		return "ok " + hex.EncodeToString(b), true
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "protodesc: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
