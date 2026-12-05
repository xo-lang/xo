// Command tls13gen records the server traces of the tls13_go golden
// (task #1460): Go's crypto/tls server on loopback, driven by the Xo TLS
// 1.3 client through internal.crypto_op's tls13.replay (./replay): each
// step replays the server's bytes so far, sends the client's new bytes to
// the server and reads what it answers, until the handshake is done; then
// the client's data, the server's reply, the client's KeyUpdate answer
// and close_notify. Each trace keeps its _START (random and session id)
// and _KEY (private key); the certificates are new (a P-256 root and one
// leaf a trace, valid 2026-02-17 to 2027-02-17, so NOW is inside and LATE
// past it). Go's server cannot start a KeyUpdate, so for the key update
// trace the recorder reads the server's traffic secret from KeyLogWriter,
// puts a KeyUpdate (update_requested) before the server's reply and seals
// the reply again under the next secret.
//
// Rerun whenever the client's ClientHello changes (1a85b2e231 broke the
// old traces: the server's transcript covers it):
//
//	go run ./scripts/xobuild
//	go run ./internal/llvm/testdata/tls13gen -xo bin/xo -golden internal/llvm/testdata/golden/tls13_go/main.xo
//
// then refresh the golden's want.txt (only the expired and no root lines'
// alert records change).
package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"hash"
	"io"
	"log"
	"math/big"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const host = "tls.example"

var (
	notBefore = time.Date(2026, 2, 17, 0, 0, 0, 0, time.UTC)
	rootAfter = time.Date(2036, 5, 25, 0, 0, 0, 0, time.UTC)
	leafAfter = time.Date(2027, 2, 17, 0, 0, 0, 0, time.UTC)
	now       = time.Unix(1780000000, 0)
	data      = []byte("GET / trace")
)

type scenario struct {
	prefix    string
	suites    string
	groups    string
	alpn      string
	curves    []tls.CurveID
	protos    []string
	certReq   bool
	key       string
	keyUpdate bool
}

var scenarios = []scenario{
	{prefix: "HRR_CHACHA", suites: "1303", groups: "29,23", alpn: "h2,http/1.1", curves: []tls.CurveID{tls.CurveP256}, protos: []string{"http/1.1"}, key: "p256"},
	{prefix: "CERTREQ_AES256", suites: "1302", groups: "29", alpn: "-", curves: []tls.CurveID{tls.X25519}, certReq: true, key: "p384", keyUpdate: true},
	{prefix: "ED25519_P256", suites: "1301", groups: "23", alpn: "-", curves: []tls.CurveID{tls.CurveP256}, key: "ed25519"},
	{prefix: "HYBRID", suites: "1301", groups: "4588,29", alpn: "-", curves: []tls.CurveID{tls.X25519MLKEM768}, key: "p256"},
	{prefix: "P521", suites: "1302", groups: "25", alpn: "-", curves: []tls.CurveID{tls.CurveP521}, key: "p521"},
	{prefix: "HYBRID_P256", suites: "1301", groups: "4587,23", alpn: "-", curves: []tls.CurveID{tls.SecP256r1MLKEM768}, key: "p256"},
	{prefix: "HYBRID_P384", suites: "1302", groups: "4589,24", alpn: "-", curves: []tls.CurveID{tls.SecP384r1MLKEM1024}, key: "p384"},
}

func main() {
	xo := flag.String("xo", "bin/xo", "the xo to build the replay driver with")
	golden := flag.String("golden", "internal/llvm/testdata/golden/tls13_go/main.xo", "the golden's main.xo, rewritten in place")
	flag.Parse()
	src, err := os.ReadFile(*golden)
	if err != nil {
		log.Fatal(err)
	}
	consts := readConsts(string(src))
	tmp, err := os.MkdirTemp("", "tls13gen")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(tmp)
	driver := filepath.Join(tmp, "replay")
	here, err := driverDir()
	if err != nil {
		log.Fatal(err)
	}
	xoAbs, _ := filepath.Abs(*xo)
	cmd := exec.Command(xoAbs, "build", "-o", driver, ".")
	cmd.Dir = here
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("build the replay driver: %v", err)
	}
	rootKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		log.Fatal(err)
	}
	rootTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "trace root"},
		NotBefore:             notBefore,
		NotAfter:              rootAfter,
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, rootTmpl, rootTmpl, &rootKey.PublicKey, rootKey)
	if err != nil {
		log.Fatal(err)
	}
	root, _ := x509.ParseCertificate(rootDER)
	out := map[string]string{"ROOT": hex.EncodeToString(rootDER)}
	for i, sc := range scenarios {
		cert, err := leaf(sc.key, int64(i+2), root, rootKey)
		if err != nil {
			log.Fatalf("%s: %v", sc.prefix, err)
		}
		rec, err := record(driver, sc, consts[sc.prefix+"_START"], consts[sc.prefix+"_KEY"], rootDER, cert)
		if err != nil {
			log.Fatalf("%s: %v", sc.prefix, err)
		}
		for k, v := range rec {
			out[sc.prefix+"_"+k] = v
		}
		fmt.Fprintf(os.Stderr, "%s: recorded\n", sc.prefix)
	}
	text := string(src)
	for name, v := range out {
		re := regexp.MustCompile(`(?m)^const ` + name + `: Str = "[0-9a-f]*"$`)
		if len(re.FindAllString(text, -1)) != 1 {
			log.Fatalf("%s: not one const line in the golden", name)
		}
		text = re.ReplaceAllLiteralString(text, `const `+name+`: Str = "`+v+`"`)
	}
	if err := os.WriteFile(*golden, []byte(text), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(os.Stderr, "wrote %d consts to %s\n", len(out), *golden)
}

// driverDir is ./replay beside this file's package directory.
func driverDir() (string, error) {
	for _, d := range []string{"internal/llvm/testdata/tls13gen/replay", "replay"} {
		if _, err := os.Stat(filepath.Join(d, "main.xo")); err == nil {
			return filepath.Abs(d)
		}
	}
	return "", errors.New("run from the repository root: no internal/llvm/testdata/tls13gen/replay")
}

func readConsts(src string) map[string]string {
	out := map[string]string{}
	re := regexp.MustCompile(`(?m)^const ([A-Z0-9_]+): Str = "([0-9a-f]*)"$`)
	for _, m := range re.FindAllStringSubmatch(src, -1) {
		out[m[1]] = m[2]
	}
	return out
}

func leaf(kind string, serial int64, root *x509.Certificate, rootKey *ecdsa.PrivateKey) (tls.Certificate, error) {
	var priv crypto.Signer
	var err error
	switch kind {
	case "p256":
		priv, err = ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case "p384":
		priv, err = ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case "p521":
		priv, err = ecdsa.GenerateKey(elliptic.P521(), rand.Reader)
	case "ed25519":
		_, priv, err = ed25519.GenerateKey(rand.Reader)
	default:
		err = fmt.Errorf("key %q", kind)
	}
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(serial),
		Subject:      pkix.Name{CommonName: host},
		DNSNames:     []string{host},
		NotBefore:    notBefore,
		NotAfter:     leafAfter,
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, root, priv.Public(), rootKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: priv}, nil
}

func pack(parts ...[]byte) []byte {
	var b []byte
	for _, p := range parts {
		b = append(b, byte(len(p)>>16), byte(len(p)>>8), byte(len(p)))
		b = append(b, p...)
	}
	return b
}

// replay runs the driver once: the result's lines.
func replay(driver string, a, b, c []byte, d string) ([]string, error) {
	line := strings.Join([]string{hex.EncodeToString(a), hex.EncodeToString(b), hex.EncodeToString(c), hex.EncodeToString([]byte(d))}, " ")
	cmd := exec.Command(driver)
	cmd.Stdin = strings.NewReader(line + "\n")
	o, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("replay driver: %v", err)
	}
	r, err := hex.DecodeString(strings.TrimSpace(string(o)))
	if err != nil {
		return nil, err
	}
	return strings.Split(strings.TrimRight(string(r), "\n"), "\n"), nil
}

// field is the hex word n of the line starting with key ("" for none).
func field(lines []string, key string, n int) string {
	for _, l := range lines {
		if strings.HasPrefix(l, key+" ") {
			f := strings.Split(l, " ")
			if n < len(f) {
				return f[n]
			}
		}
	}
	return ""
}

func has(lines []string, key string) bool {
	for _, l := range lines {
		if strings.HasPrefix(l, key+" ") {
			return true
		}
	}
	return false
}

func unhex(s string) []byte {
	b, _ := hex.DecodeString(s)
	return b
}

// readIdle reads until the server has been quiet for a moment.
func readIdle(c net.Conn) []byte {
	var out []byte
	buf := make([]byte, 1<<16)
	end := time.Now().Add(15 * time.Second)
	for time.Now().Before(end) {
		c.SetReadDeadline(time.Now().Add(400 * time.Millisecond))
		n, err := c.Read(buf)
		out = append(out, buf[:n]...)
		if err != nil {
			break
		}
	}
	return out
}

func record(driver string, sc scenario, startHex, keyHex string, rootDER []byte, cert tls.Certificate) (map[string]string, error) {
	start, key := unhex(startHex), unhex(keyHex)
	if len(start) == 0 || len(key) == 0 {
		return nil, errors.New("no _START or _KEY in the golden")
	}
	d := fmt.Sprintf("%d %s %s 0 build %s %s", now.Unix(), host, sc.suites, sc.groups, sc.alpn)
	var keylog bytes.Buffer
	cfg := &tls.Config{
		Certificates:     []tls.Certificate{cert},
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: sc.curves,
		NextProtos:       sc.protos,
		Time:             func() time.Time { return now },
		KeyLogWriter:     &keylog,
	}
	if sc.certReq {
		cfg.ClientAuth = tls.RequestClientCert
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	defer ln.Close()
	srvErr := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			srvErr <- err
			return
		}
		defer c.Close()
		tc := tls.Server(c, cfg)
		if err := tc.Handshake(); err != nil {
			srvErr <- fmt.Errorf("server handshake: %v", err)
			return
		}
		buf := make([]byte, 256)
		n, err := tc.Read(buf)
		if err != nil {
			srvErr <- fmt.Errorf("server read: %v", err)
			return
		}
		reply := "hello, " + string(buf[:n])
		if sc.keyUpdate {
			reply += " (after the key update)"
		}
		if _, err := tc.Write([]byte(reply)); err != nil {
			srvErr <- err
			return
		}
		io.Copy(io.Discard, tc)
		srvErr <- nil
	}()
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	var hs, sent []byte
	done := false
	for step := 0; step < 8 && !done; step++ {
		lines, err := replay(driver, start, pack(hs, nil, data, rootDER), key, d)
		if err != nil {
			return nil, err
		}
		out := append(unhex(field(lines, "ch", 1)), unhex(field(lines, "flight", 2))...)
		if !bytes.HasPrefix(out, sent) {
			return nil, fmt.Errorf("step %d: the client's bytes changed: %q", step, lines)
		}
		if _, err := conn.Write(out[len(sent):]); err != nil {
			return nil, err
		}
		sent = out
		if has(lines, "params") {
			done = true
			break
		}
		got := readIdle(conn)
		if len(got) == 0 {
			return nil, fmt.Errorf("step %d: the server sent nothing: %q", step, lines)
		}
		hs = append(hs, got...)
	}
	if !done {
		return nil, errors.New("no handshake in 8 steps")
	}
	// after the client's Finished: tickets, then the reply to its data
	post := readIdle(conn)
	lines, err := replay(driver, start, pack(hs, nil, data, rootDER), key, d)
	if err != nil {
		return nil, err
	}
	app := unhex(field(lines, "app", 1))
	if _, err := conn.Write(app); err != nil {
		return nil, err
	}
	reply := readIdle(conn)
	if sc.keyUpdate {
		reply, err = keyUpdate(keylog.String(), sc.suites, reply)
		if err != nil {
			return nil, err
		}
	}
	post = append(post, reply...)
	lines, err = replay(driver, start, pack(hs, post, data, rootDER), key, d)
	if err != nil {
		return nil, err
	}
	want := "hello, GET / trace"
	if sc.keyUpdate {
		want += " (after the key update)"
	}
	if field(lines, "got", 1) != hex.EncodeToString([]byte(want)) {
		return nil, fmt.Errorf("the client read %q", lines)
	}
	tail := append(unhex(field(lines, "got", 4)), unhex(field(lines, "bye", 1))...)
	conn.Write(tail)
	conn.Close()
	if err := <-srvErr; err != nil {
		return nil, err
	}
	return map[string]string{
		"SERVER_HS":   hex.EncodeToString(hs),
		"SERVER_POST": hex.EncodeToString(post),
		"CH":          field(lines, "ch", 1),
		"FLIGHT":      field(lines, "flight", 2),
		"APP":         field(lines, "app", 1),
		"REPLY":       field(lines, "got", 4),
		"BYE":         field(lines, "bye", 1),
	}, nil
}

// keyUpdate puts a KeyUpdate (update_requested) before the server's
// reply record and seals the reply under the next traffic secret.
func keyUpdate(keylog, suites string, reply []byte) ([]byte, error) {
	if suites != "1302" && suites != "1301" {
		return nil, fmt.Errorf("key update: suite %s", suites)
	}
	var secret []byte
	sc := bufio.NewScanner(strings.NewReader(keylog))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 3 && f[0] == "SERVER_TRAFFIC_SECRET_0" {
			secret = unhex(f[2])
		}
	}
	if secret == nil {
		return nil, errors.New("key update: no SERVER_TRAFFIC_SECRET_0")
	}
	h, keyLen := sha256.New, 16
	if suites == "1302" {
		h, keyLen = sha512.New384, 32
	}
	if len(reply) < 5 || int(binary.BigEndian.Uint16(reply[3:5]))+5 != len(reply) {
		return nil, fmt.Errorf("key update: the reply is not one record (%d bytes)", len(reply))
	}
	for seq := uint64(0); seq < 16; seq++ {
		plain, err := open(h, keyLen, secret, seq, reply)
		if err != nil {
			continue
		}
		next := expandLabel(h, secret, "traffic upd", nil, h().Size())
		ku, err := seal(h, keyLen, secret, seq, []byte{0x18, 0, 0, 1, 1, 0x16})
		if err != nil {
			return nil, err
		}
		again, err := seal(h, keyLen, next, 0, plain)
		if err != nil {
			return nil, err
		}
		return append(ku, again...), nil
	}
	return nil, errors.New("key update: the reply does not open under SERVER_TRAFFIC_SECRET_0")
}

func expandLabel(h func() hash.Hash, secret []byte, label string, ctx []byte, n int) []byte {
	full := "tls13 " + label
	info := []byte{byte(n >> 8), byte(n), byte(len(full))}
	info = append(info, full...)
	info = append(info, byte(len(ctx)))
	info = append(info, ctx...)
	out, err := hkdf.Expand(h, secret, string(info), n)
	if err != nil {
		log.Fatal(err)
	}
	return out
}

func aead(h func() hash.Hash, keyLen int, secret []byte, seq uint64) (cipher.AEAD, []byte, error) {
	key := expandLabel(h, secret, "key", nil, keyLen)
	iv := expandLabel(h, secret, "iv", nil, 12)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}
	g, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	for i := 0; i < 8; i++ {
		iv[4+i] ^= byte(seq >> (56 - 8*i))
	}
	return g, iv, nil
}

// open answers a record's inner plaintext with its content type last.
func open(h func() hash.Hash, keyLen int, secret []byte, seq uint64, rec []byte) ([]byte, error) {
	g, nonce, err := aead(h, keyLen, secret, seq)
	if err != nil {
		return nil, err
	}
	return g.Open(nil, nonce, rec[5:], rec[:5])
}

// seal makes a record of an inner plaintext (content type last).
func seal(h func() hash.Hash, keyLen int, secret []byte, seq uint64, inner []byte) ([]byte, error) {
	g, nonce, err := aead(h, keyLen, secret, seq)
	if err != nil {
		return nil, err
	}
	n := len(inner) + g.Overhead()
	hdr := []byte{0x17, 3, 3, byte(n >> 8), byte(n)}
	return g.Seal(hdr, nonce, inner, hdr), nil
}
