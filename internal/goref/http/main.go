// The Go reference for std/native/llrt/http1's HTTP/1.1 message parsing
// (task #1489): net/http's ReadRequest, ReadResponse and textproto's
// ReadMIMEHeader over the same bytes the Xo parser reads, plus Go's
// chunked decoding through ReadAll of the request body.
//
// Lines in: "ID KIND HEX" (KIND request|response|headers|chunkbody).
// One line out: the ID, a space, then the answer:
//
//	request/response: "ok m=... t=... p=... host=... clen=... chunked=...
//	  close=... h=NAME=HEX|... body=HEX tr=NAME=HEX|..." or "bad"
//	  (response: "ok s=... clen=... chunked=... close=... h=... body=...
//	  tr=...").
//	headers: "ok h=NAME=HEX|..." or "bad" (textproto.ReadMIMEHeader).
//	chunkbody: "ok body=HEX tr=NAME=HEX|..." or "bad".
//
// A header's name is Go's canonical name and its value the values joined
// with ", ", hex encoded (a value may hold any byte). Trailers are the
// values the body carried, sorted; a field the head declared but the body
// did not carry is left out, a carried empty value stays. Ok/Bad is Go's
// answer: any error from ReadRequest, ReadResponse, ReadMIMEHeader or the
// body read is "bad".
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
	cryptotls "crypto/tls"
)

// line reads the next "ID KIND HEX" from r and answers it.
func answer(kind string, b []byte) string {
	switch kind {
	case "request":
		return renderReq(b)
	case "response":
		return renderResp(b)
	case "headers":
		return renderHeaders(b)
	case "chunkbody":
		return renderChunkBody(b)
	case "client":
		return renderClient(b)
	}
	return "bad kind " + kind
}

func b2i(v bool) int {
	if v {
		return 1
	}
	return 0
}

// headers renders Go's header map: sorted canonical names, the values
// joined with ", " and hex encoded.
func headers(h http.Header) string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		v := strings.Join(h[k], ", ")
		parts = append(parts, k+"="+hex.EncodeToString([]byte(v)))
	}
	return strings.Join(parts, "|")
}

// trailers renders the trailer values the body carried, sorted. A field
// the head declared but the body did not carry has a nil value list and
// is left out; a field carried with an empty value has []string{""} and
// stays (readTrailer's merge).
func trailers(h http.Header) string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		if h[k] == nil {
			continue
		}
		v := strings.Join(h[k], ", ")
		parts = append(parts, k+"="+hex.EncodeToString([]byte(v)))
	}
	return strings.Join(parts, "|")
}

// validHostByte is net/http's table for ValidHostHeader
// (vendor/golang.org/x/net/http/httpguts): letters, digits and the
// bytes a URI host, its port and sub-delims may hold.
var validHostByte = [256]bool{}

func init() {
	const digits = "0123456789"
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	const subdelims = "!$%&()*+,-.:;=[']_~"
	for i := 0; i < len(digits); i++ {
		validHostByte[digits[i]] = true
	}
	for i := 0; i < len(letters); i++ {
		validHostByte[letters[i]] = true
	}
	for i := 0; i < len(subdelims); i++ {
		validHostByte[subdelims[i]] = true
	}
}

// validFieldName is httpguts.ValidHeaderFieldName: a non-empty token.
func validFieldName(v string) bool {
	if v == "" {
		return false
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' ||
			strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0) {
			return false
		}
	}
	return true
}

// validFieldValue is httpguts.ValidHeaderFieldValue: no CTL but HTAB.
func validFieldValue(v string) bool {
	for i := 0; i < len(v); i++ {
		b := v[i]
		if (b < 0x20 || b == 0x7f) && b != '\t' {
			return false
		}
	}
	return true
}

// rawHeader is the request's header block as read before ReadRequest
// deletes Host from it: the MIME header lines after the request line.
func rawHeader(b []byte) (textproto.MIMEHeader, error) {
	i := bytes.IndexByte(b, '\n')
	if i < 0 {
		return nil, io.ErrUnexpectedEOF
	}
	tp := textproto.NewReader(bufio.NewReader(bytes.NewReader(b[i+1:])))
	return tp.ReadMIMEHeader()
}

// serverCheck is the accept/reject of net/http's (*conn).readRequest
// after its readRequest: http1ServerSupportsRequest (HTTP/1.x, or the
// PRI * HTTP/2.0 preface), every field's name and value valid, the Host
// header's presence for HTTP/1.1 (an absolute-form target's host does
// not count, CONNECT and the preface excepted), and a single Host's
// bytes valid.
func serverCheck(b []byte, r *http.Request) bool {
	if r.ProtoMajor != 1 && !(r.ProtoMajor == 2 && r.ProtoMinor == 0 && r.Method == "PRI" && r.RequestURI == "*") {
		return false
	}
	raw, err := rawHeader(b)
	if err != nil {
		return false
	}
	for k, vv := range raw {
		if !validFieldName(k) {
			return false
		}
		for _, v := range vv {
			if !validFieldValue(v) {
				return false
			}
		}
	}
	hosts, haveHost := raw["Host"]
	h2up := r.Method == "PRI" && len(r.Header) == 0 && r.URL.Path == "*" && r.Proto == "HTTP/2.0"
	if r.ProtoAtLeast(1, 1) && (!haveHost || len(hosts) == 0) && !h2up && r.Method != "CONNECT" {
		return false
	}
	if len(hosts) == 1 && !validHost(hosts[0]) {
		return false
	}
	return true
}

func validHost(h string) bool {
	for i := 0; i < len(h); i++ {
		if !validHostByte[h[i]] {
			return false
		}
	}
	return true
}

func renderReq(b []byte) string {
	br := bufio.NewReader(bytes.NewReader(b))
	r, err := http.ReadRequest(br)
	if err != nil {
		return "bad"
	}
	// The checks net/http's server makes on top of its readRequest
	// ((*conn).readRequest in server.go): the version, every field's name
	// and value, the Host header's presence and bytes. http1.xo mirrors
	// the server, not only ReadRequest (task #1489).
	if !serverCheck(b, r) {
		return "bad"
	}
	body, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		return "bad"
	}
	return fmt.Sprintf("ok m=%s t=%s p=%d.%d host=%s clen=%d chunked=%d close=%d h=%s body=%x tr=%s",
		r.Method, r.RequestURI, r.ProtoMajor, r.ProtoMinor, r.Host, r.ContentLength,
		b2i(len(r.TransferEncoding) > 0), b2i(r.Close), headers(r.Header), body, trailers(r.Trailer))
}

// renderResp reads the first 2 bytes of b as the method's length (BE),
// then that many bytes of the request's method, then the response.
func renderResp(b []byte) string {
	if len(b) < 2 {
		return "bad"
	}
	n := int(binary.BigEndian.Uint16(b[:2]))
	if n > len(b)-2 {
		return "bad"
	}
	method := string(b[2 : 2+n])
	br := bufio.NewReader(bytes.NewReader(b[2+n:]))
	resp, err := http.ReadResponse(br, &http.Request{Method: method})
	if err != nil {
		return "bad"
	}
	body, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		return "bad"
	}
	return fmt.Sprintf("ok s=%d clen=%d chunked=%d close=%d h=%s body=%x tr=%s",
		resp.StatusCode, resp.ContentLength, b2i(len(resp.TransferEncoding) > 0),
		b2i(resp.Close), headers(resp.Header), body, trailers(resp.Trailer))
}

func renderHeaders(b []byte) string {
	tp := textproto.NewReader(bufio.NewReader(bytes.NewReader(b)))
	h, err := tp.ReadMIMEHeader()
	if err != nil {
		return "bad"
	}
	return "ok h=" + headers(http.Header(h))
}

func renderChunkBody(b []byte) string {
	msg := append([]byte("POST / HTTP/1.1\r\nHost: h\r\nTransfer-Encoding: chunked\r\n\r\n"), b...)
	br := bufio.NewReader(bytes.NewReader(msg))
	r, err := http.ReadRequest(br)
	if err != nil {
		return "bad"
	}
	body, err := io.ReadAll(r.Body)
	r.Body.Close()
	if err != nil {
		return "bad"
	}
	return fmt.Sprintf("ok body=%x tr=%s", body, trailers(r.Trailer))
}

// answerSafe answers a case, reading a panic net/http raises on input it
// does not expect as "bad": the goref must answer every line.
func answerSafe(kind string, b []byte) (s string) {
	defer func() {
		if recover() != nil {
			s = "bad"
		}
	}()
	return answer(kind, b)
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		var b []byte
		if len(f) >= 3 {
			if v, err := hex.DecodeString(f[2]); err == nil {
				b = v
			}
		}
		fmt.Fprintf(w, "%s %s\n", f[0], answerSafe(f[1], b))
	}
}

// renderClient answers the bytes a hostile server sends (task #1600,
// decision 0764 item 9): a loopback listener replays them to net/http's
// client and closes, as the test's client gets the same bytes through
// testing.peer_serve. "ok s=STATUS b=HEX tr=NAME=HEX|..." (the body read
// whole; std/http's client keeps no trailers), or "err CLASS": the class words
// the test maps std/http's ClientErr to (connect, timeout, protocol,
// canceled, tls), so the two clients' outcomes compare without their
// texts.
// peerWait bounds renderClient's waits: a server that never closes its
// connection must not wedge the helper (it hung for 67 minutes after seed
// 590, task #2015).
const peerWait = 2 * time.Second

// waitPeer waits for done, but not past peerWait.
func waitPeer(done <-chan struct{}) {
	select {
	case <-done:
	case <-time.After(peerWait):
	}
}

// afterWrite is what the server does once the response is written: let the
// client read it and close first, since closing with unread input or output
// resets the connection and Go's client reports that reset as a connect
// error, which made this reference's answer depend on a race (task #2015).
// A test replaces it with a peer that never closes.
var afterWrite = func(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		tc.CloseWrite()
		c.SetReadDeadline(time.Now().Add(peerWait))
		io.Copy(io.Discard, c)
	}
}

func renderClient(b []byte) string {
	l, err := listenCase()
	if err != nil {
		return "err connect"
	}
	defer l.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, err := l.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		br := bufio.NewReader(c)
		for {
			line, err := br.ReadString('\n')
			if err != nil {
				return
			}
			if line == "\r\n" {
				break
			}
		}
		c.Write(b)
		afterWrite(c)
	}()
	tr := &http.Transport{DisableKeepAlives: true}
	defer tr.CloseIdleConnections()
	cl := &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := cl.Get("http://" + l.Addr().String() + "/")
	if err != nil {
		waitPeer(done)
		return "err " + errClass(err)
	}
	body, berr := io.ReadAll(resp.Body)
	resp.Body.Close()
	waitPeer(done)
	if berr != nil {
		return "err " + errClass(berr)
	}
	// std/http's client Response carries no trailers (its head's fields
	// and the body only), so the trailers a chunked body carries are not
	// compared: the input's trailers still exercise the body read
	return fmt.Sprintf("ok s=%d b=%s", resp.StatusCode, hex.EncodeToString(body))
}

// errClass is err as one of the test's ClientErr classes.
func errClass(err error) string {
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return "timeout"
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return "connect"
	}
	var tlsErr cryptotls.RecordHeaderError
	_ = tlsErr
	if strings.Contains(err.Error(), "tls:") {
		return "tls"
	}
	return "protocol"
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
