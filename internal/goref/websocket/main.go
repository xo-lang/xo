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
//   - client: the input is the bytes a hostile server sends after the
//     WebSocket handshake (the post-handshake frames); this program
//     replays them on a loopback listener of its own, answering the
//     handshake's accept for the client's own key, and the answer is
//     every message gorilla's Dialer read until its first error ("t:<hex>"
//     or "b:<hex>" each, joined by spaces, then " err"), or "err" when it
//     read none (task #1519, then #1603; xo serves the reference after the
//     test process exits, so the reference cannot dial the test's own
//     peer). Its read limit is std/websocket's default max_message, 1 MiB,
//     as the harness set it. A text message that is not UTF-8 ends the
//     answer, as in decode (task #2012).
package main

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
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
	case "client":
		ln, err := listenCase()
		if err != nil {
			return "err", true
		}
		defer ln.Close()
		done := make(chan struct{})
		go func() {
			defer close(done)
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(60 * time.Second))
			br := bufio.NewReader(c)
			var head bytes.Buffer
			for {
				line, err := br.ReadString('\n')
				if err != nil {
					return
				}
				head.WriteString(line)
				if line == "\r\n" || line == "\n" {
					break
				}
			}
			key := ""
			for _, line := range strings.Split(head.String(), "\r\n") {
				if strings.HasPrefix(strings.ToLower(line), "sec-websocket-key:") {
					key = strings.TrimSpace(line[len("sec-websocket-key:"):])
				}
			}
			sum := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
			acc := base64.StdEncoding.EncodeToString(sum[:])
			fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", acc)
			c.Write(in)
			// the write side's FIN before the client's close (its close is
			// passive then, and its port is not held in TIME_WAIT, #1588); the
			// client's replies (pongs, its close) are drained so a reset never
			// cuts what was sent, as the harness's server did
			if tc, ok := c.(*net.TCPConn); ok {
				tc.CloseWrite()
			}
			io.Copy(io.Discard, br)
		}()
		d := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
		c, _, err := d.Dial("ws://"+ln.Addr().String()+"/", nil)
		if err != nil {
			<-done
			return "err", true
		}
		// std/websocket's default max_message, as the harness set it (1 MiB)
		c.SetReadLimit(1 << 20)
		var parts []string
		for {
			mt, data, err := c.ReadMessage()
			if err != nil {
				break
			}
			// std/websocket's documented rule, as decode applies it: a text
			// message that is not UTF-8 is an error (close 1007), where
			// gorilla leaves the check to the application (task #2012: a
			// header bit made the first fragment of a text message cut
			// mid-rune a whole message; gorilla read it, Xo stopped)
			if mt == websocket.TextMessage && !utf8.Valid(data) {
				break
			}
			k := "t"
			if mt == websocket.BinaryMessage {
				k = "b"
			}
			parts = append(parts, k+":"+hex.EncodeToString(data))
		}
		c.Close()
		<-done
		if len(parts) == 0 {
			return "err", true
		}
		return "ok " + strings.Join(parts, " ") + " err", true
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

// lastPort is the port the case before this one listened on (task #2038):
// each case listened on a new port, which with the client's and the
// TIME_WAIT left by every case ran a long property row out of ports (sql
// fuzz seed 225 failed after 115000 cases with this side answering "err
// listen"), as Xo's peer_listen did before task #2034. A case listens on
// the port the one before it closed (SO_REUSEADDR, which Go sets), and on
// any free port when that fails.
var lastPort = "0"

// listenCase is one case's listener, closed by the case as before.
func listenCase() (net.Listener, error) {
	l, err := net.Listen("tcp", "127.0.0.1:"+lastPort)
	if err != nil && lastPort != "0" {
		l, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err == nil {
		_, lastPort, _ = net.SplitHostPort(l.Addr().String())
	}
	return l, err
}
