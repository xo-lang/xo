// The grpc-go and protobuf-go reference for tests/32-grpc-proto.
//
//	desc DIR                  compile ../proto/interop.proto (protocompile, protoc's rules) and write
//	                          DIR/interop.pb, DIR/wkt-N.pb (the imports, as protoc-gen-go registered them)
//	                          and DIR/set.pb (a FileDescriptorSet of all of them)
//	certs DIR                 a test CA and a server certificate for 127.0.0.1 and localhost
//	serve tcp|tls|unix ADDR CERTDIR   the Interop service, health and reflection; prints the address
//	client tcp|tls|unix ADDR CERTDIR TAG   the scenarios, one line each (the Xo client prints the same)
//	hostile ADDR              raw HTTP/2 requests with malformed gRPC framing (hostile.go)
//	gen DIR N SEED            protobuf cases (proto.go): DIR/cases.txt, DIR/expect.txt
//	cmp CASES EXPECT GOT      compare the Xo answers with Go's (proto.go)
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/bufbuild/protocompile/protoutil"
	_ "google.golang.org/protobuf/types/known/anypb"
	_ "google.golang.org/protobuf/types/known/durationpb"
	_ "google.golang.org/protobuf/types/known/structpb"
	_ "google.golang.org/protobuf/types/known/timestamppb"
)

var (
	fileDesc protoreflect.FileDescriptor
	reqMD    protoreflect.MessageDescriptor
	respMD   protoreflect.MessageDescriptor
	allMD    protoreflect.MessageDescriptor
	innerMD  protoreflect.MessageDescriptor
	wktMD    protoreflect.MessageDescriptor
	jsonDesc protoreflect.FileDescriptor
)

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(2)
}

// protoDir is ../proto relative to the binary's source; run.sh passes it in XO_PROTO_DIR.
func protoDir() string {
	if d := os.Getenv("PROTO_DIR"); d != "" {
		return d
	}
	return "../proto"
}

// load compiles interop.proto and registers it (and its message types) globally, its imports resolved to
// the generated well-known types, so reflection, Any and protojson see one set of descriptors.
func load() {
	c := protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{ImportPaths: []string{protoDir()}})}
	files, err := c.Compile(context.Background(), "interop.proto", "json.proto")
	if err != nil {
		die("compile: %v", err)
	}
	for i, f := range files {
		fdp := protoutil.ProtoFromFileDescriptor(f)
		fd, err := protodesc.NewFile(fdp, protoregistry.GlobalFiles)
		if err != nil {
			die("newfile: %v", err)
		}
		if err := protoregistry.GlobalFiles.RegisterFile(fd); err != nil {
			die("register: %v", err)
		}
		for j := 0; j < fd.Messages().Len(); j++ {
			if err := protoregistry.GlobalTypes.RegisterMessage(dynamicpb.NewMessageType(fd.Messages().Get(j))); err != nil {
				die("register type: %v", err)
			}
		}
		if i == 0 {
			fileDesc = fd
		} else {
			jsonDesc = fd
		}
	}
	reqMD = fileDesc.Messages().ByName("Req")
	respMD = fileDesc.Messages().ByName("Resp")
	allMD = fileDesc.Messages().ByName("All")
	innerMD = fileDesc.Messages().ByName("Inner")
	wktMD = jsonDesc.Messages().ByName("Wkt")
}

func det(m proto.Message) []byte {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(m)
	if err != nil {
		die("marshal: %v", err)
	}
	return b
}

// writeDesc writes interop.proto's descriptor (protoc's, through protocompile), its imports as
// protoc-gen-go registered them (wkt-N.pb), and set.pb: every file both protos need, imports first.
func writeDesc(dir string) {
	w := func(name string, m proto.Message) {
		if err := os.WriteFile(filepath.Join(dir, name), det(m), 0o644); err != nil {
			die("%v", err)
		}
	}
	w("interop.pb", protodesc.ToFileDescriptorProto(fileDesc))
	for i := 0; i < fileDesc.Imports().Len(); i++ {
		w(fmt.Sprintf("wkt-%d.pb", i), protodesc.ToFileDescriptorProto(fileDesc.Imports().Get(i).FileDescriptor))
	}
	set := &descriptorpb.FileDescriptorSet{}
	seen := map[string]bool{}
	var add func(fd protoreflect.FileDescriptor)
	add = func(fd protoreflect.FileDescriptor) {
		if seen[fd.Path()] {
			return
		}
		seen[fd.Path()] = true
		for i := 0; i < fd.Imports().Len(); i++ {
			add(fd.Imports().Get(i).FileDescriptor)
		}
		set.File = append(set.File, protodesc.ToFileDescriptorProto(fd))
	}
	add(jsonDesc)
	w("set.pb", set)
}

func main() {
	if len(os.Args) < 2 {
		die("usage: see main.go")
	}
	a := os.Args[2:]
	switch os.Args[1] {
	case "certs":
		makeCerts(a[0])
		return
	case "hostile":
		hostile(a[0])
		return
	case "dump":
		dump(a[0], a[1])
		return
	case "cmp":
		cmpMain(a[0], a[1], a[2])
		return
	}
	load()
	switch os.Args[1] {
	case "desc":
		writeDesc(a[0])
	case "serve":
		serve(a[0], a[1], a[2])
	case "client":
		client(a[0], a[1], a[2], a[3])
	case "gen":
		gen(a[0], a[1], a[2])
	default:
		die("unknown command %s", os.Args[1])
	}
}
