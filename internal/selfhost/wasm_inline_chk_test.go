package selfhost

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// chkCallRE finds a call of a checked helper the wasm backend inlines
// and the line after it.
var chkCallRE = regexp.MustCompile(`(?m)^\s*call \$(add_chk|sub_chk|bidx_chk|idx_chk|mul_chk|shl_chk|neg_chk|ftoi_chk|abs_chk)\s*\n\s*(\S+)`)

// TestWasmInlineChecks builds testdata/wasm_inline_chk with `xo build
// --backend=wasm`, keeping the .wat: a checked Int add or sub, mul, shl,
// neg, abs or Float to Int, and a checked Bytes or List index are inline,
// and their helpers are called only on their failing branch, for the
// fault and its message, the result dropped (task #2439: as calls on
// every operation add, sub and index were 35 to 40% of a search Worker's
// time in V8; task #2444: mul, shl, neg, Float to Int and abs). The
// fault messages are the goldens' (arith_overflow, int_ops, bytes_oob,
// index_oob, fault_audit), run on wasm by TestSelfhostWasm, and each
// newly inlined operation's fault is run with its exact message.
func TestWasmInlineChecks(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found: wasm programs run under Node's WASI")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root := repoRoot(t)
	dir := filepath.Join(root, "internal", "selfhost", "testdata", "wasm_inline_chk")
	out := filepath.Join(t.TempDir(), "inline_chk.wasm")
	cmd := testtmp.Guard(exec.Command(xo, "build", "--backend=wasm", "-o", out, "."))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_BIN_CACHE=off", "XO_KEEP_WAT=1")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("xo build --backend=wasm: %v\n%s", err, b)
	}
	wat, err := os.ReadFile(strings.TrimSuffix(out, ".wasm") + ".wat")
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for _, m := range chkCallRE.FindAllStringSubmatch(string(wat), -1) {
		seen[m[1]]++
		if m[2] != "drop" {
			t.Errorf("call $%s is followed by %q, not drop: the checked operation's result comes from the helper (not inline)", m[1], m[2])
		}
	}
	for _, h := range []string{"add_chk", "sub_chk", "bidx_chk", "idx_chk", "mul_chk", "shl_chk", "neg_chk", "ftoi_chk", "abs_chk"} {
		if seen[h] == 0 {
			t.Errorf("no call of $%s: the program no longer has a checked operation it reaches", h)
		}
	}
	want, err := os.ReadFile(filepath.Join(dir, "want.txt"))
	if err != nil {
		t.Fatal(err)
	}
	runner := filepath.Join(root, "compiler", "wasm", "run.mjs")
	if got := runWasm(t, node, runner, out, dir, false); got.String() != string(want) {
		t.Fatalf("the module's run differs from want.txt\n--- got\n%s--- want\n%s", got.String(), want)
	}
	// Each newly inlined operation's fault: the helper's same message.
	faults := []struct{ mode, msg string }{
		{"mul", "fault: integer overflow: 9223372036854775807 * 2 does not fit Int at main.xo:30:7"},
		{"shl", "fault: shift amount 64 out of range for Int at main.xo:35:7"},
		{"shl_overflow", "fault: integer overflow: 4611686018427387904 << 1 does not fit Int at main.xo:40:7"},
		{"neg", "fault: integer overflow: -(-9223372036854775808) does not fit Int at main.xo:44:7"},
		{"abs", "fault: integer overflow: abs(-9223372036854775808) does not fit Int at main.xo:48"},
		{"ftoi_nan", "fault: cannot convert NaN to Int at main.xo:52:7"},
		{"ftoi_range", "fault: 1e+30 is out of range for Int at main.xo:56:7"},
	}
	for _, f := range faults {
		d := t.TempDir()
		if err := os.WriteFile(filepath.Join(d, "args.txt"), []byte(f.mode+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runWasm(t, node, runner, out, d, false)
		if got.exit != 70 || got.stderr != f.msg+"\n" {
			t.Errorf("%s: got exit %d stderr %q, want exit 70 stderr %q", f.mode, got.exit, got.stderr, f.msg+"\n")
		}
	}
}
