// The Go side of stage 36's TLS part: std/tls's server (0.55.0) against a
// Go crypto/tls server with the same settings (the control).
//
//	compare gen DIR              certificates, keys and ECH configs in DIR
//	compare matrix DIR XO        every scenario (versions, suites, curves,
//	                             ALPN, SNI, client certificates, tickets,
//	                             GO-2026-4337, ECH) with a Go client against
//	                             the Xo server (`XO serve`) and the Go one,
//	                             then the Xo client against a Go ECH server
//	compare raw DIR XO SEED N    hostile ClientHellos (mutations of real
//	                             ones, GO-2026-4340's two messages in a
//	                             record) sent raw to both servers
//	compare openssl DIR XO       openssl s_client against both servers
//
// Each prints `PASS name`, `FAIL name: detail`, `KNOWN name: why` and
// `INFO ...` lines; run.sh counts the FAILs.
package main

import (
	"bufio"
	"bytes"
	"crypto"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	mrand "math/rand"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, f+"\n", a...)
	os.Exit(2)
}

func must[T any](v T, err error) T {
	if err != nil {
		die("%v", err)
	}
	return v
}

// ---------------------------------------------------------------------------
// gen

type issued struct {
	cert *x509.Certificate
	key  any
}

var serial int64 = 100

func issue(cn string, dns []string, ips []net.IP, parent *issued, ca bool, eku []x509.ExtKeyUsage, key any) *issued {
	serial++
	now := time.Now()
	t := &x509.Certificate{
		SerialNumber: big.NewInt(serial), Subject: pkix.Name{CommonName: cn},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(30 * 24 * time.Hour),
		DNSNames: dns, IPAddresses: ips, ExtKeyUsage: eku,
		KeyUsage: x509.KeyUsageDigitalSignature, BasicConstraintsValid: true,
	}
	if _, ok := key.(*rsa.PrivateKey); ok {
		t.KeyUsage |= x509.KeyUsageKeyEncipherment
	}
	if ca {
		t.IsCA = true
		t.KeyUsage |= x509.KeyUsageCertSign
	}
	pub := key.(crypto.Signer).Public()
	signer, pc := key, t
	if parent != nil {
		signer, pc = parent.key, parent.cert
	}
	der := must(x509.CreateCertificate(rand.Reader, t, pc, pub, signer))
	return &issued{must(x509.ParseCertificate(der)), key}
}

func write(dir, name string, i *issued) {
	p := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: i.cert.Raw})
	must(0, os.WriteFile(filepath.Join(dir, name+".pem"), p, 0o644))
	k := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: must(x509.MarshalPKCS8PrivateKey(i.key))})
	must(0, os.WriteFile(filepath.Join(dir, name+".key"), k, 0o600))
}

func p256() any { return must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader)) }

// echConfig is RFC 9849's ECHConfig (Go's tls_test.go marshalECHConfig):
// version 0xfe0d, the config id, the KEM, the key, one suite, the longest
// name, the public name, no extensions.
func echConfig(id uint8, kem uint16, pub []byte, kdf, aead uint16, publicName string) []byte {
	var b bytes.Buffer
	b.WriteByte(id)
	binary.Write(&b, binary.BigEndian, kem)
	binary.Write(&b, binary.BigEndian, uint16(len(pub)))
	b.Write(pub)
	binary.Write(&b, binary.BigEndian, uint16(4))
	binary.Write(&b, binary.BigEndian, kdf)
	binary.Write(&b, binary.BigEndian, aead)
	b.WriteByte(32)
	b.WriteByte(byte(len(publicName)))
	b.WriteString(publicName)
	binary.Write(&b, binary.BigEndian, uint16(0))
	var out bytes.Buffer
	binary.Write(&out, binary.BigEndian, uint16(0xfe0d))
	binary.Write(&out, binary.BigEndian, uint16(b.Len()))
	out.Write(b.Bytes())
	return out.Bytes()
}

func echList(configs ...[]byte) []byte {
	all := bytes.Join(configs, nil)
	return append([]byte{byte(len(all) >> 8), byte(len(all))}, all...)
}

func gen(dir string) {
	ca := issue("Test CA", nil, nil, nil, true, nil, p256())
	write(dir, "ca", ca)
	local := []string{"localhost"}
	ip := []net.IP{net.ParseIP("127.0.0.1")}
	srv := []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	write(dir, "rsa", issue("rsa", local, ip, ca, false, srv, must(rsa.GenerateKey(rand.Reader, 2048))))
	write(dir, "p256", issue("p256", local, ip, ca, false, srv, p256()))
	write(dir, "p384", issue("p384", local, ip, ca, false, srv, must(ecdsa.GenerateKey(elliptic.P384(), rand.Reader))))
	_, edk := must2(ed25519.GenerateKey(rand.Reader))
	write(dir, "ed25519", issue("ed25519", local, ip, ca, false, srv, edk))
	write(dir, "sni", issue("sni", []string{"sni.example"}, nil, ca, false, srv, p256()))
	write(dir, "public", issue("public", []string{"public.example"}, nil, ca, false, srv, p256()))
	write(dir, "secret", issue("secret", []string{"secret.example"}, nil, ca, false, srv, p256()))
	cca := issue("Client CA", nil, nil, nil, true, nil, p256())
	write(dir, "clientca", cca)
	cli := []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}
	write(dir, "client", issue("client", nil, nil, cca, false, cli, p256()))
	oca := issue("Other CA", nil, nil, nil, true, nil, p256())
	write(dir, "other", issue("other", nil, nil, oca, false, cli, p256()))
	// ECH keys: DHKEM(X25519) with AES-128-GCM, DHKEM(P-256) with
	// ChaCha20-Poly1305, and an X25519 one no server holds
	var lines []string
	mk := func(name string, id uint8, curve ecdh.Curve, kem, kdf, aead uint16) {
		k := must(curve.GenerateKey(rand.Reader))
		cfg := echConfig(id, kem, k.PublicKey().Bytes(), kdf, aead, "public.example")
		lines = append(lines, fmt.Sprintf("%s %x %x", name, cfg, k.Bytes()))
	}
	mk("x25519", 1, ecdh.X25519(), 0x0020, 1, 1)
	mk("p256", 2, ecdh.P256(), 0x0010, 1, 3)
	mk("p384", 3, ecdh.P384(), 0x0011, 2, 2)
	mk("stray", 4, ecdh.X25519(), 0x0020, 1, 1)
	must(0, os.WriteFile(filepath.Join(dir, "ech.txt"), []byte(strings.Join(lines, "\n")+"\n"), 0o644))
}

func must2[A, B any](a A, b B, err error) (A, B) {
	if err != nil {
		die("%v", err)
	}
	return a, b
}

// ---------------------------------------------------------------------------
// configurations

type echKey struct {
	name  string
	retry bool
}

type scfg struct {
	certs    []string
	min, max uint16
	suites   []uint16
	curves   []tls.CurveID
	alpn     []string
	auth     int
	cas      string
	tickets  string // auto, off, or hex keys joined by ","
	ech      []echKey
}

type ccfg struct {
	sni      string
	insecure bool
	alpn     []string
	cert     string
	min, max uint16
	suites   []uint16
	curves   []tls.CurveID
	ech      string // a name in ech.txt, or "list:a,b"
	n        int
	noTicket bool
}

type env struct {
	dir     string
	xo      string
	ech     map[string][2][]byte // config, private key
	certs   map[string]tls.Certificate
	servers map[string][2]*server
}

func loadEnv(dir, xo string) *env {
	e := &env{dir: dir, xo: xo, ech: map[string][2][]byte{}, certs: map[string]tls.Certificate{}, servers: map[string][2]*server{}}
	for _, l := range strings.Split(strings.TrimSpace(string(must(os.ReadFile(filepath.Join(dir, "ech.txt"))))), "\n") {
		f := strings.Fields(l)
		e.ech[f[0]] = [2][]byte{must(hex.DecodeString(f[1])), must(hex.DecodeString(f[2]))}
	}
	for _, n := range []string{"rsa", "p256", "p384", "ed25519", "sni", "public", "secret", "client", "other"} {
		e.certs[n] = must(tls.LoadX509KeyPair(filepath.Join(dir, n+".pem"), filepath.Join(dir, n+".key")))
	}
	return e
}

func (e *env) pool(name string) *x509.CertPool {
	p := x509.NewCertPool()
	p.AppendCertsFromPEM(must(os.ReadFile(filepath.Join(e.dir, name+".pem"))))
	return p
}

func ints[T ~uint16](xs []T) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = strconv.Itoa(int(x))
	}
	return strings.Join(s, ",")
}

func hexs(xs []string) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = hx(x)
	}
	return strings.Join(s, ",")
}

func hx(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

func (e *env) xoServer(c scfg) string {
	p := []string{"certs=" + strings.Join(c.certs, ",")}
	p = append(p, fmt.Sprintf("min=%d", c.min), fmt.Sprintf("max=%d", c.max), "suites="+ints(c.suites), "curves="+ints(c.curves), "alpn="+hexs(c.alpn), fmt.Sprintf("auth=%d", c.auth))
	if c.cas != "" {
		p = append(p, "cas="+c.cas)
	}
	if c.tickets != "" {
		p = append(p, "tickets="+c.tickets)
	}
	var ek []string
	for _, k := range c.ech {
		r := "0"
		if k.retry {
			r = "1"
		}
		ek = append(ek, fmt.Sprintf("%x:%x:%s", e.ech[k.name][0], e.ech[k.name][1], r))
	}
	p = append(p, "ech="+strings.Join(ek, ","))
	return strings.Join(p, ";")
}

func (e *env) goServer(c scfg) *tls.Config {
	cfg := &tls.Config{MinVersion: c.min, MaxVersion: c.max, CipherSuites: c.suites, CurvePreferences: c.curves, NextProtos: c.alpn, ClientAuth: tls.ClientAuthType(c.auth)}
	for _, n := range c.certs {
		cfg.Certificates = append(cfg.Certificates, e.certs[n])
	}
	if c.cas != "" {
		cfg.ClientCAs = e.pool(c.cas)
	}
	switch c.tickets {
	case "", "auto":
	case "off":
		cfg.SessionTicketsDisabled = true
	default:
		var keys [][32]byte
		for _, k := range strings.Split(c.tickets, ",") {
			var a [32]byte
			copy(a[:], must(hex.DecodeString(k)))
			keys = append(keys, a)
		}
		cfg.SetSessionTicketKeys(keys)
	}
	for _, k := range c.ech {
		cfg.EncryptedClientHelloKeys = append(cfg.EncryptedClientHelloKeys, tls.EncryptedClientHelloKey{Config: e.ech[k.name][0], PrivateKey: e.ech[k.name][1], SendAsRetry: k.retry})
	}
	return cfg
}

func (e *env) eccl(name string) []byte {
	if name == "" {
		return nil
	}
	if strings.HasPrefix(name, "list:") {
		var cs [][]byte
		for _, n := range strings.Split(name[5:], ",") {
			cs = append(cs, e.ech[n][0])
		}
		return echList(cs...)
	}
	return echList(e.ech[name][0])
}

func (e *env) goClient(c ccfg, cache tls.ClientSessionCache) *tls.Config {
	cfg := &tls.Config{ServerName: c.sni, RootCAs: e.pool("ca"), InsecureSkipVerify: c.insecure, NextProtos: c.alpn, MinVersion: c.min, MaxVersion: c.max, CipherSuites: c.suites, CurvePreferences: c.curves, ClientSessionCache: cache, SessionTicketsDisabled: c.noTicket}
	if c.cert != "" {
		cfg.Certificates = []tls.Certificate{e.certs[c.cert]}
	}
	cfg.EncryptedClientHelloConfigList = e.eccl(c.ech)
	return cfg
}

func state(st tls.ConnectionState) string {
	pcn := ""
	if len(st.PeerCertificates) > 0 {
		pcn = st.PeerCertificates[0].Subject.CommonName
	}
	return fmt.Sprintf("v=%d cs=%d curve=%d alpn=%s sni=%s resumed=%t peer=%d pcn=%s chains=%d ech=%t", st.Version, st.CipherSuite, st.CurveID, hx(st.NegotiatedProtocol), hx(st.ServerName), st.DidResume, len(st.PeerCertificates), hx(pcn), len(st.VerifiedChains), st.ECHAccepted)
}

// ---------------------------------------------------------------------------
// servers

type server struct {
	addr  string
	mu    sync.Mutex
	cond  *sync.Cond
	lines map[string][]string // remote addr -> FIFO queue of `OK state` / `ERR hex kind`
	dead  bool
	hung  bool // did not exit within stopWait of its stdin closing
	stop  func()
	cmd   *exec.Cmd
	errb  *bytes.Buffer
}

func newServer() *server {
	s := &server{lines: map[string][]string{}}
	s.cond = sync.NewCond(&s.mu)
	return s
}

func (s *server) put(remote, line string) {
	s.mu.Lock()
	s.lines[remote] = append(s.lines[remote], line)
	s.cond.Broadcast()
	s.mu.Unlock()
}

// line waits up to d for the server's next line about a connection from
// remote, consuming it so ephemeral port reuse never reads a stale result
// from an earlier handshake (task #2606).
func (s *server) line(remote string, d time.Duration) string {
	deadline := time.Now().Add(d)
	t := time.AfterFunc(d, func() { s.mu.Lock(); s.cond.Broadcast(); s.mu.Unlock() })
	defer t.Stop()
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		if q := s.lines[remote]; len(q) > 0 {
			l := q[0]
			if len(q) == 1 {
				delete(s.lines, remote)
			} else {
				s.lines[remote] = q[1:]
			}
			return l
		}
		if s.dead {
			return "DEAD"
		}
		if time.Now().After(deadline) {
			return "NOLINE"
		}
		s.cond.Wait()
	}
}

func goErrKind(err error) string {
	var rh tls.RecordHeaderError
	var cv *tls.CertificateVerificationError
	var ech *tls.ECHRejectionError
	switch {
	case errors.As(err, &rh):
		return "RecordHeader:" + hex.EncodeToString(rh.RecordHeader[:])
	case errors.As(err, &cv):
		return fmt.Sprintf("CertificateVerification:%d", len(cv.UnverifiedCertificates))
	case errors.As(err, &ech):
		return fmt.Sprintf("EchRejection:%d", len(ech.RetryConfigList))
	}
	return "Other"
}

func startGo(cfg *tls.Config) *server {
	s := newServer()
	l := must(net.Listen("tcp", "127.0.0.1:0"))
	s.addr = l.Addr().String()
	s.stop = func() { l.Close() }
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				remote := c.RemoteAddr().String()
				tc := tls.Server(c, cfg)
				tc.SetDeadline(time.Now().Add(20 * time.Second))
				var line string
				if err := tc.Handshake(); err != nil {
					line = fmt.Sprintf("ERR %s %s", hx(err.Error()), goErrKind(err))
				} else {
					st := state(tc.ConnectionState())
					tc.Write([]byte("S " + st + "\n"))
					tc.Read(make([]byte, 64))
					line = "OK " + st
				}
				tc.Close()
				s.put(remote, line)
			}()
		}
	}()
	return s
}

var stopWait = 3 * time.Second

func init() {
	if d, err := time.ParseDuration(os.Getenv("STOPWAIT")); err == nil {
		stopWait = d
	}
}

func startXo(xo, dir, config string) *server {
	s := newServer()
	cmd := exec.Command(xo, "serve", dir, config)
	in := must(cmd.StdinPipe())
	out := must(cmd.StdoutPipe())
	s.errb = &bytes.Buffer{}
	cmd.Stderr = s.errb
	must(0, cmd.Start())
	s.cmd = cmd
	r := bufio.NewReader(out)
	first, err := r.ReadString('\n')
	if err != nil || !strings.HasPrefix(first, "addr ") {
		cmd.Wait()
		die("xo serve %q: %q %v %s", config, first, err, s.errb.String())
	}
	s.addr = strings.TrimSpace(first[5:])
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		for {
			l, err := r.ReadString('\n')
			if err != nil {
				break
			}
			f := strings.SplitN(strings.TrimSpace(l), " ", 3)
			if len(f) == 3 && f[0] == "R" {
				s.put(f[1], f[2])
			}
		}
		cmd.Wait()
		s.mu.Lock()
		s.dead = true
		s.cond.Broadcast()
		s.mu.Unlock()
	}()
	s.stop = func() {
		t0 := time.Now()
		defer func() {
			if os.Getenv("DEBUGSTOP") != "" {
				fmt.Fprintf(os.Stderr, "stop %s %.2fs\n", config, time.Since(t0).Seconds())
			}
		}()
		in.Close()
		// the reader's goroutine is the one Wait (two race in os/exec)
		select {
		case <-exited:
		case <-time.After(stopWait):
			s.mu.Lock()
			s.hung = true
			s.mu.Unlock()
			cmd.Process.Kill()
			<-exited
		}
	}
	return s
}

func (s *server) crashed() (bool, string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dead && s.cmd != nil && s.cmd.ProcessState != nil && !s.cmd.ProcessState.Success() {
		return true, strings.TrimSpace(firstLines(s.errb.String(), 3))
	}
	return false, ""
}

func firstLines(s string, n int) string {
	l := strings.SplitN(s, "\n", n+1)
	if len(l) > n {
		l = l[:n]
	}
	return strings.Join(l, " | ")
}

// connect runs one Go client handshake against s: the client's view and
// the server's line.
func connect(s *server, cfg *tls.Config) (string, string) {
	c, err := net.DialTimeout("tcp", s.addr, 5*time.Second)
	if err != nil {
		return "DIAL " + err.Error(), ""
	}
	local := c.LocalAddr().String()
	tc := tls.Client(c, cfg)
	tc.SetDeadline(time.Now().Add(10 * time.Second))
	var cl string
	if err := tc.Handshake(); err != nil {
		cl = fmt.Sprintf("ERR %s %s", err.Error(), goErrKind(err))
	} else {
		line, _ := bufio.NewReader(tc).ReadString('\n')
		st := state(tc.ConnectionState())
		cl = "OK " + st
		if strings.TrimSpace(line) == "" {
			cl += " (no server line)"
		}
	}
	tc.Close()
	return cl, s.line(local, 10*time.Second)
}

// ---------------------------------------------------------------------------
// the matrix

type step struct {
	s scfg
	c ccfg
}

type scenario struct {
	name  string
	steps []step
	known func(goRes, xoRes []string) string // why a difference is expected, or ""
}

func (e *env) run(sc scenario) (goRes, xoRes []string, crash string) {
	gcache := tls.NewLRUClientSessionCache(0)
	xcache := tls.NewLRUClientSessionCache(0)
	for i, st := range sc.steps {
		// one-step scenarios share the servers of their configuration;
		// a sequence gets its own
		key := e.xoServer(st.s)
		var gs, xs *server
		if p, ok := e.servers[key]; ok && len(sc.steps) == 1 {
			gs, xs = p[0], p[1]
		} else {
			gs = startGo(e.goServer(st.s))
			xs = startXo(e.xo, e.dir, key)
			if len(sc.steps) == 1 {
				e.servers[key] = [2]*server{gs, xs}
			}
		}
		n := st.c.n
		if n == 0 {
			n = 1
		}
		for j := 0; j < n; j++ {
			gc, gl := connect(gs, e.goClient(st.c, gcache))
			xc, xl := connect(xs, e.goClient(st.c, xcache))
			goRes = append(goRes, fmt.Sprintf("%d.%d client %s | server %s", i, j, gc, readable(gl)))
			xoRes = append(xoRes, fmt.Sprintf("%d.%d client %s | server %s", i, j, xc, readable(xl)))
		}
		if len(sc.steps) > 1 {
			gs.stop()
			xs.stop()
		}
		if xs.isDead() {
			if bad, why := xs.crashed(); bad {
				crash = why
			} else if len(sc.steps) == 1 {
				crash = "exited"
			}
			delete(e.servers, key)
		}
	}
	return
}

var hungServers []string

func (e *env) stopPool() {
	for k, p := range e.servers {
		p[0].stop()
		p[1].stop()
		if p[1].hung {
			hungServers = append(hungServers, k)
		}
	}
	e.servers = map[string][2]*server{}
}

// readable decodes a server line's hex error text.
func readable(l string) string {
	f := strings.SplitN(l, " ", 3)
	if len(f) == 3 && f[0] == "ERR" {
		if b, err := hex.DecodeString(f[1]); err == nil {
			return fmt.Sprintf("ERR %q %s", b, f[2])
		}
	}
	return l
}

var (
	v10, v11, v12, v13 uint16 = tls.VersionTLS10, tls.VersionTLS11, tls.VersionTLS12, tls.VersionTLS13
	allSuites                 = []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA, tls.TLS_ECDHE_ECDSA_WITH_AES_256_CBC_SHA,
		tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA,
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305_SHA256,
	}
	allCurves = []tls.CurveID{tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521, tls.X25519MLKEM768, tls.SecP256r1MLKEM768, tls.SecP384r1MLKEM1024}
	key1      = strings.Repeat("6b", 32)
	key2      = strings.Repeat("6a", 32)
)

func one(name string, s scfg, cs ...ccfg) []scenario {
	var out []scenario
	for i, c := range cs {
		if c.sni == "" {
			c.sni = "localhost"
		}
		out = append(out, scenario{name: fmt.Sprintf("%s/%d", name, i), steps: []step{{s, c}}})
	}
	return out
}

// below12 is the spec's documented difference (std.md 27: "a minimum
// below 1.2 is 1.2, as Xo has no TLS 1.0 or 1.1"): where Go's server
// speaks TLS 1.0 or 1.1, Xo's refuses (protocol_version).
func below12(g, x []string) string {
	for i := range g {
		if g[i] != x[i] && (strings.Contains(g[i], "client OK v=769") || strings.Contains(g[i], "client OK v=770")) &&
			strings.Contains(x[i], "protocol version not supported") {
			continue
		}
		if g[i] != x[i] {
			return ""
		}
	}
	return "std.md 27: Xo has no TLS 1.0 or 1.1 (a minimum below 1.2 is 1.2)"
}

func scenarios() []scenario {
	var sc []scenario
	base := scfg{certs: []string{"p256"}}
	// 1. versions
	vers := [][2]uint16{{0, 0}, {0, v12}, {v13, 0}, {v12, v12}, {v10, 0}, {v10, v11}, {v11, v12}, {v10, v10}, {v13, v13}}
	for _, sv := range vers {
		s := base
		s.min, s.max = sv[0], sv[1]
		var cs []ccfg
		for _, cv := range vers {
			cs = append(cs, ccfg{min: cv[0], max: cv[1]})
		}
		for _, x := range one(fmt.Sprintf("versions/server=%x-%x", sv[0], sv[1]), s, cs...) {
			x.known = below12
			sc = append(sc, x)
		}
	}
	// 2. TLS 1.2 suites: each server suite set against each client one,
	// for an RSA and an ECDSA certificate
	ssets := [][]uint16{nil, {tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384, tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384, tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256}, {tls.TLS_AES_128_GCM_SHA256}}
	for _, s := range allSuites {
		ssets = append(ssets, []uint16{s})
	}
	for _, cert := range []string{"rsa", "p256", "ed25519"} {
		for _, ss := range ssets {
			s := scfg{certs: []string{cert}, suites: ss}
			cs := []ccfg{{max: v12}, {max: v12, suites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_CBC_SHA, tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA}}, {}}
			for _, c := range allSuites {
				cs = append(cs, ccfg{max: v12, suites: []uint16{c}})
			}
			sc = append(sc, one(fmt.Sprintf("suites/%s/%v", cert, ss), s, cs...)...)
		}
	}
	// 2b. two certificates for one name: Go serves the first the client
	// supports (SupportsCertificate: suites, schemes, curves)
	for _, certs := range [][]string{{"p256", "rsa"}, {"rsa", "p256"}, {"ed25519", "p384", "rsa"}} {
		cs := []ccfg{{}, {max: v12}, {max: v12, suites: []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256}}, {max: v12, suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256}},
			{max: v12, suites: []uint16{tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_256_CBC_SHA}}, {max: v12, curves: []tls.CurveID{tls.CurveP256}}, {max: v12, curves: []tls.CurveID{tls.CurveP384}}}
		sc = append(sc, one(fmt.Sprintf("dualcert/%v", certs), scfg{certs: certs}, cs...)...)
	}
	// 3. curves, TLS 1.2 and 1.3 (a HelloRetryRequest when the client's
	// key share is not one the server takes)
	csets := [][]tls.CurveID{nil, {tls.CurveP256, tls.X25519}, {tls.CurveP521, tls.CurveP384}, {tls.X25519MLKEM768, tls.CurveP256}}
	for _, c := range allCurves {
		csets = append(csets, []tls.CurveID{c})
	}
	for _, ss := range csets {
		for _, max := range []uint16{v12, v13} {
			s := scfg{certs: []string{"p256"}, curves: ss}
			cs := []ccfg{{max: max}, {max: max, curves: []tls.CurveID{tls.CurveP384, tls.CurveP256}}}
			for _, c := range allCurves {
				cs = append(cs, ccfg{max: max, curves: []tls.CurveID{c}})
			}
			sc = append(sc, one(fmt.Sprintf("curves/max=%x/%v", max, ss), s, cs...)...)
		}
	}
	// 4. ALPN, with hostile names (GO-2025-4008: the error quotes them)
	alpns := [][]string{nil, {"h2", "http/1.1"}, {"http/1.1"}, {"foo"}}
	calpn := [][]string{nil, {"h2", "http/1.1"}, {"http/1.1", "h2"}, {"bar"}, {"bar", "http/1.1"}, {"\x1b[31mevil\r\nX-Injected: 1", "\x00\xff"}, {"h2", "\x7f"}}
	for _, sa := range alpns {
		for _, max := range []uint16{v12, v13} {
			var cs []ccfg
			for _, ca := range calpn {
				cs = append(cs, ccfg{max: max, alpn: ca})
			}
			sc = append(sc, one(fmt.Sprintf("alpn/max=%x/%q", max, sa), scfg{certs: []string{"p256"}, alpn: sa}, cs...)...)
		}
	}
	// 5. SNI: which certificate is served
	for _, certs := range [][]string{{"p256", "sni"}, {"sni", "p256"}, {"rsa", "ed25519", "sni"}, {"sni"}} {
		for _, max := range []uint16{v12, v13} {
			cs := []ccfg{{max: max, sni: "localhost"}, {max: max, sni: "sni.example"}, {max: max, sni: "SNI.Example"}, {max: max, sni: "unknown.example", insecure: true}, {max: max, sni: "127.0.0.1"}, {max: max, sni: "sni.example."}}
			sc = append(sc, one(fmt.Sprintf("sni/max=%x/%v", max, certs), scfg{certs: certs}, cs...)...)
		}
	}
	// 6. client certificates
	for auth := 0; auth <= 4; auth++ {
		for _, cas := range []string{"clientca", ""} {
			for _, max := range []uint16{v12, v13} {
				cs := []ccfg{{max: max}, {max: max, cert: "client"}, {max: max, cert: "other"}}
				sc = append(sc, one(fmt.Sprintf("clientauth/auth=%d/cas=%s/max=%x", auth, cas, max), scfg{certs: []string{"p256"}, auth: auth, cas: cas}, cs...)...)
			}
		}
	}
	// 7. session tickets and resumption
	for _, max := range []uint16{v12, v13} {
		for _, t := range []string{"auto", "off", key1, key2 + "," + key1} {
			for _, auth := range []int{0, 4} {
				s := scfg{certs: []string{"p256"}, tickets: t, max: max, auth: auth, cas: "clientca"}
				c := ccfg{n: 3, cert: "client"}
				sc = append(sc, one(fmt.Sprintf("resume/max=%x/tickets=%.8s/auth=%d", max, t, auth), s, c, ccfg{n: 2, cert: "client", noTicket: true})...)
			}
		}
		// keys rotated: a ticket sealed under key1 opens on [key2, key1],
		// not on [key2]
		sc = append(sc, scenario{name: fmt.Sprintf("resume/rotate/max=%x", max), steps: []step{
			{scfg{certs: []string{"p256"}, tickets: key1, max: max}, ccfg{sni: "localhost"}},
			{scfg{certs: []string{"p256"}, tickets: key2 + "," + key1, max: max}, ccfg{sni: "localhost"}},
			{scfg{certs: []string{"p256"}, tickets: key2, max: max}, ccfg{sni: "localhost"}},
		}})
		// GO-2026-4337: a ticket from a configuration without client auth
		// must not resume on one that requires it (with and without a
		// certificate offered), nor one from a VerifyIfGiven session
		// without a certificate on RequireAndVerify
		for _, from := range []int{0, 1, 2, 3} {
			for _, to := range []int{2, 3, 4} {
				for _, cert := range []string{"client", ""} {
					sc = append(sc, scenario{name: fmt.Sprintf("GO-2026-4337/max=%x/auth %d->%d/cert=%q", max, from, to, cert), steps: []step{
						{scfg{certs: []string{"p256"}, tickets: key1, max: max, auth: from, cas: "clientca"}, ccfg{sni: "localhost"}},
						{scfg{certs: []string{"p256"}, tickets: key1, max: max, auth: to, cas: "clientca"}, ccfg{sni: "localhost", cert: cert}},
					}})
				}
			}
		}
		// and a ticket from a server whose client CAs differ
		sc = append(sc, scenario{name: fmt.Sprintf("resume/other-client-cas/max=%x", max), steps: []step{
			{scfg{certs: []string{"p256"}, tickets: key1, max: max, auth: 4, cas: "clientca"}, ccfg{sni: "localhost", cert: "client"}},
			{scfg{certs: []string{"p256"}, tickets: key1, max: max, auth: 4, cas: "ca"}, ccfg{sni: "localhost", cert: "client"}},
		}})
	}
	// 8. ECH
	echCerts := []string{"public", "secret"}
	for _, keys := range [][]echKey{{{"x25519", true}}, {{"p256", false}, {"x25519", true}}, {{"p384", true}}, nil} {
		cs := []ccfg{
			{sni: "secret.example", ech: "x25519"}, {sni: "secret.example", ech: "p256"}, {sni: "secret.example", ech: "p384"},
			{sni: "secret.example", ech: "stray"}, {sni: "secret.example", ech: "list:stray,x25519"},
			{sni: "secret.example"}, {sni: "public.example", ech: "x25519"},
			{sni: "secret.example", ech: "x25519", curves: []tls.CurveID{tls.CurveP384}},
			{sni: "secret.example", ech: "x25519", alpn: []string{"h2"}},
			{sni: "secret.example", ech: "x25519", n: 2},
		}
		var names []string
		for _, k := range keys {
			names = append(names, k.name)
		}
		for i, c := range cs {
			sc = append(sc, scenario{name: fmt.Sprintf("ech/keys=%v/%d", names, i), steps: []step{{scfg{certs: echCerts, ech: keys, alpn: []string{"h2"}}, c}}})
		}
	}
	return sc
}

func matrix(dir, xo string) int {
	e := loadEnv(dir, xo)
	groups := map[string][3]int{} // pass, known, fail
	var order []string
	var fails []string
	known := map[string]int{}
	crashes := 0
	var retried []string
	all, _ := os.Create(filepath.Join(dir, "matrix-all.txt"))
	defer all.Close()
	for _, sc := range scenarios() {
		if only := os.Getenv("ONLY"); only != "" && !strings.HasPrefix(sc.name, only) {
			continue
		}
		t0 := time.Now()
		g := strings.SplitN(sc.name, "/", 2)[0]
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		cnt := groups[g]
		gr, xr, crash := e.run(sc)
		fmt.Fprintf(all, "%s %.2fs\n  go: %s\n  xo: %s\n", sc.name, time.Since(t0).Seconds(), strings.Join(gr, "\n      "), strings.Join(xr, "\n      "))
		if crash != "" {
			crashes++
			fails = append(fails, fmt.Sprintf("%s: Xo server CRASHED: %s", sc.name, crash))
		}
		same := strings.Join(gr, "\n") == strings.Join(xr, "\n")
		if !same && crash == "" && timingDiff(gr, xr) {
			// a deadline, not a verdict: run it once more (task #1863);
			// a content difference is never retried
			gr2, xr2, crash2 := e.run(sc)
			fmt.Fprintf(all, "%s retry after a timeout\n  go: %s\n  xo: %s\n", sc.name, strings.Join(gr2, "\n      "), strings.Join(xr2, "\n      "))
			if crash2 == "" && strings.Join(gr2, "\n") == strings.Join(xr2, "\n") {
				retried = append(retried, sc.name)
				same = true
			} else {
				gr, xr, crash = gr2, xr2, crash2
			}
		}
		switch {
		case same:
			cnt[0]++
		case sc.known != nil && sc.known(gr, xr) != "":
			cnt[1]++
			known[sc.known(gr, xr)]++
		default:
			if why := knownDiff(sc.name, gr, xr); why != "" {
				cnt[1]++
				known[why]++
				break
			}
			cnt[2]++
			var d []string
			for i := range gr {
				if gr[i] != xr[i] {
					d = append(d, fmt.Sprintf("\n      go: %s\n      xo: %s", gr[i], xr[i]))
				}
			}
			fails = append(fails, fmt.Sprintf("%s:%s", sc.name, strings.Join(d, "")))
		}
		groups[g] = cnt
	}
	e.stopPool()
	nfail := 0
	for _, g := range order {
		c := groups[g]
		if c[2] == 0 {
			fmt.Printf("PASS  matrix %s: %d scenarios as Go's server (%d known)\n", g, c[0]+c[1], c[1])
		} else {
			nfail++
			fmt.Printf("FAIL  matrix %s: %d of %d scenarios differ from Go's server\n", g, c[2], c[0]+c[1]+c[2])
			// the group's diffs right under its FAIL line: gate.sh keeps
			// the 8 lines after a FAIL, and the go/xo pair printed after
			// every group was cut off (task #1863, v0.60.1 run 1)
			shown := 0
			for _, l := range fails {
				if strings.SplitN(l, "/", 2)[0] != g {
					continue
				}
				if shown == 2 {
					fmt.Printf("  ... more in matrix-diffs.txt\n")
					break
				}
				fmt.Printf("  %s\n", l)
				shown++
			}
		}
	}
	if len(retried) > 0 {
		fmt.Printf("RETRY  matrix: %d scenarios matched Go's server on a second run after a timeout: %.300s\n", len(retried), strings.Join(retried, " "))
	}
	if len(hungServers) > 0 {
		nfail++
		fmt.Printf("FAIL  matrix: %d Xo servers did not exit after their input closed: %.200s\n", len(hungServers), strings.Join(hungServers, " | "))
	}
	if crashes > 0 {
		nfail++
		fmt.Printf("FAIL  matrix: the Xo server crashed in %d scenarios\n", crashes)
	}
	var ks []string
	for k, n := range known {
		ks = append(ks, fmt.Sprintf("%d %s", n, k))
	}
	sort.Strings(ks)
	for _, k := range ks {
		fmt.Printf("KNOWN  %s\n", k)
	}
	if len(fails) > 0 {
		f, _ := os.Create(filepath.Join(dir, "matrix-diffs.txt"))
		for _, l := range fails {
			fmt.Fprintln(f, l)
		}
		f.Close()
		// a crash names its scenario too; the groups' diffs are above
		for _, l := range fails {
			if strings.Contains(l, ": Xo server CRASHED: ") {
				fmt.Printf("  %s\n", l)
			}
		}
	}
	nfail += echXoClient(e)
	return nfail
}

// timingDiff reports whether a difference involves a deadline (the
// server's line not seen in 10 s, a dial or handshake timeout) rather
// than a verdict: release-eval runs stages side by side, and one stalled
// handshake failed v0.60.1's run 1 (task #1863; 50 reruns and 100000
// ML-KEM-768 cases against Go matched).
func timingDiff(g, x []string) bool {
	for _, l := range append(append([]string{}, g...), x...) {
		if strings.Contains(l, "NOLINE") || strings.Contains(l, "i/o timeout") || strings.Contains(l, "deadline exceeded") || strings.Contains(l, "client DIAL ") {
			return true
		}
	}
	return false
}

// knownDiff names filed bugs and documented differences by a stable
// pattern of the difference.
func knownDiff(name string, g, x []string) string {
	diff := 0
	resume, noCA := true, true
	for i := range g {
		if g[i] == x[i] {
			continue
		}
		diff++
		// see bugs/b100-tls-server-no-resume-client-auth: a server that asks
		// for client certificates resumes none of RequireAndVerify's
		// sessions (1.2 and 1.3) nor, on TLS 1.3, a session without a
		// certificate under VerifyIfGiven; Go's resumes them
		if !(strings.Contains(g[i], "client OK") && strings.Contains(g[i], "resumed=true") &&
			strings.Contains(x[i], "client OK") && strings.Contains(x[i], "resumed=false")) {
			resume = false
		}
		// tls.xo ServerConfig.client_cas: None names no CA "and a
		// certificate that must verify fails"; Go verifies against the
		// system roots (on macOS its platform verifier: "... is not
		// trusted", bad_certificate)
		if !(strings.Contains(name, "/cas=/") && strings.Contains(g[i], "certificate is not trusted") &&
			strings.Contains(x[i], "x509: certificate signed by unknown authority")) {
			noCA = false
		}
	}
	switch {
	case diff == 0:
		return ""
	case strings.HasPrefix(name, "dualcert/") && dual(g, x):
		return "bugs/b99-tls-server-cert-selection: the first certificate for the name, not the first the client supports"
	case resume && (strings.HasPrefix(name, "resume/") || strings.HasPrefix(name, "GO-2026-4337/")):
		return "bugs/b100-tls-server-no-resume-client-auth: no resumption where Go's server resumes (client auth)"
	case noCA:
		return "tls.xo ServerConfig.client_cas None: no system roots for client certificates (Go: macOS verifier)"
	}
	return ""
}

// dual: every difference is a Go handshake that succeeds where Xo's server
// chose a certificate the client cannot use.
func dual(g, x []string) bool {
	for i := range g {
		if g[i] != x[i] && !(strings.Contains(g[i], "client OK") &&
			(strings.Contains(x[i], "peer doesn't support any of the certificate's signature algorithms") ||
				strings.Contains(x[i], "no cipher suite supported by both client and server") ||
				strings.Contains(x[i], "client OK"))) {
			return false
		}
	}
	return true
}

// echXoClient: the Xo client (`XO client`) with an ECHConfigList against
// a Go 1.26 server holding the keys, and the same Go client as control.
func echXoClient(e *env) int {
	type tc struct {
		keys []echKey
		c    ccfg
	}
	cases := []tc{
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "x25519"}},
		{[]echKey{{"p256", true}}, ccfg{sni: "secret.example", ech: "p256"}},
		{[]echKey{{"p384", true}}, ccfg{sni: "secret.example", ech: "p384"}},
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "stray"}},
		{[]echKey{{"x25519", false}}, ccfg{sni: "secret.example", ech: "stray"}},
		{nil, ccfg{sni: "secret.example", ech: "x25519"}},
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "list:stray,x25519"}},
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "x25519", curves: []tls.CurveID{tls.CurveP256}}},
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "x25519", n: 2}},
		{[]echKey{{"x25519", true}}, ccfg{sni: "secret.example", ech: "x25519", max: v12}},
	}
	bad := 0
	var diffs []string
	for i, t := range cases {
		cfg := e.goServer(scfg{certs: []string{"public", "secret"}, ech: t.keys})
		var gl, xl []string
		// Go client
		gs := startGo(cfg)
		cache := tls.NewLRUClientSessionCache(0)
		n := t.c.n
		if n == 0 {
			n = 1
		}
		for j := 0; j < n; j++ {
			c, s := connect(gs, e.goClient(t.c, cache))
			gl = append(gl, normClient(c)+" | server "+readable(s))
		}
		gs.stop()
		// Xo client
		xs := startGo(cfg)
		conf := []string{"sni=" + hx(t.c.sni), "roots=ca", fmt.Sprintf("cache=%d", n), fmt.Sprintf("min=%d", t.c.min), fmt.Sprintf("max=%d", t.c.max), "curves=" + ints(t.c.curves)}
		if t.c.ech != "" {
			conf = append(conf, fmt.Sprintf("eccl=%x", e.eccl(t.c.ech)))
		}
		cmd := exec.Command(e.xo, "client", e.dir, strings.Join(conf, ";"), xs.addr)
		out, err := cmd.CombinedOutput()
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		// the server lines in connection order
		xs.mu.Lock()
		var srv []string
		for _, q := range xs.lines {
			srv = append(srv, q...)
		}
		xs.mu.Unlock()
		sort.Strings(srv)
		xs.stop()
		if err != nil {
			lines = append(lines, "exit "+err.Error())
		}
		for j, l := range lines {
			f := strings.SplitN(l, " ", 4)
			if len(f) >= 3 && f[0] == "C" && f[1] == "ERR" {
				b, _ := hex.DecodeString(f[2])
				l = fmt.Sprintf("ERR %s %s", b, strings.Join(f[3:], " "))
			} else {
				l = strings.TrimPrefix(l, "C ")
			}
			xl = append(xl, fmt.Sprintf("%s [%d]", l, j))
		}
		_ = srv
		g := strings.Join(gl, "\n")
		x := strings.Join(xl, "\n")
		// see bugs/b103-tls-ech-maxversion-text: Go's client says "no
		// supported versions" (std.md 27 promises Go's MinVersion text);
		// Xo's says "MaxVersion must be >= VersionTLS13 ..."
		if t.c.max == v12 && strings.Contains(g, "no supported versions satisfy MinVersion and MaxVersion") &&
			strings.Contains(x, "MaxVersion must be >= VersionTLS13 if EncryptedClientHelloConfigList is populated") {
			fmt.Printf("KNOWN  ech: bugs/b103-tls-ech-maxversion-text\n")
			continue
		}
		if clientOnly(g) != clientOnly(x) {
			bad++
			diffs = append(diffs, fmt.Sprintf("case %d:\n      go: %s\n      xo: %s", i, g, x))
		}
	}
	if bad == 0 {
		fmt.Printf("PASS  ech: Xo client against a Go server, %d cases as Go's client\n", len(cases))
		return 0
	}
	fmt.Printf("FAIL  ech: Xo client against a Go server: %d of %d cases differ from Go's client\n", bad, len(cases))
	for _, d := range diffs {
		fmt.Printf("  %s\n", d)
	}
	return 1
}

// normClient is a Go client's line in the Xo client's shape.
func normClient(c string) string { return c }

// clientOnly keeps each line's client part, its state or error text.
func clientOnly(s string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.SplitN(l, " | ", 2)[0]
		if i := strings.LastIndex(l, " ["); i > 0 {
			l = l[:i]
		}
		out = append(out, strings.TrimSpace(l))
	}
	return strings.Join(out, "\n")
}

// ---------------------------------------------------------------------------
// raw ClientHellos

// hello captures the first record a Go client with cfg writes.
func hello(cfg *tls.Config) []byte {
	a, b := net.Pipe()
	go func() {
		tc := tls.Client(a, cfg)
		tc.Handshake()
	}()
	hdr := make([]byte, 5)
	must(io.ReadFull(b, hdr))
	body := make([]byte, int(hdr[3])<<8|int(hdr[4]))
	must(io.ReadFull(b, body))
	b.Close()
	a.Close()
	return append(hdr, body...)
}

// outcome sends data, shuts the sending half, and reads what the server
// writes until it closes (hang after 6 s): `hello` (a ServerHello),
// `hrr` (a HelloRetryRequest), `alert:N`, `close` (nothing),
// `other:TYPE`.
func outcome(addr string, data []byte) string {
	var c net.Conn
	var err error
	for try := 0; try < 20; try++ {
		if c, err = net.DialTimeout("tcp", addr, 5*time.Second); err == nil {
			break
		}
		time.Sleep(time.Duration(50*(try+1)) * time.Millisecond)
	}
	if err != nil {
		return "dial"
	}
	defer c.Close()
	c.Write(data)
	c.(*net.TCPConn).CloseWrite()
	c.SetReadDeadline(time.Now().Add(6 * time.Second))
	got, err := io.ReadAll(c)
	var ne net.Error
	hang := errors.As(err, &ne) && ne.Timeout()
	res := classify(got)
	if hang {
		res += "+hang"
	}
	return res
}

// stream sends data and, without closing the sending half, reads for 3 s:
// the records the server wrote (type:length for plaintext ones, the type
// for encrypted ones, which differ in length with the keys' randomness)
// and whether it closed the connection itself.
func stream(addr string, data []byte) string {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return "dial"
	}
	defer c.Close()
	c.Write(data)
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	got, err := io.ReadAll(c)
	end := "closed"
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		end = "open"
	}
	var recs []string
	for len(got) >= 5 {
		n := int(got[3])<<8 | int(got[4])
		switch got[0] {
		case 21:
			if len(got) >= 7 {
				recs = append(recs, fmt.Sprintf("alert:%d", got[6]))
			}
		case 22:
			recs = append(recs, fmt.Sprintf("hs:%d", got[5]))
		default:
			// encrypted records: a run counts once (Xo writes a flight in
			// fewer records than Go)
			t := strconv.Itoa(int(got[0]))
			if len(recs) == 0 || recs[len(recs)-1] != t {
				recs = append(recs, t)
			}
		}
		if len(got) < 5+n {
			recs = append(recs, "partial")
			break
		}
		got = got[5+n:]
	}
	return strings.Join(recs, ",") + " " + end
}

var hrrRandom = []byte{0xCF, 0x21, 0xAD, 0x74, 0xE5, 0x9A, 0x61, 0x11, 0xBE, 0x1D, 0x8C, 0x02, 0x1E, 0x65, 0xB8, 0x91, 0xC2, 0xA2, 0x11, 0x16, 0x7A, 0xBB, 0x8C, 0x5E, 0x07, 0x9E, 0x09, 0xE2, 0xC8, 0xA8, 0x33, 0x9C}

func classify(b []byte) string {
	if len(b) == 0 {
		return "close"
	}
	if len(b) < 5 {
		return "short"
	}
	switch b[0] {
	case 21:
		if len(b) >= 7 {
			return fmt.Sprintf("alert:%d", b[6])
		}
		return "alert:?"
	case 22:
		if len(b) >= 5+6+32 && b[5] == 2 {
			if bytes.Equal(b[11:43], hrrRandom) {
				return "hrr"
			}
			return "hello"
		}
		return fmt.Sprintf("handshake:%d", b[5])
	}
	return fmt.Sprintf("other:%d", b[0])
}

type rawCase struct {
	name string
	data []byte
}

func mutate(r *mrand.Rand, h []byte) (string, []byte) {
	d := append([]byte(nil), h...)
	if len(d) < 60 {
		return "", d
	}
	switch r.Intn(10) {
	case 0: // flip bits in the body
		n := 1 + r.Intn(4)
		for i := 0; i < n; i++ {
			p := 5 + r.Intn(len(d)-5)
			d[p] ^= 1 << r.Intn(8)
		}
		return "flip", d
	case 1: // a random byte
		p := r.Intn(len(d))
		d[p] = byte(r.Intn(256))
		return "byte", d
	case 2: // truncate, the lengths kept
		return "trunc", d[:5+r.Intn(len(d)-5)]
	case 3: // truncate the handshake, lengths fixed up
		n := 4 + r.Intn(len(d)-9)
		d = d[:5+n]
		fix(d, true)
		return "trunc-fixed", d
	case 4: // a length field near a random spot made larger or smaller
		p := 5 + r.Intn(len(d)-6)
		v := int(d[p])<<8 | int(d[p+1])
		v += []int{-1, 1, 2, -2, 0x100, 0x7fff, -v}[r.Intn(7)]
		d[p], d[p+1] = byte(v>>8), byte(v)
		return "len", d
	case 5: // duplicate a slice in the body, lengths fixed up
		a := 5 + 4 + r.Intn(len(d)-9)
		b := a + r.Intn(min(40, len(d)-a))
		d = append(d[:b:b], append(append([]byte(nil), d[a:b]...), d[b:]...)...)
		fix(d, true)
		return "dup", d
	case 6: // delete a slice, lengths fixed up
		a := 5 + 4 + r.Intn(len(d)-9)
		b := a + r.Intn(min(40, len(d)-a))
		d = append(d[:a:a], d[b:]...)
		fix(d, true)
		return "del", d
	case 7: // split into records of random sizes (legal fragmentation)
		body := d[5:]
		var out []byte
		for len(body) > 0 {
			n := 1 + r.Intn(min(len(body), 64))
			out = append(out, 22, d[1], d[2], byte(n>>8), byte(n))
			out = append(out, body[:n]...)
			body = body[n:]
		}
		return "fragment", out
	case 8: // the record version or type changed
		if r.Intn(2) == 0 {
			d[1], d[2] = byte(r.Intn(4)), byte(r.Intn(6))
		} else {
			d[0] = []byte{20, 21, 23, 24, 0, 255}[r.Intn(6)]
		}
		return "header", d
	default: // an extension's data replaced by random bytes
		a := 5 + 4 + r.Intn(len(d)-9)
		for i := a; i < min(len(d), a+8+r.Intn(32)); i++ {
			d[i] = byte(r.Intn(256))
		}
		return "noise", d
	}
}

// oddLaterRecord: a record after the first whose version Go's
// first-record check refuses (>= 0x1000) or whose type is not a handshake
// or alert.
func oddLaterRecord(d []byte) bool {
	first := true
	for len(d) >= 5 {
		n := int(d[3])<<8 | int(d[4])
		if !first && (int(d[1])<<8|int(d[2]) >= 0x1000 || (d[0] != 21 && d[0] != 22)) {
			return true
		}
		first = false
		if len(d) < 5+n {
			break
		}
		d = d[5+n:]
	}
	return false
}

// fix sets the record and handshake lengths to the data's.
func fix(d []byte, hs bool) {
	n := len(d) - 5
	d[3], d[4] = byte(n>>8), byte(n)
	if hs && len(d) >= 9 {
		m := n - 4
		d[6], d[7], d[8] = byte(m>>16), byte(m>>8), byte(m)
	}
}

func rawCases(e *env, seed int64, n int) []rawCase {
	var hellos []rawCase
	for _, c := range []ccfg{{}, {max: v12}, {min: v13, alpn: []string{"h2"}}, {curves: []tls.CurveID{tls.CurveP384}}, {sni: "secret.example", ech: "x25519"}, {max: v12, suites: []uint16{tls.TLS_ECDHE_ECDSA_WITH_AES_128_CBC_SHA}}} {
		if c.sni == "" {
			c.sni = "localhost"
		}
		// the hellos' random parts differ per run: raw-results.txt keeps
		// each case's bytes for `compare replay`
		hellos = append(hellos, rawCase{fmt.Sprintf("hello%d", len(hellos)), hello(e.goClient(c, nil))})
	}
	var out []rawCase
	out = append(out, hellos...)
	// GO-2026-4340: the ClientHello and another handshake message in one
	// record (a Finished, a second ClientHello, a KeyUpdate, a
	// Certificate), TLS 1.3 and 1.2 hellos
	for i, h := range hellos[:3] {
		for _, extra := range [][]byte{
			{20, 0, 0, 32}, // Finished header ...
			{24, 0, 0, 1, 0},
			{11, 0, 0, 4, 0, 0, 0, 0},
			h.data[5:],
		} {
			x := extra
			if x[0] == 20 {
				x = append(append([]byte(nil), x...), make([]byte, 32)...)
			}
			d := append(append([]byte(nil), h.data...), x...)
			fix(d, false)
			out = append(out, rawCase{fmt.Sprintf("GO-2026-4340/hello%d+type%d", i, x[0]), d})
		}
		// and the extra message in a record of its own (legal framing of a
		// second message: still unexpected)
		d := append(append([]byte(nil), h.data...), 22, 3, 3, 0, 36, 20, 0, 0, 32)
		d = append(d, make([]byte, 32)...)
		out = append(out, rawCase{fmt.Sprintf("GO-2026-4340/hello%d+finished-own-record", i), d})
	}
	// fixed hostile shapes
	out = append(out,
		rawCase{"empty-record", []byte{22, 3, 1, 0, 0}},
		rawCase{"huge-record", []byte{22, 3, 1, 0xff, 0xff, 1, 0, 0xff, 0xfb}},
		rawCase{"sslv2", []byte{0x80, 0x2e, 0x01, 0x03, 0x01, 0x00, 0x15, 0x00, 0x00, 0x00, 0x10}},
		rawCase{"http", []byte("GET / HTTP/1.1\r\nHost: x\r\n\r\n")},
		rawCase{"alert-first", []byte{21, 3, 3, 0, 2, 2, 40}},
		rawCase{"ccs-first", []byte{20, 3, 3, 0, 1, 1}},
		rawCase{"appdata-first", []byte{23, 3, 3, 0, 1, 0}},
		rawCase{"hs-len-16M", []byte{22, 3, 1, 0, 4, 1, 0xff, 0xff, 0xff}},
		rawCase{"many-empty-hs-records", bytes.Repeat([]byte{22, 3, 1, 0, 0}, 200)},
	)
	r := mrand.New(mrand.NewSource(seed))
	for i := 0; i < n; i++ {
		h := hellos[r.Intn(len(hellos))]
		kind, d := mutate(r, h.data)
		if r.Intn(5) == 0 {
			_, d = mutate(r, d)
			kind += "+"
		}
		out = append(out, rawCase{fmt.Sprintf("mut%d/%s/%s", i, h.name, kind), d})
	}
	return out
}

func rawServer() scfg {
	// ECDSA certificates only: with an RSA one too, a mutated signature
	// scheme list meets bugs/b99-tls-server-cert-selection
	return scfg{certs: []string{"p256", "public", "secret"}, alpn: []string{"h2", "http/1.1"}, ech: []echKey{{"x25519", true}}}
}

func raw(dir, xo string, seed int64, n int) int {
	e := loadEnv(dir, xo)
	cases := rawCases(e, seed, n)
	s := rawServer()
	gs := startGo(e.goServer(s))
	defer gs.stop()
	xs := startXo(xo, dir, e.xoServer(s))
	type res struct{ g, x string }
	results := make([]res, len(cases))
	var crashes []string
	var mu sync.Mutex
	sem := make(chan struct{}, 16)
	var wg sync.WaitGroup
	for i := range cases {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			g := outcome(gs.addr, cases[i].data)
			mu.Lock()
			addr := xs.addr
			mu.Unlock()
			x := outcome(addr, cases[i].data)
			results[i] = res{g, x}
		}(i)
		// a crashed server: rerun the cases since the last check one by one
		if i%200 == 199 || i == len(cases)-1 {
			wg.Wait()
			if dead, why := xs.crashed(); dead || xs.isDead() {
				for j := max(0, i-199); j <= i; j++ {
					xs.stop()
					xs = startXo(xo, dir, e.xoServer(s))
					x := outcome(xs.addr, cases[j].data)
					time.Sleep(50 * time.Millisecond)
					if d, w := xs.crashed(); d || xs.isDead() {
						crashes = append(crashes, fmt.Sprintf("%s (%x): %s", cases[j].name, trunc(cases[j].data, 48), w))
						results[j].x = "CRASH"
					} else {
						results[j].x = x
					}
				}
				_ = why
				xs.stop()
				xs = startXo(xo, dir, e.xoServer(s))
			}
		}
	}
	xs.stop()
	fails := 0
	var hangs, verdict, alerts []string
	alertDiff := map[string]int{}
	knownRaw := 0
	for i, r := range results {
		c := cases[i]
		if strings.Contains(r.x, "+hang") && !strings.Contains(r.g, "+hang") {
			hangs = append(hangs, fmt.Sprintf("%s go=%s xo=%s", c.name, r.g, r.x))
		}
		accepted := func(s string) bool { return strings.HasPrefix(s, "hello") || strings.HasPrefix(s, "hrr") }
		if accepted(r.g) != accepted(r.x) && oddLaterRecord(c.data) && r.g == "close" {
			// see bugs/b102-tls-server-clienthello-records (b): Go checks
			// every record before the version is set, Xo the first only
			knownRaw++
		} else if accepted(r.g) != accepted(r.x) {
			verdict = append(verdict, fmt.Sprintf("%s go=%s xo=%s data=%x", c.name, r.g, r.x, trunc(c.data, 64)))
		} else if r.g != r.x {
			alerts = append(alerts, fmt.Sprintf("%s go=%s xo=%s", c.name, r.g, r.x))
			alertDiff[fmt.Sprintf("go=%s xo=%s", strings.TrimSuffix(r.g, "+hang"), r.x)]++
		}
	}
	t := func(name string, bad []string) {
		if len(bad) == 0 {
			fmt.Printf("PASS  raw: %s (%d ClientHellos)\n", name, len(cases))
			return
		}
		fails++
		fmt.Printf("FAIL  raw: %s: %d cases\n", name, len(bad))
		for i, b := range bad {
			if i == 8 {
				fmt.Printf("    ... %d more\n", len(bad)-8)
				break
			}
			fmt.Printf("    %s\n", b)
		}
	}
	t("the Xo server never crashes", crashes)
	t("no hang where Go's server answers", hangs)
	t("accepted (ServerHello) or refused as Go's server", verdict)
	if knownRaw > 0 {
		fmt.Printf("KNOWN  raw: %d hellos with a later record of an odd version or type: bugs/b102-tls-server-clienthello-records\n", knownRaw)
	}
	// GO-2026-4340 in particular: without closing the sending half, does
	// the server end the connection by itself (Go 1.26.11 does), and
	// with what records

	var g4340, bad4340 []string
	known4340 := 0
	for _, c := range cases {
		if strings.HasPrefix(c.name, "GO-2026-4340") {
			gs2 := startGo(e.goServer(s))
			xs2 := startXo(xo, dir, e.xoServer(s))
			g, x := stream(gs2.addr, c.data), stream(xs2.addr, c.data)
			gs2.stop()
			xs2.stop()
			if g != x && strings.Contains(c.name, "hello1") && strings.Contains(x, "alert:70") && (strings.Replace(g, "alert:10", "alert:70", 1) == x || strings.Replace(g, "alert:50", "alert:70", 1) == x) {
				// see bugs/b102-tls-server-clienthello-records (a): the TLS 1.2
				// server reads the rest of the ClientHello's record as a new
				// record header ("received record with version 0"),
				// protocol_version where Go's says unexpected_message
				known4340++
			} else if g != x {
				bad4340 = append(bad4340, fmt.Sprintf("%s go=%s xo=%s", c.name, g, x))
			}
			g4340 = append(g4340, fmt.Sprintf("%s go=%s xo=%s", c.name, g, x))
		}
	}
	t("GO-2026-4340: a ClientHello record with another message ends as Go's", bad4340)
	if known4340 > 0 {
		fmt.Printf("KNOWN  raw: %d TLS 1.2 hellos with a second message: bugs/b102-tls-server-clienthello-records (a)\n", known4340)
	}
	if os.Getenv("VERBOSE") != "" {
		for _, l := range g4340 {
			fmt.Printf("INFO  %s\n", l)
		}
	}
	var ad []string
	for k, n := range alertDiff {
		ad = append(ad, fmt.Sprintf("%d %s", n, k))
	}
	sort.Strings(ad)
	fmt.Printf("INFO  raw: %d cases refused by both with another alert (or none):", len(alerts))
	for _, a := range ad {
		fmt.Printf(" [%s]", a)
	}
	fmt.Println()
	f, _ := os.Create(filepath.Join(dir, "raw-results.txt"))
	for i, c := range cases {
		fmt.Fprintf(f, "%s go=%s xo=%s %x\n", c.name, results[i].g, results[i].x, c.data)
	}
	f.Close()
	return fails
}

func (s *server) isDead() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dead
}

func trunc(b []byte, n int) []byte {
	if len(b) > n {
		return b[:n]
	}
	return b
}

// ---------------------------------------------------------------------------
// openssl s_client

func sclient(addr string, args []string, wait bool) string {
	cmd := exec.Command("perl", append([]string{"-e", "alarm 10; exec @ARGV", "openssl", "s_client", "-connect", addr}, args...)...)
	cmd.Stdin = strings.NewReader("")
	if wait {
		// a TLS 1.3 server refuses a client certificate (or its absence)
		// after the client's Finished: keep stdin open a moment so
		// s_client reads the alert
		r, w := io.Pipe()
		time.AfterFunc(400*time.Millisecond, func() { w.Close() })
		cmd.Stdin = r
	}
	out, _ := cmd.CombinedOutput()
	s := string(out)
	var f []string
	pick := func(prefix string) {
		for _, l := range strings.Split(s, "\n") {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, prefix) {
				f = append(f, l)
				return
			}
		}
	}
	pick("Protocol")
	pick("Cipher is")
	pick("Negotiated TLS1.3 group")
	pick("Server Temp Key")
	pick("ALPN protocol")
	pick("No ALPN")
	pick("subject=")
	pick("Verify return code")
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, "alert") {
			// `...:tlsv1 alert protocol version:...`
			if i := strings.Index(l, "alert "); i >= 0 {
				a := l[i:]
				if j := strings.Index(a, ":"); j > 0 {
					a = a[:j]
				}
				f = append(f, a)
			}
			break
		}
	}
	return strings.Join(f, "; ")
}

func sclientResume(addr string, args []string, sess string) string {
	os.Remove(sess)
	sclient(addr, append(append([]string(nil), args...), "-sess_out", sess), false)
	cmd := exec.Command("perl", append([]string{"-e", "alarm 10; exec @ARGV", "openssl", "s_client", "-connect", addr, "-sess_in", sess}, args...)...)
	cmd.Stdin = strings.NewReader("")
	out, _ := cmd.CombinedOutput()
	for _, l := range strings.Split(string(out), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "Reused,") || strings.HasPrefix(l, "New,") {
			return strings.SplitN(l, ",", 2)[0]
		}
	}
	return "?"
}

func openssl(dir, xo string) int {
	e := loadEnv(dir, xo)
	ca := filepath.Join(dir, "ca.pem")
	common := []string{"-CAfile", ca, "-servername", "localhost", "-verify_return_error"}
	type oc struct {
		s    scfg
		args []string
	}
	var cases []oc
	for _, cert := range []string{"p256", "rsa", "ed25519"} {
		s := scfg{certs: []string{cert}, alpn: []string{"h2", "http/1.1"}}
		for _, a := range [][]string{
			{}, {"-tls1_3"}, {"-tls1_2"}, {"-tls1_1", "-cipher", "DEFAULT@SECLEVEL=0"}, {"-tls1", "-cipher", "DEFAULT@SECLEVEL=0"},
			{"-tls1_3", "-ciphersuites", "TLS_AES_256_GCM_SHA384"}, {"-tls1_3", "-ciphersuites", "TLS_CHACHA20_POLY1305_SHA256"},
			{"-tls1_3", "-ciphersuites", "TLS_AES_128_CCM_SHA256"},
			{"-tls1_2", "-cipher", "ECDHE-ECDSA-CHACHA20-POLY1305:ECDHE-RSA-CHACHA20-POLY1305"},
			{"-tls1_2", "-cipher", "ECDHE-ECDSA-AES256-SHA:ECDHE-RSA-AES256-SHA"},
			{"-tls1_2", "-cipher", "AES128-GCM-SHA256"}, {"-tls1_2", "-cipher", "ECDHE-RSA-AES128-SHA256:ECDHE-ECDSA-AES128-SHA256"},
			{"-tls1_2", "-cipher", "DHE-RSA-AES128-GCM-SHA256"},
			{"-tls1_3", "-groups", "X25519MLKEM768"}, {"-tls1_3", "-groups", "SecP256r1MLKEM768"}, {"-tls1_3", "-groups", "SecP384r1MLKEM1024"},
			{"-tls1_3", "-groups", "P-521"}, {"-tls1_3", "-groups", "ffdhe2048"}, {"-tls1_3", "-groups", "X448:P-384"},
			{"-tls1_2", "-groups", "P-384"}, {"-tls1_2", "-groups", "X25519MLKEM768:P-256"},
			{"-alpn", "http/1.1"}, {"-alpn", "foo"}, {"-alpn", "foo,h2"},
			{"-tls1_2", "-sigalgs", "RSA-PSS+SHA256:ECDSA+SHA256:ed25519"}, {"-tls1_3", "-sigalgs", "ECDSA+SHA384:rsa_pss_rsae_sha384"},
			{"-tls1_2", "-no_ems"}, {"-tls1_2", "-legacy_renegotiation"}, {"-tls1_3", "-no_tx_cert_comp"},
		} {
			cases = append(cases, oc{s, a})
		}
	}
	// client certificates
	for auth := 1; auth <= 4; auth++ {
		s := scfg{certs: []string{"p256"}, auth: auth, cas: "clientca"}
		for _, a := range [][]string{{}, {"-cert", filepath.Join(dir, "client.pem"), "-key", filepath.Join(dir, "client.key")}, {"-cert", filepath.Join(dir, "other.pem"), "-key", filepath.Join(dir, "other.key")}} {
			for _, v := range []string{"-tls1_2", "-tls1_3"} {
				cases = append(cases, oc{s, append([]string{v}, a...)})
			}
		}
	}
	// a server whose MinVersion allows TLS 1.0 (Xo's is 1.2 at least)
	for _, a := range [][]string{{"-tls1", "-cipher", "DEFAULT@SECLEVEL=0"}, {"-tls1_1", "-cipher", "DEFAULT@SECLEVEL=0"}, {"-tls1_2"}} {
		cases = append(cases, oc{scfg{certs: []string{"p256"}, min: v10}, a})
	}
	// SNI
	for _, n := range []string{"sni.example", "unknown.example"} {
		cases = append(cases, oc{scfg{certs: []string{"p256", "sni"}}, []string{"-servername", n, "-verify_return_error"}})
	}
	bad := 0
	var diffs []string
	byCfg := map[string][]oc{}
	var keys []string
	for _, c := range cases {
		k := e.xoServer(c.s)
		if _, ok := byCfg[k]; !ok {
			keys = append(keys, k)
		}
		byCfg[k] = append(byCfg[k], c)
	}
	nres := 0
	for _, k := range keys {
		cs := byCfg[k]
		gs := startGo(e.goServer(cs[0].s))
		xs := startXo(xo, dir, k)
		for _, c := range cs {
			args := append(append([]string(nil), common...), c.args...)
			g := sclient(gs.addr, args, c.s.auth > 0)
			x := sclient(xs.addr, args, c.s.auth > 0)
			nres++
			if g != x {
				if why := opensslKnown(c.args, g, x); why != "" {
					fmt.Printf("KNOWN  openssl %v: %s\n", c.args, why)
					continue
				}
				bad++
				diffs = append(diffs, fmt.Sprintf("%v certs=%v auth=%d\n      go: %s\n      xo: %s", c.args, c.s.certs, c.s.auth, g, x))
			}
		}
		if d, w := xs.crashed(); d {
			bad++
			diffs = append(diffs, "Xo server crashed: "+w)
		}
		gs.stop()
		xs.stop()
	}
	// resumption
	for _, max := range []string{"-tls1_2", "-tls1_3"} {
		for _, t := range []string{"auto", "off", key1} {
			s := scfg{certs: []string{"p256"}, tickets: t}
			gs := startGo(e.goServer(s))
			xs := startXo(xo, dir, e.xoServer(s))
			args := append(append([]string(nil), common...), max)
			g := sclientResume(gs.addr, args, filepath.Join(dir, "sess-go"))
			x := sclientResume(xs.addr, args, filepath.Join(dir, "sess-xo"))
			nres++
			if g != x {
				bad++
				diffs = append(diffs, fmt.Sprintf("resume %s tickets=%.8s go=%s xo=%s", max, t, g, x))
			}
			gs.stop()
			xs.stop()
		}
	}
	if bad == 0 {
		fmt.Printf("PASS  openssl s_client: %d handshakes see the Xo server as Go's\n", nres)
		return 0
	}
	fmt.Printf("FAIL  openssl s_client: %d of %d handshakes differ from Go's server\n", bad, nres)
	for _, d := range diffs {
		fmt.Printf("  %s\n", d)
	}
	return 1
}

func opensslKnown(args []string, g, x string) string {
	for _, a := range args {
		if a == "-tls1" || a == "-tls1_1" {
			if strings.Contains(x, "alert protocol version") {
				return "std.md 27: Xo has no TLS 1.0 or 1.1"
			}
		}
	}
	return ""
}

func main() {
	if len(os.Args) < 2 {
		die("usage: compare gen DIR | matrix DIR XO | raw DIR XO SEED N | openssl DIR XO")
	}
	switch os.Args[1] {
	case "gen":
		gen(os.Args[2])
	case "matrix":
		os.Exit(matrix(os.Args[2], os.Args[3]))
	case "raw":
		seed := must(strconv.ParseInt(os.Args[4], 10, 64))
		n := must(strconv.Atoi(os.Args[5]))
		os.Exit(raw(os.Args[2], os.Args[3], seed, n))
	case "replay": // replay DIR XO HEX: one raw case against both servers
		e := loadEnv(os.Args[2], os.Args[3])
		s := rawServer()
		data := must(hex.DecodeString(os.Args[4]))
		gs := startGo(e.goServer(s))
		xs := startXo(os.Args[3], os.Args[2], e.xoServer(s))
		g, x := outcome(gs.addr, data), outcome(xs.addr, data)
		time.Sleep(300 * time.Millisecond)
		xs.mu.Lock()
		for _, q := range xs.lines {
			for _, l := range q {
				fmt.Println("xo server:", readable(l))
			}
		}
		xs.mu.Unlock()
		gs.mu.Lock()
		for _, q := range gs.lines {
			for _, l := range q {
				fmt.Println("go server:", readable(l))
			}
		}
		gs.mu.Unlock()
		fmt.Printf("go=%s xo=%s\n", g, x)
		gs.stop()
		xs.stop()
	case "openssl":
		os.Exit(openssl(os.Args[2], os.Args[3]))
	default:
		die("unknown mode %s", os.Args[1])
	}
}
