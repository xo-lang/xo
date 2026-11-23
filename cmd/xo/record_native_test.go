package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestRecordReplayNative: `xo run --backend=native --record` writes a
// trace without the Go backend and `xo replay` replays it natively
// (decision 0350 stage 4, task #725): the same output and status, the
// effects answered from the trace (a file the program wrote is not
// written again, the random number and the clock are the recorded
// ones), a program whose main returns and one that ends in an error, and
// the two ways a trace stops matching, each with status 3: a recorded
// call that differs and a trace that ends early.
func TestRecordReplayNative(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds four programs")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	write := func(name, src string) string {
		d := filepath.Join(dir, name)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "main.xo"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return d
	}
	xo := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := run(t, args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	work := filepath.Join(dir, "work")
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	setenv(t, "XO_REC_WORK", work)

	// main ends in an error: effects of every kind recorded so far
	failing := write("failing", `fn main(os: Os) ! {
  let d = os.env.get("XO_REC_WORK").or_fault("set by the test")
  let n = os.rand.int(0, 1000000)
  os.stdio.println("args ${os.env.args().join(",")} rand ${n} now ${os.clock.now()} float ${os.rand.float()} bytes ${os.rand.bytes(4)[0]}")
  os.fs.create_dir_all("${d}/a/b")?
  os.fs.write("${d}/a/w.txt", b"hello")?
  os.fs.rename("${d}/a/w.txt", "${d}/a/b/w.txt")?
  let st = os.fs.stat("${d}/a/b/w.txt")?.or_fault("written above")
  os.stdio.println("read ${os.fs.read("${d}/a/b/w.txt")?.len()} size ${st.size} entries ${os.fs.read_dir("${d}/a")?.len()} walk ${os.fs.walk("${d}/a")?.len()}")
  let text = os.fs.read_text("missing-${n}.txt")?
  os.stdio.println(text)
}
`)
	trace := filepath.Join(dir, "failing.xotrace")
	code, recOut, recErr := xo("run", "--backend=native", "--record="+trace, failing, "--", "a", "b")
	if code != 1 || !strings.HasPrefix(recOut, "args a,b rand ") || !strings.Contains(recErr, "error: missing-") || !strings.Contains(recErr, "xo run: recorded "+trace) {
		t.Fatalf("run --record: exit %d\n%s\n%s", code, recOut, recErr)
	}
	data, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if !strings.Contains(lines[0], `"backend":"native"`) || !strings.Contains(lines[0], `"xotrace":1`) || !strings.HasPrefix(lines[len(lines)-1], `{"end":{"code":1,"error":"missing-`) || !strings.HasSuffix(lines[len(lines)-1], `.txt: no such file or directory"}}`) {
		t.Fatalf("the trace's header and end:\n%s\n%s", lines[0], lines[len(lines)-1])
	}
	// every effect says where the program made it
	for _, l := range lines[1 : len(lines)-1] {
		if !strings.Contains(l, `"at":"main.xo:`) {
			t.Errorf("an effect without its place in the program: %s", l)
		}
	}
	for _, op := range []string{"env.get", "rand.int", "env.args", "clock.now", "rand.float", "rand.bytes", "fs.create_dir_all", "fs.write", "fs.rename", "fs.stat", "fs.read", "fs.read_dir"} {
		if !strings.Contains(string(data), `"op":"`+op+`"`) {
			t.Errorf("the trace has no %s effect:\n%s", op, data)
		}
	}
	// the replay does none of it: the directory stays gone
	if err := os.RemoveAll(filepath.Join(work, "a")); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := xo("replay", trace)
	if code != 1 || out != recOut || !strings.Contains(errOut, "xo replay: identical run: error: missing-") || !strings.Contains(errOut, ".txt: no such file or directory, exit status 1 (") {
		t.Fatalf("replay: exit %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, out, recOut, errOut)
	}
	if _, err := os.Stat(filepath.Join(work, "a")); err == nil {
		t.Errorf("the replay made %s again: a replay does no I/O", filepath.Join(work, "a"))
	}

	// a recorded call that differs
	changed := filepath.Join(dir, "changed.xotrace")
	if err := os.WriteFile(changed, []byte(strings.Replace(string(data), `"a":[0,1000000]`, `"a":[0,9]`, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = xo("replay", changed)
	if code != 3 || !strings.Contains(errOut, "xo replay: diverged from changed.xotrace after 1 effects: effect 2 differs:") || !strings.Contains(errOut, "the program calls  rand.int(0,1000000) at main.xo:3") || !strings.Contains(errOut, "the trace recorded rand.int(0,9) at main.xo:3") {
		t.Errorf("a changed trace: exit %d, want 3 and both calls\n%s", code, errOut)
	}
	// a trace that ends early
	short := filepath.Join(dir, "short.xotrace")
	if err := os.WriteFile(short, []byte(strings.Join(lines[:3], "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = xo("replay", short)
	if code != 3 || !strings.Contains(errOut, "xo replay: diverged from short.xotrace after 2 effects: the program calls env.args() at main.xo:4, but the trace has no more effects (it recorded 2)") {
		t.Errorf("a short trace: exit %d, want 3 and the call it has no answer for\n%s", code, errOut)
	}

	// main returns: the end is written and the replay reports
	plain := write("plain", `fn main(os: Os) ! {
  let d = os.env.get("XO_REC_WORK").or_fault("set by the test")
  let tmp = os.fs.create_temp(d, "t-")?
  os.fs.copy(tmp, "${d}/copy")?
  os.fs.set_mode("${d}/copy", 0o640)?
  os.stdio.println("shuffle ${os.rand.shuffle([1, 2, 3, 4, 5, 6, 7, 8])} bool ${os.rand.bool()} mode ${os.fs.mode("${d}/copy")?} host ${os.env.hostname().len() > 0}")
  os.fs.remove(tmp)?
  os.fs.remove_all("${d}/copy")?
}
`)
	// open files: the replay holds no file of the program's
	files := write("files", `fn main(os: Os) ! {
  let d = os.env.get("XO_REC_WORK").or_fault("set by the test")
  let w = os.fs.create("${d}/f.txt")?
  w.write(b"line one\nline two\nthird\n")?
  w.sync()?
  w.close()?
  os.fs.append("${d}/f.txt", b"appended\n")?
  let r = os.fs.open("${d}/f.txt")?
  let first = r.read_line()? ?? "<end>"
  let chunk = r.read(5)? ?? b""
  let size = r.stat()?.size
  let pos = r.seek(0, Whence.Start)?
  var n = 0
  while let Some(_) = r.read_line()? {
    n += 1
  }
  let at = r.read_at(5, 3)? ?? b""
  r.close()?
  let rw = os.fs.open_rw("${d}/f.txt")?
  rw.truncate(4)?
  rw.write_at(0, b"L")?
  rw.close()?
  os.stdio.println("first ${first} chunk ${chunk.len()} size ${size} pos ${pos} lines ${n} at ${at.to_str() ?? "?"} after ${os.fs.read_text("${d}/f.txt")?} missing ${os.fs.open("${d}/none.txt").is_err()}")
  os.fs.remove("${d}/f.txt")?
}
`)
	trace3 := filepath.Join(dir, "files.xotrace")
	code, recOut, recErr = xo("run", "--backend=native", "--record="+trace3, files)
	if code != 0 || recOut != "first line one chunk 5 size 33 pos 0 lines 4 at one after Line missing true\n" {
		t.Fatalf("run --record of a program with open files: exit %d\n%s\n%s", code, recOut, recErr)
	}
	data, _ = os.ReadFile(trace3)
	for _, op := range []string{"fs.open", "file.write", "file.sync", "file.close", "file.read_line", "file.read", "file.stat", "file.seek", "file.read_at", "file.truncate", "file.write_at"} {
		if !strings.Contains(string(data), `"op":"`+op+`"`) {
			t.Errorf("the trace has no %s effect:\n%s", op, data)
		}
	}
	code, out, errOut = xo("replay", trace3)
	if code != 0 || out != recOut || !strings.Contains(errOut, "xo replay: identical run: exit status 0 (") {
		t.Errorf("replay of a program with open files: exit %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, out, recOut, errOut)
	}
	if _, err := os.Stat(filepath.Join(work, "f.txt")); err == nil {
		t.Errorf("the replay made %s: a replay opens no file of the program's", filepath.Join(work, "f.txt"))
	}

	trace2 := filepath.Join(dir, "plain.xotrace")
	code, recOut, recErr = xo("run", "--backend=native", "--record="+trace2, plain)
	if code != 0 || !strings.HasPrefix(recOut, "shuffle [") {
		t.Fatalf("run --record of a program that returns: exit %d\n%s\n%s", code, recOut, recErr)
	}
	data, _ = os.ReadFile(trace2)
	if !strings.HasSuffix(strings.TrimSpace(string(data)), `{"end":{"code":0}}`) {
		t.Errorf("a program whose main returns writes no end line:\n%s", data)
	}
	code, out, errOut = xo("replay", trace2)
	if code != 0 || out != recOut || !strings.Contains(errOut, "xo replay: identical run: exit status 0 (") {
		t.Errorf("replay of a program that returns: exit %d\n%s\nrecorded:\n%s\nstderr:\n%s", code, out, recOut, errOut)
	}
}

// TestRecordReplayNativeSeed: a replay runs on the recording's seed. The
// order in which detProg's six tasks append depends on the scheduler's
// picks, which the seed decides; a replay took seed 1 whatever the
// recording's was (the header's "seed" was written and not read), so a
// recording under another seed replayed with another output (task #725).
func TestRecordReplayNativeSeed(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program")
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("native recording is on linux and darwin so far (std/native/llrt fxrec.xo)")
	}
	dir := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(dir, "build"))
	src := filepath.Join(dir, "det")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(detProg), 0o644); err != nil {
		t.Fatal(err)
	}
	outs := map[string]bool{}
	for _, seed := range []string{"1", "2", "3", "5", "7", "11"} {
		trace := filepath.Join(dir, "seed"+seed+".xotrace")
		var out, errOut bytes.Buffer
		if code := run(t, []string{"run", "--backend=native", "--seed=" + seed, "--record=" + trace, src}, &out, &errOut); code != 0 {
			t.Fatalf("run --seed=%s --record: exit %d\n%s\n%s", seed, code, out.String(), errOut.String())
		}
		rec := out.String()
		outs[rec] = true
		data, _ := os.ReadFile(trace)
		if !strings.Contains(strings.SplitN(string(data), "\n", 2)[0], `"seed":`+seed+`,`) {
			t.Errorf("seed %s: the trace's header does not have it:\n%s", seed, strings.SplitN(string(data), "\n", 2)[0])
		}
		out.Reset()
		errOut.Reset()
		if code := run(t, []string{"replay", trace}, &out, &errOut); code != 0 || out.String() != rec {
			t.Errorf("seed %s: the replay printed another interleaving (exit %d):\n%srecorded:\n%s%s", seed, code, out.String(), rec, errOut.String())
		}
		// the picks are in the trace, by task, and the replay made each
		if !strings.Contains(string(data), `{"s":"`) || !regexp.MustCompile(`identical run: exit status 0 \(0 effects, [0-9]+ scheduling decisions\)`).MatchString(errOut.String()) {
			t.Errorf("seed %s: the trace has no picks, or the replay does not say it made them:\n%s", seed, errOut.String())
		}
		if seed == "5" {
			// the same picks under another seed: the first one that differs is said
			other := filepath.Join(dir, "other.xotrace")
			if err := os.WriteFile(other, []byte(strings.Replace(string(data), `"seed":5,`, `"seed":6,`, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
			out.Reset()
			errOut.Reset()
			if code := run(t, []string{"replay", other}, &out, &errOut); code != 3 || !regexp.MustCompile(`diverged from other.xotrace after 0 effects: scheduling decision [0-9]+ differs: the scheduler picks task [0-9]+, the recording picked task [0-9]+`).MatchString(errOut.String()) {
				t.Errorf("a trace whose picks are another seed's: exit %d, want 3 and the decision that differs\n%s", code, errOut.String())
			}
		}
	}
	if len(outs) < 2 {
		t.Fatalf("six seeds gave one interleaving: the test would pass whatever seed a replay took\n%v", outs)
	}
}
