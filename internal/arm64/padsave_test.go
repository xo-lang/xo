package arm64

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestPadReadsCallSavedValue: a value a call's landing pad reads is not
// kept in a caller saved register across that call (task #1022). The
// module's second test faults on purpose (`?? e => fault(e)`); the
// fault's pad drops the Result the error came from. With call_saves
// (task #381) the allocator kept one word of that Result in x12, saved
// around `fault_raise`: the unwinder entered the pad with x12 lost and
// the drop read address 4 (SIGSEGV in "drop Result[Bytes, Str]", on
// darwin and linux; only in a test build, where a fault unwinds). The
// shape is fragile (it took the inliner, ranges and thread_const to make
// the value's range short enough to be saved around the call), so the
// allocator also refuses any such allocation (regalloc.xo).
func TestPadReadsCallSavedValue(t *testing.T) {
	t.Parallel()
	if !native() {
		t.Skip("the host is not arm64")
	}
	if testing.Short() {
		t.Skip("builds a test program")
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-padsave-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	files := map[string]string{
		"xo.mod": "module example.com/padsave\n",
		"lib.xo": `fn hash_parts(parts: List[(Str, Bytes)]) -> Str {
  var b = BytesBuilder.with_capacity(1 << 16)
  for (name, data) in parts {
    b.write_str("${name}\n${data.len()}\n")
    b.write(data)
  }
  b.freeze().to_hex()
}

fn engine_key(sources: Str, shim: Bytes) -> Str {
  hash_parts([("sources", sources.bytes()), ("shim", shim)])
}

fn shim_bytes(fs: Fs, path: Str) -> Bytes ! Str uses fs.read {
  if path == "" {
    return Err("the path is not known")
  }
  fs.read(path) ?? e => Err("${path}: ${e}")
}

fn wid(fs: Fs, dir: Str) -> Str ! Str uses fs.read {
  let cfg = fs.read("${dir}/config.json") ?? e => return Err("${e}")
  Ok("${cfg.len()}")
}
`,
		"lib_test.xo": `test "first" {
  let id = wid(os.fs, "w1") ?? _e => ""
  expect(id.len() >= 0) == true
}

test "second" {
  let dir = os.env.get("QERR_DIR") ?? "/nonexistent-qerr"
  let bytes = shim_bytes(os.fs, "${dir}/lib.dylib") ?? e => fault(e)
  expect(bytes.len() > 10000) == true
  let cut = bytes.len() / 2
  var ob = BytesBuilder.with_capacity(bytes.len() + 2)
  ob.write(bytes[0..cut])
  ob.write_le(1, 2)
  ob.write(bytes[cut..bytes.len()])
  let other = ob.freeze()
  expect(engine_key("s", other) != engine_key("s", bytes)) == true
}
`,
	}
	for p, s := range files {
		if err := os.WriteFile(filepath.Join(work, p), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := testtmp.Guard(exec.Command(xo, "test", "--backend=arm64", "."))
	cmd.Dir = work
	cmd.Env = append(os.Environ(), "XO_BACKEND_CACHE_DIR="+filepath.Join(work, "cache"), "XO_PASSES=")
	out, _ := cmd.CombinedOutput()
	log := string(out)
	// the second test fails with its own fault, and nothing else goes wrong
	if strings.Contains(log, "SIGSEGV") || strings.Contains(log, "fatal error") || strings.Contains(log, "internal:") {
		t.Fatalf("the fault's landing pad did not run cleanly:\n%s", log)
	}
	if !strings.Contains(log, "fault: /nonexistent-qerr/lib.dylib: ") || !strings.Contains(log, "1 passed, 1 failed") {
		t.Fatalf("want the second test's own fault and \"1 passed, 1 failed\":\n%s", log)
	}
}
