// Command tls is std/tls's reference program (task #1519, decision 0764
// item 9): each `ID server HEX` line in, where HEX is a ClientHello
// record, answered `ID HEX` with the summary of what Go's crypto/tls
// server writes back to it (the summary internal/stdtest's retired
// TestTlsFuzz compared): the plaintext handshake messages (ServerHello or
// HelloRetryRequest: version, cipher suite, compression, session id
// length, key share group, ALPN and extension ids; an ECDHE curve for a
// 1.2 ServerKeyExchange; any other message by type), then the records
// (an alert's level and description, a change cipher spec, encrypted
// records, others by type). "close" when nothing was written.
//
// The server is the same one the test ran: an ECDSA P-256 certificate for
// 127.0.0.1 and example.com and ALPN h2 and http/1.1. The hello is read
// from a connection that ends after it, as the test ended its stream, so
// no network is involved.
package main

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// conn is a server-side connection over one hello: Read serves the
// hello's bytes then the end of stream, Write keeps what the server
// wrote, and Close ends it.
type conn struct {
	in  []byte
	out bytes.Buffer
}

func (c *conn) Read(b []byte) (int, error) {
	if len(c.in) == 0 {
		return 0, io.EOF
	}
	n := copy(b, c.in)
	c.in = c.in[n:]
	return n, nil
}
func (c *conn) Write(b []byte) (int, error)      { return c.out.Write(b) }
func (c *conn) Close() error                     { return nil }
func (c *conn) LocalAddr() net.Addr              { return &net.TCPAddr{} }
func (c *conn) RemoteAddr() net.Addr             { return &net.TCPAddr{} }
func (c *conn) SetDeadline(time.Time) error      { return nil }
func (c *conn) SetReadDeadline(time.Time) error  { return nil }
func (c *conn) SetWriteDeadline(time.Time) error { return nil }

// cert makes the test's certificate: ECDSA P-256, self-signed, for
// 127.0.0.1 and example.com (its bytes never reach the summary).
func cert() tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "example.com"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"example.com"},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1)},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// summary is the retired harness's tlfSummary: the plaintext records a
// server wrote, as one line of text.
func summary(b []byte) string {
	var parts []string
	var hs []byte
	for len(b) >= 5 {
		typ, l := b[0], int(binary.BigEndian.Uint16(b[3:5]))
		if 5+l > len(b) {
			parts = append(parts, fmt.Sprintf("short record %d", typ))
			b = nil
			break
		}
		frag := b[5 : 5+l]
		b = b[5+l:]
		switch typ {
		case 22:
			hs = append(hs, frag...)
		case 21:
			if len(frag) == 2 {
				parts = append(parts, fmt.Sprintf("alert %d %d", frag[0], frag[1]))
			} else {
				parts = append(parts, fmt.Sprintf("alert len %d", len(frag)))
			}
		case 20:
			parts = append(parts, "ccs")
		case 23:
			if len(parts) == 0 || parts[len(parts)-1] != "encrypted" {
				parts = append(parts, "encrypted")
			}
		default:
			parts = append(parts, fmt.Sprintf("record %d", typ))
		}
	}
	if len(b) > 0 {
		parts = append(parts, fmt.Sprintf("trailing %d", len(b)))
	}
	var msgs []string
	for len(hs) >= 4 {
		mt, l := hs[0], int(hs[1])<<16|int(hs[2])<<8|int(hs[3])
		if 4+l > len(hs) {
			msgs = append(msgs, fmt.Sprintf("short %d", mt))
			break
		}
		body := hs[4 : 4+l]
		hs = hs[4+l:]
		switch mt {
		case 2:
			msgs = append(msgs, serverHello(body))
		case 12:
			if len(body) >= 3 && body[0] == 3 {
				msgs = append(msgs, fmt.Sprintf("ske curve %d", binary.BigEndian.Uint16(body[1:3])))
			} else {
				msgs = append(msgs, "ske")
			}
		default:
			msgs = append(msgs, fmt.Sprintf("hs %d", mt))
		}
	}
	out := strings.Join(msgs, "; ")
	if len(parts) > 0 {
		if out != "" {
			out += " | "
		}
		out += strings.Join(parts, ", ")
	}
	if out == "" {
		out = "close"
	}
	return out
}

// hrr is the HelloRetryRequest's special server random (RFC 8446 4.1.3).
var hrr = []byte{0xCF, 0x21, 0xAD, 0x74, 0xE5, 0x9A, 0x61, 0x11, 0xBE, 0x1D, 0x8C, 0x02, 0x1E, 0x65, 0xB8, 0x91, 0xC2, 0xA2, 0x11, 0x16, 0x7A, 0xBB, 0x8C, 0x5E, 0x07, 0x9E, 0x09, 0xE2, 0xC8, 0xA8, 0x33, 0x9C}

// serverHello is the retired harness's tlfServerHello.
func serverHello(b []byte) string {
	if len(b) < 38 {
		return fmt.Sprintf("serverhello len %d", len(b))
	}
	vers := binary.BigEndian.Uint16(b[:2])
	kind := "serverhello"
	if bytes.Equal(b[2:34], hrr) {
		kind = "hrr"
	}
	sl := int(b[34])
	if 35+sl+3 > len(b) {
		return kind + " short"
	}
	rest := b[35+sl:]
	suite := binary.BigEndian.Uint16(rest[:2])
	comp := rest[2]
	rest = rest[3:]
	var ids []int
	alpn, group := "", ""
	if len(rest) >= 2 {
		e := rest[2:]
		for len(e) >= 4 {
			id := int(binary.BigEndian.Uint16(e[:2]))
			l := int(binary.BigEndian.Uint16(e[2:4]))
			if 4+l > len(e) {
				break
			}
			body := e[4 : 4+l]
			e = e[4+l:]
			ids = append(ids, id)
			switch id {
			case 43:
				if len(body) == 2 {
					vers = binary.BigEndian.Uint16(body)
				}
			case 51:
				if len(body) >= 2 {
					group = fmt.Sprintf(" group %d", binary.BigEndian.Uint16(body[:2]))
				}
			case 16:
				if len(body) > 3 {
					alpn = " alpn " + string(body[3:])
				}
			}
		}
	}
	sort.Ints(ids)
	return fmt.Sprintf("%s v%x suite %x comp %d sid %d%s%s exts %v", kind, vers, suite, comp, sl, group, alpn, ids)
}

// clientClass answers the bytes a hostile server sends (task #1602): Go's
// crypto/tls client reads them as the test's client does, and the outcome
// is one class, never an error text: "ok", "alert" (the peer sent one),
// "record" (a record that is not TLS), or "other". Verification is off on both sides (the bytes are
// a hostile server's, not a certificate being checked).
func clientClass(flight []byte) string {
	c := &conn{in: flight}
	tc := tls.Client(c, &tls.Config{ServerName: "example.com", InsecureSkipVerify: true})
	err := tc.Handshake()
	if err == nil {
		return "ok"
	}
	var rh tls.RecordHeaderError
	if errors.As(err, &rh) {
		return "record"
	}
	// Go reports a peer's alert as a plain "remote error: tls: NAME"
	// (a permanentError over an untyped error), so the class comes from
	// that prefix, not an alert number
	if strings.HasPrefix(err.Error(), "remote error: tls: ") {
		return "alert"
	}
	return "other"
}

func answer(hello []byte) string {
	c := &conn{in: hello}
	tc := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{cert()}, NextProtos: []string{"h2", "http/1.1"}})
	tc.Handshake()
	tc.Close()
	return summary(c.out.Bytes())
}

// certFor is cert() for one DNS name (the SNI case).
func certFor(name string) tls.Certificate {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: name},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{name},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		panic(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

// splitList reads "-" as empty and a comma list otherwise.
func splitList(s string) []string {
	if s == "-" || s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// curveIDs maps the test's curve ids (29 X25519, 23 P-256, 24 P-384, 25 P-521).
func curveIDs(s string) []tls.CurveID {
	if s == "-" || s == "" {
		return nil
	}
	var out []tls.CurveID
	for _, p := range strings.Split(s, ",") {
		switch p {
		case "29":
			out = append(out, tls.X25519)
		case "23":
			out = append(out, tls.CurveP256)
		case "24":
			out = append(out, tls.CurveP384)
		case "25":
			out = append(out, tls.CurveP521)
		}
	}
	return out
}

// negotiate answers the server/client negotiation cases the std/tls inline
// tables state (task #2209): the same configs on both sides, a real
// handshake over net.Pipe, Go's negotiated answer or its error text.
//   alpn <serverprotos|- > <clientprotos|->   -> ok <protocol>
//   suite <id> <version>                      -> ok <name> | err <text>
//   curve <servercurves|-> <clientcurves|->   -> ok <CurveID> | err <text>
//   sni <name>                                -> ok <server name seen>
func negotiate(spec string) string {
	f := strings.Fields(spec)
	if len(f) == 0 {
		return "err bad spec"
	}
	srv := &tls.Config{Certificates: []tls.Certificate{cert()}}
	cli := &tls.Config{InsecureSkipVerify: true}
	sni := ""
	switch f[0] {
	case "alpn":
		if len(f) != 3 {
			return "err bad alpn spec"
		}
		srv.NextProtos = splitList(f[1])
		cli.NextProtos = splitList(f[2])
	case "suite":
		if len(f) != 3 {
			return "err bad suite spec"
		}
		id, err := strconv.Atoi(f[1])
		if err != nil {
			return "err bad suite"
		}
		ver, err := strconv.Atoi(f[2])
		if err != nil {
			return "err bad version"
		}
		v := uint16(ver)
		srv.MinVersion, srv.MaxVersion = v, v
		srv.CipherSuites = []uint16{uint16(id)}
		cli.MinVersion, cli.MaxVersion = v, v
		cli.CipherSuites = []uint16{uint16(id)}
	case "curve":
		if len(f) != 3 {
			return "err bad curve spec"
		}
		srv.CurvePreferences = curveIDs(f[1])
		cli.CurvePreferences = curveIDs(f[2])
	case "sni":
		if len(f) != 2 {
			return "err bad sni spec"
		}
		cli.ServerName = f[1]
		srv.GetCertificate = func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
			sni = h.ServerName
			c := certFor(h.ServerName)
			return &c, nil
		}
	default:
		return "err bad kind"
	}
	c1, c2 := net.Pipe()
	done := make(chan struct{})
	go func() {
		s := tls.Server(c1, srv)
		s.Handshake()
		// close the raw end, not the tls.Conn: Close would write a
		// close_notify and block on the pipe until the peer reads it
		c1.Close()
		close(done)
	}()
	c := tls.Client(c2, cli)
	err := c.Handshake()
	st := c.ConnectionState()
	c2.Close()
	<-done
	if err != nil {
		return "err " + err.Error()
	}
	switch f[0] {
	case "alpn":
		return "ok " + st.NegotiatedProtocol
	case "suite":
		return "ok " + tls.CipherSuiteName(st.CipherSuite)
	case "curve":
		return "ok " + st.CurveID.String()
	default:
		return "ok " + sni
	}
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
			fmt.Fprintf(os.Stderr, "tls: bad hex %q\n", sc.Text())
			os.Exit(2)
		}
		ans := ""
		switch f[1] {
		case "server":
			ans = answer(b)
		case "cclass":
			ans = clientClass(b)
		case "negotiate":
			ans = negotiate(string(b))
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(ans)))
	}
}
