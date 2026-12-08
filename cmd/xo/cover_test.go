package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// Function coverage (decision 0790, task #1627): a program built with
// --cover=func writes, at its end, a `mode: func` profile naming every
// function that ran (its own, std's, the runtime's) and none that did
// not, sorted. The cases end the three ways a process ends: main
// returning, os.proc.exit, and a fault nothing caught.
const coverProg = `fn used(n: Int) -> Int { n + 1 }

fn unused(n: Int) -> Int { n * 3 }

fn twice[T](v: T) -> List[T] { [v, v] }

fn main(os: Os) uses (env, proc, stdio) {
  let f = fn(a: Int) -> Int { used(a) }
  let xs = twice(f(1))
  os.stdio.println("${xs.len()}")
  let mode = os.env.get("COVER_END") ?? ""
  if mode == "exit" {
    os.proc.exit(3)
  }
  if mode == "fault" {
    let ys: List[Int] = []
    os.stdio.println("${ys[xs.len()]}")
  }
}
`

// coverBackends: the native backend of this host, and llvm with clang.
func coverBackends() []string {
	bs := []string{"native"}
	if _, err := exec.LookPath("clang"); err == nil || os.Getenv("XO_CLANG") != "" {
		bs = append(bs, "llvm")
	}
	if _, err := exec.LookPath("node"); err == nil {
		// under the repository's WASI runner (compiler/wasm/run.mjs)
		bs = append(bs, "wasm")
	}
	return bs
}

func TestCoverFunc(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs native programs")
	}
	dir := writeFiles(t, map[string]string{"xo.mod": "module c\n", "main.xo": coverProg})
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	setenv(t, "XO_COVER", "")
	setenv(t, "XO_COVERPROFILE", "")
	for _, be := range coverBackends() {
		t.Run(be, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "prog")
			if be == "wasm" {
				bin += ".wasm"
			} else if runtime.GOOS == "windows" {
				bin += ".exe"
			}
			var out bytes.Buffer
			if code := run(t, []string{"build", "--cover=func", "--backend=" + be, "-o", bin, dir}, &out, &out); code != 0 {
				t.Fatalf("xo build --cover=func --backend=%s: exit %d\n%s", be, code, out.String())
			}
			for _, end := range []struct{ mode, want string }{{"", ""}, {"exit", "exit 3"}, {"fault", "exit 70"}} {
				prof := filepath.Join(t.TempDir(), "cover-%p.out")
				cmd := exec.Command(bin)
				if be == "wasm" {
					runner, _ := filepath.Abs(filepath.Join("..", "..", "compiler", "wasm", "run.mjs"))
					cmd = exec.Command("node", "--no-warnings", runner, bin)
				}
				cmd.Env = append(os.Environ(), "XO_COVERPROFILE="+prof, "COVER_END="+end.mode)
				got, err := cmd.CombinedOutput()
				status := ""
				if ee, ok := err.(*exec.ExitError); ok {
					status = "exit " + strconv.Itoa(ee.ExitCode())
				} else if err != nil {
					t.Fatalf("run: %v", err)
				}
				if status != end.want {
					t.Fatalf("end %q: %s, want %q\n%s", end.mode, status, end.want, got)
				}
				ms, _ := filepath.Glob(strings.Replace(prof, "%p", "*", 1))
				if len(ms) != 1 {
					t.Fatalf("end %q: %d profiles at %s, want 1\n%s", end.mode, len(ms), prof, got)
				}
				data, err := os.ReadFile(ms[0])
				if err != nil {
					t.Fatal(err)
				}
				checkCoverProfile(t, be, end.mode, string(data))
			}
		})
	}
}

// coverRaceProg: tasks on several threads call the same function, whose
// entry sets its hit byte each time (task #1700).
const coverRaceProg = `fn work(n: Int) -> Int { n * 2 + 1 }

fn main(os: Os) uses stdio {
  scope s {
    for k in 0..8 {
      s.spawn(fn() {
        var x = 0
        for i in 0..200000 {
          x = x + work(i + k)
        }
        x
      })
    }
  }
  os.stdio.println("done")
}
`

// TestCoverFuncRace: a --race --cover=func build whose tasks run one
// function at once runs clean (task #1700: the hit byte was a plain store,
// so ThreadSanitizer reported a data race on .xo.cover and the run exited
// 66; every stdproven --race stress run failed). The store is a monotonic
// atomic byte store, still one strb on arm64.
func TestCoverFuncRace(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a race program")
	}
	if _, err := exec.LookPath("clang"); err != nil && os.Getenv("XO_CLANG") == "" {
		t.Skip("no clang")
	}
	if runtime.GOOS == "windows" {
		t.Skip("--race is not on windows")
	}
	dir := writeFiles(t, map[string]string{"xo.mod": "module c\n", "main.xo": coverRaceProg})
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	setenv(t, "XO_COVER", "")
	setenv(t, "XO_COVERPROFILE", "")
	for _, mode := range []string{"func", "block"} {
		t.Run(mode, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "prog")
			var out bytes.Buffer
			if code := run(t, []string{"build", "--race", "--cover=" + mode, "--backend=llvm", "-o", bin, dir}, &out, &out); code != 0 {
				t.Fatalf("xo build --race --cover=%s: exit %d\n%s", mode, code, out.String())
			}
			cmd := exec.Command(bin)
			cmd.Env = append(os.Environ(), "XO_COVERPROFILE="+filepath.Join(t.TempDir(), "c.out"))
			got, err := cmd.CombinedOutput()
			if err != nil || strings.Contains(string(got), "ThreadSanitizer") || !strings.Contains(string(got), "done") {
				t.Fatalf("run: %v\n%s", err, firstLines(string(got), 30))
			}
		})
	}
}

// checkCoverProfile: the profile's form and the functions it names.
func checkCoverProfile(t *testing.T, be, end, p string) {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(p, "\n"), "\n")
	if len(lines) < 2 || lines[0] != "mode: func" {
		t.Fatalf("end %q: profile does not start with `mode: func`:\n%s", end, p)
	}
	body := lines[1:]
	if !sort.StringsAreSorted(body) {
		t.Errorf("end %q: the lines are not sorted", end)
	}
	have := map[string]bool{}
	for _, l := range body {
		if have[l] {
			t.Errorf("end %q: %q twice", end, l)
		}
		have[l] = true
		if strings.Count(l, " ") != 1 {
			t.Errorf("end %q: %q is not `PATH FUNCTION`", end, l)
		}
	}
	// main's closure counts as main, the generic's instance as twice
	want := []string{"main.xo main", "main.xo used", "main.xo twice"}
	if be != "wasm" {
		// the runtime's own functions (a WASI module's runtime is
		// compiler/wasm's text, which has no hit bytes)
		want = append(want, "std/native/llrt/entry.xo entry.main")
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("end %q: no %q in the profile", end, w)
		}
	}
	for _, l := range body {
		if l == "main.xo unused" || strings.Contains(l, "[") || strings.Contains(l, ".fn1") {
			t.Errorf("end %q: unexpected line %q", end, l)
		}
	}
	if t.Failed() {
		t.Logf("profile:\n%s", p)
	}
}

// TestCoverFuncXoTest: `xo test --cover=func` merges its test processes'
// profiles into --coverprofile, and XO_COVER is its environment form.
func TestCoverFuncXoTest(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a test binary")
	}
	dir := writeFiles(t, map[string]string{
		"xo.mod":      "module c\n",
		"lib.xo":      "fn add(a: Int, b: Int) -> Int { a + b }\n\nfn unused() -> Int { 7 }\n",
		"lib_test.xo": "test \"add\" {\n  expect(add(1, 2)) == 3\n}\n\ntest \"add again\" {\n  expect(add(2, 2)) == 4\n}\n",
	})
	setenv(t, "XO_BUILD_DIR", filepath.Join(t.TempDir(), "build"))
	for _, form := range []string{"flag", "env"} {
		t.Run(form, func(t *testing.T) {
			prof := filepath.Join(t.TempDir(), "c.out")
			chdir(t, dir)
			args := []string{"test"}
			if form == "flag" {
				setenv(t, "XO_COVER", "")
				setenv(t, "XO_COVERPROFILE", "")
				args = append(args, "--cover=func", "--coverprofile="+prof)
			} else {
				setenv(t, "XO_COVER", "func")
				setenv(t, "XO_COVERPROFILE", prof)
			}
			var out bytes.Buffer
			if code := run(t, append(args, "."), &out, &out); code != 0 {
				t.Fatalf("xo test: exit %d\n%s", code, out.String())
			}
			data, err := os.ReadFile(prof)
			if err != nil {
				t.Fatalf("no merged profile: %v\n%s", err, out.String())
			}
			p := string(data)
			if !strings.HasPrefix(p, "mode: func\n") || !strings.Contains(p, "\nlib.xo add\n") || strings.Contains(p, "lib.xo unused") {
				t.Fatalf("merged profile:\n%s\nxo test:\n%s", p, out.String())
			}
			left, _ := filepath.Glob(filepath.Join(dir, ".xo-cover-*"))
			if len(left) != 0 {
				t.Fatalf("parts left: %v", left)
			}
		})
	}
}
