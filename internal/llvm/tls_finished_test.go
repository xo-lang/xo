package llvm

import (
	"crypto/tls"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestTLSClientSendsFinished: an Xo client's handshake returns only after
// its Finished went out, as Go's Handshake does (task #2112, found by
// ds-2 in #2111, 2026-12-12): a Go server whose explicit Handshake waits
// for that Finished returns while the Xo client stays idle (no read, no
// write). Before the fix the client kept its TLS 1.3 Finished queued
// until its first write or read, so the server's Handshake ran into its
// deadline. TLS 1.2 is the control: its client sends Finished first.
func TestTLSClientSendsFinished(t *testing.T) {
	t.Parallel()
	xotool.NeedPorts(t)
	if testing.Short() {
		t.Skip("builds a TLS program")
	}
	pki := newTestPKI(t)
	for _, v := range []struct {
		name string
		max  uint16
	}{{"tls1.3", tls.VersionTLS13}, {"tls1.2", tls.VersionTLS12}} {
		v := v
		t.Run(v.name, func(t *testing.T) {
			t.Parallel()
			ln, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer ln.Close()
			res := make(chan error, 1)
			go func() {
				c, err := ln.Accept()
				if err != nil {
					res <- err
					return
				}
				defer c.Close()
				s := tls.Server(c, &tls.Config{Certificates: []tls.Certificate{pki.goodTLS}, MaxVersion: v.max})
				// the client sleeps 4 s after its handshake: a Handshake
				// that needs the client to write or read again ends here
				s.SetDeadline(time.Now().Add(2 * time.Second))
				res <- s.Handshake()
			}()
			dir := t.TempDir()
			prog := fmt.Sprintf(`use std/tls

fn main(os: Os) {
  let roots = tls.roots(%q.bytes()).or_fault("roots")
  let c = tls.dial_config(os.net, %q, tls.ClientConfig{server_name: "127.0.0.1", roots: Some(roots)}).or_fault("dial")
  c.handshake().or_fault("handshake")
  os.stdio.println("client handshake ok")
  os.clock.sleep(4s)
  c.close()
}
`, string(pki.caPEM), ln.Addr().String())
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
			if err := <-res; err != nil {
				t.Errorf("the Go server's Handshake with an idle Xo client: %v (want nil: the client's handshake must send its Finished before it returns)\nclient: %s", err, out)
			}
		})
	}
}
