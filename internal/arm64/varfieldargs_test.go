package arm64

import (
	"bytes"
	"fmt"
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

// TestStructSizeSweep crosses the native argument register boundaries
// (6 words on amd64, 8 on arm64). One build per operation and backend,
// not per width. Both must agree with the same independently computed
// rows, including the fields and the second value a write must not touch.
func TestStructSizeSweep(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs native and LLVM programs")
	}
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		t.Skip("needs a native arm64 or amd64 host")
	}
	for _, op := range []string{"field", "nested", "loop", "method", "list", "return", "var"} {
		t.Run(op, func(t *testing.T) {
			src, want := structSizeProgram(op)
			dir := t.TempDir()
			for file, text := range map[string]string{"xo.mod": "module sweep\n", "main.xo": src, "env.txt": "XO_FREE_CHECK=1\n"} {
				if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, backend := range []string{runtime.GOARCH, xotool.BackendLLVM} {
				t.Run(backend, func(t *testing.T) {
					// Keep the calls across the native ABI. In the main module
					// SSA names are writeN and ValueN.touch, without a module prefix.
					env := []string{"XO_HEAP_GUARD=1", "XO_INLINE_DENY=write*,Value*"}
					got, err := buildRunWith(t, dir, xotool.Options{Backend: backend, Env: env})
					if err != nil {
						t.Fatal(err)
					}
					if got != (runResult{stdout: want}) {
						t.Errorf("want exit 0 and rows:\n%s--- got\n%s", want, got)
					}
				})
			}
		})
	}
}

func structSizeProgram(op string) (string, string) {
	var src, calls, want strings.Builder
	for words := 1; words <= 12; words++ {
		id := strconv.Itoa(words)
		typ, inner := "Value"+id, "Inner"+id
		// Int and List each take one word. Use two independently owned
		// lists as soon as they fit, and fill the remaining words with
		// distinct sentinels. Nesting adds no words.
		ints := max(1, words-2)
		fields := "  x: Int = 0\n"
		for i := 1; i < ints; i++ {
			fields += fmt.Sprintf("  p%d: Int = %d\n", i, i)
		}
		prefix, init := "", ""
		if op != "field" {
			fmt.Fprintf(&src, "struct %s {\n%s}\n", inner, fields)
			fields = "  inner: " + inner + "\n"
			prefix, init = "inner.", "inner: "+inner+"{}"
		}
		setup, touch := "", "  v."+prefix+"x += 1\n"
		if words >= 2 {
			fields = "  list: List[Int] = []\n" + fields
			setup = "  a.list.push(7)\n"
		}
		if words >= 3 {
			fields += "  other: List[Int] = []\n"
			touch = "  for i in 0..v.other.len() {\n    v.other[i] = 0\n  }\n"
		}
		fmt.Fprintf(&src, "struct %s {\n%s}\n", typ, fields)
		x := prefix + "x"
		switch op {
		case "method", "loop":
			fmt.Fprintf(&src, "fn (var v: %s) touch() {\n%s}\n", typ, touch)
		case "return":
			fmt.Fprintf(&src, "fn write%s(v: %s) -> %s {\n  var r = v\n  r.%s = 42\n  r\n}\n", id, typ, typ, x)
		case "var":
			fmt.Fprintf(&src, "fn write%s(var v: %s) {\n  v.%s = 42\n}\n", id, typ, x)
		}
		fmt.Fprintf(&src, "fn row%s(os: Os) {\n  var a = %s{%s}\n%s  var b = %s{%s}\n", id, typ, init, setup, typ, init)
		if words >= 3 {
			src.WriteString("  b.other.push(3)\n")
		}
		bx, other := 0, 3
		switch op {
		case "field", "nested":
			fmt.Fprintf(&src, "  a.%s = 42\n", x)
		case "loop":
			// #14: a owns the home before the loop, b on its back edge.
			fmt.Fprintf(&src, "  a.touch()\n  for _ in 0..2 {\n    b.touch()\n  }\n  a.%s = 42\n", x)
			if words < 3 {
				bx = 2
			}
			other = 0
		case "method":
			fmt.Fprintf(&src, "  a.touch()\n  a.%s = 42\n", x)
		case "list":
			fmt.Fprintf(&src, "  var items = [b, a]\n  items[1].%s = 42\n  a = items[1]\n  b = items[0]\n", x)
		case "return":
			fmt.Fprintf(&src, "  a = write%s(a)\n", id)
		case "var":
			fmt.Fprintf(&src, "  write%s(a)\n", id)
		}
		fmt.Fprintf(&src, "  os.stdio.println(\"%d:", words)
		fmt.Fprintf(&want, "%d:", words)
		for _, v := range []string{"a", "b"} {
			fmt.Fprintf(&src, " ${%s.%s}", v, x)
			if v == "a" {
				want.WriteString(" 42")
			} else {
				fmt.Fprintf(&want, " %d", bx)
			}
			for i := 1; i < ints; i++ {
				fmt.Fprintf(&src, " ${%s.%sp%d}", v, prefix, i)
				fmt.Fprintf(&want, " %d", i)
			}
			if words >= 2 {
				fmt.Fprintf(&src, " ${%s.list}", v)
				if v == "a" {
					want.WriteString(" [7]")
				} else {
					want.WriteString(" []")
				}
			}
			if words >= 3 {
				fmt.Fprintf(&src, " ${%s.other}", v)
				if v == "a" {
					want.WriteString(" []")
				} else {
					fmt.Fprintf(&want, " [%d]", other)
				}
			}
		}
		src.WriteString("\")\n}\n\n")
		want.WriteByte('\n')
		fmt.Fprintf(&calls, "  row%s(os)\n", id)
	}
	fmt.Fprintf(&src, "fn main(os: Os) {\n%s}\n", calls.String())
	return src.String(), want.String()
}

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
