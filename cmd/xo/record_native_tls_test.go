package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// TestRecordReplayTlsResumeClock: a TLS 1.3 resumption replays the
// recording's wall clock (task #1908). The client's ticket age (in its
// ClientHello and so in the handshake's transcript) and the server's
// ticket keys read the wall clock; unrecorded, a replay that reached the
// resumption in another second than the recording sent a ClientHello
// the recorded server bytes did not answer, and diverged at a tls.out
// (tls_resume, 4 in 8 runs of the goldens in parallel, 2026-12-10). The
// program sleeps 2 s between the connections, which a replay does not
// wait for, so the second is always another one without the fix.
func TestRecordReplayTlsResumeClock(t *testing.T) {
	xotool.NeedPorts(t)
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "resume")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/tls
use std/x509
use std/crypto
use std/base64
use std/netip

fn pem_block(kind: Str, der: Bytes) -> Bytes {
  "-----BEGIN ${kind}-----\n${base64.encode(der)}\n-----END ${kind}-----\n".bytes()
}

fn serve(l: tls.TlsListener, n: Int) -> List[Str] uses net {
  var out: List[Str] = []
  for _i in 0..n {
    let c = match l.accept() {
      Ok(c) => c
      Err(e) => {
        out.push("accept: ${e}")
        continue
      }
    }
    match c.handshake() {
      Ok(_) => {
        c.write(b"hi").ignore_err("the client may be gone")
        out.push("resumed ${c.state().did_resume}")
        match c.read(16) {
          _ => {}
        }
      }
      Err(e) => out.push("${e}")
    }
    c.close()
  }
  out
}

fn dial(os: Os, addr: Str, cfg: tls.ClientConfig) -> Str uses net, clock {
  match tls.dial_config(os.net, addr, cfg, timeout: Some(5s)) {
    Ok(c) => {
      let r = match c.read(16) {
        Ok(Some(b)) => b.to_str() ?? "?"
        Ok(None) => "EOF"
        Err(e) => "${e}"
      }
      let st = c.state()
      c.write(b"bye").ignore_err("the server may be gone")
      c.close()
      "resumed ${st.did_resume} read ${r}"
    }
    Err(e) => "${e}"
  }
}

fn main(os: Os) uses net, stdio, rand, clock {
  let now = os.clock.now()
  let key = crypto.generate_key(os.rand, crypto.KeyAlg.EcdsaP256).or_fault("key")
  let t = x509.Template{subject: x509.Name{common_name: "server"}, not_before: now - 1h, not_after: now + 24h, ip_addresses: [netip.parse_addr("127.0.0.1").or_fault("ip")], key_usage: [x509.KeyUsage.DigitalSignature], ext_key_usage: [x509.ExtKeyUsage.ServerAuth]}
  let cert = x509.create_certificate(os.rand, t, key.public_key(), None, key).or_fault("cert")
  let pair = tls.cert(cert.pem(), pem_block("PRIVATE KEY", crypto.marshal_private_key(key))).or_fault("pair")
  let roots = tls.roots_of([cert]).or_fault("roots")
  let l = tls.listen(os.net, "127.0.0.1:0", tls.ServerConfig{certificates: [pair], max_version: tls.VERSION_TLS13}).or_fault("listen")
  let cc = tls.ClientConfig{server_name: "127.0.0.1", roots: Some(roots), session_cache: Some(tls.lru_session_cache(0))}
  scope s {
    let srv = s.spawn(fn() -> List[Str] { serve(l, 2) })
    let first = dial(os, l.addr(), cc)
    os.clock.sleep(2s)
    let second = dial(os, l.addr(), cc)
    os.stdio.println("client ${first}; ${second}")
    os.stdio.println("server ${srv.await}")
  }
  l.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "resume.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "client resumed false read hi; resumed true read hi") || !strings.Contains(rec, `server ["resumed false", "resumed true"]`) {
		t.Fatalf("the recording did not resume:\n%s", rec)
	}
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0 (") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
	data, _ := os.ReadFile(trace)
	if !strings.Contains(string(data), `"op":"tls.now"`) {
		t.Errorf("the trace has no tls.now effect")
	}
}
