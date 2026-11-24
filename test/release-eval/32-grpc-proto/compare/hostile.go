package main

// Raw HTTP/2 (h2c, prior knowledge) requests with malformed gRPC framing, for a server that must answer each with a
// status (or a reset), not crash, hang or allocate what a length prefix declares. Each case runs on a connection of
// its own; the answer is the response's :status, grpc-status and grpc-message, or the reset or GOAWAY that ended it.

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/http2"
	"golang.org/x/net/http2/hpack"
)

type hcase struct {
	name    string
	path    string
	headers [][2]string // added to (or replacing) the defaults
	frames  [][]byte    // DATA frame payloads, in order
	end     bool        // END_STREAM on the last DATA frame
	wait    time.Duration
}

func prefix(flag byte, n uint32) []byte {
	b := make([]byte, 5)
	b[0] = flag
	binary.BigEndian.PutUint32(b[1:], n)
	return b
}

func msgFrame(flag byte, payload []byte) []byte {
	return append(prefix(flag, uint32(len(payload))), payload...)
}

func gz(b []byte) []byte {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	w.Write(b)
	w.Close()
	return buf.Bytes()
}

// reqBytes is an interop.Req{mode: "echo", payload: p} on the wire.
func reqBytes(p []byte) []byte {
	b := []byte{0x0a, 4, 'e', 'c', 'h', 'o'}
	b = append(b, 0x12)
	b = binary.AppendUvarint(b, uint64(len(p)))
	return append(b, p...)
}

func hostileCases() []hcase {
	unary := "/interop.Interop/Unary"
	ok := reqBytes([]byte("hi"))
	bomb := gz(make([]byte, 32<<20)) // 32 KB: inside the 64 KB stream window
	return []hcase{
		{name: "control.ok", path: unary, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "control.empty_message", path: unary, frames: [][]byte{msgFrame(0, nil)}, end: true},
		{name: "no_message", path: unary, end: true},
		{name: "truncated_prefix", path: unary, frames: [][]byte{{0, 0, 0}}, end: true},
		{name: "truncated_body", path: unary, frames: [][]byte{append(prefix(0, 100), ok...)}, end: true},
		{name: "length_ffffffff", path: unary, frames: [][]byte{append(prefix(0, 0xffffffff), ok...)}, end: true},
		{name: "length_ffffffff_open", path: unary, frames: [][]byte{append(prefix(0, 0xffffffff), ok...)}, end: false, wait: 2 * time.Second},
		{name: "length_7fffffff_open", path: unary, frames: [][]byte{prefix(0, 0x7fffffff)}, end: false, wait: 2 * time.Second},
		{name: "length_4MiB_plus1_open", path: unary, frames: [][]byte{prefix(0, 4<<20+1)}, end: false, wait: 2 * time.Second},
		{name: "compressed_no_encoding", path: unary, frames: [][]byte{msgFrame(1, ok)}, end: true},
		{name: "compressed_identity", path: unary, headers: [][2]string{{"grpc-encoding", "identity"}}, frames: [][]byte{msgFrame(1, ok)}, end: true},
		{name: "flag_2", path: unary, frames: [][]byte{msgFrame(2, ok)}, end: true},
		{name: "flag_ff", path: unary, frames: [][]byte{msgFrame(0xff, ok)}, end: true},
		{name: "gzip_garbage", path: unary, headers: [][2]string{{"grpc-encoding", "gzip"}}, frames: [][]byte{msgFrame(1, []byte("not gzip at all"))}, end: true},
		{name: "gzip_truncated", path: unary, headers: [][2]string{{"grpc-encoding", "gzip"}}, frames: [][]byte{msgFrame(1, gz(ok)[:10])}, end: true},
		{name: "gzip_ok", path: unary, headers: [][2]string{{"grpc-encoding", "gzip"}}, frames: [][]byte{msgFrame(1, gz(ok))}, end: true},
		{name: "gzip_bomb_32MiB", path: unary, headers: [][2]string{{"grpc-encoding", "gzip"}}, frames: [][]byte{msgFrame(1, bomb)}, end: true},
		{name: "encoding_zstd", path: unary, headers: [][2]string{{"grpc-encoding", "zstd"}}, frames: [][]byte{msgFrame(1, ok)}, end: true},
		{name: "bad_proto", path: unary, frames: [][]byte{msgFrame(0, []byte{0x0a, 0xff, 0xff, 0xff, 0xff, 0x0f})}, end: true},
		{name: "two_messages_unary", path: unary, frames: [][]byte{msgFrame(0, ok), msgFrame(0, ok)}, end: true},
		{name: "split_prefix", path: unary, frames: [][]byte{{0, 0}, {0, 0, byte(len(ok))}, ok}, end: true},
		{name: "trailing_garbage", path: unary, frames: [][]byte{append(msgFrame(0, ok), 0, 0)}, end: true},
		{name: "content_type_text", path: unary, headers: [][2]string{{"content-type", "text/plain"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "content_type_grpc_proto", path: unary, headers: [][2]string{{"content-type", "application/grpc+proto"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "content_type_grpc_json", path: unary, headers: [][2]string{{"content-type", "application/grpc+json"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "timeout_malformed", path: unary, headers: [][2]string{{"grpc-timeout", "abc"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "timeout_9_digits", path: unary, headers: [][2]string{{"grpc-timeout", "123456789S"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "timeout_huge_hours", path: unary, headers: [][2]string{{"grpc-timeout", "99999999H"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "timeout_zero", path: unary, headers: [][2]string{{"grpc-timeout", "0n"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "path_no_method", path: "/interop.Interop", frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "path_extra", path: "/interop.Interop/Unary/x", frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "path_relative", path: "interop.Interop/Unary", frames: [][]byte{msgFrame(0, ok)}, end: true},
		{name: "bin_header_bad_base64", path: unary, headers: [][2]string{{"x-a-bin", "!!!"}}, frames: [][]byte{msgFrame(0, ok)}, end: true},
	}
}

func encHeaders(fields [][2]string) []byte {
	var buf bytes.Buffer
	e := hpack.NewEncoder(&buf)
	for _, f := range fields {
		e.WriteField(hpack.HeaderField{Name: f[0], Value: f[1]})
	}
	return buf.Bytes()
}

// rawCall sends one request and reads until the stream ends; it returns a one line answer.
func rawCall(addr string, c hcase) string {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return "dial " + err.Error()
	}
	defer conn.Close()
	conn.Write([]byte(http2.ClientPreface))
	fr := http2.NewFramer(conn, conn)
	fr.ReadMetaHeaders = hpack.NewDecoder(65536, nil)
	fr.MaxHeaderListSize = 1 << 20
	fr.WriteSettings(http2.Setting{ID: http2.SettingInitialWindowSize, Val: 1 << 30}, http2.Setting{ID: http2.SettingMaxFrameSize, Val: 1 << 20})
	fr.WriteWindowUpdate(0, 1<<30)
	h := map[string]string{":method": "POST", ":scheme": "http", ":path": c.path, ":authority": addr,
		"content-type": "application/grpc", "te": "trailers"}
	order := []string{":method", ":scheme", ":path", ":authority", "content-type", "te"}
	for _, kv := range c.headers {
		if _, ok := h[kv[0]]; !ok {
			order = append(order, kv[0])
		}
		h[kv[0]] = kv[1]
	}
	var fields [][2]string
	for _, k := range order {
		fields = append(fields, [2]string{k, h[k]})
	}
	fr.WriteHeaders(http2.HeadersFrameParam{StreamID: 1, BlockFragment: encHeaders(fields), EndHeaders: true, EndStream: len(c.frames) == 0 && c.end})
	// the frames go out from another goroutine, so a server that answers
	// before reading them all is seen. A Framer is not safe for concurrent
	// writes, and the reader below answers SETTINGS and PING: every write
	// after this point holds wmu (without it, interleaved frames made both
	// servers see a PROTOCOL_ERROR about 1 call in 100).
	var wmu sync.Mutex
	go func() {
		for i, d := range c.frames {
			last := i == len(c.frames)-1
			for len(d) > 16384 {
				wmu.Lock()
				fr.WriteData(1, false, d[:16384])
				wmu.Unlock()
				d = d[16384:]
			}
			wmu.Lock()
			fr.WriteData(1, last && c.end, d)
			wmu.Unlock()
		}
	}()
	wait := c.wait
	if wait == 0 {
		wait = 10 * time.Second
	}
	conn.SetReadDeadline(time.Now().Add(wait))
	var out []string
	data := 0
	for {
		f, err := fr.ReadFrame()
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				out = append(out, "no-end")
			} else {
				out = append(out, "conn-closed")
			}
			break
		}
		switch f := f.(type) {
		case *http2.SettingsFrame:
			if !f.IsAck() {
				wmu.Lock()
				fr.WriteSettingsAck()
				wmu.Unlock()
			}
		case *http2.PingFrame:
			if !f.IsAck() {
				wmu.Lock()
				fr.WritePing(true, f.Data)
				wmu.Unlock()
			}
		case *http2.MetaHeadersFrame:
			var parts []string
			for _, hf := range f.Fields {
				switch hf.Name {
				case ":status", "grpc-status", "grpc-message", "content-type":
					parts = append(parts, hf.Name+"="+hf.Value)
				default:
					if dumpAll && hf.Name != "date" {
						parts = append(parts, hf.Name+"="+hf.Value)
					}
				}
			}
			sort.Strings(parts)
			if data > 0 {
				out = append(out, fmt.Sprintf("data=%d", data))
				data = 0
			}
			es := ""
			if f.StreamEnded() {
				es = " END_STREAM"
			}
			out = append(out, "HEADERS{"+strings.Join(parts, " ")+"}"+es)
			if f.StreamEnded() {
				return strings.Join(out, " ")
			}
		case *http2.DataFrame:
			data += len(f.Data())
			if f.StreamEnded() {
				out = append(out, fmt.Sprintf("data=%d end", data))
				return strings.Join(out, " ")
			}
		case *http2.RSTStreamFrame:
			out = append(out, "rst="+f.ErrCode.String())
			return strings.Join(out, " ")
		case *http2.GoAwayFrame:
			out = append(out, "goaway="+f.ErrCode.String())
			return strings.Join(out, " ")
		}
	}
	return strings.Join(out, " ")
}

var dumpAll bool

// dump: one call of PATH with an empty message, every response header shown.
func dump(addr, path string) {
	dumpAll = true
	fmt.Println(rawCall(addr, hcase{name: "dump", path: path, frames: [][]byte{msgFrame(0, nil)}, end: true}))
}

func hostile(addr string) {
	for _, c := range hostileCases() {
		fmt.Printf("%s: %s\n", c.name, rawCall(addr, c))
	}
	// still serving
	fmt.Printf("after: %s\n", rawCall(addr, hostileCases()[0]))
}
