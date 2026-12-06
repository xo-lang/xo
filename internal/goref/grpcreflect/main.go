// Command grpcreflect is std/grpcreflect's reference program (task #1449):
// each request `ID queries HEX` in, where HEX is the hex of a JSON object
// {"files":[{"name","src"}...],"services":[...],"queries":[...]},
// answered `ID ok:<answers>` with one answer per query:
//
//	list                    services:<names in the response, sorted>
//	file:NAME               files:<the descriptor names, in order>
//	sym:NAME                files:<the descriptor names, in order>
//	ext:TYPE:NUMBER         files:<the descriptor names, in order>
//	extnums:TYPE            nums:<numbers, sorted>
//	anything not found      err:<code>:<message>
//
// A KIND `rreq` or `rres` reads the bytes itself with protobuf-go instead
// (task #1519, the grpcreflect fuzz harness's cases): a
// ServerReflectionRequest answers "ok <kind>|<host>|<text>|<number>" (its
// oneof's question), a ServerReflectionResponse "ok <kind>|<text>" (its
// oneof's answer, kind 0 with no text when none is set), or "err" when
// protobuf-go refuses the bytes. Every answer is sent hex encoded.
//
// The server is google.golang.org/grpc v1.83.2's reflection v1alpha server
// (reflection.NewServer), its descriptors bufbuild/protocompile v0.14.1's
// compilation of the same sources, and its stream is a fake one that sends
// each query and keeps the answers, so no network is involved.
package main

import (
	"bufio"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	v1alpha "google.golang.org/grpc/reflection/grpc_reflection_v1alpha"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

type file struct {
	Name string `json:"name"`
	Src  string `json:"src"`
}

type request struct {
	Files    []file   `json:"files"`
	Services []string `json:"services"`
	Queries  []string `json:"queries"`
}

// services is a ServiceInfoProvider of a fixed list of names.
type services []string

func (s services) GetServiceInfo() map[string]grpc.ServiceInfo {
	m := make(map[string]grpc.ServiceInfo, len(s))
	for _, n := range s {
		m[n] = grpc.ServiceInfo{}
	}
	return m
}

// fakeStream sends the queries and keeps every response.
type fakeStream struct {
	grpc.ServerStream
	reqs  []*v1alpha.ServerReflectionRequest
	sent  int
	resps []*v1alpha.ServerReflectionResponse
}

func (f *fakeStream) Context() context.Context { return context.Background() }

func (f *fakeStream) Send(m *v1alpha.ServerReflectionResponse) error {
	f.resps = append(f.resps, m)
	return nil
}

func (f *fakeStream) Recv() (*v1alpha.ServerReflectionRequest, error) {
	if f.sent >= len(f.reqs) {
		return nil, io.EOF
	}
	r := f.reqs[f.sent]
	f.sent++
	return r, nil
}

// extensions registers every extension of the files in types.
func extensions(fd protoreflect.FileDescriptor, types *protoregistry.Types) {
	var walk func(ms protoreflect.MessageDescriptors)
	walk = func(ms protoreflect.MessageDescriptors) {
		for i := 0; i < ms.Len(); i++ {
			m := ms.Get(i)
			xs := m.Extensions()
			for j := 0; j < xs.Len(); j++ {
				types.RegisterExtension(dynamicpb.NewExtensionType(xs.Get(j)))
			}
			walk(m.Messages())
		}
	}
	xs := fd.Extensions()
	for j := 0; j < xs.Len(); j++ {
		types.RegisterExtension(dynamicpb.NewExtensionType(xs.Get(j)))
	}
	walk(fd.Messages())
}

func query(q string) *v1alpha.ServerReflectionRequest {
	f := strings.SplitN(q, ":", 3)
	switch f[0] {
	case "list":
		return &v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_ListServices{ListServices: ""}}
	case "file":
		return &v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_FileByFilename{FileByFilename: f[1]}}
	case "sym":
		return &v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: f[1]}}
	case "ext":
		n, _ := strconv.Atoi(f[2])
		return &v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_FileContainingExtension{
			FileContainingExtension: &v1alpha.ExtensionRequest{ContainingType: f[1], ExtensionNumber: int32(n)}}}
	case "extnums":
		return &v1alpha.ServerReflectionRequest{MessageRequest: &v1alpha.ServerReflectionRequest_AllExtensionNumbersOfType{AllExtensionNumbersOfType: f[1]}}
	}
	return nil
}

func answer(r *v1alpha.ServerReflectionResponse) string {
	switch m := r.MessageResponse.(type) {
	case *v1alpha.ServerReflectionResponse_FileDescriptorResponse:
		var names []string
		for _, b := range m.FileDescriptorResponse.FileDescriptorProto {
			var fd descriptorpb.FileDescriptorProto
			if err := proto.Unmarshal(b, &fd); err != nil {
				return "err:0:undecodable descriptor: " + err.Error()
			}
			names = append(names, fd.GetName())
		}
		return "files:" + strings.Join(names, ",")
	case *v1alpha.ServerReflectionResponse_AllExtensionNumbersResponse:
		ns := m.AllExtensionNumbersResponse.ExtensionNumber
		sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
		var ss []string
		for _, n := range ns {
			ss = append(ss, strconv.Itoa(int(n)))
		}
		return "nums:" + strings.Join(ss, ",")
	case *v1alpha.ServerReflectionResponse_ListServicesResponse:
		var names []string
		for _, s := range m.ListServicesResponse.Service {
			names = append(names, s.Name)
		}
		sort.Strings(names)
		return "services:" + strings.Join(names, ",")
	case *v1alpha.ServerReflectionResponse_ErrorResponse:
		return fmt.Sprintf("err:%d:%s", m.ErrorResponse.ErrorCode, m.ErrorResponse.ErrorMessage)
	}
	return "err:0:no response"
}

func run(in []byte) string {
	var req request
	if err := json.Unmarshal(in, &req); err != nil {
		return "err:input: " + err.Error()
	}
	srcs := map[string]string{}
	var names []string
	for _, f := range req.Files {
		srcs[f.Name] = f.Src
		names = append(names, f.Name)
	}
	comp := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{Accessor: protocompile.SourceAccessorFromMap(srcs)}),
	}
	files, err := comp.Compile(context.Background(), names...)
	if err != nil {
		return "err:compile: " + err.Error()
	}
	reg := new(protoregistry.Files)
	types := new(protoregistry.Types)
	for _, f := range files {
		if err := reg.RegisterFile(f); err != nil {
			return "err:register: " + err.Error()
		}
		extensions(f, types)
	}
	srv := reflection.NewServer(reflection.ServerOptions{Services: services(req.Services), DescriptorResolver: reg, ExtensionResolver: types})
	st := &fakeStream{}
	for _, q := range req.Queries {
		nreq := query(q)
		if nreq == nil {
			return "err:bad query " + q
		}
		st.reqs = append(st.reqs, nreq)
	}
	if err := srv.ServerReflectionInfo(st); err != nil {
		return "err:server: " + err.Error()
	}
	var parts []string
	for _, r := range st.resps {
		parts = append(parts, answer(r))
	}
	return "ok:" + strings.Join(parts, " ")
}

// keep protodesc referenced (the registry's FindFileByPath is what the
// server uses); the import documents the resolver the server expects.
var _ protodesc.Resolver = (*protoregistry.Files)(nil)

// kindAnswer answers a KIND `rreq` or `rres` (task #1519): the bytes as
// protobuf-go reads grpc-go's reflection messages, in the shape the fuzz
// harness printed (its REQUESTS and RESPONSES tables). The second result
// is false for a kind it does not know.
func kindAnswer(kind string, b []byte) (string, bool) {
	switch kind {
	case "rreq":
		var m v1alpha.ServerReflectionRequest
		if err := proto.Unmarshal(b, &m); err != nil {
			return "err", true
		}
		k, text, num := 0, "", 0
		switch x := m.MessageRequest.(type) {
		case *v1alpha.ServerReflectionRequest_FileByFilename:
			k, text = 1, x.FileByFilename
		case *v1alpha.ServerReflectionRequest_FileContainingSymbol:
			k, text = 2, x.FileContainingSymbol
		case *v1alpha.ServerReflectionRequest_FileContainingExtension:
			k, text, num = 3, x.FileContainingExtension.GetContainingType(), int(x.FileContainingExtension.GetExtensionNumber())
		case *v1alpha.ServerReflectionRequest_AllExtensionNumbersOfType:
			k, text = 4, x.AllExtensionNumbersOfType
		case *v1alpha.ServerReflectionRequest_ListServices:
			k = 5
		}
		return fmt.Sprintf("ok %d|%s|%s|%d", k, m.GetHost(), text, num), true
	case "rres":
		var m v1alpha.ServerReflectionResponse
		if err := proto.Unmarshal(b, &m); err != nil {
			return "err", true
		}
		k, text := 0, ""
		switch x := m.MessageResponse.(type) {
		case *v1alpha.ServerReflectionResponse_FileDescriptorResponse:
			var fs []string
			for _, f := range x.FileDescriptorResponse.GetFileDescriptorProto() {
				fs = append(fs, hex.EncodeToString(f))
			}
			k, text = 4, strings.Join(fs, ",")
		case *v1alpha.ServerReflectionResponse_AllExtensionNumbersResponse:
			var ns []string
			for _, v := range x.AllExtensionNumbersResponse.GetExtensionNumber() {
				ns = append(ns, strconv.Itoa(int(v)))
			}
			k, text = 5, x.AllExtensionNumbersResponse.GetBaseTypeName()+"|"+strings.Join(ns, ",")
		case *v1alpha.ServerReflectionResponse_ListServicesResponse:
			var ns []string
			for _, s := range x.ListServicesResponse.GetService() {
				ns = append(ns, s.GetName())
			}
			k, text = 6, strings.Join(ns, ",")
		case *v1alpha.ServerReflectionResponse_ErrorResponse:
			k, text = 7, strconv.Itoa(int(x.ErrorResponse.GetErrorCode()))+"|"+x.ErrorResponse.GetErrorMessage()
		}
		return fmt.Sprintf("ok %d|%s", k, text), true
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
		if err != nil {
			fmt.Fprintf(os.Stderr, "grpcreflect: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		// protobuf-go's errors deliberately pick a non-breaking space or a
		// regular one for their "proto:" prefix per process (internal/errors'
		// detrand); normalize so 5000 cases see one text (xw #1449)
		ans, ok := kindAnswer(f[1], b)
		if !ok {
			ans = run(b)
		}
		ans = strings.ReplaceAll(ans, "\u00a0", " ")
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}
