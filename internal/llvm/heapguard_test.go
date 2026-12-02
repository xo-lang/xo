package llvm

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// heapGuardGoldens are the golden programs TestGoldenHeapGuard runs
// outside the full tier: those that use the runtime's records most
// (tasks, channels, contexts, servers), arm64's TestGoldenRunHeapGuard
// set.
var heapGuardGoldens = []string{"conc_scopes", "fault_unwind", "fault_tasks", "http_server", "tls_nistec", "json_text", "maps", "closures", "http_tls", "http_stream", "http_conn_fault", "http_tls_keys", "list_elem_homes"}

// TestGoldenHeapGuard runs golden programs under --check=free,guard on
// the LLVM backend (decision 0638 step 1, task #642): built with
// XO_HEAP_GUARD=1 (a guard page after each large block, List slot writes
// checked) and run with XO_FREE_CHECK=1 (freed blocks filled and held)
// and XO_LEAKCHECK=1. A correct program and runtime never touch a freed
// or guarded byte, so the output is want.txt's and nothing is live at
// exit. Every golden in the full tier (XO_SELFHOST_TIER=full), else
// heapGuardGoldens (list_elem_homes: a fault exit's zero written back to a
// list element home before the unwind goes on).
func TestGoldenHeapGuard(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	var dirs []string
	if os.Getenv("XO_SELFHOST_TIER") == "full" {
		all, err := filepath.Glob(filepath.Join("testdata", "golden", "*"))
		if err != nil || len(all) == 0 {
			t.Fatalf("no golden programs: %v", err)
		}
		dirs = all
	} else {
		for _, name := range heapGuardGoldens {
			dirs = append(dirs, filepath.Join("testdata", "golden", name))
		}
	}
	for _, dir := range dirs {
		if _, err := os.Stat(filepath.Join(dir, "want.txt")); err != nil {
			continue
		}
		t.Run(filepath.Base(dir), func(t *testing.T) {
			t.Parallel()
			env := append(goldenEnv(dir), "XO_HEAP_GUARD=1")
			got, _ := buildRunProg(t, dir, xotool.Options{Backend: xotool.BackendLLVM, Env: env}, true, false, []string{"XO_FREE_CHECK=1"})
			want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
			if err != nil {
				t.Fatal(err)
			}
			if string(want) != got.String() {
				t.Errorf("output differs from want.txt under --check=free,guard (XO_HEAP_GUARD=1 build, XO_FREE_CHECK=1 run)\n--- want\n%s\n--- got\n%s", want, got)
			}
		})
	}
}

// TestCheckFlagPlantsLLVM is internal/arm64's TestCheckFlagPlants on the
// LLVM backend (task #642): xo test --backend=llvm --check=guard and
// --check=free find the bugs native/llrt's tests plant for them (the
// overrun of a guarded record, a block written after its free), which
// pass without the flag. Before #642 xo refused both flags on LLVM.
func TestCheckFlagPlantsLLVM(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip("clang not found: the LLVM backend tests need it")
	}
	if testing.Short() {
		t.Skip("builds and runs programs")
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	run := func(module, sub string, flags ...string) (string, error) {
		args := append([]string{"test", "--std-module=" + module, "--backend=llvm", "--run=" + sub, "--count=1"}, flags...)
		cmd := testtmp.Guard(exec.Command(xo, args...))
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root)
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	for _, c := range []struct {
		module, sub, flag string
		want              []string
	}{
		{"native/llrt/libcmem", "an overrun", "--check=guard", nil},
		{"native/llrt/heapos", "write after free", "--check=free", []string{
			"fault: XO_FREE_CHECK: a freed block was written after its free",
		}},
	} {
		if out, err := run(c.module, c.sub); err != nil {
			t.Errorf("%s %q without %s: %v\n%s", c.module, c.sub, c.flag, err, out)
		}
		out, err := run(c.module, c.sub, c.flag)
		if err == nil {
			t.Errorf("%s %q with %s ran to the end:\n%s", c.module, c.sub, c.flag, out)
			continue
		}
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%s %q with %s: no %q in the output:\n%s", c.module, c.sub, c.flag, w, out)
			}
		}
	}
}
