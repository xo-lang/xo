package selfhost

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestWasmStdTests runs std modules' tests with `xo test --backend=wasm`
// under Node's WASI (XO_TEST_EXEC, decision 0610): the harness's channel
// and the test world work in a WASI test module (base32's property test,
// native/time's virtual clock and tickers, uuid's clock.advance, the
// prelude's FakeEnv through look_path), and what WASI preview 1 cannot run
// is a listed skip with its reason, never a pass or a build failure
// (amqp's sockets, raw's native Str view).
func TestWasmStdTests(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs test modules")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found: wasm test modules run under Node's WASI")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	runner := filepath.Join(root, "compiler", "wasm", "run.mjs")
	// the wasm run's counts come from the same module on arm64 (owner's
	// lead, 2026-11-13: hard-coded counts failed twice in a day on new
	// tests, not bugs): every test arm64 runs passes under wasm, less the
	// listed wasm skips, which name their reason; all marks a module
	// wasm skips whole
	for _, c := range []struct {
		mod    string
		skip   int
		all    bool
		reason string
		// reasons of one skip each, when a module's skips differ
		reasons []string
	}{
		{mod: "base32"},
		{mod: "native/time"},
		{mod: "uuid"},
		// MutBytes.alloc's page alignment is native only (task #2372, #2426)
		{mod: "native/prelude", skip: 1, reason: "MutBytes.alloc's page alignment and fresh mappings are native only"},
		// its tests reach the test world's terminal (set_tty, set_size,
		// hold_input: rt.tw_* has no wasm lowering, so the llrt calls
		// serve every target); output capture and heap counts are native
		// only (task #2385)
		{mod: "term", skip: 2, reasons: []string{"Stdio.output() captures nothing in a WASI test module", "a WASI module's heap keeps no allocation counts"}},
		// its one_key scaling guard reads 200,000 lines: a WASI module's
		// slice copies, so an open-ended slice per line was quadratic there
		// (task #2385)
		{mod: "textproto"},
		// its tests write through an open File of the test's MemFs
		// (rt.mem_file_id and fsops.no_file in a WASI module, task #770)
		{mod: "safetensors"},
		{mod: "amqp", all: true, reason: "WASI preview 1 has no sockets"},
		{mod: "native/llrt/raw", skip: 1, reason: "a native Str view"},
	} {
		t.Run(strings.ReplaceAll(c.mod, "/", "_"), func(t *testing.T) {
			run := func(backend string, env ...string) string {
				cmd := testtmp.Guard(exec.Command(xo, "test", "--backend="+backend, "--count=1", "--std-module="+c.mod))
				cmd.Dir = root
				cmd.Env = append(append(os.Environ(), "XO_STD="+filepath.Join(root, "std")), env...)
				b, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("xo test --backend=%s --std-module=%s: %v\n%s", backend, c.mod, err, b)
				}
				return string(b)
			}
			native := run("arm64")
			m := wasmCountRE.FindStringSubmatch(native)
			if m == nil {
				t.Fatalf("xo test --backend=arm64 --std-module=%s: no count line\n%s", c.mod, native)
			}
			passed, _ := strconv.Atoi(m[1])
			nskip, _ := strconv.Atoi(m[2])
			total := passed + nskip
			if total == 0 {
				t.Fatalf("--std-module=%s ran no tests on arm64\n%s", c.mod, native)
			}
			// arm64's own skips (a test that uses clock, fs or net without
			// --real, task #1896: the scaling guards of task #874 and
			// prelude's net rows of task #1788) are wasm's too, and the
			// listed wasm skips come on top of them
			var want []string
			switch {
			case c.all:
				want = []string{fmt.Sprintf("skipped (%d wasm: %s)", total, c.reason)}
			case c.skip > 0:
				want = []string{fmt.Sprintf("ok: %d passed, 0 failed, %d skipped (", passed-c.skip, nskip+c.skip)}
				if c.reason != "" {
					want = append(want, fmt.Sprintf("%d wasm: %s", c.skip, c.reason))
				}
				for _, r := range c.reasons {
					want = append(want, "1 wasm: "+r)
				}
			default:
				want = []string{fmt.Sprintf("ok: %d passed, 0 failed, %d skipped", passed, nskip)}
			}
			got := run("wasm", "XO_TEST_EXEC="+node+" --no-warnings "+runner)
			for _, w := range want {
				if !strings.Contains(got, w) {
					t.Errorf("xo test --backend=wasm --std-module=%s (arm64 passed %d, skipped %d):\n%s\nwant a line with %q", c.mod, passed, nskip, got, w)
				}
			}
		})
	}
}

// wasmCountRE reads `xo test`'s summary line: passed and skipped.
var wasmCountRE = regexp.MustCompile(`ok: (\d+) passed, 0 failed, (\d+) skipped`)
