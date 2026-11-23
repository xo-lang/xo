package main

import (
	"bytes"
	"fmt"
	"io"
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
// not ready"); it is the effect proc.signal 7 now, handed over between
// two tasks where the recording got it.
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
	if !strings.Contains(string(data), `"op":"proc.signal","a":[7,`) {
		t.Errorf("the trace has no stop (proc.signal 7):\n%s", data)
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
