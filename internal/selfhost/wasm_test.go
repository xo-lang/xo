package selfhost

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/xo-lang/xo/internal/runfilter"
	"github.com/xo-lang/xo/internal/testtmp"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// wasmMinPass is the number of LLVM goldens the WebAssembly backend must
// run correctly (stage 2 of decision 0179: 116 of 134; raise it as
// stages land). 128 of 145 since std/json's text is Xo (decision 0193
// step 4: native_json, text_table, codex_gaps, json_text).
const wasmMinPass = 170

// TestSelfhostWasm is stages 1 and 2 of decision 0179: compiler/wasm (built
// with the go backend) lowers every golden program of
// internal/llvm/testdata/golden to a WebAssembly module, Node runs it
// under WASI preview1 (compiler/wasm/run.mjs, what the playground's
// worker does), and its exit status, standard output, and fault lines
// must be want.txt's. A golden the backend does not support yet must say
// so (`== unsupported <why>`, no module) and is counted; any other
// difference fails. Programs that exit 0 run again with XO_LEAKCHECK=1
// and must free every allocation. Not under -short (it builds the
// checker and the SSA builder).
// wasmCCallRE matches the run time faults of what a WASI module cannot
// do: a C library platform call (decision 0232, std/native/sys_c.xo), a
// function address or a call through one (decision 0233: rt.fn_addr,
// rt.frame_addr, rt.call_c2, rt.call_c4), and the working directory
// (WASI preview1 has none: rt.fs_raw_getcwd gives "", so
// os.fs.cwd_path() reports Io "getcwd failed"; the playground's compiler
// passes --wd), and a file's permission bits or advisory lock (WASI
// preview1 has neither: compiler/wasm rt4.xo's fs_perm, fs_chmod, and
// fs_lock report it as an Io error), and a modification time before 1970
// (WASI timestamps are unsigned). The test counts them as
// unsupported and logs each. (The native runtime's entropy was one until
// the SSA builder sent rand.xo's entropy to the wasm runtime's
// random_get, gotchas/wasm-native-rand-no-entropy.md.)
// WASI's missing features print as plain messages since decision 0358
// (`PATH: operation not supported (...)`, `.: no working directory under
// WASI`); the Debug forms (`msg: "..."`) are kept for older runtimes.
var wasmCCallRE = regexp.MustCompile("the platform call `[A-Za-z0-9_]+` of (c|darwin|linux|windows) on another OS|the wasm backend does not support the call `rt\\.(fn_addr|frame_addr|call_c2|call_c4)`|getcwd failed|no working directory under WASI|operation not supported \\(WASI has no file modes or locks\\)|WASI has no times before 1970|WASI has no hard links|WASI has no file identities")

func TestSelfhostWasm(t *testing.T) {
	if selfhostTier(t) == tierShort {
		t.Skip("builds compiler/wasm (merge and full tiers)")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found: the wasm goldens run under Node's WASI")
	}
	bin, err := selfhostBinary("wasm", refBackend())
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	setModEnv(t, root)
	dirs, err := filepath.Glob(filepath.Join(root, "internal", "llvm", "testdata", "golden", "*"))
	if err != nil || len(dirs) == 0 {
		t.Fatalf("no goldens: %v", err)
	}
	// XO_WASM_GOLDENS: comma separated globs of golden names to run (the
	// hourly main check's subset, 2026-10-21), else every golden
	if pats := os.Getenv("XO_WASM_GOLDENS"); pats != "" {
		var keep []string
		for _, d := range dirs {
			for _, p := range strings.Split(pats, ",") {
				if ok, _ := filepath.Match(strings.TrimSpace(p), filepath.Base(d)); ok {
					keep = append(keep, d)
					break
				}
			}
		}
		if len(keep) == 0 {
			t.Fatalf("XO_WASM_GOLDENS=%q matches no golden", pats)
		}
		dirs = keep
	}
	// -run TestSelfhostWasm/NAME (and -skip) choose the goldens compiled,
	// not only the subtests reported: compiler/wasm --each over every
	// golden took about 14 minutes to check one
	sel, filtered := runfilter.Sub(t)
	var chosen []string
	for _, d := range dirs {
		if sel(filepath.Base(d)) {
			chosen = append(chosen, d)
		}
	}
	if len(chosen) == 0 {
		t.Skip("-run selects no golden")
	}
	dirs = chosen
	out := t.TempDir()
	var rel []string
	for _, d := range dirs {
		r, _ := filepath.Rel(root, d)
		rel = append(rel, r)
	}
	// compiler/wasm --each is one single threaded process: over the 686
	// goldens it was 2087 of the test's 2343 s on host 2 (18 CPUs,
	// 2026-11-12; the node runs after it 256 s), at about 5.5 GB. So the
	// goldens are dealt round robin to XO_WASM_EACH_JOBS processes
	// (default 3, which fits a 24 GB host) that compile at once into the
	// same --out directory (each golden's own file).
	results, err := wasmEach(bin, root, out, rel, wasmEachJobs())
	if err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(root, "compiler", "wasm", "run.mjs")
	pass, unsupported, failed := 0, 0, 0
	passed := map[string]bool{}
	var why []string
	for _, r := range rel {
		name := filepath.Base(r)
		t.Run(name, func(t *testing.T) {
			line, ok := results[r]
			if !ok {
				t.Errorf("%s: no result from compiler/wasm", name)
				failed++
				return
			}
			if !strings.HasPrefix(line, "== ok ") {
				// the backend's own assembler rejecting its output is a bug,
				// not an unsupported construct (u64_to_float32's
				// f32.convert_i64_u counted as unsupported from 2026-10-23 to
				// 2026-10-29)
				if strings.HasPrefix(line, "== unsupported ") && !strings.Contains(line, "the assembler:") {
					unsupported++
					why = append(why, name+": "+strings.TrimPrefix(line, "== unsupported "))
					return
				}
				t.Errorf("%s: %s", name, line)
				failed++
				return
			}
			dir := filepath.Join(root, r)
			// want_wasm.txt, when a golden's output names the target (target.os
			// is Wasi in a WASI module, 4da985517), else want.txt
			wantFile := filepath.Join(dir, "want_wasm.txt")
			if _, err := os.Stat(wantFile); err != nil {
				wantFile = filepath.Join(dir, "want.txt")
			}
			want, err := os.ReadFile(wantFile)
			if err != nil {
				t.Fatal(err)
			}
			wasm := filepath.Join(out, name+".wasm")
			got := runWasm(t, node, runner, wasm, dir, false)
			if m := wasmCCallRE.FindString(got.String()); m != "" && got.String() != string(want) {
				// a C library call (decision 0232) in a WASI module: std's
				// guard faults by design, as an unsupported call would
				unsupported++
				why = append(why, name+": "+m)
				return
			}
			if got.String() != string(want) {
				t.Errorf("%s: the wasm module's run differs from want.txt\n--- got\n%s--- want\n%s", name, got.String(), want)
				failed++
				return
			}
			// a main error's frames (decisions 0092, 0104), which want.txt
			// leaves out: frames.txt is the native run (internal/llvm
			// TestErrorTracesNative), and wasm prints the same lines
			if fr, err := os.ReadFile(filepath.Join(dir, "frames.txt")); err == nil {
				if full := got.full(); full != string(fr) {
					t.Errorf("%s: the wasm module's error frames differ from frames.txt\n--- got\n%s--- want\n%s", name, full, fr)
					failed++
					return
				}
			}
			if got.exit == 0 {
				lk := runWasm(t, node, runner, wasm, dir, true)
				if m := wasmLeakRE.FindStringSubmatch(lk.rawStderr); m == nil || m[1] != "0" {
					t.Errorf("%s: leak check: %q", name, lk.rawStderr)
					failed++
					return
				}
			}
			pass++
			passed[name] = true
		})
	}
	t.Logf("wasm goldens: %d pass, %d WASI limits, %d fail of %d", pass, unsupported, failed, len(rel))
	for _, w := range why {
		t.Logf("WASI limit %s", w)
	}
	// a golden that stops building or running for wasm must not hide in the
	// unsupported count (0.34.0: every scope, spawn and Chan golden went
	// unsupported at once): only the goldens of testdata/wasm_unsupported.txt
	// may be, and a new one is an error. This holds for a subset too
	// (XO_WASM_GOLDENS, -run): pushq runs the new goldens that way, and
	// skipping the check there let net_dial_dual_stack reach main unlisted
	// (2026-11-02); only the pass count below needs every golden
	{
		expected := wasmLimits(t, filepath.Join(root, "internal", "selfhost", "testdata", "wasm_unsupported.txt"), "wasip1")
		got := map[string]bool{}
		for _, w := range why {
			name, _, _ := strings.Cut(w, ":")
			got[name] = true
			if _, ok := expected[name]; !ok {
				t.Errorf("golden %s became unsupported for wasm (%s); fix the backend, or, when WASI preview1 lacks what it uses, list it as a WASI limit in internal/selfhost/testdata/wasm_unsupported.txt", name, w)
			}
		}
		// a listed golden that ran and passed is no limit (debug_routes,
		// metrics_text and trace_ring were, listed for a heap call wasm had
		// since gained; 2026-11-05)
		for _, r := range rel {
			name := filepath.Base(r)
			if _, ok := expected[name]; ok && !got[name] && passed[name] {
				t.Errorf("golden %s passes on wasip1/wasm: drop wasip1 from its targets in internal/selfhost/testdata/wasm_unsupported.txt", name)
			}
		}
	}
	if os.Getenv("XO_WASM_GOLDENS") == "" && !filtered && pass < wasmMinPass {
		t.Errorf("%d goldens pass, want at least %d (wasmMinPass)", pass, wasmMinPass)
	}
}

// wasmFsWriteProg writes files through rt.fs_write (WASI path_open and
// fd_write): create, truncate, a file larger than one write, an empty
// file, and the errors of a missing directory and of a directory.
const wasmFsWriteProg = `fn main(os: Os) ! {
  let out = os.stdio
  os.fs.write("a.txt", b"hello wasm\n")?
  os.fs.write("a.txt", b"hi\n")?
  out.println("read ${os.fs.read_text("a.txt")?.quote()}")
  var big = BytesBuilder.new()
  var i = 0
  while i < 20000 {
    big.write_str("row ${i}\n")
    i += 1
  }
  let data = big.freeze()
  os.fs.write("big.txt", data)?
  let back = os.fs.read("big.txt")?
  out.println("big ${back.len()} of ${data.len()} same ${back == data}")
  os.fs.write("d/e.txt", b"")?
  out.println("empty ${os.fs.read("d/e.txt")?.len()}")
  match os.fs.write("missing/x.txt", b"x") {
    Ok(_) => out.println("missing: written")
    Err(e) => out.println("missing: ${e}")
  }
  match os.fs.write("d", b"x") {
    Ok(_) => out.println("dir: written")
    Err(e) => out.println("dir: ${e}")
  }
}
`

// wasmFsWriteWant is what the go backend prints for wasmFsWriteProg.
const wasmFsWriteWant = `read "hi\n"
big 188890 of 188890 same true
empty 0
missing: missing/x.txt: no such file or directory
dir: d: is a directory
`

// TestSelfhostWasmFsWrite is stage 3's rt.fs_write (decision 0179): a
// program built by compiler/wasm writes files under Node's WASI in its
// working directory, prints what the go backend prints, and frees every
// allocation; the files hold what was written.
func TestSelfhostWasmFsWrite(t *testing.T) {
	if selfhostTier(t) == tierShort {
		t.Skip("builds compiler/wasm (merge and full tiers)")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found: the wasm goldens run under Node's WASI")
	}
	bin, err := selfhostBinary("wasm", refBackend())
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	setModEnv(t, root)
	src := filepath.Join(t.TempDir(), "fsw")
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "main.xo"), []byte(wasmFsWriteProg), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	cmd := testtmp.Guard(exec.Command(bin, "--std="+filepath.Join(root, "std"), "--wd="+src, "--out="+out, "."))
	cmd.Dir = src
	res, err := cmd.CombinedOutput()
	if err != nil || !strings.HasPrefix(string(res), "== ok ") {
		t.Fatalf("compiler/wasm: %v\n%s", err, res)
	}
	run := t.TempDir()
	if err := os.Mkdir(filepath.Join(run, "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	got := runWasm(t, node, filepath.Join(root, "compiler", "wasm", "run.mjs"), filepath.Join(out, "fsw.wasm"), run, true)
	if got.exit != 0 || got.stdout != wasmFsWriteWant {
		t.Fatalf("got %s\nwant stdout\n%s", got, wasmFsWriteWant)
	}
	if m := wasmLeakRE.FindStringSubmatch(got.rawStderr); m == nil || m[1] != "0" {
		t.Errorf("leak check: %q", got.rawStderr)
	}
	if b, err := os.ReadFile(filepath.Join(run, "a.txt")); err != nil || string(b) != "hi\n" {
		t.Errorf("a.txt: %q %v", b, err)
	}
	if st, err := os.Stat(filepath.Join(run, "big.txt")); err != nil || st.Size() != 188890 {
		t.Errorf("big.txt: %v %v", st, err)
	}
}

var wasmTimeRE = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z`)

var wasmLeakRE = regexp.MustCompile(`xo leakcheck: (\d+) live of (\d+) allocations`)

// wasmEachJobs is $XO_WASM_EACH_JOBS, else 6 (at most the CPU count): on
// the 18 CPU arm64 offload host the compile phase took 2087 s in one
// process, 798 s in 3 and 468 s in 6, peak memory 7.6 of 24 GB (2026-11-12)
func wasmEachJobs() int {
	if v := os.Getenv("XO_WASM_EACH_JOBS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return min(6, runtime.NumCPU())
}

// wasmEach compiles the goldens rel (repository relative) with
// compiler/wasm --each in up to jobs processes at once, each golden to
// out/NAME.wasm, and returns each golden's result line (parseWasmRuns).
func wasmEach(bin, root, out string, rel []string, jobs int) (map[string]string, error) {
	if jobs > len(rel) {
		jobs = len(rel)
	}
	if jobs < 1 {
		jobs = 1
	}
	shards := make([][]string, jobs)
	for i, r := range rel {
		shards[i%jobs] = append(shards[i%jobs], r)
	}
	outs := make([]string, jobs)
	errs := make([]error, jobs)
	var wg sync.WaitGroup
	for i, sh := range shards {
		wg.Add(1)
		go func(i int, sh []string) {
			defer wg.Done()
			cmd := testtmp.Guard(exec.Command(bin, append([]string{"--std=std", "--wd=" + root, "--each", "--out=" + out}, sh...)...))
			cmd.Dir = root
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			res, err := cmd.Output()
			outs[i] = string(res)
			if err != nil {
				errs[i] = fmt.Errorf("compiler/wasm (shard %d of %d, %d goldens): %v\n%s", i+1, jobs, len(sh), err, stderr.String())
			}
		}(i, sh)
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	results := map[string]string{}
	for _, o := range outs {
		for k, v := range parseWasmRuns(o) {
			results[k] = v
		}
	}
	return results, nil
}

// parseWasmRuns maps each run of `compiler/wasm --each` to its result line.
func parseWasmRuns(s string) map[string]string {
	out := map[string]string{}
	cur := ""
	for _, l := range strings.Split(s, "\n") {
		if d, ok := strings.CutPrefix(l, "=== wasm "); ok {
			cur = d
			continue
		}
		if strings.HasPrefix(l, "== ") && cur != "" {
			out[cur] = l
			cur = ""
		}
	}
	return out
}

type wasmRun struct {
	exit      int
	stdout    string
	stderr    string
	rawStderr string
}

func (r wasmRun) String() string {
	return fmt.Sprintf("exit %d\n--- stdout\n%s--- stderr\n%s", r.exit, r.stdout, r.stderr)
}

// full is the run as internal/llvm's fullRun shows it: the whole stderr,
// frames included, without crash bundle and leak check lines.
func (r wasmRun) full() string {
	var keep []string
	for _, l := range strings.Split(r.rawStderr, "\n") {
		if !strings.HasPrefix(l, "crash bundle:") && !strings.HasPrefix(l, "xo leakcheck:") {
			keep = append(keep, l)
		}
	}
	return fmt.Sprintf("exit %d\n--- stdout\n%s--- stderr\n%s", r.exit, r.stdout, strings.Join(keep, "\n"))
}

// wasmRunTimeout bounds one module's run under Node: the slowest golden
// took seconds (TestSelfhostWasm's node runs were 256 s for 686 goldens).
const wasmRunTimeout = 2 * time.Minute

// runWasm runs module wasm under Node in dir with the golden's args.txt,
// env.txt, and stdin.txt, as internal/llvm's golden test runs a binary.
func runWasm(t *testing.T, node, runner, wasm, dir string, leak bool) wasmRun {
	t.Helper()
	args := []string{"--no-warnings", runner, wasm}
	if data, err := os.ReadFile(filepath.Join(dir, "args.txt")); err == nil {
		args = append(args, strings.Fields(string(data))...)
	}
	// guarded (testtmp.Guard): a node runner left by a killed or timed out
	// test ran a stuck golden for 12 hours (2026-11-02,
	// gotchas/wasm-runner-orphaned.md)
	cmd := testtmp.Guard(exec.Command(node, args...))
	cmd.Dir = dir
	cmd.Env = os.Environ()
	if data, err := os.ReadFile(filepath.Join(dir, "stdin.txt")); err == nil {
		cmd.Stdin = bytes.NewReader(data)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "env.txt")); err == nil {
		cmd.Env = append(cmd.Env, strings.Fields(string(data))...)
	}
	if leak {
		cmd.Env = append(cmd.Env, "XO_LEAKCHECK=1")
	}
	if data, err := os.ReadFile(filepath.Join(dir, "stdin.txt")); err == nil {
		cmd.Stdin = bytes.NewReader(data)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	// a golden that never ends (cancellation's busy wait on its task's
	// cancel, which one WASI thread never delivers; task #821) fails as
	// itself after wasmRunTimeout, its stderr saying so, instead of
	// holding the whole test to go test's -timeout
	if err := cmd.Start(); err != nil {
		t.Fatalf("node: %v", err)
	}
	var hung atomic.Bool
	timer := time.AfterFunc(wasmRunTimeout, func() {
		hung.Store(true)
		_ = cmd.Process.Kill()
	})
	err := cmd.Wait()
	timer.Stop()
	if hung.Load() {
		msg := fmt.Sprintf("xo test: the wasm run did not end in %v (node killed)\n", wasmRunTimeout)
		return wasmRun{exit: -1, stdout: stdout.String(), stderr: msg, rawStderr: stderr.String() + msg}
	}
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("node: %v", err)
	}
	return wasmRun{exit: code, stdout: stdout.String(), stderr: stableWasmStderr(stderr.String()), rawStderr: stderr.String()}
}

// stableWasmStderr keeps the lines internal/llvm's golden test keeps
// (stableStderr there): timestamps as <time> (std/log's records), no
// indented lines, no crash bundle paths, no leak check line.
func stableWasmStderr(s string) string {
	s = wasmTimeRE.ReplaceAllString(s, "<time>")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if l == "" || strings.HasPrefix(l, " ") || strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "crash bundle:") || strings.HasPrefix(l, "xo leakcheck:") || strings.HasPrefix(l, "xo wasm seed:") {
			continue
		}
		out = append(out, l)
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}
