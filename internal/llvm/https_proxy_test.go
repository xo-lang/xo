package llvm

import (
	"bufio"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestHTTPSProxyGoPeers: an Xo client's https request through an https
// proxy (task #2087), against Go's net/http: the origin is a net/http
// TLS server and the proxy a Go TLS listener answering CONNECT, so the
// client's TLS to the proxy, its CONNECT inside it, and its TLS to the
// origin inside that (TLS inside TLS) all meet crypto/tls. Before #2087
// the client refused an https proxy for an https request.
func TestHTTPSProxyGoPeers(t *testing.T) {
	t.Parallel()
	xotool.NeedPorts(t)
	if testing.Short() {
		t.Skip("builds an HTTPS program")
	}
	pki := newTestPKI(t)

	// the origin: net/http over crypto/tls
	ol, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	origin := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "hello %s %s", r.Proto, r.URL.Path)
	}), TLSConfig: &tls.Config{Certificates: []tls.Certificate{pki.goodTLS}}}
	go origin.ServeTLS(ol, "", "")
	defer origin.Close()

	// the proxy: crypto/tls, then CONNECT, then a byte relay
	pl, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{pki.goodTLS}, NextProtos: []string{"http/1.1"}})
	if err != nil {
		t.Fatal(err)
	}
	defer pl.Close()
	var mu sync.Mutex
	var seen []string
	go func() {
		for {
			c, err := pl.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				req, err := http.ReadRequest(br)
				if err != nil {
					return
				}
				mu.Lock()
				seen = append(seen, req.Method+" "+req.Host+" "+req.Header.Get("Proxy-Authorization"))
				mu.Unlock()
				if req.Method != http.MethodConnect {
					io.WriteString(c, "HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\n\r\n")
					return
				}
				d, err := net.Dial("tcp", req.Host)
				if err != nil {
					io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\n\r\n")
					return
				}
				defer d.Close()
				io.WriteString(c, "HTTP/1.1 200 Connection established\r\n\r\n")
				go func() { io.Copy(d, br); d.(*net.TCPConn).CloseWrite() }()
				io.Copy(c, d)
			}(c)
		}
	}()

	prog := fmt.Sprintf(`use std/http

fn main(os: Os) {
  let proxy = http.parse_url("https://u:p@127.0.0.1:%s").or_fault("proxy url")
  let c = http.client(os.net).with_roots(%q.bytes()).or_fault("roots").with_proxy(proxy)
  for path in ["/a", "/b"] {
    match c.get("https://127.0.0.1:%s" + path) {
      Ok(r) => os.stdio.println("${r.status} ${r.body.to_str() ?? "?"}")
      Err(e) => os.stdio.println("error: ${e}")
    }
  }
}
`, portOf(pl.Addr()), string(pki.caPEM), portOf(ol.Addr()))
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64})
	if err != nil {
		t.Fatal(err)
	}
	if b.Failed {
		t.Fatalf("build failed: %v", b.Output)
	}
	cmd := testtmp.Guard(exec.Command(b.Binaries[xotool.Host()]))
	testtmp.Lifeline(t, cmd, 2*time.Minute)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("client: %v\n%s", err, out)
	}
	// ALPN picks HTTP/2 with Go's server, through the tunnel; the second
	// request reuses the pooled connection, so the proxy sees one CONNECT
	want := "200 hello HTTP/2.0 /a\n200 hello HTTP/2.0 /b\n"
	if string(out) != want {
		t.Errorf("client output:\n%s\nwant:\n%s", out, want)
	}
	mu.Lock()
	defer mu.Unlock()
	wantSeen := "CONNECT 127.0.0.1:" + portOf(ol.Addr()) + " Basic dTpw"
	if len(seen) != 1 || seen[0] != wantSeen {
		t.Errorf("the proxy saw %q, want [%q]", seen, wantSeen)
	}
}

func portOf(a net.Addr) string {
	s := a.String()
	return s[strings.LastIndex(s, ":")+1:]
}
