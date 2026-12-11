package main

import (
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// tlsSpinProg holds a TLS write for 2 s: the server reads nothing until
// then, so the client's 8 MiB write waits for room.
const tlsSpinProg = `use std/tls
use std/x509

fn main(os: Os) uses (net, clock, rand, sync, stdio) {
  let (cp, kp) = x509.self_signed(os.rand, ["localhost"], os.clock.now()).or_fault("cert")
  let crt = tls.cert(cp, kp).or_fault("pair")
  let rts = tls.roots(cp).or_fault("roots")
  let l = tls.listen(os.net, "127.0.0.1:0", tls.ServerConfig{certificates: [crt]}).or_fault("listen")
  scope s {
    s.spawn(fn() uses (net, clock, sync) {
      match l.accept() {
        Ok(c) => {
          c.handshake().ignore_err("the client reports it")
          os.clock.sleep(2s)
          while let Ok(Some(_)) = c.read(65536) {}
          c.close()
        }
        Err(_) => {}
      }
    })
    let c = tls.dial(os.net, l.addr(), server_name: "localhost", roots: Some(rts)).or_fault("dial")
    c.handshake().or_fault("client handshake")
    c.write(b"a".repeat(8 << 20)).or_fault("write")
    c.close_write().ignore_err("the peer's read ends either way")
    c.close()
  }
  l.close()
  os.stdio.println("done")
}
`

// TestTLSBlockedWriteSleeps: a TLS write that a peer holds 2 s, with no
// deadline, sleeps until there is room or input (task #2005). It woke in
// 2 ms slices to read what the peer sent between waits (tasks #1854,
// #1858): about 900 task parks in the 2 s (XO_RTSTATS fiber_park,
// darwin/arm64), where the wait for room or input parks about 35 times.
func TestTLSBlockedWriteSleeps(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := writeFiles(t, map[string]string{
		"app/xo.mod":  "module app\n",
		"app/main.xo": tlsSpinProg,
	})
	bin := filepath.Join(t.TempDir(), "app")
	if code, out := xoOut(t, "build", "-o", bin, filepath.Join(dir, "app")); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, out)
	}
	cmd := command(t, bin)
	cmd.Env = append(cmd.Environ(), "XO_RTSTATS=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	m := regexp.MustCompile(`fiber_park=(\d+)`).FindSubmatch(out)
	if m == nil {
		t.Fatalf("no fiber_park in the run's statistics:\n%s", out)
	}
	parks, _ := strconv.Atoi(string(m[1]))
	t.Logf("fiber_park=%d over a 2 s held write", parks)
	if parks > 300 {
		t.Errorf("fiber_park=%d over a 2 s held write: the write wakes to poll (about 900 with 2 ms slices), want under 300", parks)
	}
}
