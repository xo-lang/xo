package llvm

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// raceStdGoldens are goldens whose --race build (decision 0273 mode 2:
// the C library's heap, so ThreadSanitizer sees every free) showed a
// heap-use-after-free in std, each a raw address used after its value's
// last use (gotchas/raw-address-outlives-bytes.md), found by the
// 2026-11-02 race stress. A non-race build reads the freed bytes
// correctly until the block is reused, so only this build shows them.
var raceStdGoldens = []struct{ golden, site string }{
	// an h2 response's content-length string, freed before field copied it
	{"http_h2c_sniff", "h2w.field"},
	// a chunked request body, freed before it was appended to the request
	{"http_wire", "http1.x_put"},
	// a client frame's mask bytes, freed before they were read
	{"websocket", "WsConn.write_frame"},
	// the resolver configuration's host name and hosts file, freed before they were copied
	{"net_lookup_dial_timeout", "dns.config and dns.hosts_text"},
	// the inflater's output list, freed before a growing back reference copied it
	{"http_gzip", "raw.u8s_copy_back"},
}

// TestRaceStdNoUseAfterFree builds each of raceStdGoldens with --race on
// the arm64 backend and runs it once: no heap-use-after-free report. The
// runtime's known false reports (atomics on a record set up by another
// context, gotchas/tsan-fiber-switch-sync.md) are not checked here.
func TestRaceStdNoUseAfterFree(t *testing.T) {
	if runtime.GOOS != "linux" {
		// 2026-11-02: on darwin the h2w build passed without its fix too
		t.Skip("the use after free shows only in the Linux --race build (its heap is glibc's, which ThreadSanitizer intercepts)")
	}
	for _, g := range raceStdGoldens {
		g := g
		t.Run(g.golden, func(t *testing.T) {
			bin := raceBuild(t, filepath.Join("golden", g.golden), xotool.BackendArm64)
			dir := filepath.Join("testdata", "golden", g.golden)
			cmd := testtmp.Guard(exec.Command(bin))
			cmd.Dir = dir
			cmd.Env = append(append(os.Environ(), progEnv(dir)...), "TSAN_OPTIONS=halt_on_error=0:atexit_sleep_ms=0")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			_ = cmd.Run()
			if text := stderr.String(); strings.Contains(text, "heap-use-after-free") {
				if len(text) > 6000 {
					text = text[:6000]
				}
				t.Fatalf("a use after free (was in %s):\n%s", g.site, text)
			}
		})
	}
}

// raceInlinedGoldens are goldens whose --race build on the LLVM backend
// reported the runtime's own accesses as the program's races: xo's
// inliner copied std/native/llrt code into a program function, whose
// sanitize_thread then covered it (the 2026-11-05 race stress:
// hconn.tls_ops_set's CAS against its plain read in
// http.Server.with_protocols, pool.held in http.sput). func.xo emit
// marks those accesses !nosanitize, as the arm64 backend leaves them out
// (race.xo race_instrument). The trailer and server limit goldens also
// stopped on TSan's allocator CHECK before hserve.xo released its blocks
// at their prefix (gotchas/heap-large-prefix-not-malloc-address.md).
// lazy_const_cycle_tasks: two tasks' faults on one worker zeroed and
// copied the unwinder's per-thread scratch through the C library's
// memset and memcpy, which a --race build intercepts (unwind.xo
// zero_regs, scratch_copy; linux, 23 runs in 24).
// race_fault_msg_tasks: the same for a fault's message, which fault.xo at
// copies into the worker's message buffer (task #225, the 2026-11-17
// std/task race stress). race_debug_sched: debug's /sched read the
// counters with plain loads while rtstats.fiber_counted added to them
// atomically (task #225, the std/debug race stress).
var raceInlinedGoldens = []string{"http_h2_config", "http_trailers", "http_server_limits", "websocket_tls_deadline", "lazy_const_cycle_tasks", "race_fault_msg_tasks", "race_debug_sched"}

// TestRaceRuntimeInlinedUnchecked builds each of raceInlinedGoldens with
// --race on the LLVM backend and runs it once: no ThreadSanitizer report.
func TestRaceRuntimeInlinedUnchecked(t *testing.T) {
	for _, g := range raceInlinedGoldens {
		g := g
		t.Run(g, func(t *testing.T) {
			bin := raceBuild(t, filepath.Join("golden", g), xotool.BackendLLVM)
			dir := filepath.Join("testdata", "golden", g)
			cmd := testtmp.Guard(exec.Command(bin))
			cmd.Dir = dir
			cmd.Env = append(append(os.Environ(), progEnv(dir)...), "TSAN_OPTIONS=halt_on_error=0:atexit_sleep_ms=0")
			var stdout, stderr bytes.Buffer
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			_ = cmd.Run()
			if text := stderr.String(); strings.Contains(text, "ThreadSanitizer") {
				if len(text) > 6000 {
					text = text[:6000]
				}
				t.Fatalf("a ThreadSanitizer report:\n%s", text)
			}
		})
	}
}

// TestRaceRuntimeCallsNotForced checks http_h2_config's IR: a non-race
// build marks the call of srvh2c.install_h2c in http.Server.with_protocols
// alwaysinline (#6), a --race build does not (call.xo race_keeps_call).
// The forced inline put the runtime's code under with_protocols's
// sanitize_thread, and the optimizer dropped the !nosanitize of a load it
// speculated: the 2026-11-05 darwin race stress (1 run in 12, 13 in 24
// with the runtime's own accesses marked) reported hconn.tls_ops_set's
// table. Without the mark LLVM does not inline across the two functions'
// sanitize attributes.
func TestRaceRuntimeCallsNotForced(t *testing.T) {
	dir := filepath.Join("testdata", "golden", "http_h2_config")
	site := func(ir []byte) string {
		in := false
		for _, l := range strings.Split(string(ir), "\n") {
			if strings.HasPrefix(l, "define ") && strings.Contains(l, "@\"x.http.Server.with_protocols\"(") {
				in = true
				continue
			}
			if in && l == "}" {
				break
			}
			if in && strings.Contains(l, "@\"x.srvh2c.install_h2c\"(") {
				return l
			}
		}
		t.Fatal("no call of srvh2c.install_h2c in http.Server.with_protocols")
		return ""
	}
	plain, err := xotool.LLVMIR(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l := site(plain); !strings.Contains(l, ") #6") {
		t.Fatalf("the non-race call is not alwaysinline (the check below would prove nothing): %s", strings.TrimSpace(l))
	}
	race, err := xotool.LLVMIRRace(dir)
	if err != nil {
		t.Fatal(err)
	}
	if l := site(race); strings.Contains(l, ") #6") {
		t.Fatalf("--race forces the runtime's inline into an instrumented function: %s", strings.TrimSpace(l))
	}
}

// TestRaceRuntimeHandleRelease (task #437) checks http_h2_config's
// --race IR: the runtime's own releases of a handle (tasks.h_release,
// stop.h_release, h2srv.gone_close) go through obj.h_dec, which tells
// ThreadSanitizer the release before its decrement, and obj.h_free_n
// tells it the acquire before the free, as the generated drop code does
// (obj.dec_shared_race). The runtime is not instrumented in a --race
// build (decision 0273 mode 2), so without them ThreadSanitizer saw a
// free on one thread and an earlier read of the handle's count word on
// another with no order between them: TestRaceOrphanScope failed in 9
// of 34 gate runs on the 20 CPU hosts (the main thread's free in
// obj.h_free_n against the test fiber's read in ClientStream.read) and
// in none of 1,560 runs outside a gate, so this test reads the code.
func TestRaceRuntimeHandleRelease(t *testing.T) {
	ir, err := xotool.LLVMIRRace(filepath.Join("testdata", "golden", "http_h2_config"))
	if err != nil {
		t.Fatal(err)
	}
	body := func(name string) string {
		var b strings.Builder
		in := false
		for _, l := range strings.Split(string(ir), "\n") {
			if strings.HasPrefix(l, "define ") && strings.Contains(l, "@\"x."+name+"\"(") {
				in = true
				continue
			}
			if in && l == "}" {
				return b.String()
			}
			if in {
				b.WriteString(l)
				b.WriteByte('\n')
			}
		}
		t.Fatalf("no function %s in the IR", name)
		return ""
	}
	calls := func(fn, callee string) bool {
		return strings.Contains(body(fn), "@\"x."+callee+"\"(")
	}
	for _, fn := range []string{"tasks.h_release", "stop.h_release", "h2srv.gone_close"} {
		if !calls(fn, "obj.h_dec") {
			t.Errorf("%s does not release through obj.h_dec", fn)
		}
		if calls(fn, "rc.dec") {
			t.Errorf("%s decrements the count itself (rc.dec), with no release told to ThreadSanitizer", fn)
		}
	}
	dec := body("obj.h_dec")
	rel, d := strings.Index(dec, "@\"x.sanhook.release\"("), strings.Index(dec, "@\"x.rc.dec\"(")
	if rel < 0 || d < 0 || rel > d {
		t.Errorf("obj.h_dec does not call sanhook.release before rc.dec:\n%s", dec)
	}
	if !calls("obj.h_free_n", "sanhook.acquire") {
		t.Errorf("obj.h_free_n does not call sanhook.acquire before the free")
	}
}

// TestRaceHserveResumerStop (task #2667) stresses HTTP server scope
// cancellation with parked keep-alive connections under --race and
// XO_LOCKCHECK=1. Previously hserve.xo (cont_fire, kick_resumer, srv_stop)
// loaded SR_RESUMER under SR_RLOCK, released SR_RLOCK, and then called
// wake_resumer(w) -> pool.park_signal; the resumer task could wake, clear
// SR_RESUMER, exit, and free its xo_ctx via free_tc before park_signal ran,
// causing a TSan heap-use-after-free in x.pool.klock / x.pool.park_signal.
func TestRaceHserveResumerStop(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program with ThreadSanitizer")
	}
	if why := sanitizerRuns("-fsanitize=thread"); why != "" {
		t.Skipf("ThreadSanitizer does not run here: %s", why)
	}
	dir := t.TempDir()
	src := `use std/http

fn main(os: Os) {
  var r = http.router()
  r.handle("GET /ok", fn(_req) { http.text(200, "ok") })
  for _ in 0..20 {
    let l = os.net.listen("127.0.0.1:0").or_fault("listen")
    let srv = http.server(l, r)
    let addr = srv.addr()
    scope s {
      s.spawn_background(fn() {
        let _ = srv.serve().ignore_err("serve")
      })
      let c = http.client(os.net, timeout: 10s)
      let resp = c.send(http.new_request("GET", "http://${addr}/ok")).or_fault("get")
      if resp.status != 200 {
        fault("bad status ${resp.status}")
      }
    }
  }
  os.stdio.println("ok")
}
`
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module ex\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	ir, err := xotool.LLVMIRRace(dir)
	if err != nil {
		t.Fatal(err)
	}
	ll := filepath.Join(t.TempDir(), "prog.ll")
	if err := os.WriteFile(ll, ir, 0o644); err != nil {
		t.Fatal(err)
	}
	bin := tsanBuild(t, []string{"-Wno-override-module"}, []string{ll})
	cmd := testtmp.Guard(exec.Command(bin))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_LOCKCHECK=1", "TSAN_OPTIONS=halt_on_error=0:atexit_sleep_ms=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run failed: %v\nstdout: %s\nstderr: %s", err, stdout.String(), stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "ok" {
		t.Fatalf("unexpected stdout %q\nstderr: %s", stdout.String(), stderr.String())
	}
	if text := stderr.String(); strings.Contains(text, "ThreadSanitizer") {
		if len(text) > 6000 {
			text = text[:6000]
		}
		t.Fatalf("a ThreadSanitizer report:\n%s", text)
	}
}
