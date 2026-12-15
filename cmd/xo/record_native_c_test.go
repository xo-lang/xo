package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestRecordReplayNativeUseC: calls into C that cross by value are
// recorded and replayed (task #725; decisions 0093 and 0116): each is an
// ffi.call effect with a hash of its arguments and its results (an int, a
// double, a Bool, text, a struct), and a replay does not call C: every
// one of them answers with the recording's process id, which the replay
// (another process) could not produce. A call that passes or returns a C
// handle runs again.
func TestRecordReplayNativeUseC(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "usec")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"fxc.h": `#ifndef FXC_H
#define FXC_H
typedef struct fxc_counter fxc_counter;
struct fxc_point {
  int x;
  int y;
};
int fxc_pid(void);
double fxc_half(double x);
const char *fxc_tag(int n);
_Bool fxc_even(long n);
struct fxc_point fxc_point_of(int a);
fxc_counter *fxc_counter_new(long start);
long fxc_counter_get(const fxc_counter *c);
void fxc_counter_free(fxc_counter *c);
#endif
`,
		"fxc.c": `#include "fxc.h"
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
struct fxc_counter { long n; };
int fxc_pid(void) { return (int)getpid(); }
double fxc_half(double x) { return x / 2 + (double)getpid(); }
const char *fxc_tag(int n) {
  static char buf[64];
  snprintf(buf, sizeof buf, "tag-%d-%d", n, (int)getpid());
  return buf;
}
_Bool fxc_even(long n) { return (n + getpid()) % 2 == 0; }
struct fxc_point fxc_point_of(int a) {
  struct fxc_point p = {a, (int)getpid()};
  return p;
}
fxc_counter *fxc_counter_new(long start) {
  fxc_counter *c = malloc(sizeof *c);
  c->n = start;
  return c;
}
long fxc_counter_get(const fxc_counter *c) { return c->n; }
void fxc_counter_free(fxc_counter *c) { free(c); }
`,
		"main.xo": `use c "fxc.h" link "fxc.c"

fn main(os: Os) {
  let p = fxc.fxc_point_of(3)
  os.stdio.println("pid ${fxc.fxc_pid()} half ${fxc.fxc_half(5.0)} ${fxc.fxc_tag(7)} even ${fxc.fxc_even(4)} point ${p.x} ${p.y}")
  if let Some(c) = fxc.fxc_counter_new(41) {
    os.stdio.println("counter ${fxc.fxc_counter_get(c)}")
    fxc.fxc_counter_free(c)
  }
}
`,
	}
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(src, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	trace := filepath.Join(dir, "usec.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.HasPrefix(rec, "pid ") || !strings.Contains(rec, " tag-7-") || !strings.Contains(rec, " point 3 ") || !strings.HasSuffix(rec, "counter 41\n") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	if got := strings.Count(string(data), `"op":"ffi.call"`); got != 5 {
		t.Errorf("the trace has %d ffi.call effects, want 5 (the three counter calls pass a handle and run again):\n%s", got, data)
	}
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}

// TestRecordNativeAtOfWaitingCall: the place kept for a call that waited
// is its own (task #725). A task's accept waits while main makes other
// calls; its effect is written when it ends, and carried the place of
// main's last call (the place was one word for the whole program; it is
// kept a task now).
func TestRecordNativeAtOfWaitingCall(t *testing.T) {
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
	src := filepath.Join(dir, "at")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let l = os.net.listen("127.0.0.1:0")?
  let addr = l.addr()
  scope s {
    s.spawn(fn() {
      match l.accept() {
        Ok(c) => c.close()
        Err(_) => {}
      }
    })
    os.clock.sleep(20ms)
    let _h = os.env.get("HOME")
    let c = os.net.dial(addr)?
    c.close()
  }
  l.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "at.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	data, _ := os.ReadFile(trace)
	var accept string
	for _, l := range strings.Split(string(data), "\n") {
		if strings.Contains(l, `"op":"net.accept"`) {
			accept = l
		}
	}
	if !strings.Contains(accept, `"at":"main.xo:6"`) {
		t.Errorf("the accept's effect is not at main.xo:6: %s\n%s", accept, data)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%s%s", code, out.String(), errOut.String())
	}
}

// TestRecordReplayNativeServerStop: an HTTP server recorded until SIGTERM
// stops it replays offline (task #725): the requests come from the
// trace, and so does the stop. The signal that begins the shutdown was
// not recorded, so a replay served the recorded requests and then waited
// for a stop that never came ("the recording picked task 1, which is
// not ready"); it is the effect proc.signal 15 now (llrt stop.xo
// STOP_SIG, past Signal's nine since d6d91bca5b gave 7 to
// Signal.Continue), handed over between two tasks where the recording
// got it.
func TestRecordReplayNativeServerStop(t *testing.T) {
	xotool.NeedPorts(t)
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "srv")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http

fn main(os: Os) ! {
  let port = os.env.get("PORT_725").or_fault("set by the test")
  let hits = Atomic[Int].new(0)
  var r = http.router()
  r.handle("GET /hello/{name}", fn(req) {
    let n = hits.add(1)
    os.stdio.println("hello ${req.param("name")} #${n}")
    http.text(200, "hello ${req.param("name")} ${os.rand.int(0, 100)}")
  })
  r.handle("POST /echo", fn(req) {
    hits.add(1)
    os.stdio.println("echo ${req.body.len()} bytes")
    http.text(200, req.body.to_str() ?? "")
  })
  let srv = http.server(os.net.listen("127.0.0.1:${port}")?, r)
  os.stdio.println("ready")
  srv.serve()?
  os.stdio.println("served ${hits.get()}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "srv.bin")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "--backend=native", "--seed=1", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, errOut.String())
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
	l.Close()
	trace := filepath.Join(dir, "srv.xotrace")
	cmd := testtmp.Guard(exec.Command(bin))
	cmd.Env = append(os.Environ(), "XO_RECORD="+trace, "PORT_725="+port)
	var recOut, recErr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &recOut, &recErr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	base := "http://127.0.0.1:" + port
	var body []byte
	for i := 0; i < 100; i++ {
		resp, err := http.Get(base + "/hello/ann")
		if err == nil {
			body, _ = io.ReadAll(resp.Body)
			resp.Body.Close()
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !strings.HasPrefix(string(body), "hello ann ") {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatalf("GET /hello/ann: %q\n%s", body, recErr.String())
	}
	resp, err := http.Post(base+"/echo", "text/plain", strings.NewReader("payload"))
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		t.Fatal(err)
	}
	echo, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	// the test's own child, by the handle it started it with
	_ = cmd.Process.Signal(syscall.SIGTERM)
	werr := cmd.Wait()
	if werr != nil || string(echo) != "payload" || !strings.HasSuffix(recOut.String(), "served 2\n") {
		t.Fatalf("the recording: %v, echo %q\n%s%s", werr, echo, recOut.String(), recErr.String())
	}
	data, _ := os.ReadFile(trace)
	if !strings.Contains(string(data), `"op":"proc.signal","a":[15,`) {
		t.Errorf("the trace has no stop (proc.signal 15, llrt stop.xo STOP_SIG):\n%s", data)
	}
	// offline: no listener, no request, no signal
	r := testtmp.Guard(exec.Command(bin))
	r.Env = append(os.Environ(), "XO_REPLAY="+trace, "PORT_725="+port)
	var repOut, repErr bytes.Buffer
	r.Stdout, r.Stderr = &repOut, &repErr
	rerr := r.Run()
	if rerr != nil || repOut.String() != recOut.String() || !strings.Contains(repErr.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: %v\n%srecorded:\n%s%s", rerr, repOut.String(), recOut.String(), repErr.String())
	}
}

// TestRecordReplayNativeHttpClient: std/http's client is recorded and
// replayed (task #725). It reads and writes its sockets itself (llrt
// hclient.xo), below the Conn calls the recorder hooks, so a recording
// held the dial alone. Three exchanges with a server of this test (two
// on one kept connection, a POST, and one the server refuses after it
// is closed) replay with the server gone: the bodies carry a count only
// the server knows.
func TestRecordReplayNativeHttpClient(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("X-Hit", strconv.Itoa(int(hits.Add(1))))
		fmt.Fprintf(w, "%s %s hit %d pid %d body %q", r.Method, r.URL.Path, hits.Load(), os.Getpid(), body)
	}))
	defer srv.Close()
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	setenv(t, "URL_725", srv.URL)
	src := filepath.Join(dir, "client")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http

fn main(os: Os) ! {
  let base = os.env.get("URL_725").or_fault("set by the test")
  let c = http.client(os.net, timeout: 20s)
  for path in ["/a", "/b"] {
    let r = c.get(base + path)?
    os.stdio.println("${r.status} ${r.headers.get("X-Hit") ?? "?"} ${r.body.to_str() ?? "?"}")
  }
  let p = c.send(http.new_request("POST", base + "/post", body: b"payload"))?
  os.stdio.println("${p.status} ${p.body.to_str() ?? "?"}")
  match c.get("http://127.0.0.1:1/none") {
    Ok(r) => os.stdio.println("port 1 answered ${r.status}?")
    Err(e) => os.stdio.println("refused: ${e}")
  }
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "client.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "200 1 GET /a hit 1 pid ") || !strings.Contains(rec, "200 2 GET /b hit 2 pid ") || !strings.Contains(rec, `POST /post hit 3 pid `) || !strings.Contains(rec, `body "payload"`) || !strings.Contains(rec, "refused: ") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	for _, op := range []string{"hc.fill", "hc.send"} {
		if !strings.Contains(string(data), `"op":"`+op+`"`) {
			t.Errorf("the trace has no %s effect:\n%s", op, data)
		}
	}
	srv.Close()
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
	if n := hits.Load(); n != 3 {
		t.Errorf("the server got %d requests, want the recording's 3", n)
	}
}

// TestRecordReplayNativeHttpsClient: std/http's client over TLS is
// recorded and replayed (task #725): the handshake's outcome and what
// it negotiated come from the trace, and the plaintext as for a plain
// connection; the server is closed before the replay.
func TestRecordReplayNativeHttpsClient(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	var hits atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s hit %d pid %d proto %s", r.Method, r.URL.Path, hits.Add(1), os.Getpid(), r.Proto)
	}))
	srv.StartTLS()
	defer srv.Close()
	dir := t.TempDir()
	pemPath := filepath.Join(dir, "root.pem")
	if err := os.WriteFile(pemPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o644); err != nil {
		t.Fatal(err)
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	setenv(t, "URL_725S", srv.URL)
	setenv(t, "ROOT_725S", pemPath)
	src := filepath.Join(dir, "client")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http

fn main(os: Os) ! {
  let base = os.env.get("URL_725S").or_fault("set by the test")
  let pem = os.fs.read(os.env.get("ROOT_725S").or_fault("set by the test"))?
  let c = http.client(os.net, timeout: 20s).with_roots(pem).or_fault("roots").with_protocols(#{http.Protocol.Http1})
  for path in ["/a", "/b"] {
    let r = c.get(base + path)?
    os.stdio.println("${r.status} ${r.body.to_str() ?? "?"}")
  }
  let plain = http.client(os.net, timeout: 20s)
  match plain.get(base + "/untrusted") {
    Ok(r) => os.stdio.println("untrusted answered ${r.status}?")
    Err(e) => os.stdio.println("untrusted: ${e}")
  }
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "client.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "200 GET /a hit 1 pid ") || !strings.Contains(rec, "200 GET /b hit 2 pid ") || !strings.Contains(rec, "untrusted: ") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	srv.Close()
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
	if n := hits.Load(); n != 2 {
		t.Errorf("the server got %d requests, want the recording's 2", n)
	}
}

// TestRecordReplayNativeH2Client: std/http's client over HTTP/2 (ALPN
// chose it) is recorded and replayed (task #725): the connection's
// reader is a task of its own, and a replay runs it on the trace's
// bytes; the server is closed before the replay.
func TestRecordReplayNativeH2Client(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	var hits atomic.Int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "%s %s hit %d pid %d proto %s", r.Method, r.URL.Path, hits.Add(1), os.Getpid(), r.Proto)
	}))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	defer srv.Close()
	dir := t.TempDir()
	pemPath := filepath.Join(dir, "root.pem")
	if err := os.WriteFile(pemPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}), 0o644); err != nil {
		t.Fatal(err)
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	setenv(t, "URL_725H", srv.URL)
	setenv(t, "ROOT_725H", pemPath)
	src := filepath.Join(dir, "client")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http

fn main(os: Os) ! {
  let base = os.env.get("URL_725H").or_fault("set by the test")
  let pem = os.fs.read(os.env.get("ROOT_725H").or_fault("set by the test"))?
  let c = http.client(os.net, timeout: 20s).with_roots(pem).or_fault("roots")
  for path in ["/a", "/b"] {
    let r = c.get(base + path)?
    os.stdio.println("${r.status} ${r.body.to_str() ?? "?"}")
  }
  let plain = http.client(os.net, timeout: 20s)
  match plain.get(base + "/untrusted") {
    Ok(r) => os.stdio.println("untrusted answered ${r.status}?")
    Err(e) => os.stdio.println("untrusted: ${e}")
  }
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "client.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "200 GET /a hit 1 pid ") || !strings.Contains(rec, "200 GET /b hit 2 pid ") || strings.Count(rec, "proto HTTP/2.0") != 2 || !strings.Contains(rec, "untrusted: ") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	srv.Close()
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
	if n := hits.Load(); n != 2 {
		t.Errorf("the server got %d requests, want the recording's 2", n)
	}
}

// TestRecordReplayNativeTlsServer: an HTTPS server (std/http with_tls)
// recorded through requests and SIGTERM replays offline (task #725),
// over HTTP/1.1 and over HTTP/2: no listener, no handshake, the
// requests from the trace.
func TestRecordReplayNativeTlsServer(t *testing.T) {
	xotool.NeedPorts(t)
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "srv")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(725), Subject: pkix.Name{CommonName: "localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour), DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDer, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDer}), 0o600); err != nil {
		t.Fatal(err)
	}
	prog := `use std/http

fn main(os: Os) ! {
  let port = os.env.get("PORT_725T").or_fault("set by the test")
  let cert = http.tls_cert(os.fs.read(os.env.get("CERT_725T").or_fault("set"))?, os.fs.read(os.env.get("KEY_725T").or_fault("set"))?).or_fault("cert")
  let hits = Atomic[Int].new(0)
  var r = http.router()
  r.handle("GET /hello/{name}", fn(req) {
    let n = hits.add(1)
    os.stdio.println("hello ${req.param("name")} #${n}")
    http.text(200, "hello ${req.param("name")} ${os.rand.int(0, 100)}")
  })
  r.handle("POST /echo", fn(req) {
    hits.add(1)
    os.stdio.println("echo ${req.body.len()} bytes")
    http.text(200, req.body.to_str() ?? "")
  })
  let srv = http.server(os.net.listen("127.0.0.1:${port}")?, r).with_tls([cert])
  os.stdio.println("ready")
  srv.serve()?
  os.stdio.println("served ${hits.get()}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "srv.bin")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "--backend=native", "--seed=1", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, errOut.String())
	}
	for _, h2 := range []bool{false, true} {
		name := "http1"
		if h2 {
			name = "http2"
		}
		t.Run(name, func(t *testing.T) {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			port := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
			l.Close()
			trace := filepath.Join(dir, name+".xotrace")
			env := append(os.Environ(), "PORT_725T="+port, "CERT_725T="+certPath, "KEY_725T="+keyPath)
			cmd := testtmp.Guard(exec.Command(bin))
			cmd.Env = append(env, "XO_RECORD="+trace)
			var recOut, recErr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &recOut, &recErr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			stopped := false
			defer func() {
				if !stopped {
					// the test's own child, by the handle it started it with
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, ForceAttemptHTTP2: h2}
			if !h2 {
				tr.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
			}
			client := &http.Client{Transport: tr, Timeout: 10 * time.Second}
			base := "https://127.0.0.1:" + port
			var body []byte
			var proto string
			for i := 0; i < 100; i++ {
				resp, err := client.Get(base + "/hello/ann")
				if err == nil {
					body, _ = io.ReadAll(resp.Body)
					proto = resp.Proto
					resp.Body.Close()
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			want := "HTTP/1.1"
			if h2 {
				want = "HTTP/2.0"
			}
			if !strings.HasPrefix(string(body), "hello ann ") || proto != want {
				t.Fatalf("GET /hello/ann: %q over %s, want %s\n%s", body, proto, want, recErr.String())
			}
			resp, err := client.Post(base+"/echo", "text/plain", strings.NewReader("payload"))
			if err != nil {
				t.Fatal(err)
			}
			echo, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			tr.CloseIdleConnections()
			_ = cmd.Process.Signal(syscall.SIGTERM)
			werr := cmd.Wait()
			stopped = true
			if werr != nil || string(echo) != "payload" || !strings.HasSuffix(recOut.String(), "served 2\n") {
				t.Fatalf("the recording: %v, echo %q\n%s%s", werr, echo, recOut.String(), recErr.String())
			}
			r := testtmp.Guard(exec.Command(bin))
			r.Env = append(env, "XO_REPLAY="+trace)
			var repOut, repErr bytes.Buffer
			r.Stdout, r.Stderr = &repOut, &repErr
			rerr := r.Run()
			if rerr != nil || repOut.String() != recOut.String() || !strings.Contains(repErr.String(), "xo replay: identical run: exit status 0") {
				t.Fatalf("replay: %v\n%srecorded:\n%s%s", rerr, repOut.String(), recOut.String(), repErr.String())
			}
		})
	}
}

// TestRecordReplayNativeReadEndsAfterWait: a read that waited and then
// ended with the stream's end is recorded (task #725, a bug of part 4).
// conn_read asked whether the read had written an effect by comparing
// the program's effect count before and after it; another task's effect
// during the wait changed the count, so the end, a failure or a cancel
// of such a read wrote nothing and the replay diverged at the next call.
func TestRecordReplayNativeReadEndsAfterWait(t *testing.T) {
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
	src := filepath.Join(dir, "rd")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let l = os.net.listen("127.0.0.1:0")?
  let addr = l.addr()
  scope s {
    s.spawn(fn() {
      match l.accept() {
        Ok(c) => {
          let r = c.read(16)
          os.stdio.println("the server's read ended: ${r is Ok(None)}")
          c.close()
        }
        Err(e) => os.stdio.println("accept: ${e}")
      }
    })
    let c = os.net.dial(addr)?
    os.clock.sleep(30ms)
    let home = os.env.get("HOME_725R") ?? "none"
    os.stdio.println("main read the environment: ${home}")
    c.close()
  }
  l.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "rd.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if rec != "main read the environment: none\nthe server's read ended: true\n" {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	if !strings.Contains(string(data), `"op":"conn.read"`) {
		t.Errorf("the trace has no conn.read effect for the read that ended:\n%s", data)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%srecorded:\n%s%s", code, out.String(), rec, errOut.String())
	}
}

// recordReplayNative records the program text natively and replays it:
// the recording's exit status and output, the trace's text, and the
// replay's exit status, output and standard error.
func recordReplayNative(t *testing.T, name, prog string) (code int, rec, trace string, rcode int, rep, repErr string) {
	t.Helper()
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, name)
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name+".xotrace")
	var out, errOut bytes.Buffer
	code = run(t, []string{"run", "--backend=native", "--record=" + path, src}, &out, &errOut)
	rec = out.String()
	data, _ := os.ReadFile(path)
	out.Reset()
	errOut.Reset()
	rcode = run(t, []string{"replay", path}, &out, &errOut)
	return code, rec, string(data), rcode, out.String(), errOut.String()
}

// TestRecordReplayNativeFault: a recording of a program that faults has
// its end (task #725): the fault's exit status, the header redacted. A
// fault ended the process past the recorder, so the trace had no end
// line, its header still said "redacted": false and a replay could not
// say the run was the same (9 of 136 goldens in a sweep).
func TestRecordReplayNativeFault(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	code, rec, trace, rcode, rep, repErr := recordReplayNative(t, "fault", `fn main(os: Os) {
  let xs = [1, 2, 3]
  let n = (os.env.get("N_725F") ?? "7").len() + 6
  os.stdio.println("before the fault")
  os.stdio.println("${xs[n]}")
}
`)
	if code != 70 || rec != "before the fault\n" {
		t.Fatalf("the recording: exit %d, want 70\n%s", code, rec)
	}
	if !strings.Contains(trace, `{"end":{"code":70}}`) || !strings.Contains(trace, `"redacted":true`) {
		t.Errorf("the trace of a fault has no end or is not marked redacted:\n%s", trace)
	}
	if rcode != 70 || rep != rec || !strings.Contains(repErr, "xo replay: identical run: exit status 70") {
		t.Fatalf("replay: exit %d\n%s%s", rcode, rep, repErr)
	}
}

// TestRecordReplayNativeCallWaitingAtEnd: a call still waiting when the
// recording ended (an accept of a background task the program leaves
// behind when main returns) has no effect in the trace; a replay's task
// reaches the same call and waits there too, on nothing, until the
// program ends (task #725). It was a divergence: "the program calls
// net.accept(...), but the trace has no more effects".
func TestRecordReplayNativeCallWaitingAtEnd(t *testing.T) {
	xotool.NeedPorts(t)
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	code, rec, trace, rcode, rep, repErr := recordReplayNative(t, "waiting", `fn main(os: Os) ! {
  let l = os.net.listen("127.0.0.1:0")?
  os.tasks.spawn(fn() {
    match l.accept() {
      Ok(c) => c.close()
      Err(_) => {}
    }
  })
  os.clock.sleep(20ms)
  os.stdio.println("main is done; the accept still waits")
  os.proc.exit(0)
}
`)
	if code != 0 || rec != "main is done; the accept still waits\n" {
		t.Fatalf("the recording: exit %d\n%s", code, rec)
	}
	if strings.Contains(trace, `"op":"net.accept"`) {
		t.Fatalf("the accept ended in the recording; the test needs it waiting:\n%s", trace)
	}
	if rcode != 0 || rep != rec || !strings.Contains(repErr, "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%s%s", rcode, rep, repErr)
	}
}

// TestRecordNativeChildEnv: a recording's own variables are not handed
// to the children it starts (task #725). A child that was an Xo program
// built to record opened the same XO_RECORD file and emptied it: the
// parent's trace came out as the child's, or with a run of NUL bytes in
// it (two goldens of a sweep: "not an Xo trace", "line 683: not a JSON
// object").
func TestRecordNativeChildEnv(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	code, rec, trace, rcode, rep, repErr := recordReplayNative(t, "childenv", `fn main(os: Os) ! {
  let out = os.proc.cmd("sh", ["-c", "echo record [$XO_RECORD] build [$XO_RECORD_BUILD] replay [$XO_REPLAY]"]).output()?
  os.stdio.println((out.stdout.to_str() ?? "?").trim())
  os.stdio.println("the program's own: ${os.env.get("XO_RECORD") is None} ${os.env.vars().get("XO_REPLAY") is None}")
}
`)
	if code != 0 || rec != "record [] build [] replay []\nthe program's own: true true\n" {
		t.Fatalf("the recording: exit %d\n%s%s", code, rec, trace)
	}
	if rcode != 0 || rep != rec || !strings.Contains(repErr, "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%s%s", rcode, rep, repErr)
	}
}

// TestRecordReplayNativeFsMore: the file system calls a sweep of the
// goldens found unrecorded replay from the trace (task #725): a
// temporary directory's name, a hard link, same_file, a mapped read, an
// atomic write, a directory's entries and a walk. The directory is
// removed before the replay, so a call that reaches the file system
// fails there.
func TestRecordReplayNativeFsMore(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	setenv(t, "DIR_725P", work)
	src := filepath.Join(dir, "fsmore")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let out = os.stdio
  let base = os.fs.sub(os.env.get("DIR_725P").or_fault("set by the test"))
  let d = create_temp_dir(base, ".", "probe-")?
  out.println("temp ${d}")
  let root = base.sub(d)
  root.write("f.txt", b"hello")?
  root.write("g.txt", b"hello")?
  hard_link(root, "f.txt", "h.txt")?
  out.println("same f h ${same_file(root, "f.txt", "h.txt")?} f g ${same_file(root, "f.txt", "g.txt")?}")
  out.println("mapped ${read_mapped(root, "f.txt")?.len()}")
  write_atomic(root, "a.txt", b"atomic")?
  out.println("atomic ${root.read_text("a.txt")?}")
  out.println("entries ${read_dir_entries(root, ".")?.len()} walked ${walk_entries(root, ".")?.len()}")
  out.println("or ${read_or(root, "none.txt", b"dflt")?.len()} ${read_text_or(root, "f.txt", "x")?}")
  match hard_link(root, "g.txt", "h.txt") {
    Ok(_) => out.println("linked over a name?")
    Err(e) => out.println("link over a name: ${e}")
  }
  let f = root.open("f.txt")?
  match f.seek(-5) {
    Ok(n) => out.println("a seek before the start gave ${n}?")
    Err(e) => out.println("seek: ${e}")
  }
  f.close()?
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "fsmore.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "temp ") || !strings.Contains(rec, "same f h true f g false") || !strings.Contains(rec, "mapped 5") || !strings.Contains(rec, "atomic atomic") || !strings.Contains(rec, "or 4 hello") || !strings.Contains(rec, "link over a name: ") || !strings.Contains(rec, "seek: f.txt: invalid argument") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	if err := os.RemoveAll(work); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%srecorded:\n%s%s", code, out.String(), rec, errOut.String())
	}
}

// TestRecordReplayNativeGoldens: programs of internal/llvm's goldens
// that a sweep found not replaying, recorded and replayed natively
// (task #725): the output and the exit status are the recording's.
// std/tls's own connections (a replay runs the TLS engines on the
// recorded bytes with the recording's entropy: owner 2026-11-23, xw
// decision #321; they crashed in a replay before), a resumed session,
// mutual TLS, a deadline that passes, std/http's tls_state, std/dns's
// record lookups, a WebSocket, a listen an attenuated Net denies,
// std/sqlite (its C handles are integers that differ from run to run), a
// client trace's events and their times, a server's Date over HTTP/2.
// Timers (task #768): a replay fires each one where the recording did
// (`clock.timer`: after as many picks, at the running task's point, the
// timer by its number), so a gRPC call a deadline ends, 400 channel
// waits ended by 1 ms deadlines, a deadline around a budgeted loop and
// sleeps of several lengths replay; by the clock they diverged.
func TestRecordReplayNativeGoldens(t *testing.T) {
	xotool.NeedPorts(t)
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	for _, name := range []string{"tls_client", "tls_server", "tls_mtls", "tls_resume", "tls_deadline", "tls_ekm", "http_tls_state", "dns_records", "websocket", "net_only", "replay_sqlite_file", "http_client_trace", "metrics_client_trace", "http_stream_body_h2", "http_idle_pings", "http_idle_ping_dead", "http_h2_config", "pty_own_terminal", "term_stdio", "cmd_inherit", "proc_cmd", "grpc_calls", "deadline_chan_wait", "task_budget", "clock_timers", "websocket_deadline"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			golden, err := filepath.Abs(filepath.Join("..", "..", "internal", "llvm", "testdata", "golden", name))
			if strings.HasPrefix(name, "replay_") {
				// the test's own copy of a golden that a replay cannot run
				// as it stands (testdata/replay_sqlite_file/main.xo, #1056)
				golden, err = filepath.Abs(filepath.Join("testdata", name))
			}
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			src := filepath.Join(dir, name)
			if err := os.CopyFS(src, os.DirFS(golden)); err != nil {
				t.Fatal(err)
			}
			setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
			chdir(t, src)
			trace := filepath.Join(dir, name+".xotrace")
			var out, errOut bytes.Buffer
			code := run(t, []string{"run", "--backend=native", "--record=" + trace, "."}, &out, &errOut)
			rec := out.String()
			if rec == "" {
				t.Fatalf("the recording printed nothing: exit %d\n%s", code, errOut.String())
			}
			out.Reset()
			errOut.Reset()
			if rcode := run(t, []string{"replay", trace}, &out, &errOut); rcode != code || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run") {
				t.Fatalf("replay: exit %d (recorded %d)\n%srecorded:\n%s%s", rcode, code, out.String(), rec, errOut.String())
			}
		})
	}
}

// TestRecordDefaultBackend: `xo run --record` with no backend given
// records natively on linux and darwin (decision 0350 stage 5; owner
// 2026-11-23, xw decision #321), and with the Go backend for a program
// that uses a Go package. The trace's header says which.
func TestRecordDefaultBackend(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("the native recorder is on linux and darwin")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	record := func(name, prog string) (string, string) {
		src := filepath.Join(dir, name)
		if err := os.MkdirAll(src, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
			t.Fatal(err)
		}
		trace := filepath.Join(dir, name+".xotrace")
		var out, errOut bytes.Buffer
		if code := run(t, []string{"run", "--record=" + trace, src}, &out, &errOut); code != 0 {
			t.Fatalf("%s: run --record: exit %d\n%s\n%s", name, code, out.String(), errOut.String())
		}
		data, _ := os.ReadFile(trace)
		header, _, _ := strings.Cut(string(data), "\n")
		rec := out.String()
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("%s: replay: exit %d\n%srecorded:\n%s%s", name, code, out.String(), rec, errOut.String())
		}
		return header, rec
	}
	header, rec := record("plain", `fn main(os: Os) {
  os.stdio.println("rand ${os.rand.int(0, 1000000)}")
}
`)
	if !strings.Contains(header, `"backend":"native"`) || !strings.HasPrefix(rec, "rand ") {
		t.Errorf("a program is not recorded natively: %s", header)
	}
}
