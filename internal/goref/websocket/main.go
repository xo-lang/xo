// Command websocket is std/websocket's reference program (decision 0764
// item 7, task #1407): each `ID KIND HEX` line in, github.com/gorilla/
// websocket v1.5.3's answer out as an `ID HEX` line, for a server-side
// connection (its frames are unmasked) over a fake in-memory connection:
// the frames under test are its input, and what it writes goes into a
// buffer.
//
//   - encode: the input is one message, a byte 0 (text) or 1 (binary) and
//     its data; the answer is the frames gorilla's WriteMessage wrote.
//   - decode: the input is a stream of client frames; the answer is the
//     messages gorilla's ReadMessage read ("t:<hex>" or "b:<hex>" each,
//     joined by ","), then the error it returned ("err:<text>"), hex
//     encoded as one string. A text message that is not UTF-8 is the error
//     std/websocket documents ("websocket: invalid UTF-8 in text frame");
//     gorilla leaves that check to the application.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

// fakeConn is a net.Conn gorilla reads the frames under test from; its
// writes (the handshake and control replies) go into out, so nothing
// blocks on a peer.
type fakeConn struct {
	data []byte
	pos  int
	out  bytes.Buffer
}

func (c *fakeConn) Read(b []byte) (int, error) {
	if c.pos >= len(c.data) {
		return 0, io.EOF
	}
	n := copy(b, c.data[c.pos:])
	c.pos += n
	return n, nil
}
func (c *fakeConn) Write(b []byte) (int, error) { return c.out.Write(b) }
func (c *fakeConn) Close() error                { return nil }
func (c *fakeConn) LocalAddr() net.Addr         { return fakeAddr{} }
func (c *fakeConn) RemoteAddr() net.Addr        { return fakeAddr{} }
func (c *fakeConn) SetDeadline(time.Time) error { return nil }
func (c *fakeConn) SetReadDeadline(time.Time) error {
	return nil
}
func (c *fakeConn) SetWriteDeadline(time.Time) error { return nil }

type fakeAddr struct{}

func (fakeAddr) Network() string { return "memory" }
func (fakeAddr) String() string  { return "memory" }

// fakeRW is the http.ResponseWriter and Hijacker Upgrade needs: the 101
// goes through the hijacked connection, into fakeConn.out.
type fakeRW struct {
	hdr  http.Header
	conn *fakeConn
}

func (f *fakeRW) Header() http.Header         { return f.hdr }
func (f *fakeRW) Write(b []byte) (int, error) { return len(b), nil }
func (f *fakeRW) WriteHeader(int)             {}
func (f *fakeRW) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return f.conn, bufio.NewReadWriter(bufio.NewReader(f.conn), bufio.NewWriter(f.conn)), nil
}

// serverConn upgrades a fake connection that reads in, and returns the
// gorilla connection and the fake one.
func serverConn(in []byte) (*websocket.Conn, *fakeConn) {
	fc := &fakeConn{data: in}
	w := &fakeRW{hdr: http.Header{}, conn: fc}
	r := &http.Request{Method: "GET", Header: http.Header{}, Host: "h"}
	r.Header.Set("Connection", "Upgrade")
	r.Header.Set("Upgrade", "websocket")
	r.Header.Set("Sec-WebSocket-Version", "13")
	r.Header.Set("Sec-WebSocket-Key", "dGhlIHNhbXBsZSBub25jZQ==")
	u := websocket.Upgrader{}
	c, err := u.Upgrade(w, r, nil)
	if err != nil {
		panic("upgrade: " + err.Error())
	}
	return c, fc
}

// decodeFrames reads the messages of a client frame stream.
func decodeFrames(in []byte) string {
	c, _ := serverConn(in)
	var parts []string
	for {
		mt, data, err := c.ReadMessage()
		if err != nil {
			parts = append(parts, "err:"+err.Error())
			break
		}
		if mt == websocket.TextMessage && !utf8.Valid(data) {
			parts = append(parts, "err:websocket: invalid UTF-8 in text frame")
			break
		}
		tag := "b:"
		if mt == websocket.TextMessage {
			tag = "t:"
		}
		parts = append(parts, tag+hex.EncodeToString(data))
	}
	return strings.Join(parts, ",")
}

// rawFrames writes one message through gorilla and returns the frames it
// wrote: whatever follows the handshake response in the fake connection's
// output.
func rawFrames(kind int, data []byte) []byte {
	c, fc := serverConn(nil)
	if err := c.WriteMessage(kind, data); err != nil {
		panic("write: " + err.Error())
	}
	out := fc.out.Bytes()
	i := bytes.Index(out, []byte("\r\n\r\n"))
	if i < 0 {
		panic("no handshake response")
	}
	return out[i+4:]
}

// answer is the answer for kind on the input bytes.
func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "encode":
		if len(in) == 0 {
			return "", false
		}
		mt := websocket.BinaryMessage
		if in[0] == 0 {
			mt = websocket.TextMessage
		}
		return hex.EncodeToString(rawFrames(mt, in[1:])), true
	case "decode":
		// the decoded messages and error as one hex string
		return hex.EncodeToString([]byte(decodeFrames(in))), true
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
			fmt.Fprintf(os.Stderr, "websocket: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "websocket: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
