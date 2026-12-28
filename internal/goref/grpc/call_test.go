package main

import (
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

// TestServeConnDrainsBeforeClose: the raw server reads the client's frames
// to its close before closing the connection itself (task #1832). Closing
// with the client's later frames unread (its RST_STREAM after a refused
// content type, a WINDOW_UPDATE) makes the kernel reset the connection,
// and Linux then drops the response the client had not read yet: grpc-go
// answered Unavailable for a call whose answer is Unknown (fuzzrot run 28,
// std/grpc seed 419, host 3; the Mac passed). Here the client writes after
// the response's FIN, then again: with the old close the second write
// meets the reset.
func TestServeConnDrainsBeforeClose(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	c := callCase{H: [][2]string{{":status", "200"}, {"content-type", "application/grpc"}}, T: [][2]string{{"grpc-status", "0"}}}
	done := make(chan struct{})
	go func() {
		defer close(done)
		conn, err := l.Accept()
		if err != nil {
			return
		}
		serveConn(conn, c)
	}()
	cl, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()
	cl.SetDeadline(time.Now().Add(10 * time.Second))
	if _, err := io.WriteString(cl, http2.ClientPreface); err != nil {
		t.Fatal(err)
	}
	fr := http2.NewFramer(cl, cl)
	fr.WriteSettings()
	var buf strings.Builder
	e := hpack.NewEncoder(&buf)
	for _, kv := range [][2]string{{":method", "POST"}, {":path", "/f.S/M"}, {":scheme", "http"}, {":authority", "x"}, {"content-type", "application/grpc"}} {
		e.WriteField(hpack.HeaderField{Name: kv[0], Value: kv[1]})
	}
	if err := fr.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: []byte(buf.String()), EndHeaders: true, EndStream: true}); err != nil {
		t.Fatal(err)
	}
	// the whole response, to the server's FIN
	if _, err := io.Copy(io.Discard, cl); err != nil {
		t.Fatalf("reading the response: %v", err)
	}
	// the client's frames after the response, as grpc-go's RST_STREAM
	if err := fr.WriteRSTStream(1, http2.ErrCodeCancel); err != nil {
		t.Fatalf("first write after the response: %v", err)
	}
	time.Sleep(200 * time.Millisecond)
	if err := fr.WriteWindowUpdate(0, 1024); err != nil {
		t.Fatalf("the server closed with the client's frames unread (the kernel reset the connection): %v", err)
	}
	select {
	case <-done:
		t.Fatal("the server returned before the client closed")
	default:
	}
	cl.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the server did not return after the client closed")
	}
}

func TestCallAnswerEmptyNoTrailers(t *testing.T) {
	// Seed 423 saved case (10dc379d6c96ef67): :status 200, content-type
	// application/grpc, empty body, no trailers -> Unknown (2), not "err".
	c := callCase{
		Only: false,
		H:    [][2]string{{":status", "200"}, {"content-type", "application/grpc"}},
		Body: "",
	}
	if got := callAnswer(c); got != "s 2;x -" {
		t.Fatalf("callAnswer(empty no trailers) = %q, want %q", got, "s 2;x -")
	}
	if !portsOut("listen tcp 127.0.0.1:0: bind: cannot assign requested address") || !portsOut("bind: address already in use") {
		t.Fatal("portsOut did not match ephemeral port exhaustion errors")
	}
}
