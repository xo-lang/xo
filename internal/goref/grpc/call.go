// The canned response answer (task #1519, decision 0764): KIND "call" takes
// the hex of a JSON case ({"only": bool, "h": [[name, value]...], "body":
// hex, "split": [n...], "t": [[name, value]...]}) of an HTTP/2 response, has
// grpc-go serve it raw (x/net/http2's Framer, as internal/stdtest/grpcref's
// cannedserve did) to one grpc-go call (cannedclient's), and answers the hex
// of the renderer's text: "m HEX" per message received, then "s CODE", then
// "x HEX" or "x -" (the status message only when the status came from the
// server, that is the case's numeric grpc-status is the code received).
//
// The property in std/grpc_test.xo makes the same text from std/grpc's
// client against a raw server the test writes itself (testing.peer_listen
// and peer_serve, task #1519). Two harness tolerances are gone by construction there: a
// numeric grpc-status above 16 (grpc-go keeps it, std/grpc's Code says
// Unknown) is not drawn, and a body cut 1 to 4 bytes into a frame's header
// is not drawn either.

package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	_ "google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/mem"
	"google.golang.org/grpc/status"
)

// callCase is one HTTP/2 response: Only serves it trailers-only.
type callCase struct {
	Only  bool        `json:"only"`
	H     [][2]string `json:"h"`
	Body  string      `json:"body"`
	Split []int       `json:"split"`
	T     [][2]string `json:"t"`
}

// callCodec passes the message bytes through unchanged (Name is "proto", so
// the wire's content type and framing are the ordinary ones).
type callCodec struct{}

func (callCodec) Marshal(v any) (mem.BufferSlice, error) {
	return mem.BufferSlice{mem.SliceBuffer(*v.(*[]byte))}, nil
}
func (callCodec) Unmarshal(d mem.BufferSlice, v any) error {
	*(v.(*[]byte)) = d.Materialize()
	return nil
}
func (callCodec) Name() string { return "proto" }

func portsOut(msg string) bool {
	return strings.Contains(msg, "assign requested address") || strings.Contains(msg, "address already in use")
}

// callAnswer serves c to one grpc-go call and returns the renderer's text.
// Retries on ephemeral-port exhaustion (EADDRNOTAVAIL / EADDRINUSE, up to
// 30 s, matching std/grpc_test.xo's gq_ports_out) so a long fuzz shard does
// not return a spurious "err" or UNAVAILABLE when Linux TIME_WAIT fills
// the port range (task #2569).
func callAnswer(c callCase) string {
	for attempt := 0; ; attempt++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			if attempt < 30 && portsOut(err.Error()) {
				time.Sleep(time.Second)
				continue
			}
			return "err"
		}
		done := make(chan struct{})
		connCh := make(chan net.Conn, 1)
		go func() {
			defer close(done)
			conn, err := l.Accept()
			if err != nil {
				return
			}
			connCh <- conn
			serveConn(conn, c)
		}()
		cc, err := grpc.NewClient("passthrough:///"+l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			l.Close()
			<-done
			return "err"
		}
		var msgs []string
		var got error
		st, err := cc.NewStream(context.Background(), &grpc.StreamDesc{ServerStreams: true, ClientStreams: true}, "/f.S/M", grpc.ForceCodecV2(callCodec{}))
		if err == nil {
			st.CloseSend()
			for {
				var b []byte
				got = st.RecvMsg(&b)
				if got != nil {
					break
				}
				msgs = append(msgs, hex.EncodeToString(b))
			}
		} else {
			got = err
		}
		if got == io.EOF {
			got = nil
		}
		s, _ := status.FromError(got)
		// closing the client ends the server's read (the conn is closed, the
		// goroutine returns); waiting first would hang on a server still reading
		cc.Close()
		l.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			select {
			case sc := <-connCh:
				sc.Close()
			default:
			}
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				return "err"
			}
		}
		if s.Code() == 14 && attempt < 30 && portsOut(s.Message()) {
			time.Sleep(time.Second)
			continue
		}
		var b strings.Builder
		// one line: testing.Gen.expect keeps its answer on one line
		for i, m := range msgs {
			if i > 0 {
				b.WriteString(";")
			}
			b.WriteString("m " + m)
		}
		if len(msgs) > 0 {
			b.WriteString(";")
		}
		fmt.Fprintf(&b, "s %d;", s.Code())
		// the message is the server's when the status is (the case's own
		// grpc-status, when numeric, is the code received)
		if n, ok := caseStatus(c); ok && int(s.Code()) == n {
			b.WriteString("x " + hex.EncodeToString([]byte(s.Message())))
		} else {
			b.WriteString("x -")
		}
		return b.String()
	}
}

// caseStatus is the case's numeric grpc-status (in the trailers, or the
// headers of a trailers-only response) and whether it is a number (a
// negative one, as grpc-go's parser refuses, is not).
func caseStatus(c callCase) (int, bool) {
	h := c.T
	if c.Only {
		h = c.H
	}
	for _, kv := range h {
		if strings.EqualFold(kv[0], "grpc-status") {
			n, err := strconv.Atoi(kv[1])
			if err != nil || n < 0 {
				return 0, false
			}
			return n, true
		}
	}
	return 0, false
}

// serveConn serves c on conn, then reads the client's frames until the
// client closes (at most 5 s) before closing conn itself: a close with the
// client's later frames unread (its RST_STREAM after a refused content
// type, a WINDOW_UPDATE) makes the kernel reset the connection, and Linux
// drops the response the client had not read yet, so grpc-go answered
// Unavailable for a call whose answer is Unknown (task #1832; std/grpc's
// test server reads to the client's END_STREAM for the same reason).
func serveConn(conn net.Conn, c callCase) {
	defer conn.Close()
	serveCall(conn, c)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	io.Copy(io.Discard, conn)
}

// serveCall writes c over conn as the raw HTTP/2 server cannedserve was: the
// response to the first stream, whichever server-driven answer arrives
// first; PINGs are answered.
func serveCall(conn net.Conn, c callCase) {
	pre := make([]byte, len(http2.ClientPreface))
	if _, err := io.ReadFull(conn, pre); err != nil {
		return
	}
	fr := http2.NewFramer(conn, conn)
	fr.SetMaxReadFrameSize(1 << 24)
	fr.WriteSettings(http2.Setting{ID: http2.SettingMaxFrameSize, Val: 1<<24 - 1})
	for {
		f, err := fr.ReadFrame()
		if err != nil {
			return
		}
		switch f := f.(type) {
		case *http2.SettingsFrame:
			if !f.IsAck() {
				fr.WriteSettingsAck()
			}
		case *http2.PingFrame:
			if !f.IsAck() {
				fr.WritePing(true, f.Data)
			}
		case *http2.HeadersFrame:
			id := f.StreamID
			var e hpack.Encoder
			var buf strings.Builder
			e = *hpack.NewEncoder(&buf)
			for _, kv := range c.H {
				e.WriteField(hpack.HeaderField{Name: kv[0], Value: kv[1]})
			}
			fr.WriteHeaders(http2.HeadersFrameParam{StreamID: id, BlockFragment: []byte(buf.String()), EndHeaders: true, EndStream: c.Only})
			if c.Only {
				continue
			}
			body, _ := hex.DecodeString(c.Body)
			for i := 0; len(body) > 0; i++ {
				m := len(body)
				if i < len(c.Split) && c.Split[i] > 0 && c.Split[i] < m {
					m = c.Split[i]
				}
				fr.WriteData(id, false, body[:m])
				body = body[m:]
			}
			buf.Reset()
			for _, kv := range c.T {
				e.WriteField(hpack.HeaderField{Name: kv[0], Value: kv[1]})
			}
			fr.WriteHeaders(http2.HeadersFrameParam{StreamID: id, BlockFragment: []byte(buf.String()), EndHeaders: true, EndStream: true})
			// the write side's FIN before the client's close (its close is
			// passive then, its port not held in TIME_WAIT, #1588); serveConn
			// reads the client's frames to its close before the full close
			if tc, ok := conn.(*net.TCPConn); ok {
				tc.CloseWrite()
			}
			return
		case *http2.DataFrame:
			// the request's body: no answer depends on it
		case *http2.WindowUpdateFrame:
		}
	}
}

// callAnswerLine is main's dispatch for KIND call: the input is the case's
// JSON text.
func callAnswerLine(in []byte) string {
	var c callCase
	if err := json.Unmarshal(in, &c); err != nil {
		return "err"
	}
	return callAnswer(c)
}
