package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	_ "google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
	rpb "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
)

// ---- messages

type req struct {
	mode    string
	payload []byte
	n       int64
	msg     string
	details []byte
}

type resp struct {
	payload []byte
	n       int64
	info    string
}

func fld(md protoreflect.MessageDescriptor, name string) protoreflect.FieldDescriptor {
	return md.Fields().ByName(protoreflect.Name(name))
}

func (r req) msgOf() *dynamicpb.Message {
	m := dynamicpb.NewMessage(reqMD)
	m.Set(fld(reqMD, "mode"), protoreflect.ValueOfString(r.mode))
	m.Set(fld(reqMD, "payload"), protoreflect.ValueOfBytes(r.payload))
	m.Set(fld(reqMD, "n"), protoreflect.ValueOfInt64(r.n))
	m.Set(fld(reqMD, "msg"), protoreflect.ValueOfString(r.msg))
	m.Set(fld(reqMD, "details"), protoreflect.ValueOfBytes(r.details))
	return m
}

func reqFrom(m *dynamicpb.Message) req {
	return req{m.Get(fld(reqMD, "mode")).String(), m.Get(fld(reqMD, "payload")).Bytes(), m.Get(fld(reqMD, "n")).Int(),
		m.Get(fld(reqMD, "msg")).String(), m.Get(fld(reqMD, "details")).Bytes()}
}

func (r resp) msgOf() *dynamicpb.Message {
	m := dynamicpb.NewMessage(respMD)
	m.Set(fld(respMD, "payload"), protoreflect.ValueOfBytes(r.payload))
	m.Set(fld(respMD, "n"), protoreflect.ValueOfInt64(r.n))
	m.Set(fld(respMD, "info"), protoreflect.ValueOfString(r.info))
	return m
}

func respFrom(m *dynamicpb.Message) resp {
	return resp{m.Get(fld(respMD, "payload")).Bytes(), m.Get(fld(respMD, "n")).Int(), m.Get(fld(respMD, "info")).String()}
}

// ---- the server

type state struct {
	mu    sync.Mutex
	ended map[string]string
	flaky map[string]int64
}

var st = &state{ended: map[string]string{}, flaky: map[string]int64{}}

func (s *state) set(k, v string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ended[k]; !ok {
		s.ended[k] = v
	}
}

func (s *state) get(k string) string {
	for i := 0; i < 100; i++ {
		s.mu.Lock()
		v, ok := s.ended[k]
		s.mu.Unlock()
		if ok {
			return v
		}
		time.Sleep(20 * time.Millisecond)
	}
	return "unset"
}

// mdInfo lists the x- metadata the server got, sorted, -bin values in hex.
func mdInfo(md metadata.MD) string {
	var keys []string
	for k := range md {
		if strings.HasPrefix(k, "x-") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := strings.Join(md[k], ",")
		if strings.HasSuffix(k, "-bin") {
			v = hex.EncodeToString([]byte(v))
		}
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, " ")
}

func statusErr(r req) error {
	p := &spb.Status{Code: int32(r.n), Message: r.msg}
	if len(r.details) > 0 {
		p.Details = []*anypb.Any{{TypeUrl: "type.googleapis.com/interop.Inner", Value: r.details}}
	}
	return status.FromProto(p).Err()
}

func unaryLogic(ctx context.Context, r req) (resp, error) {
	switch r.mode {
	case "echo":
		return resp{payload: r.payload, n: int64(len(r.payload))}, nil
	case "big":
		return resp{payload: []byte(strings.Repeat("b", int(r.n))), n: r.n}, nil
	case "status":
		return resp{}, statusErr(r)
	case "sleep":
		select {
		case <-ctx.Done():
			st.set(r.msg, "canceled")
			return resp{}, ctx.Err()
		case <-time.After(time.Duration(r.n) * time.Millisecond):
			st.set(r.msg, "done")
			return resp{info: "slept"}, nil
		}
	case "query":
		return resp{info: st.get(r.msg)}, nil
	case "md":
		md, _ := metadata.FromIncomingContext(ctx)
		grpc.SetHeader(ctx, metadata.Pairs("x-h", "hv", "x-hb-bin", "\x00\x01\xff"))
		grpc.SetTrailer(ctx, metadata.Pairs("x-t", "tv", "x-tb-bin", "\xfe\x00"))
		return resp{info: mdInfo(md)}, nil
	case "deadline":
		dl, ok := ctx.Deadline()
		left := time.Until(dl)
		return resp{info: fmt.Sprintf("deadline=%v within=%v", ok, ok && left > 0 && left <= time.Duration(r.n)*time.Millisecond)}, nil
	case "flaky":
		st.mu.Lock()
		st.flaky[r.msg]++
		c := st.flaky[r.msg]
		st.mu.Unlock()
		if c <= r.n {
			return resp{}, status.Errorf(codes.Unavailable, "flaky %d", c)
		}
		return resp{n: c}, nil
	case "count":
		st.mu.Lock()
		c := st.flaky[r.msg]
		st.mu.Unlock()
		return resp{n: c}, nil
	}
	return resp{}, status.Errorf(codes.InvalidArgument, "unknown mode %s", r.mode)
}

func unaryHandler(_ any, ctx context.Context, dec func(any) error, ic grpc.UnaryServerInterceptor) (any, error) {
	in := dynamicpb.NewMessage(reqMD)
	if err := dec(in); err != nil {
		return nil, err
	}
	h := func(ctx context.Context, m any) (any, error) {
		out, err := unaryLogic(ctx, reqFrom(m.(*dynamicpb.Message)))
		if err != nil {
			return nil, err
		}
		return out.msgOf(), nil
	}
	if ic == nil {
		return h(ctx, in)
	}
	return ic(ctx, in, &grpc.UnaryServerInfo{FullMethod: "/interop.Interop/Unary"}, h)
}

func serverStream(_ any, ss grpc.ServerStream) error {
	in := dynamicpb.NewMessage(reqMD)
	if err := ss.RecvMsg(in); err != nil {
		return err
	}
	r := reqFrom(in)
	switch r.mode {
	case "count":
		for i := int64(0); i < r.n; i++ {
			if err := ss.SendMsg(resp{n: i}.msgOf()); err != nil {
				return err
			}
		}
		return nil
	case "status":
		for i := int64(0); i < 3; i++ {
			if err := ss.SendMsg(resp{n: i}.msgOf()); err != nil {
				return err
			}
		}
		return statusErr(r)
	case "tick":
		for i := int64(0); i < 200; i++ {
			if err := ss.SendMsg(resp{n: i}.msgOf()); err != nil {
				st.set(r.msg, "canceled")
				return err
			}
			select {
			case <-ss.Context().Done():
				st.set(r.msg, "canceled")
				return ss.Context().Err()
			case <-time.After(20 * time.Millisecond):
			}
		}
		st.set(r.msg, "done")
		return nil
	case "md":
		md, _ := metadata.FromIncomingContext(ss.Context())
		ss.SetHeader(metadata.Pairs("x-h", "hv"))
		ss.SetTrailer(metadata.Pairs("x-t", "tv"))
		return ss.SendMsg(resp{info: mdInfo(md)}.msgOf())
	case "big":
		for i := 0; i < 3; i++ {
			if err := ss.SendMsg(resp{payload: []byte(strings.Repeat("s", int(r.n))), n: r.n}.msgOf()); err != nil {
				return err
			}
		}
		return nil
	}
	return status.Errorf(codes.InvalidArgument, "unknown mode %s", r.mode)
}

func clientStream(_ any, ss grpc.ServerStream) error {
	var sum, count, bytes int64
	for {
		in := dynamicpb.NewMessage(reqMD)
		err := ss.RecvMsg(in)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		r := reqFrom(in)
		if r.mode == "status" {
			return statusErr(r)
		}
		sum += r.n
		count++
		bytes += int64(len(r.payload))
	}
	return ss.SendMsg(resp{n: sum, info: fmt.Sprintf("count=%d bytes=%d", count, bytes)}.msgOf())
}

func bidi(_ any, ss grpc.ServerStream) error {
	for {
		in := dynamicpb.NewMessage(reqMD)
		err := ss.RecvMsg(in)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		r := reqFrom(in)
		if r.mode == "status" {
			return statusErr(r)
		}
		if err := ss.SendMsg(resp{n: r.n * 2, payload: r.payload}.msgOf()); err != nil {
			return err
		}
	}
}

var serviceDesc = grpc.ServiceDesc{
	ServiceName: "interop.Interop",
	HandlerType: (*any)(nil),
	Methods:     []grpc.MethodDesc{{MethodName: "Unary", Handler: unaryHandler}},
	Streams: []grpc.StreamDesc{
		{StreamName: "ServerStream", Handler: serverStream, ServerStreams: true},
		{StreamName: "ClientStream", Handler: clientStream, ClientStreams: true},
		{StreamName: "Bidi", Handler: bidi, ServerStreams: true, ClientStreams: true},
	},
	Metadata: "interop.proto",
}

func serve(netw, addr, certDir string) {
	var lis net.Listener
	var err error
	if netw == "unix" {
		os.Remove(addr)
		lis, err = net.Listen("unix", addr)
	} else {
		lis, err = net.Listen("tcp", addr)
	}
	if err != nil {
		die("listen: %v", err)
	}
	opts := []grpc.ServerOption{
		grpc.KeepaliveParams(keepalive.ServerParameters{Time: time.Second, Timeout: time.Second}),
		grpc.ChainUnaryInterceptor(func(ctx context.Context, r any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
			md, _ := metadata.FromIncomingContext(ctx)
			if len(md["x-deny"]) > 0 {
				return nil, status.Error(codes.PermissionDenied, "denied by interceptor")
			}
			grpc.SetTrailer(ctx, metadata.Pairs("x-server-int", "unary"))
			return h(ctx, r)
		}),
		grpc.ChainStreamInterceptor(func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
			md, _ := metadata.FromIncomingContext(ss.Context())
			if len(md["x-deny"]) > 0 {
				return status.Error(codes.PermissionDenied, "denied by interceptor")
			}
			ss.SetTrailer(metadata.Pairs("x-server-int", "stream"))
			return h(srv, ss)
		}),
	}
	if netw == "tls" {
		cert, err := tls.LoadX509KeyPair(filepath.Join(certDir, "server.pem"), filepath.Join(certDir, "server.key"))
		if err != nil {
			die("cert: %v", err)
		}
		opts = append(opts, grpc.Creds(credentials.NewServerTLSFromCert(&cert)))
	}
	s := grpc.NewServer(opts...)
	s.RegisterService(&serviceDesc, nil)
	hs := health.NewServer()
	hs.SetServingStatus("interop.Interop", healthpb.HealthCheckResponse_SERVING)
	hs.SetServingStatus("down", healthpb.HealthCheckResponse_NOT_SERVING)
	healthpb.RegisterHealthServer(s, hs)
	reflection.Register(s)
	fmt.Println(lis.Addr().String())
	if err := s.Serve(lis); err != nil {
		die("serve: %v", err)
	}
}

// ---- the client

func show(err error) string {
	s := status.Convert(err)
	d := "-"
	if len(s.Proto().Details) > 0 {
		d = hex.EncodeToString(det(s.Proto()))
	}
	return fmt.Sprintf("err %d %s details=%s", s.Code(), q(s.Message()), d)
}

// q quotes as main.xo's qb: printable ASCII as is, every other byte \xNN;
// protobuf-go's error texts put a no-break space after "proto:" at random
// (detrand), read as a space.
func q(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '"' || c == '\\':
			b.WriteByte('\\')
			b.WriteByte(c)
		case c >= 32 && c < 127:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "\\x%02x", c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func listNs(ns []string) string {
	if len(ns) > 20 {
		t := 0
		for _, x := range ns {
			var v int
			fmt.Sscan(x, &v)
			t += v
		}
		return fmt.Sprintf("count=%d sum=%d", len(ns), t)
	}
	return strings.Join(ns, ",")
}

func sum8(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:4])
}

func showMD(md metadata.MD) string {
	var keys []string
	for k := range md {
		if strings.HasPrefix(k, "x-") {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := strings.Join(md[k], ",")
		if strings.HasSuffix(k, "-bin") {
			v = hex.EncodeToString([]byte(v))
		}
		parts = append(parts, k+"="+v)
	}
	return "[" + strings.Join(parts, " ") + "]"
}

type cli struct {
	cc *grpc.ClientConn
}

func (c cli) unary(ctx context.Context, r req, opts ...grpc.CallOption) (resp, error) {
	out := dynamicpb.NewMessage(respMD)
	err := c.cc.Invoke(ctx, "/interop.Interop/Unary", r.msgOf(), out, opts...)
	return respFrom(out), err
}

func (c cli) stream(ctx context.Context, method string, sd *grpc.StreamDesc, opts ...grpc.CallOption) (grpc.ClientStream, error) {
	return c.cc.NewStream(ctx, sd, "/interop.Interop/"+method, opts...)
}

func recvResp(s grpc.ClientStream) (resp, error) {
	out := dynamicpb.NewMessage(respMD)
	err := s.RecvMsg(out)
	return respFrom(out), err
}

const retryConfig = `{"methodConfig":[{"name":[{"service":"interop.Interop","method":"Unary"}],
 "retryPolicy":{"maxAttempts":4,"initialBackoff":"0.01s","maxBackoff":"0.05s","backoffMultiplier":2,
 "retryableStatusCodes":["UNAVAILABLE"]}}]}`

func dial(netw, addr, certDir string, extra ...grpc.DialOption) cli {
	target := addr
	var creds credentials.TransportCredentials = insecure.NewCredentials()
	switch netw {
	case "unix":
		target = "unix://" + addr
	case "tls":
		pem, err := os.ReadFile(filepath.Join(certDir, "ca.pem"))
		if err != nil {
			die("ca: %v", err)
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(pem)
		creds = credentials.NewTLS(&tls.Config{RootCAs: pool, ServerName: "localhost"})
	}
	opts := append([]grpc.DialOption{grpc.WithTransportCredentials(creds),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{Time: 10 * time.Second, Timeout: 2 * time.Second})}, extra...)
	cc, err := grpc.NewClient(target, opts...)
	if err != nil {
		die("dial: %v", err)
	}
	return cli{cc}
}

func client(netw, addr, certDir, tag string) {
	c := dial(netw, addr, certDir)
	bg := context.Background()
	p := func(name, res string) { fmt.Printf("%s: %s\n", name, res) }
	unary := func(name string, r req, opts ...grpc.CallOption) {
		out, err := c.unary(bg, r, opts...)
		if err != nil {
			p(name, show(err))
		} else {
			p(name, fmt.Sprintf("ok n=%d len=%d sum=%s info=%s", out.n, len(out.payload), sum8(out.payload), q(out.info)))
		}
	}
	const max = 4 << 20
	unary("unary.empty", req{mode: "echo"})
	unary("unary.small", req{mode: "echo", payload: []byte("hello \x00\xff")})
	unary("unary.near_max", req{mode: "echo", payload: []byte(strings.Repeat("x", max-16))})
	unary("unary.over_max", req{mode: "echo", payload: []byte(strings.Repeat("x", max+16))})
	unary("unary.resp_over_max", req{mode: "big", n: max + 100})
	unary("unary.resp_limit", req{mode: "big", n: 2000}, grpc.MaxCallRecvMsgSize(1000))
	unary("unary.send_limit", req{mode: "echo", payload: []byte(strings.Repeat("y", 2000))}, grpc.MaxCallSendMsgSize(1000))
	unary("unary.gzip", req{mode: "echo", payload: []byte(strings.Repeat("compress me ", 50000))}, grpc.UseCompressor("gzip"))
	unary("unary.gzip_over_max", req{mode: "echo", payload: []byte(strings.Repeat("z", max+16))}, grpc.UseCompressor("gzip"))
	for code := 1; code <= 16; code++ {
		var d []byte
		if code%3 == 0 {
			d = []byte{0x08, byte(code), 0x12, 0x02, 'h', 'i'}
		}
		unary(fmt.Sprintf("status.%d", code), req{mode: "status", n: int64(code), msg: fmt.Sprintf("fail %d: café 100%% \x01 \n end", code), details: d})
	}
	unary("status.unknown_code", req{mode: "status", n: 42, msg: "code past the enum"})
	unary("status.empty_msg", req{mode: "status", n: 5})
	if _, err := c.unary(bg, req{mode: "status", n: 9, msg: strings.Repeat("long message ", 500)}); err != nil {
		m := status.Convert(err).Message()
		p("status.long_msg", fmt.Sprintf("err %d len=%d sum=%s", status.Code(err), len(m), sum8([]byte(m))))
	} else {
		p("status.long_msg", "ok")
	}

	// deadlines and cancellation
	ctx, cancel := context.WithTimeout(bg, 300*time.Millisecond)
	_, err := c.unary(ctx, req{mode: "sleep", n: 3000, msg: tag + "-dl"})
	cancel()
	qr, _ := c.unary(bg, req{mode: "query", msg: tag + "-dl"})
	p("deadline.unary", show(err)+" server="+qr.info)
	ctx, cancel = context.WithTimeout(bg, 1500*time.Millisecond)
	out, err := c.unary(ctx, req{mode: "deadline", n: 1500})
	cancel()
	if err != nil {
		p("deadline.propagated", show(err))
	} else {
		p("deadline.propagated", out.info)
	}
	out, err = c.unary(bg, req{mode: "deadline", n: 1500})
	if err != nil {
		p("deadline.none", show(err))
	} else {
		p("deadline.none", out.info)
	}
	ctx, cancel = context.WithCancel(bg)
	s, err := c.stream(ctx, "ServerStream", &grpc.StreamDesc{ServerStreams: true})
	got := 0
	if err == nil {
		s.SendMsg(req{mode: "tick", msg: tag + "-cancel"}.msgOf())
		s.CloseSend()
		for got < 2 {
			if _, err = recvResp(s); err != nil {
				break
			}
			got++
		}
	}
	cancel()
	qr, _ = c.unary(bg, req{mode: "query", msg: tag + "-cancel"})
	p("cancel.stream", fmt.Sprintf("got=%d server=%s", got, qr.info))
	ctx, cancel = context.WithTimeout(bg, 200*time.Millisecond)
	s, err = c.stream(ctx, "ServerStream", &grpc.StreamDesc{ServerStreams: true})
	got = 0
	if err == nil {
		s.SendMsg(req{mode: "tick", msg: tag + "-sdl"}.msgOf())
		s.CloseSend()
		for {
			if _, err = recvResp(s); err != nil {
				break
			}
			got++
		}
	}
	cancel()
	qr, _ = c.unary(bg, req{mode: "query", msg: tag + "-sdl"})
	p("deadline.stream", fmt.Sprintf("%s some=%v server=%s", show(err), got > 0, qr.info))

	// metadata
	var hdr, trl metadata.MD
	mctx := metadata.AppendToOutgoingContext(bg, "x-a", "1", "x-b-bin", "\x00\xff\x10")
	out, err = c.unary(mctx, req{mode: "md"}, grpc.Header(&hdr), grpc.Trailer(&trl))
	if err != nil {
		p("md.unary", show(err))
	} else {
		p("md.unary", fmt.Sprintf("info=%s header=%s trailer=%s", q(out.info), showMD(hdr), showMD(trl)))
	}
	out, err = c.unary(metadata.AppendToOutgoingContext(bg, "x-multi", "one", "x-multi", "two"), req{mode: "md"})
	if err != nil {
		p("md.multi", show(err))
	} else {
		p("md.multi", "info="+q(out.info))
	}
	s, err = c.stream(metadata.AppendToOutgoingContext(bg, "x-s", "sv"), "ServerStream", &grpc.StreamDesc{ServerStreams: true})
	if err == nil {
		s.SendMsg(req{mode: "md"}.msgOf())
		s.CloseSend()
		h, _ := s.Header()
		r1, e1 := recvResp(s)
		_, e2 := recvResp(s)
		if e1 != nil {
			p("md.stream", show(e1))
		} else {
			p("md.stream", fmt.Sprintf("info=%s header=%s trailer=%s end=%v", q(r1.info), showMD(h), showMD(s.Trailer()), e2 == io.EOF))
		}
	} else {
		p("md.stream", show(err))
	}
	_, err = c.unary(metadata.AppendToOutgoingContext(bg, "x-deny", "1"), req{mode: "echo"})
	p("intercept.deny", show(err))

	// streams
	readAll := func(s grpc.ClientStream) string {
		var ns []string
		for {
			r, err := recvResp(s)
			if err == io.EOF {
				return listNs(ns) + " end"
			}
			if err != nil {
				return listNs(ns) + " " + show(err)
			}
			ns = append(ns, fmt.Sprint(r.n))
		}
	}
	ss := func(name string, r req, opts ...grpc.CallOption) {
		s, err := c.stream(bg, "ServerStream", &grpc.StreamDesc{ServerStreams: true}, opts...)
		if err != nil {
			p(name, show(err))
			return
		}
		s.SendMsg(r.msgOf())
		s.CloseSend()
		p(name, readAll(s))
	}
	ss("sstream.count", req{mode: "count", n: 5})
	ss("sstream.zero", req{mode: "count", n: 0})
	ss("sstream.many", req{mode: "count", n: 1000})
	ss("sstream.status", req{mode: "status", n: 10, msg: "aborted after 3"})
	ss("sstream.big", req{mode: "big", n: 3 << 20})
	ss("sstream.big_over", req{mode: "big", n: max + 1})
	ss("sstream.gzip", req{mode: "count", n: 3}, grpc.UseCompressor("gzip"))
	cs := func(name string, rs []req, opts ...grpc.CallOption) {
		s, err := c.stream(bg, "ClientStream", &grpc.StreamDesc{ClientStreams: true}, opts...)
		if err != nil {
			p(name, show(err))
			return
		}
		for _, r := range rs {
			if err := s.SendMsg(r.msgOf()); err != nil {
				break
			}
		}
		s.CloseSend()
		r, err := recvResp(s)
		if err != nil {
			p(name, show(err))
		} else {
			p(name, fmt.Sprintf("ok n=%d info=%s", r.n, q(r.info)))
		}
	}
	var five []req
	for i := 1; i <= 5; i++ {
		five = append(five, req{mode: "add", n: int64(i), payload: []byte(strings.Repeat("p", i*100))})
	}
	cs("cstream.sum", five)
	cs("cstream.empty", nil)
	cs("cstream.status", append(five[:2:2], req{mode: "status", n: 3, msg: "bad item"}))
	cs("cstream.gzip", five, grpc.UseCompressor("gzip"))
	var many []req
	for i := 0; i < 500; i++ {
		many = append(many, req{mode: "add", n: 1, payload: []byte(strings.Repeat("q", 10000))})
	}
	cs("cstream.many", many)
	bd := func(name string, rs []req, opts ...grpc.CallOption) {
		s, err := c.stream(bg, "Bidi", &grpc.StreamDesc{ClientStreams: true, ServerStreams: true}, opts...)
		if err != nil {
			p(name, show(err))
			return
		}
		var ns []string
		for _, r := range rs {
			if err := s.SendMsg(r.msgOf()); err != nil {
				break
			}
			o, err := recvResp(s)
			if err == io.EOF {
				ns = append(ns, "eof")
				break
			}
			if err != nil {
				ns = append(ns, show(err))
				break
			}
			ns = append(ns, fmt.Sprint(o.n))
		}
		s.CloseSend()
		_, err = recvResp(s)
		end := "end"
		if err != io.EOF {
			end = show(err)
		}
		p(name, strings.Join(ns, ",")+" "+end)
	}
	bd("bidi.pingpong", five)
	bd("bidi.status", append(five[:2:2], req{mode: "status", n: 7, msg: "no"}, req{n: 9}))
	bd("bidi.gzip", five, grpc.UseCompressor("gzip"))
	bd("bidi.none", nil)

	// unknown methods
	err = c.cc.Invoke(bg, "/interop.Interop/Nope", req{}.msgOf(), dynamicpb.NewMessage(respMD))
	p("unimpl.method", show(err))
	err = c.cc.Invoke(bg, "/other.Svc/X", req{}.msgOf(), dynamicpb.NewMessage(respMD))
	p("unimpl.service", show(err))

	// health
	hc := healthpb.NewHealthClient(c.cc)
	for _, svc := range []string{"", "interop.Interop", "down", "nope"} {
		r, err := hc.Check(bg, &healthpb.HealthCheckRequest{Service: svc})
		if err != nil {
			p("health.check."+svc, show(err))
		} else {
			p("health.check."+svc, r.Status.String())
		}
	}
	lr, err := hc.List(bg, &healthpb.HealthListRequest{})
	if err != nil {
		p("health.list", show(err))
	} else {
		var ks []string
		for k, v := range lr.Statuses {
			ks = append(ks, fmt.Sprintf("%s=%s", q(k), v.Status))
		}
		sort.Strings(ks)
		p("health.list", strings.Join(ks, " "))
	}
	for _, svc := range []string{"interop.Interop", "nope"} {
		wctx, wcancel := context.WithTimeout(bg, 3*time.Second)
		w, err := hc.Watch(wctx, &healthpb.HealthCheckRequest{Service: svc})
		if err == nil {
			var r *healthpb.HealthCheckResponse
			r, err = w.Recv()
			if err == nil {
				p("health.watch."+svc, r.Status.String())
			}
		}
		if err != nil {
			p("health.watch."+svc, show(err))
		}
		wcancel()
	}

	// reflection
	rc, err := rpb.NewServerReflectionClient(c.cc).ServerReflectionInfo(bg)
	if err != nil {
		p("reflect", show(err))
	} else {
		ask := func(name string, r *rpb.ServerReflectionRequest) {
			if err := rc.Send(r); err != nil {
				p(name, show(err))
				return
			}
			a, err := rc.Recv()
			if err != nil {
				p(name, show(err))
				return
			}
			switch m := a.MessageResponse.(type) {
			case *rpb.ServerReflectionResponse_ListServicesResponse:
				var ns []string
				for _, s := range m.ListServicesResponse.Service {
					ns = append(ns, s.Name)
				}
				p(name, strings.Join(ns, " "))
			case *rpb.ServerReflectionResponse_FileDescriptorResponse:
				var ns []string
				for _, b := range m.FileDescriptorResponse.FileDescriptorProto {
					f := &descriptorpb.FileDescriptorProto{}
					proto.Unmarshal(b, f)
					ns = append(ns, f.GetName()+"@"+sum8(b))
				}
				p(name, strings.Join(ns, " "))
			case *rpb.ServerReflectionResponse_ErrorResponse:
				p(name, fmt.Sprintf("error %d %s", m.ErrorResponse.ErrorCode, q(m.ErrorResponse.ErrorMessage)))
			default:
				p(name, fmt.Sprintf("other %T", m))
			}
		}
		ask("reflect.list", &rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_ListServices{ListServices: "*"}})
		ask("reflect.symbol", &rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: "interop.Interop"}})
		ask("reflect.symbol_again", &rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: "interop.All.f_inner"}})
		ask("reflect.file", &rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileByFilename{FileByFilename: "google/protobuf/any.proto"}})
		ask("reflect.missing", &rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: "no.Such"}})
		rc.CloseSend()
	}

	// retries per service config
	rcl := dial(netw, addr, certDir, grpc.WithDefaultServiceConfig(retryConfig))
	r1, err := rcl.unary(bg, req{mode: "flaky", n: 2, msg: tag + "-r1"})
	if err != nil {
		p("retry.recovers", show(err))
	} else {
		p("retry.recovers", fmt.Sprintf("ok attempts=%d", r1.n))
	}
	_, err = rcl.unary(bg, req{mode: "flaky", n: 10, msg: tag + "-r2"})
	r2, _ := rcl.unary(bg, req{mode: "count", msg: tag + "-r2"})
	p("retry.gives_up", fmt.Sprintf("%s attempts=%d", show(err), r2.n))
	_, err = c.unary(bg, req{mode: "flaky", n: 1, msg: tag + "-r3"})
	r3, _ := c.unary(bg, req{mode: "count", msg: tag + "-r3"})
	p("retry.none", fmt.Sprintf("%s attempts=%d", show(err), r3.n))
	rcl.cc.Close()

	// client interceptors
	icl := dial(netw, addr, certDir,
		grpc.WithUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, inv grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			return inv(metadata.AppendToOutgoingContext(ctx, "x-client-int", "u"), method, req, reply, cc, opts...)
		}),
		grpc.WithStreamInterceptor(func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, st grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
			return st(metadata.AppendToOutgoingContext(ctx, "x-client-int", "s"), desc, cc, method, opts...)
		}))
	out, err = icl.unary(bg, req{mode: "md"})
	if err != nil {
		p("intercept.unary", show(err))
	} else {
		p("intercept.unary", "info="+q(out.info))
	}
	s, err = icl.stream(bg, "ServerStream", &grpc.StreamDesc{ServerStreams: true})
	if err == nil {
		s.SendMsg(req{mode: "md"}.msgOf())
		s.CloseSend()
		r, err := recvResp(s)
		recvResp(s)
		if err != nil {
			p("intercept.stream", show(err))
		} else {
			p("intercept.stream", fmt.Sprintf("info=%s trailer=%s", q(r.info), showMD(s.Trailer())))
		}
	}
	icl.cc.Close()

	// keepalive: the server pings every second; a call outlives several pings
	out, err = c.unary(bg, req{mode: "sleep", n: 2500, msg: tag + "-ka"})
	if err != nil {
		p("keepalive.call", show(err))
	} else {
		p("keepalive.call", "ok "+out.info)
	}

	// concurrency: 64 calls at once on one connection
	var wg sync.WaitGroup
	var mu sync.Mutex
	okc := 0
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			o, err := c.unary(bg, req{mode: "echo", payload: []byte(strings.Repeat("c", i*1000))})
			if err == nil && len(o.payload) == i*1000 {
				mu.Lock()
				okc++
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	p("concurrent.64", fmt.Sprintf("ok=%d", okc))
	c.cc.Close()
}

// ---- certificates

func makeCerts(dir string) {
	caKey, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	now := time.Now()
	caT := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"}, NotBefore: now.Add(-time.Hour),
		NotAfter: now.Add(24 * time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, caT, caT, &caKey.PublicKey, caKey)
	if err != nil {
		die("%v", err)
	}
	ca, _ := x509.ParseCertificate(caDER)
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	t := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "localhost"}, NotBefore: now.Add(-time.Hour),
		NotAfter: now.Add(24 * time.Hour), DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, KeyUsage: x509.KeyUsageDigitalSignature}
	der, err := x509.CreateCertificate(rand.Reader, t, ca, &key.PublicKey, caKey)
	if err != nil {
		die("%v", err)
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	w := func(name, typ string, b []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b}), 0o600); err != nil {
			die("%v", err)
		}
	}
	w("ca.pem", "CERTIFICATE", caDER)
	w("server.pem", "CERTIFICATE", der)
	w("server.key", "EC PRIVATE KEY", kb)
}

var _ = errors.New
