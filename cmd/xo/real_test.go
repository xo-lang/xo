package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestTestReal checks core 9.2: a test that names effects (`test "..."
// uses env`) is skipped by `xo test` and runs with real capabilities
// under `xo test --real`, where `os.env` reads the real environment.
func TestTestReal(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := filepath.Join(t.TempDir(), "realcap")
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn twice(n: Int) -> Int { n * 2 }\n",
		"lib_test.xo": "test \"pure\" { expect(twice(2)) == 4 }\n\n" +
			"test \"reads the real environment\" uses env {\n  expect(os.env.get(\"XO_AUDIT_REAL\")) == Some(\"yes\")\n}\n",
	})
	setenv(t, "XO_AUDIT_REAL", "yes")
	r := xo(t, "test", "-v", dir).want(0)
	if !strings.Contains(r.out+r.err, "reads the real environment") || !strings.Contains(r.out+r.err, "--real") {
		t.Errorf("without --real the test is not reported as skipped:\n%s\n%s", r.out, r.err)
	}
	r = xo(t, "test", "--real", "-v", "--json", dir).want(0)
	if !strings.Contains(r.out, "reads the real environment") || strings.Contains(r.out, `"skip"`) {
		t.Errorf("--real did not run the test:\n%s\n%s", r.out, r.err)
	}
	// it really reads the environment: another value fails it
	setenv(t, "XO_AUDIT_REAL", "no")
	r = xo(t, "test", "--real", dir).want(1)
	if !strings.Contains(r.out+r.err, "reads the real environment") {
		t.Errorf("failing real test:\n%s\n%s", r.out, r.err)
	}
}

// TestTestRealPropertyCases checks that a property test with real
// capabilities runs every case --cases asks for (task #1562): under
// --real it ran one case, so a --cases=3000 run took 0.05 s and read as
// a cached replay. Each case appends a line to a file the test names.
func TestTestRealPropertyCases(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds Go")
	}
	setenv(t, "XO_NO_SERVE", "1")
	setenv(t, "XO_TEST_CACHE", "off")
	dir := filepath.Join(t.TempDir(), "realprop")
	log := filepath.Join(t.TempDir(), "cases.log")
	setenv(t, "XO_CASES_LOG", log)
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn twice(n: Int) -> Int { n * 2 }\n",
		"lib_test.xo": "test \"counts its cases\" for g: testing.Gen uses (env, fs) {\n" +
			"  let n = g.int() % 10\n" +
			"  let p = os.env.get(\"XO_CASES_LOG\") ?? fault(\"no XO_CASES_LOG\")\n" +
			"  let old = os.fs.read(p).ok() ?? b\"\"\n" +
			"  os.fs.write(p, old + \"c\\n\".bytes()).ok() ?? fault(\"write\")\n" +
			"  expect(twice(n) % 2) == 0\n}\n",
	})
	for _, cases := range []int{1, 40} {
		if err := os.WriteFile(log, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		r := xo(t, "test", "--real", "--seed=1", fmt.Sprintf("--cases=%d", cases), dir).want(0)
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(b), "c\n"); got != cases {
			t.Errorf("--real --cases=%d ran %d cases:\n%s\n%s", cases, got, r.out, r.err)
		}
	}
}

// TestTestRealListenFirst checks a `xo test --real` test whose first
// network call is a listen (GitHub xo-lang/xo#13, task #1987): on Windows
// a test binary skips signals(), whose poller starts Winsock, so
// getaddrinfo failed with WSANOTINITIALISED ("listen tcp 127.0.0.1:0:
// server misbehaving") until resolve started Winsock itself (c3682ee8cf).
func TestTestRealListenFirst(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a test binary")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := filepath.Join(t.TempDir(), "listenfirst")
	modtest.WriteFiles(t, dir, map[string]string{
		"lib.xo": "pub fn one() -> Int { 1 }\n",
		"lib_test.xo": "test \"real listen\" uses net {\n  let listener = os.net.listen(\"127.0.0.1:0\")?\n" +
			"  defer { listener.close() }\n  expect(listener.addr().starts_with(\"127.0.0.1:\")) == true\n}\n",
	})
	r := xo(t, "test", "--real", "--fail-empty", "--count=1", "--json", dir)
	if r.code != 0 || !strings.Contains(r.out, `"pass"`) {
		t.Errorf("xo test --real of a first listen: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}

// TestRealChildIgnoresXoTest (task #2338): a built Xo program that a `xo
// test --real` test runs inherits XO_TEST, XO_TEST_REAL and XO_TEST_SEED,
// and must still behave as the built program: its Proc.notify
// subscription receives SIGTERM and it ends with status 0. Before, the
// runtime's entry read XO_TEST to tell a test binary and took the test
// world's signals (no SIGTERM handler and notify register), so SIGTERM
// ended the built child with its default action (status 143).
func TestRealChildIgnoresXoTest(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds programs")
	}
	if runtime.GOOS == "windows" {
		t.Skip("SIGTERM and sh")
	}
	setenv(t, "XO_NO_SERVE", "1")
	dir := t.TempDir()
	trapDir := filepath.Join(dir, "trap")
	bin := filepath.Join(dir, "trapbin")
	modtest.WriteFiles(t, trapDir, map[string]string{
		"xo.mod": "module example.com/lptrap\nedition preview\n",
		"main.xo": `fn main(os: Os) {
  let sigs = os.proc.notify([Signal.Interrupt, Signal.Terminate])
  os.stdio.println("armed")
  os.proc.run("sh", ["-c", "kill -TERM $PPID"]).or_fault("kill")
  match sigs.recv() {
    Some(Signal.Terminate) => os.stdio.println("got terminate")
    Some(_) => os.stdio.println("got another signal")
    None => os.stdio.println("closed")
  }
}
`,
	})
	if r := xo(t, "build", "-o", bin, trapDir); r.code != 0 {
		t.Fatalf("xo build: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
	testDir := filepath.Join(dir, "t")
	modtest.WriteFiles(t, testDir, map[string]string{
		"xo.mod":       "module example.com/lpreal\nedition preview\n",
		"trap_test.xo": fmt.Sprintf("test \"built child traps SIGTERM\" uses proc {\n  let r = os.proc.run(%q, [])?\n  expect(\"${r.code} ${r.stdout.to_str_lossy()}\") == \"0 armed\\ngot terminate\\n\"\n}\n", bin),
	})
	if r := xo(t, "test", "--real", testDir); r.code != 0 {
		t.Fatalf("xo test --real: exit %d\n%s\n%s", r.code, r.out, r.err)
	}
}

// TestTestRealStdFsHelpers (task #2563): std helpers that call Fs methods
// (write_atomic, path.eval_symlinks, Fs.glob, walk_dir) must route to the
// real OS filesystem under `xo test --real` even when linked from std's
// precompiled `--test` variant (separate compilation), while still routing
// to MemFs under plain `xo test` and for tests without `uses (fs)`.
func TestTestRealStdFsHelpers(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds std test variant and test binary")
	}
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlinks")
	}
	sepcompDefault(t)
	setenv(t, "XO_NO_SERVE", "1")
	setenv(t, "XO_TEST_CACHE", "off")
	// the cache on (a gate and the public CI export XO_BACKEND_CACHE=off,
	// and stdcache then refuses)
	setenv(t, "XO_BACKEND_CACHE", "on")

	// Ensure the precompiled std test variants exist so sepcomp links them
	// rather than falling back to a whole-program build.
	xo(t, "dev", "stdcache", "--test", "--conc=0").want(0)
	xo(t, "dev", "stdcache", "--test", "--conc=1").want(0)

	base := t.TempDir()
	waDir := filepath.Join(base, "wa_probe")
	lnDir := filepath.Join(base, "ln_probe")
	// Delete probe dirs before running so a pre-existing directory cannot mask the bug.
	_ = os.RemoveAll(waDir)
	_ = os.RemoveAll(lnDir)
	t.Cleanup(func() {
		_ = os.RemoveAll(waDir)
		_ = os.RemoveAll(lnDir)
	})

	dir := filepath.Join(base, "pkg")
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod": "module example.com/realfshelpers\nedition preview\n",
		"realfs_test.xo": fmt.Sprintf(`use std/path
use std/testing

test "memfs std fs helpers" {
  let d = %q
  os.fs.create_dir_all(d)?
  write_atomic(os.fs, "${d}/a", b"mem")?
  expect(os.fs.read("${d}/a")?) == b"mem"
  os.fs.write("${d}/real", b"1")?
  os.fs.symlink("${d}/real", "${d}/ln")?
  let resolved = path.eval_symlinks(os.fs, "${d}/ln")?
  expect(resolved.ends_with("real")) == true
}

test "real write_atomic" uses (fs) {
  let rc = testing.run_main(fn(o: Os) -> () ! Error {
    let d = %q
    o.fs.create_dir_all(d)?
    defer { let _ = o.fs.remove_all(d).ignore_err("cleanup") }
    write_atomic(o.fs, "${d}/a", b"real")?
    if o.fs.read("${d}/a")? != b"real" { fault("mismatch") }
    let matches = o.fs.glob("${d}/*")?
    if matches.len() != 1 { fault("glob len ${matches.len()}") }
    Ok(())
  }, os)
  expect(rc) == 0
}

test "real eval_symlinks" uses (fs) {
  let rc = testing.run_main(fn(o: Os) -> () ! Error {
    let d = %q
    o.fs.create_dir_all(d)?
    defer { let _ = o.fs.remove_all(d).ignore_err("cleanup") }
    o.fs.write("${d}/real", b"1")?
    o.fs.symlink("${d}/real", "${d}/ln")?
    let resolved = path.eval_symlinks(o.fs, "${d}/ln")?
    if !resolved.ends_with("real") { fault("eval ${resolved}") }
    Ok(())
  }, os)
  expect(rc) == 0
}
`, waDir, waDir, lnDir),
	})

	// 1. Plain `xo test`: MemFs test passes, real tests skipped, real disk untouched.
	r := xo(t, "test", "--count=1", dir).want(0)
	if !strings.Contains(r.out+r.err, "1 passed") {
		t.Fatalf("plain xo test did not pass memfs test:\n%s\n%s", r.out, r.err)
	}
	if _, err := os.Stat(waDir); !os.IsNotExist(err) {
		t.Fatalf("plain xo test touched real disk at %s", waDir)
	}

	// 2. `xo test --real`: sepcomp reuses std test variant and all 3 tests pass.
	_ = os.RemoveAll(waDir)
	_ = os.RemoveAll(lnDir)
	r = xo(t, "test", "--count=1", "--real", "--phase-times", dir).want(0)
	if !strings.Contains(r.out+r.err, "3 passed") {
		t.Fatalf("xo test --real did not pass all 3 tests:\n%s\n%s", r.out, r.err)
	}
	if !strings.Contains(r.out+r.err, "test=1 reused") {
		t.Fatalf("xo test --real did not reuse std test variant:\n%s\n%s", r.out, r.err)
	}
}

// statID is path's inode and device as Go's os.Stat gives them, the
// device as Xo's FileInfo says it: on Linux its major number in the high
// 32 bits and its minor in the low, elsewhere st_dev.
func statID(t *testing.T, path string) (ino, dev uint64) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	st := reflect.ValueOf(fi.Sys()).Elem() // *syscall.Stat_t, which Windows has not
	d := st.FieldByName("Dev")
	if d.CanInt() {
		dev = uint64(uint32(d.Int()))
	} else {
		dev = d.Uint()
	}
	if runtime.GOOS == "linux" {
		major := (dev>>8)&0xfff | (dev>>32)&^0xfff
		minor := dev&0xff | (dev>>12)&0xffffff00
		dev = major<<32 | minor
	}
	return st.FieldByName("Ino").Uint(), dev
}

// TestFsSubConfinementAndFileInfo (task #2568):
//  1. Fs.sub rejects symlink escapes (relative, absolute, and intermediate dir
//     symlinks) on open/read/write/stat/remove/rename/sub while allowing
//     in-root symlinks and lazy sub on nonexistent dirs.
//  2. FileInfo populates mode, inode, and device consistently between
//     fs.stat() and File.stat() with distinct inodes for different files.
//
// Verified in MemFs (`xo test`), real OS (`xo test --real`), and LLVM.
func TestFsSubConfinementAndFileInfo(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds and runs test binaries")
	}
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlinks and permissions")
	}
	setenv(t, "XO_NO_SERVE", "1")
	setenv(t, "XO_TEST_CACHE", "off")

	base := t.TempDir()
	realRoot := filepath.Join(base, "real_case")
	_ = os.RemoveAll(realRoot)
	t.Cleanup(func() { _ = os.RemoveAll(realRoot) })

	// What Go's os.Stat says of one file: on Linux the inode was the
	// file's access time and the device a part of it (fixed 2026-12-23), so
	// that two files differ is not enough to check.
	known := filepath.Join(base, "known.txt")
	if err := os.WriteFile(known, []byte("known"), 0o644); err != nil {
		t.Fatal(err)
	}
	ino, dev := statID(t, known)

	dir := filepath.Join(base, "pkg")
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod": "module example.com/fssubinfo\nedition preview\n",
		"fssub_test.xo": fmt.Sprintf(`fn is_denied[T](r: Result[T, FsErr]) -> Bool {
  match r {
    Err(FsErr.Denied(..)) => true
    _ => false
  }
}

fn check_fileinfo(fs: Fs, d: Str, check_dev: Bool) -> () ! Error {
  fs.create_dir_all(d)?
  let pa = "${d}/a.txt"
  let pb = "${d}/b.txt"
  fs.write(pa, b"hello")?
  fs.set_mode(pa, 0o600)?
  fs.write(pb, b"world")?
  let sa = fs.stat(pa)? ?? fault("missing a")
  let sb = fs.stat(pb)? ?? fault("missing b")
  let f = fs.open(pa)?
  defer { f.close().ignore_err("close") }
  let fa = f.stat()?
  if sa.mode != 0o600 || fa.mode != 0o600 { fault("mode mismatch: sa=${sa.mode} fa=${fa.mode}") }
  if sa.inode <= 0 || fa.inode != sa.inode { fault("inode mismatch: sa=${sa.inode} fa=${fa.inode}") }
  if sa.device != fa.device { fault("device mismatch: sa=${sa.device} fa=${fa.device}") }
  if check_dev && sa.device == 0 { fault("expected non-zero device on real OS") }
  if sb.inode <= 0 || sb.inode == sa.inode { fault("distinct files share inode: ${sa.inode} vs ${sb.inode}") }
  Ok(())
}

fn check_sub_confinement(fs: Fs, d: Str) -> () ! Error {
  let outside = "${d}/outside"
  let sandbox = "${d}/sandbox"
  fs.create_dir_all(outside)?
  fs.create_dir_all("${sandbox}/a")?
  fs.write("${outside}/secret.txt", b"topsecret")?
  fs.write("${sandbox}/ok.txt", b"inside")?
  fs.symlink("../outside/secret.txt", "${sandbox}/esc_rel")?
  fs.symlink("${outside}/secret.txt", "${sandbox}/esc_abs")?
  fs.symlink("../outside", "${sandbox}/esc_dir")?
  fs.symlink("../ok.txt", "${sandbox}/a/in_link")?

  let sub = fs.sub(sandbox)
  // Relative & absolute symlink escapes denied on open, read, write, stat.
  if !is_denied(sub.open("esc_rel")) { fault("open esc_rel not denied") }
  if !is_denied(sub.read("esc_rel")) { fault("read esc_rel not denied") }
  if !is_denied(sub.write("esc_rel", b"x")) { fault("write esc_rel not denied") }
  if !is_denied(sub.stat("esc_rel")) { fault("stat esc_rel not denied") }
  if !is_denied(sub.open("esc_abs")) { fault("open esc_abs not denied") }
  if !is_denied(sub.read("esc_abs")) { fault("read esc_abs not denied") }
  if !is_denied(sub.write("esc_abs", b"x")) { fault("write esc_abs not denied") }
  if !is_denied(sub.stat("esc_abs")) { fault("stat esc_abs not denied") }
  // Intermediate directory symlink escape denied on read, write, stat, remove, rename, sub.
  if !is_denied(sub.read("esc_dir/secret.txt")) { fault("read esc_dir not denied") }
  if !is_denied(sub.write("esc_dir/new.txt", b"x")) { fault("write esc_dir not denied") }
  if !is_denied(sub.stat("esc_dir/secret.txt")) { fault("stat esc_dir not denied") }
  if !is_denied(sub.remove("esc_dir/secret.txt")) { fault("remove esc_dir not denied") }
  if !is_denied(sub.rename("esc_dir/secret.txt", "stolen.txt")) { fault("rename from esc_dir not denied") }
  if !is_denied(sub.rename("ok.txt", "esc_dir/moved.txt")) { fault("rename to esc_dir not denied") }
  if !is_denied(sub.sub("esc_dir").read("secret.txt")) { fault("sub(esc_dir) not denied") }
  // Outside secret must be untouched.
  if fs.read("${outside}/secret.txt")? != b"topsecret" { fault("outside secret modified") }
  // Normal in-root symlink still works.
  if sub.read("a/in_link")? != b"inside" { fault("in-root symlink read failed") }
  if sub.stat("a/in_link")?.is_none() { fault("in-root symlink stat failed") }
  // Lazy infallible sub on nonexistent directory still works.
  let lazy = sub.sub("not_yet")
  lazy.create_dir_all(".")?
  lazy.write("f.txt", b"ok")?
  if lazy.read("f.txt")? != b"ok" { fault("lazy sub failed") }
  Ok(())
}

test "memfs fileinfo and sub confinement" {
  check_fileinfo(os.fs, "/mem_fi", false)?
  check_sub_confinement(os.fs, "/mem_sub")?
}

test "real fileinfo and sub confinement" uses (fs) {
  let known = %q
  let k = os.fs.stat(known)? ?? fault("missing known")
  let kf = os.fs.open(known)?
  defer { kf.close().ignore_err("close") }
  let o = kf.stat()?
  expect((k.inode, k.device)) == (%d, %d)
  expect((o.inode, o.device)) == (%d, %d)
  let d = %q
  defer { let _ = os.fs.remove_all(d).ignore_err("cleanup") }
  check_fileinfo(os.fs, "${d}/fi", true)?
  check_sub_confinement(os.fs, "${d}/sub")?
}
`, known, ino, dev, ino, dev, realRoot),
	})

	// 1. MemFs mode
	r := xo(t, "test", "--count=1", dir).want(0)
	if !strings.Contains(r.out+r.err, "1 passed") {
		t.Fatalf("plain xo test failed:\n%s\n%s", r.out, r.err)
	}
	// 2. Real OS mode (native backend)
	r = xo(t, "test", "--count=1", "--real", dir).want(0)
	if !strings.Contains(r.out+r.err, "2 passed") {
		t.Fatalf("xo test --real (native) failed:\n%s\n%s", r.out, r.err)
	}
	// 3. Real OS mode (LLVM backend)
	r = xo(t, "test", "--count=1", "--real", "--backend=llvm", dir).want(0)
	if !strings.Contains(r.out+r.err, "2 passed") {
		t.Fatalf("xo test --real (llvm) failed:\n%s\n%s", r.out, r.err)
	}
}

// TestProcStdinConcurrentFeed verifies that Cmd.stdin(data) feeds input
// exactly once (byte-for-byte, no duplicates, no double-close/free) when
// one task calls child.read while another calls child.read_err, both when
// stderr receives data (tee /dev/stderr), when stdout only receives data
// (cat), and when stderr closes early while stdin still has data left.
func TestProcStdinConcurrentFeed(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("spawns child processes with 1 MiB stdin")
	}
	if runtime.GOOS == "windows" {
		t.Skip("POSIX tee/cat/sh")
	}
	dir := writeFiles(t, map[string]string{
		"main.xo": `fn check_case(os: Os, label: Str, cmd: Str, args: List[Str], data: Bytes, want_err: Bool) -> () ! ProcErr uses proc, stdio {
  let child = os.proc.cmd(cmd, args).stdin(data).spawn()?
  let err_task = os.tasks.spawn(fn() -> Bytes uses proc {
    var eb = BytesBuilder.new()
    while let Ok(Some(chunk)) = child.read_err(32768) {
      eb.write(chunk)
    }
    eb.freeze()
  })
  var ob = BytesBuilder.new()
  while let Ok(Some(chunk)) = child.read(32768) {
    ob.write(chunk)
  }
  let got_err = err_task.await
  let code = child.wait()?
  if code != 0 {
    fault("${label}: exit code ${code}")
  }
  let got_out = ob.freeze()
  if got_out.len() != data.len() {
    fault("${label}: stdout len ${got_out.len()} != ${data.len()}")
  }
  if got_out != data {
    fault("${label}: stdout bytes differ")
  }
  if want_err {
    if got_err.len() != data.len() {
      fault("${label}: stderr len ${got_err.len()} != ${data.len()}")
    }
    if got_err != data {
      fault("${label}: stderr bytes differ")
    }
  } else if got_err.len() != 0 {
    fault("${label}: unexpected stderr len ${got_err.len()}")
  }
  Ok(())
}

fn main(os: Os) -> () ! ProcErr uses proc, stdio {
  let data = "0123456789abcdef".repeat(65536).bytes()
  for i in 0..3 {
    check_case(os, "tee-${i}", "tee", ["/dev/stderr"], data, true)?
  }
  check_case(os, "cat", "cat", [], data, false)?
  check_case(os, "stderr-closed", "sh", ["-c", "exec 2>&-; cat"], data, false)?
  os.stdio.println("ok ${data.len()}")
  Ok(())
}
`,
	})
	r := xo(t, "run", dir).want(0)
	if strings.TrimSpace(r.out) != "ok 1048576" {
		t.Fatalf("unexpected output: %q (stderr: %s)", r.out, r.err)
	}
}

// Regression test for task #2602: waiting in Child.read on a quiet child must
// not busy-spin a CPU core (on Windows, wait_events rounded sub-ms waits down
// to 0 ms while step_wait slept 1 ms at a time).
func TestProcChildReadIdleLowCPU(t *testing.T) {
	t.Parallel()
	var childCmd, childArgs string
	if runtime.GOOS == "windows" {
		childCmd = `"powershell.exe"`
		childArgs = `["-NoProfile", "-Command", "Start-Sleep -Milliseconds 1500"]`
	} else {
		childCmd = `"sleep"`
		childArgs = `["1.5"]`
	}
	dir := filepath.Join(t.TempDir(), "quietread")
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod": "module example/quietread\n",
		"main.xo": fmt.Sprintf(`fn main(os: Os) -> () ! ProcErr uses proc, stdio {
  let ch = os.proc.cmd(%s, %s).spawn()?
  let _ = ch.read(100)?
  let _ = ch.wait()?
  os.stdio.println("done")
  Ok(())
}
`, childCmd, childArgs),
	})
	bin := filepath.Join(t.TempDir(), "quietread")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	xo(t, "build", "-o", bin, dir).want(0)
	cmd := exec.Command(bin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run failed: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "done" {
		t.Fatalf("unexpected output: %q", out)
	}
	cpu := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	if cpu > 400*time.Millisecond {
		t.Fatalf("idle Child.read burned %v CPU time (user %v, sys %v); expected < 400ms",
			cpu, cmd.ProcessState.UserTime(), cmd.ProcessState.SystemTime())
	}
}

// Regression test for task #2604: Child.write on a full pipe must not spin at
// 100% CPU after the child's read deadline (CH_RDL) has passed.
func TestProcChildWriteAfterReadDeadlineLowCPU(t *testing.T) {
	t.Parallel()
	var childCmd, childArgs string
	if runtime.GOOS == "windows" {
		childCmd = `"powershell.exe"`
		childArgs = `["-NoProfile", "-Command", "Start-Sleep -Milliseconds 1500"]`
	} else {
		childCmd = `"sleep"`
		childArgs = `["1.5"]`
	}
	dir := filepath.Join(t.TempDir(), "writedl")
	modtest.WriteFiles(t, dir, map[string]string{
		"xo.mod": "module example/writedl\n",
		"main.xo": fmt.Sprintf(`fn main(os: Os) -> () ! ProcErr uses proc, clock, stdio {
  let ch = os.proc.cmd(%s, %s).spawn()?
  ch.set_read_deadline(os.clock, Some(os.clock.now() + 1ms))
  ch.read(100).ignore_err("expected read timeout")
  os.clock.sleep(10ms)
  let payload = "0123456789abcdef".repeat(65536).bytes()
  ch.write(payload).ignore_err("child exits without reading stdin")
  ch.wait().ignore_err("child exit")
  os.stdio.println("done")
  Ok(())
}
`, childCmd, childArgs),
	})
	bin := filepath.Join(t.TempDir(), "writedl")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	xo(t, "build", "-o", bin, dir).want(0)
	cmd := exec.Command(bin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run failed: %v\n%s", err, out)
	}
	if strings.TrimSpace(string(out)) != "done" {
		t.Fatalf("unexpected output: %q", out)
	}
	cpu := cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
	if cpu > 400*time.Millisecond {
		t.Fatalf("blocked Child.write after read deadline burned %v CPU time (user %v, sys %v); expected < 400ms",
			cpu, cmd.ProcessState.UserTime(), cmd.ProcessState.SystemTime())
	}
}
