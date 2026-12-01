package arm64

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// varFieldArgsProg updates two List fields of a struct through a call
// that takes both by var, after a write to a third field.
const varFieldArgsProg = `struct E {
  buckets: List[Int]
  buf: List[UInt8]
  num: List[Int]
  n: Int
}

fn poke(var bk: List[Int], var num: List[Int], b: List[UInt8], i: Int) {
  if i < 0 {
    poke(bk, num, b, i + 1)
  }
  num[i % num.len()] = num[i % num.len()] + Int(b[i % b.len()])
  bk[i % bk.len()] = bk[i % bk.len()] + 2
}

fn step(var e: E, i: Int) {
  e.n = e.n + 1
  poke(e.buckets, e.num, e.buf, i)
}

fn main(os: Os) {
  var e = E{buckets: List.filled(1 << 20, 0), buf: [UInt8(1), 2, 3], num: List.filled(1 << 20, 0), n: 0}
  for i in 0..2000 {
    step(e, i)
  }
  os.stdio.println("${e.buckets[5] + e.num[4] + e.n}")
}
`

// TestVarFieldArgsNoCopy passes two List fields of a var struct to one
// call that updates both, 2,000 times: each update is in place. The
// second field was copied at every call (task #470, 2026-12-01: 12.56G
// instructions against 24.6M with the fix): the write-back setfield of
// the first field took every other field of the struct, the second's
// list too, so rc retained it before the call and the callee's first
// write copied 8 MB. set_holes in compiler/ssa/rc.xo leaves a field the
// next setfield replaces out of the first one's operand. On darwin the
// ceiling is /usr/bin/time's instruction count, elsewhere the user CPU
// time.
func TestVarFieldArgsNoCopy(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module varfields\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(varFieldArgsProg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := sharedBuild(dir, xotool.Options{Backend: xotool.BackendArm64})
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed {
		t.Fatalf("build failed:\n%s", res.Output)
	}
	bin := res.Binaries[xotool.Host()]
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/time", "-l", bin)
	} else {
		cmd = exec.Command(bin)
	}
	cmd = testtmp.Guard(cmd)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v\n%s", err, stderr.String())
	}
	// buckets[5]: i = 5 only, +2; num[4]: i = 4, + b[1] = 2; n: 2000
	if got := strings.TrimSpace(stdout.String()); got != "2004" {
		t.Fatalf("stdout %q, want 2004", got)
	}
	if runtime.GOOS == "darwin" {
		m := instrRE.FindStringSubmatch(stderr.String())
		if m == nil {
			t.Skipf("no instruction count from /usr/bin/time -l:\n%s", stderr.String())
		}
		n, _ := strconv.ParseInt(m[1], 10, 64)
		if n > 1_000_000_000 {
			t.Errorf("%d instructions for 2,000 calls updating two var fields, over the 1G ceiling: a field's list is copied at each call", n)
		}
		return
	}
	if u := cmd.ProcessState.UserTime(); u > time.Second {
		t.Errorf("%v of user CPU time for 2,000 calls updating two var fields, over 1 s: a field's list is copied at each call", u)
	}
}

// setHolesInlineProg copies macho.store_prepare_half's shape: a struct
// built in a function that the caller inlines, two setfields into a
// nested field (l.opts.embed, l.opts.dsym), then two into the outer one
// (l.from, l.objs), and the struct returned inside another.
const setHolesInlineProg = `struct Opts {
  embed: Bool
  dsym: Bool
  dwarf: Bool
  name: Str
}

struct L {
  opts: Opts
  from: Int = 0
  objs: List[Str] = []
  tag: Str = ""
}

struct Out {
  l: L
  n: Int
  stubs: List[Str]
}

fn prep(objs: List[Str], h: List[Str], stubs: List[Str], opts: Opts) -> Out {
  var l = L{opts: opts}
  var prog = objs
  for i in 0..prog.len() {
    prog[i] = prog[i] + "!"
  }
  if opts.dwarf && !prog.any(fn(o) { o.len() > 9 }) {
    l.opts.embed = false
    l.opts.dsym = false
  }
  l.from = h.len()
  l.objs = h + prog
  Out{l: l, n: h.len(), stubs: stubs}
}

fn main(os: Os) {
  let opts = Opts{embed: true, dsym: true, dwarf: true, name: "x" + "y"}
  var total = 0
  for i in 0..3 {
    let o = prep(["a${i}", "b"], ["h"], ["s${i}"], opts)
    total += o.l.objs.len() + o.n + o.l.from
    if !o.l.opts.embed && !o.l.opts.dsym {
      total += 10
    }
    total += o.stubs[0].len() + o.l.opts.name.len()
  }
  os.stdio.println("${total}")
}
`

// TestSetHolesInlinedVerify builds setHolesInlineProg with
// XO_INLINE_STRICT=1: the inlined module must verify. The first version
// of task #470's fix had verify find a setfield's holes again in the
// inlined code, where other uses made other holes than InsertRC's, and
// the self build failed (macho.store_prepare_half: "consumes v253.1,
// which is not held"); InsertRC now records them in Func.holes.
func TestSetHolesInlinedVerify(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module setholes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(setHolesInlineProg), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := xotool.Build([]string{dir}, xotool.Options{Backend: xotool.BackendArm64, Env: []string{"XO_INLINE_STRICT=1", "XO_BACKEND_CACHE=off"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Failed {
		t.Fatalf("build failed:\n%s", res.Output)
	}
	out, err := testtmp.Guard(exec.Command(res.Binaries[xotool.Host()])).Output()
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	// each round: objs 3, n 1, from 1, +10, stubs[0] 2, name 2
	if got := strings.TrimSpace(string(out)); got != "57" {
		t.Fatalf("stdout %q, want 57", got)
	}
}
