package main

import (
	"bufio"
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

// TestRecordReplayNativeNetRest: the rest of a TCP program is recorded
// and replayed (task #725): a host lookup that answers and one that
// fails, a connection's own and peer addresses (a replay's connection is
// a stand-in, so they come from the trace), close_write, and a read
// deadline, which a replay does not arm.
func TestRecordReplayNativeNetRest(t *testing.T) {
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
	src := filepath.Join(dir, "net")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let lo = os.net.lookup_host("localhost")?
  os.stdio.println("localhost: ${lo.join(" ")}")
  match os.net.lookup_host("no-such-host-725.invalid") {
    Ok(a) => os.stdio.println("found ${a.len()}?")
    Err(e) => os.stdio.println("lookup failed: ${e}")
  }
  let l = os.net.listen("127.0.0.1:0")?
  let addr = l.addr()
  scope s {
    s.spawn(fn() {
      match l.accept() {
        Ok(c) => {
          os.stdio.println("server at ${c.local_addr()}")
          let got = c.read(64).ok() ?? None
          let _w = c.write(got ?? b"").ok()
          let _s = c.close_write().ok()
          c.close()
        }
        Err(e) => os.stdio.println("accept: ${e}")
      }
    })
    let c = os.net.dial(addr)?
    os.stdio.println("client ${c.local_addr()} to ${c.remote_addr()}")
    c.set_read_deadline(os.clock, Some(os.clock.now() + 5s))
    c.write(b"ping")?
    let back = c.read(64)? ?? b""
    os.stdio.println("back ${back.to_str() ?? "?"} then end ${c.read(64)? is None}")
    c.set_linger(None)?
    c.close()
  }
  l.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "net.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "localhost: ") || !strings.Contains(rec, "lookup failed: ") || !strings.Contains(rec, "back ping then end true") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	for _, op := range []string{"net.lookup_host", "conn.addr", "conn.close_write", "conn.set_linger"} {
		if !strings.Contains(string(data), `"op":"`+op+`"`) {
			t.Errorf("the trace has no %s effect:\n%s", op, data)
		}
	}
	// the ports the system picked are printed again: the addresses are the
	// trace's, not the stand-in's
	for i := 0; i < 3; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0 (") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}

// TestRecordReplayNativeUdp: datagrams are recorded and replayed (task
// #725): a replay opens no socket, and prints the ports the recording's
// sockets got, the datagrams and their senders.
func TestRecordReplayNativeUdp(t *testing.T) {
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
	src := filepath.Join(dir, "udp")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `use std/udp

fn main(os: Os) ! {
  let server = udp.listen(os.net, "127.0.0.1:0")?
  let addr = server.local_addr()
  let client = udp.dial(os.net, addr)?
  os.stdio.println("server ${addr} client ${client.local_addr()}")
  client.write(b"ping")?
  let (got, from) = server.read_from()?
  os.stdio.println("server got ${got.to_str() ?? "?"} from ${from}")
  server.write_to(b"pong \u{0}", from)?
  let back = client.read(4)?
  os.stdio.println("client got ${back.len()} bytes: ${back.to_str() ?? "?"}")
  match server.write_to(b"x", "127.0.0.1") {
    Ok(_) => os.stdio.println("sent with no port?")
    Err(e) => os.stdio.println("write_to: ${e}")
  }
  match server.read() {
    Ok(_) => os.stdio.println("read on a listener?")
    Err(e) => os.stdio.println("read: ${e}")
  }
  client.close()
  server.close()
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "udp.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.Contains(rec, "server got ping from 127.0.0.1:") || !strings.Contains(rec, "client got 4 bytes: pong") || !strings.Contains(rec, "write_to: ") || !strings.Contains(rec, "read: ") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	for op, n := range map[string]int{"udp.open": 2, "udp.addr": 2, "udp.read": 2, "udp.write": 2} {
		if got := strings.Count(string(data), `"op":"`+op+`"`); got < n {
			t.Errorf("the trace has %d %s effects, want at least %d:\n%s", got, op, n, data)
		}
	}
	for i := 0; i < 3; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}

// TestRecordReplayNativeSignals: signals that reach Proc.notify's
// subscribers are recorded and replayed (task #725), with the program of
// the signal_notify golden (it sends itself Hangup, User1 and Interrupt
// through a child, then User2 later): a recording hands each to the channels between two
// tasks and keeps it as a proc.signal effect with its place; a replay
// starts no child, gets no signal and hands over the trace's.
func TestRecordReplayNativeSignals(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "sig")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog, err := os.ReadFile(filepath.Join("..", "..", "internal", "llvm", "testdata", "golden", "signal_notify", "main.xo"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), prog, 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "sig.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	for _, want := range []string{"Hangup", "User1", "Interrupt"} {
		if !strings.Contains(rec, want) {
			t.Fatalf("the recording's output has no %s:\n%s", want, rec)
		}
	}
	data, _ := os.ReadFile(trace)
	if got := strings.Count(string(data), `"op":"proc.signal"`); got != 4 {
		t.Errorf("the trace has %d proc.signal effects, want 4 (Hangup, User1, Interrupt, then User2 from a child left behind):\n%s", got, data)
	}
	for i := 0; i < 3; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}

// TestRecordReplayNativeProcIds: the process's own ids, its usage and a
// signal sent are recorded and replayed (task #725): a replay is another
// process and prints the recorded ids; it sends no signal (the recorded
// pid is some other process now) and starts no child, and the child the
// recording ended with TERM ends the same way in the trace.
func TestRecordReplayNativeProcIds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "ids")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  os.stdio.println("pid ${os.proc.pid()} ppid ${os.proc.ppid()}")
  let u = os.proc.usage()
  os.stdio.println("usage rss ${u.max_rss} user ${u.user.nanos()} children ${os.proc.children_usage().max_rss}")
  match os.proc.kill(999999999, "TERM") {
    Ok(_) => os.stdio.println("killed nothing?")
    Err(e) => os.stdio.println("kill: ${e}")
  }
  let c = os.proc.cmd("sleep", ["30"]).spawn()?
  os.proc.kill(c.pid(), "TERM")?
  os.stdio.println("child ${c.pid()} ended with ${c.wait()?}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "ids.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.HasPrefix(rec, "pid ") || !strings.Contains(rec, "kill: ") || !strings.Contains(rec, " ended with 143\n") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	for _, op := range []string{"proc.pid", "proc.ppid", "proc.usage", "proc.children_usage", "proc.kill"} {
		if !strings.Contains(string(data), `"op":"`+op+`"`) {
			t.Errorf("the trace has no %s effect:\n%s", op, data)
		}
	}
	// the recorded process numbers, its memory and its child's are printed
	// again by another process
	for i := 0; i < 2; i++ {
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0 (") {
			t.Fatalf("replay %d: exit %d\n%srecorded:\n%s%s", i+1, code, out.String(), rec, errOut.String())
		}
	}
}

// TestRecordReplayNativeLocksInterfaces: file locks and the machine's
// network interfaces are recorded and replayed (task #725): a replay
// locks no file (the lock it holds is no lock, and the file is not there)
// and lists the recorded machine's interfaces.
func TestRecordReplayNativeLocksInterfaces(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	work := filepath.Join(dir, "work")
	src := filepath.Join(dir, "locks")
	for _, d := range []string{work, src} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	setenv(t, "XO_REC_WORK", work)
	prog := `fn main(os: Os) ! {
  let d = os.env.get("XO_REC_WORK").or_fault("set by the test")
  var names: List[Str] = []
  for i in os.net.interfaces()? {
    names.push("${i.name}:${i.mtu}:${i.flags.loopback}:${i.flags.up}:${i.addrs.len()}")
  }
  os.stdio.println("interfaces ${names.join(" ")}")
  os.fs.write("${d}/lockfile", b"")?
  let l = os.fs.lock("${d}/lockfile")?
  let again = os.fs.try_lock("${d}/lockfile")?
  os.stdio.println("locked; a second try got it: ${again is Some(_)}")
  l.unlock()
  let after = os.fs.try_lock("${d}/lockfile")?
  os.stdio.println("after unlock a try got it: ${after is Some(_)}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "locks.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if !strings.HasPrefix(rec, "interfaces ") || !strings.Contains(rec, ":true:") || !strings.Contains(rec, "locked; a second try got it: false\nafter unlock a try got it: true\n") {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	if strings.Count(string(data), `"op":"fs.lock"`) != 3 || !strings.Contains(string(data), `"op":"net.interfaces"`) {
		t.Errorf("the trace's fs.lock and net.interfaces effects:\n%s", data)
	}
	lockfile := filepath.Join(work, "lockfile")
	if err := os.Remove(lockfile); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0 (") {
		t.Fatalf("replay: exit %d\n%srecorded:\n%s%s", code, out.String(), rec, errOut.String())
	}
	if _, err := os.Stat(lockfile); err == nil {
		t.Errorf("the replay made %s: it locks no file", lockfile)
	}
}

// TestRecordReplayNativeSources: a native trace's header names the
// sources it was recorded from, and a replay says which changed since
// (task #725): none for the same sources, a changed file and an added
// one by name after an edit.
func TestRecordReplayNativeSources(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program twice")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "app")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	mainXo := filepath.Join(src, "main.xo")
	prog := "fn main(os: Os) {\n  os.stdio.println(\"n ${os.rand.int(0, 100)}\")\n}\n"
	if err := os.WriteFile(mainXo, []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "xo.mod"), []byte("module app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "app.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	data, _ := os.ReadFile(trace)
	header := strings.SplitN(string(data), "\n", 2)[0]
	if !strings.Contains(header, `"sources":{"main.xo":"`) || !strings.Contains(header, `"xo.mod":"`) || !strings.Contains(header, `"id":"`) {
		t.Fatalf("the header does not name the sources:\n%s", header)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || strings.Contains(errOut.String(), "the sources changed") {
		t.Fatalf("replay of unchanged sources: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	if err := os.WriteFile(mainXo, []byte(prog+"// a comment\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "extra.xo"), []byte("fn helper() -> Int { 1 }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	errOut.Reset()
	code := run(t, []string{"replay", trace}, &out, &errOut)
	if code != 0 || !strings.Contains(errOut.String(), "xo replay: warning: the sources changed since the recording (build ") || !strings.Contains(errOut.String(), "  extra.xo (added)\n") || !strings.Contains(errOut.String(), "  main.xo (changed)\n") || strings.Contains(errOut.String(), "xo.mod (") {
		t.Errorf("replay after an edit: exit %d, want a warning naming extra.xo (added) and main.xo (changed) only\n%s", code, errOut.String())
	}
}

// TestRecordReplayNativeSecrets: a native recording redacts the values
// the program wraps in Secret (task #725; owner decision 2026-11-22, xw
// #320). A line written after the value became a Secret never holds it;
// the end of the run redacts the lines written before (the env.get that
// read it), names the variable it came from and marks the header
// redacted; a replay takes the value from the environment again and
// ends with status 3 naming the variable when it is not there.
func TestRecordReplayNativeSecrets(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	const secret = "s3cr3t-725-\"value\""
	setenv(t, "TOKEN_725", secret)
	src := filepath.Join(dir, "sec")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let plain = os.env.get("HOME_725") ?? "none"
  let tok = Secret.new(os.env.get("TOKEN_725").or_fault("set by the test"))
  os.stdio.println("token ${tok} plain ${plain}")
  let out = os.proc.run("sh", ["-c", "printf %s \"$1\" | wc -c", "sh", tok.reveal()])?
  os.stdio.println("bytes ${(out.stdout.to_str() ?? "?").trim()}")
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(dir, "sec.xotrace")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"run", "--backend=native", "--record=" + trace, src}, &out, &errOut); code != 0 {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, out.String(), errOut.String())
	}
	rec := out.String()
	if rec != "token <redacted> plain none\nbytes 18\n" {
		t.Fatalf("the recording's output:\n%s", rec)
	}
	data, _ := os.ReadFile(trace)
	text := string(data)
	lines := strings.Split(text, "\n")
	if strings.Contains(text, "s3cr3t-725") {
		t.Errorf("the trace holds the secret:\n%s", text)
	}
	if !strings.Contains(lines[0], `"redacted":true`) {
		t.Errorf("the header does not say redacted: %s", lines[0])
	}
	if len(lines) < 2 || !strings.HasPrefix(lines[1], `{"secret":1,"src":"env:TOKEN_725","at":"main.xo:3`) {
		t.Errorf("no secret line after the header naming TOKEN_725:\n%s", text)
	}
	if strings.Count(text, "<redacted:1>") != 2 {
		t.Errorf("want <redacted:1> twice (env.get's result, the command's argument):\n%s", text)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec || !strings.Contains(errOut.String(), "xo replay: identical run: exit status 0") {
		t.Fatalf("replay: exit %d\n%srecorded:\n%s%s", code, out.String(), rec, errOut.String())
	}
	// the value under the name the trace gives every secret
	unset := func(key string) {
		testEnvMu.Lock()
		delete(envOf(t).vars, key)
		testEnvMu.Unlock()
	}
	unset("TOKEN_725")
	setenv(t, "XO_REPLAY_SECRET_1", secret)
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec {
		t.Fatalf("replay with XO_REPLAY_SECRET_1: exit %d\n%s%s", code, out.String(), errOut.String())
	}
	unset("XO_REPLAY_SECRET_1")
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"replay", trace}, &out, &errOut); code != 3 || !strings.Contains(errOut.String(), `the trace redacts secret 1 (the value of env.get("TOKEN_725") at main.xo:3`) || !strings.Contains(errOut.String(), "set TOKEN_725 (or XO_REPLAY_SECRET_1) to replay it") {
		t.Fatalf("replay with no value: exit %d, want 3 naming TOKEN_725\n%s%s", code, out.String(), errOut.String())
	}
}

// TestRecordNativeKilledRunSecrets: what a killed recording leaves (task
// #725, xw #320): the header still says "redacted": false, so `xo
// replay` warns; the lines written after the program made its Secret do
// not hold the value, and the one written before does (the env.get that
// read it: the gap spec toolchain 11.3 states).
func TestRecordNativeKilledRunSecrets(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "sec")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	prog := `fn main(os: Os) ! {
  let tok = Secret.new(os.env.get("TOKEN_725K").or_fault("set by the test"))
  let out = os.proc.run("sh", ["-c", "printf %s \"$1\" | wc -c", "sh", tok.reveal()])?
  os.stdio.println("ready ${(out.stdout.to_str() ?? "?").trim()}")
  let _l = os.stdio.read_line()?
}
`
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "sec.bin")
	var out, errOut bytes.Buffer
	if code := run(t, []string{"build", "--backend=native", "--seed=1", "-o", bin, src}, &out, &errOut); code != 0 {
		t.Fatalf("build: exit %d\n%s", code, errOut.String())
	}
	trace := filepath.Join(dir, "killed.xotrace")
	cmd := testtmp.Guard(exec.Command(bin))
	cmd.Env = append(os.Environ(), "XO_RECORD="+trace, "TOKEN_725K=k1ll3d-725-value")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(stdout).ReadString('\n')
	// the test's own child, by the handle it started it with
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if line != "ready 16\n" {
		t.Fatalf("the program printed %q before it was killed, want ready 16", line)
	}
	data, _ := os.ReadFile(trace)
	lines := strings.Split(string(data), "\n")
	if !strings.Contains(lines[0], `"redacted":false`) {
		t.Errorf("a killed run's header: %s", lines[0])
	}
	var get, cmdLine string
	for _, l := range lines {
		if strings.Contains(l, `"op":"env.get"`) {
			get = l
		}
		if strings.Contains(l, `"op":"proc.run"`) {
			cmdLine = l
		}
	}
	if !strings.Contains(get, "k1ll3d-725-value") {
		t.Errorf("the env.get line (written before the value was a Secret) is the stated gap; got %s", get)
	}
	if cmdLine == "" || strings.Contains(cmdLine, "k1ll3d-725") || !strings.Contains(cmdLine, "<redacted:1>") {
		t.Errorf("the command's line, written after the Secret was made, must not hold it: %s", cmdLine)
	}
	r := testtmp.Guard(exec.Command(bin))
	r.Env = append(os.Environ(), "XO_REPLAY="+trace, "TOKEN_725K=k1ll3d-725-value")
	got, _ := r.CombinedOutput()
	if !strings.Contains(string(got), "was not finished by its recording") {
		t.Errorf("a replay of a killed run's trace does not warn:\n%s", got)
	}
}
