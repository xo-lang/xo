package selfhost

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestWasmUseCGoldens builds the `use c` goldens for wasip1/wasm (decision
// 0759 steps 2 and 3: the C is compiled with clang's wasm32 target and
// linked into the module by compiler/wasm, with the libc subset, the malloc
// shim and printf's family from compiler/xo/wasmc.xo) and runs each under
// wasmtime against want_wasm.txt, else want.txt. long and size_t are 32
// bits on wasm32, so a golden that prints one past 32 bits has a
// want_wasm.txt. It skips without clang or wasmtime (XO_TEST_WASM_TOOLS=1
// makes that a failure).
func TestWasmUseCGoldens(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	needWasmTools(t, "clang", "wasmtime")
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	dirs, err := filepath.Glob(filepath.Join(root, "internal", "llvm", "testdata", "golden", "use_c_*"))
	if err != nil || len(dirs) < 7 {
		t.Fatalf("want the 7 use_c goldens, found %d: %v", len(dirs), err)
	}
	env := append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_BIN_CACHE=off")
	for _, d := range dirs {
		t.Run(filepath.Base(d), func(t *testing.T) {
			t.Parallel()
			if msg := useCWasmGolden(t, xo, env, d, false); msg != "" {
				t.Error(msg)
			}
		})
	}
}

// TestWasmSqliteGoldens builds the std/sqlite goldens for wasip1/wasm
// (decision 0759 step 3: the amalgamation with SQLITE_OS_OTHER, the VFS
// in compiler/xo/wasmc.xo over WASI's files, no WAL) and runs each under
// wasmtime in a copy of its directory. native_sqlite_file's want_wasm.txt
// has journal_mode wal answer delete. Before the C link named every C
// function first (task #724), sqlite's free reached the runtime's $free
// with the malloc shim's pointer: CREATE TABLE failed with "too many
// schema objects" and the pool trapped.
func TestWasmSqliteGoldens(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs")
	}
	needWasmTools(t, "clang", "wasmtime")
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	env := append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_BIN_CACHE=off")
	for _, name := range []string{"native_sqlite", "native_sqlite_math", "native_sqlite_file"} {
		d := filepath.Join(root, "internal", "llvm", "testdata", "golden", name)
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if msg := useCWasmGolden(t, xo, env, d, true); msg != "" {
				t.Error(msg)
			}
		})
	}
	// A second build from a warm backend cache: the rc cache's Func codec
	// dropped wasm_c, so the cached math functions (sqrt, fmod, ...) lost
	// their C names and the link failed (task #724).
	t.Run("native_sqlite_math_warm", func(t *testing.T) {
		t.Parallel()
		d := filepath.Join(root, "internal", "llvm", "testdata", "golden", "native_sqlite_math")
		warm := append(env[:len(env):len(env)], "XO_BACKEND_CACHE=on", "XO_BACKEND_CACHE_DIR="+t.TempDir())
		for i := 0; i < 2; i++ {
			if msg := useCWasmGolden(t, xo, warm, d, true); msg != "" {
				t.Fatalf("build %d: %s", i+1, msg)
			}
		}
	})
}

// useCWasmGolden builds and runs one golden for wasip1/wasm: "" when its
// output is the want file's, else what differs. With files, it runs in a
// copy of the golden's directory, preopened as ".".
func useCWasmGolden(t *testing.T, xo string, env []string, d string, files bool) string {
	mod := filepath.Join(t.TempDir(), "m.wasm")
	build := testtmp.Guard(exec.Command(xo, "build", "--target=wasip1/wasm", "-o", mod, "."))
	build.Dir, build.Env = d, env
	if b, err := build.CombinedOutput(); err != nil {
		return "build: " + string(b)
	}
	cmd := testtmp.Guard(exec.Command("wasmtime", "run", "-C", "cache=n", mod))
	cmd.Dir = d
	if files {
		run := t.TempDir()
		if err := os.CopyFS(run, os.DirFS(d)); err != nil {
			return "copy: " + err.Error()
		}
		cmd = testtmp.Guard(exec.Command("wasmtime", "run", "-C", "cache=n", "--dir=.", mod))
		cmd.Dir = run
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	code := 0
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return "wasmtime: " + err.Error()
		}
		code = ee.ExitCode()
	}
	wantFile := filepath.Join(d, "want_wasm.txt")
	if _, err := os.Stat(wantFile); err != nil {
		wantFile = filepath.Join(d, "want.txt")
	}
	want, err := os.ReadFile(wantFile)
	if err != nil {
		return "no want file"
	}
	got := "exit " + strconv.Itoa(code) + "\n--- stdout\n" + stdout.String() + "--- stderr\n" + stableWasmStderr(stderr.String())
	if got != string(want) {
		return "output differs\n--- got\n" + got + "--- want\n" + string(want)
	}
	return ""
}
