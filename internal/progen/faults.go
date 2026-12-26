package progen

import (
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strings"
)

// Faults returns a program that raises the runtime's faults and catches
// them with task.isolate, and what it must print: the message of each
// fault (core 3 and 5: overflow, division, shifts, conversions, indexes,
// slices, contracts, or_fault, fault), and a log of the deferred code that
// ran on its way out. A fault is raised under a few frames of different
// kinds (a call, a closure, a mutex, a loop, a task, a method by an
// interface, recursion, an inner isolate, a closure std calls, deferred
// code, a channel's sender and receiver, an update of a value deferred code
// reads, a mutex that is reset), each holding heap values and
// deferred code of its own. The same calls also run with operands that do
// not fault. Cleanup's programs fault too, but count any message of the
// runtime as the same.
func Faults(seed int64) (files map[string]string, want string) {
	g := &faults{r: rand.New(rand.NewSource(seed*6151 + 5))}
	return map[string]string{"xo.mod": "module example.com/faults\n", "main.xo": g.program(seed)}, g.out.String()
}

type faults struct {
	r   *rand.Rand
	out strings.Builder
	n   int
	// a frame of the call being built waits for a scope to cancel it
	cancels bool
}

// fltCall is a function of the program: its value, or the message of its
// fault ("" for none). log is the program's log of deferred code.
type fltCall func(a, b int64, log *int64) (int64, string)

const faultTypes = `use std/task

interface Step {
  fn go(var self, log: Atomic[Int], a: Int, b: Int) -> Int
}

struct Box {
  n: Int
  names: List[Str]
}

fn note(log: Atomic[Int], tag: Int) { log.set(log.get().wrapping_mul(31).wrapping_add(tag)) }

fn same(n: Int) -> Int { n }

fn once(first: Atomic[Int]) -> Bool {
  if first.get() == 1 {
    first.set(0)
    true
  } else {
    false
  }
}

fn pack(l: List[Int], s: Str, n: Int, m: Map[Str, List[Int]]) -> Int {
  n.wrapping_add(l.len() + s.len() + m.len())
}

fn mk(n: Int) -> List[Int] {
  var l: List[Int] = []
  for i in 0..n {
    l.push(i * 3)
  }
  l
}

fn some(n: Int) -> Int? { if n > 0 { Some(n) } else { None } }

fn check(n: Int) -> Result[Int, Str] { if n > 0 { Ok(n) } else { Err("e${n}") } }

fn above(a: Int, b: Int) -> Int
  requires a > b
{
  a.wrapping_sub(b)
}

fn below(a: Int, b: Int) -> Int
  ensures result < b
{
  a
}

fn show(r: Result[Int, task.Isolated[()]]) -> Str {
  match r {
    Ok(v) => "ok ${v}"
    Err(Faulted(info)) => info.msg
    Err(Failed(_)) => "failed"
  }
}

`

var fltSized = []struct {
	name     string
	min, max *big.Int
}{
	{"Int8", big.NewInt(-128), big.NewInt(127)},
	{"Int16", big.NewInt(-32768), big.NewInt(32767)},
	{"Int32", big.NewInt(math.MinInt32), big.NewInt(math.MaxInt32)},
	{"UInt8", big.NewInt(0), big.NewInt(255)},
	{"UInt16", big.NewInt(0), big.NewInt(65535)},
	{"UInt32", big.NewInt(0), big.NewInt(math.MaxUint32)},
}

// arith is a op b in the type [min, max] called name.
func fltArith(op string, a, b int64, name string, lo, hi *big.Int) (int64, string) {
	x, y, v := big.NewInt(a), big.NewInt(b), new(big.Int)
	switch op {
	case "+":
		v.Add(x, y)
	case "-":
		v.Sub(x, y)
	case "*":
		v.Mul(x, y)
	default:
		if b == 0 {
			return 0, fmt.Sprintf("division by zero: %d %s 0", a, op)
		}
		if op == "/" {
			v.Quo(x, y)
		} else {
			v.Rem(x, y)
		}
	}
	if v.Cmp(lo) < 0 || v.Cmp(hi) > 0 {
		return 0, fmt.Sprintf("integer overflow: %d %s %d does not fit %s", a, op, b, name)
	}
	return v.Int64(), ""
}

var fltMin, fltMax = big.NewInt(math.MinInt64), big.NewInt(math.MaxInt64)

func (g *faults) pick(xs ...int64) int64 { return xs[g.r.Intn(len(xs))] }

// wide is an operand near a limit of Int or small.
func (g *faults) wide() int64 {
	return g.pick(math.MaxInt64, math.MinInt64, math.MaxInt64-g.r.Int63n(9), math.MinInt64+g.r.Int63n(9), 1<<62, -1<<62, 3037000500, 0, 1, -1, 2, g.r.Int63n(100)-50)
}

// raise is an expression over a and b that may fault, its model, and
// operands for it.
func (g *faults) raise() (text string, do func(a, b int64) (int64, string), args func() (int64, int64)) {
	wide := func() (int64, int64) { return g.wide(), g.wide() }
	small := func() (int64, int64) { return g.r.Int63n(12) - 3, g.r.Int63n(8) }
	slice := func(kind string) func(a, b int64) (int64, string) {
		return func(a, b int64) (int64, string) {
			if a < 0 || a > b || b > 5 {
				return 0, fmt.Sprintf("slice %d..%d out of range for %s of length 5", a, b, kind)
			}
			return b - a, ""
		}
	}
	switch k := g.r.Intn(24); k {
	case 0, 1, 2, 3, 4:
		op := "+-*/%"[k : k+1]
		return "a " + op + " b", func(a, b int64) (int64, string) { return fltArith(op, a, b, "Int", fltMin, fltMax) }, wide
	case 5:
		return "a << b", func(a, b int64) (int64, string) {
				if b < 0 || b > 63 {
					return 0, fmt.Sprintf("shift amount %d out of range for Int", b)
				}
				v := new(big.Int).Lsh(big.NewInt(a), uint(b))
				if v.Cmp(fltMin) < 0 || v.Cmp(fltMax) > 0 {
					return 0, fmt.Sprintf("integer overflow: %d << %d does not fit Int", a, b)
				}
				return v.Int64(), ""
			}, func() (int64, int64) {
				return g.pick(1, -1, 5, 0, math.MaxInt64, -77), g.pick(0, 1, 3, 60, 61, 62, 63, 64, -1, 200)
			}
	case 6:
		return "a >> b", func(a, b int64) (int64, string) {
			if b < 0 || b > 63 {
				return 0, fmt.Sprintf("shift amount %d out of range for Int", b)
			}
			return a >> uint(b), ""
		}, func() (int64, int64) { return g.wide(), g.pick(0, 1, 63, 64, -1, 1000) }
	case 7, 8:
		text, form := "(-a).wrapping_add(b)", "-(%d)"
		if k == 8 {
			text, form = "a.abs().wrapping_add(b)", "abs(%d)"
		}
		return text, func(a, b int64) (int64, string) {
			if a == math.MinInt64 {
				return 0, "integer overflow: " + fmt.Sprintf(form, a) + " does not fit Int"
			}
			if k == 7 || a < 0 {
				a = -a
			}
			return a + b, ""
		}, func() (int64, int64) { return g.pick(math.MinInt64, math.MinInt64, 4, -9, math.MaxInt64), g.wide() }
	case 9, 10, 11, 12:
		t, op := fltSized[g.r.Intn(len(fltSized))], "+-*/%"[g.r.Intn(5):][:1]
		return fmt.Sprintf("Int(%s(a) %s %s(b))", t.name, op, t.name), func(a, b int64) (int64, string) {
				for _, v := range []int64{a, b} {
					if x := big.NewInt(v); x.Cmp(t.min) < 0 || x.Cmp(t.max) > 0 {
						return 0, fmt.Sprintf("%d is out of range for %s", v, t.name)
					}
				}
				return fltArith(op, a, b, t.name, t.min, t.max)
			}, func() (int64, int64) {
				lo, hi := t.min.Int64(), t.max.Int64()
				v := func() int64 { return g.pick(lo, hi, lo+1, hi-1, 0, 1, 2, 7, hi/2+1, lo-1, hi+1) }
				return v(), v()
			}
	case 13:
		return "mk(b)[a]", func(a, b int64) (int64, string) {
			if a < 0 || a >= b {
				return 0, fmt.Sprintf("index %d out of range for List of length %d", a, b)
			}
			return a * 3, ""
		}, small
	case 14:
		return `Int("hello".bytes()[a]).wrapping_add(b)`, func(a, b int64) (int64, string) {
			if a < 0 || a >= 5 {
				return 0, fmt.Sprintf("index %d out of range for Bytes of length 5", a)
			}
			return int64("hello"[a]) + b, ""
		}, small
	case 15:
		return "mk(5)[a..b].len()", slice("List"), small
	case 16:
		return `"hello"[a..b].len()`, slice("Str"), small
	case 17:
		return `"hello".bytes()[a..b].len()`, slice("Bytes"), small
	case 18:
		return `{"k1": a, "k2": b}.get_or_fault("k${b}", "why ${a}")`, func(a, b int64) (int64, string) {
			switch b {
			case 1:
				return a, ""
			case 2:
				return b, ""
			}
			return 0, fmt.Sprintf(`key "k%d" not found in Map of length 2: why %d`, b, a)
		}, small
	case 19:
		return `some(a).or_fault("none ${b}")`, func(a, b int64) (int64, string) {
			if a > 0 {
				return a, ""
			}
			return 0, fmt.Sprintf("none %d", b)
		}, small
	case 20:
		return `check(a).or_fault("bad ${b}")`, func(a, b int64) (int64, string) {
			if a > 0 {
				return a, ""
			}
			return 0, fmt.Sprintf("bad %d: e%d", b, a)
		}, small
	case 21:
		return "above(a, b)", func(a, b int64) (int64, string) {
			if a > b {
				return a - b, ""
			}
			return 0, "requires failed: a > b"
		}, wide
	case 22:
		return "below(a, b)", func(a, b int64) (int64, string) {
			if a < b {
				return a, ""
			}
			return 0, "ensures failed: result < b"
		}, wide
	default:
		return `if a > b { fault("mine ${a} ${b}") } else { b }`, func(a, b int64) (int64, string) {
			if a > b {
				return 0, fmt.Sprintf("mine %d %d", a, b)
			}
			return b, ""
		}, wide
	}
}

// frame writes a function whose value comes from calling next, or from the
// expression text when next is "", and returns its name and model.
func (g *faults) frame(b *strings.Builder, text string, next fltCall) (string, fltCall) {
	g.n++
	name, tag := fmt.Sprintf("f%d", g.n), int64(g.n)
	pre, post := "", ""
	deferred := g.r.Intn(2) == 0
	if deferred {
		pre += fmt.Sprintf("  defer { note(log, %d) }\n", tag)
	}
	heap := int64(0)
	if g.r.Intn(2) == 0 { // a heap value that lives over the call
		heap = int64(1 + g.r.Intn(40))
		pre += fmt.Sprintf("  let held = \"h\".repeat(%d)\n  var more = [held, \"${a}\"]\n", heap)
		post += "  more.push(\"${r}\")\n"
		post += "  let extra = held.len() + more.len()\n"
		heap += 3
	} else {
		post += "  let extra = 0\n"
	}
	do := next
	body := ""
	switch g.r.Intn(18) {
	case 0:
		body = fmt.Sprintf("  let call = fn(x: Int) -> Int { %s }\n  let r = call(b)\n", strings.NewReplacer("log, a, b", "log, a, x").Replace(text))
		if !strings.Contains(text, "log, a, b") {
			body = fmt.Sprintf("  let call = fn(a: Int) -> Int { %s }\n  let r = call(a)\n", text)
		}
	case 1:
		body = fmt.Sprintf("  let m = Mutex.new([a])\n  let r = m.with(fn(var c) {\n    c.push(b)\n    %s\n  })\n", text)
	case 2: // a fault on a later turn: each turn's deferred code runs
		turn := int64(g.r.Intn(4))
		body = fmt.Sprintf("  var r = 0\n  for i in 0..4 {\n    defer { note(log, %d + i) }\n    if i == %d {\n      r = %s\n    }\n  }\n", 100*tag, turn, fltParen(text))
		do = func(a, b int64, log *int64) (int64, string) {
			v, msg := int64(0), ""
			for i := int64(0); i < 4 && msg == ""; i++ {
				if i == turn {
					v, msg = next(a, b, log)
				}
				*log = *log*31 + 100*tag + i
			}
			return v, msg
		}
	case 3:
		body = fmt.Sprintf("  var r = 0\n  scope s {\n    let t = s.spawn(fn() -> Int { %s })\n    r = t.await\n  }\n", text)
	case 4: // caught here
		body = fmt.Sprintf("  let caught = task.isolate(fn() -> Int ! () { %s })\n  let r = match caught {\n    Ok(v) => v\n    Err(_) => {\n      note(log, %d)\n      show(caught).len()\n    }\n  }\n", text, 1000*tag)
		do = func(a, b int64, log *int64) (int64, string) {
			v, msg := next(a, b, log)
			if msg != "" {
				*log = *log*31 + 1000*tag
				return int64(len(msg)), ""
			}
			return v, ""
		}
	case 5:
		fmt.Fprintf(b, "struct S%d {\n  box: Box\n}\n\nfn (var s: S%d) go(log: Atomic[Int], a: Int, b: Int) -> Int {\n  s.box.names.push(\"n${s.box.n}\")\n  s.box.n += 1\n  %s\n}\n\n", tag, tag, text)
		body = fmt.Sprintf("  var step: Step = S%d{box: Box{n: 1, names: [\"${b}\"]}}\n  let r = step.go(log, a, b)\n", tag)
	case 6:
		depth := 1 + g.r.Intn(5)
		fmt.Fprintf(b, "fn deep%d(log: Atomic[Int], a: Int, b: Int, n: Int) -> Int {\n  defer { note(log, n) }\n  if n > 0 {\n    return deep%d(log, a, b, n - 1).wrapping_add(1)\n  }\n  %s\n}\n\n", tag, tag, text)
		body = fmt.Sprintf("  let r = deep%d(log, a, b, %d)\n", tag, depth)
		do = func(a, b int64, log *int64) (int64, string) {
			v, msg := next(a, b, log)
			for n := 0; n <= depth; n++ {
				*log = *log*31 + int64(n)
			}
			return v + int64(depth), msg
		}
	case 7:
		body = fmt.Sprintf("  let r = [a].map(fn(a) { %s })[0]\n", text)
	case 8, 9:
		body = fmt.Sprintf("  let r = %s\n", fltParen(text))
	default:
		body, do = g.more(text, tag, next)
	}
	fmt.Fprintf(b, "fn %s(log: Atomic[Int], a: Int, b: Int) -> Int {\n%s%s%s  r.wrapping_mul(3).wrapping_add(extra)\n}\n\n", name, pre, body, post)
	return name, func(a, b int64, log *int64) (int64, string) {
		v, msg := do(a, b, log)
		if deferred {
			*log = *log*31 + tag
		}
		return v*3 + heap, msg
	}
}

func fltParen(text string) string {
	if strings.HasPrefix(text, "if ") || strings.HasPrefix(text, "{") {
		return "(" + text + ")"
	}
	return text
}

func (g *faults) program(seed int64) string {
	var b, main strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Faults, seed %d\n\n", seed)
	b.WriteString(faultTypes)
	main.WriteString("fn main(os: Os) {\n  let log = Atomic[Int].new(0)\n")
	log := int64(0)
	for i := 0; i < 5; i++ {
		text, do, args := g.raise()
		g.cancels = false
		call := fltCall(func(a, b int64, _ *int64) (int64, string) { return do(a, b) })
		for n := 1 + g.r.Intn(4); n > 0; n-- {
			var name string
			name, call = g.frame(&b, text, call)
			text = name + "(log, a, b)"
		}
		var vals []string
		for j := 0; j < 5; j++ {
			x, y := args()
			for _, v := range []int64{x, y} {
				if v == math.MinInt64 {
					vals = append(vals, "Int.min")
				} else {
					vals = append(vals, fmt.Sprint(v))
				}
			}
			v, msg := call(x, y, &log)
			if msg == "" {
				msg = fmt.Sprintf("ok %d", v)
			}
			fmt.Fprintf(&g.out, "%s %d\n", msg, log)
		}
		fmt.Fprintf(&main, "  let v%d = [%s]\n  for i in 0..5 {\n    let (a, b) = (v%d[i * 2], v%d[i * 2 + 1])\n    let r = show(task.isolate(fn() -> Int ! () { %s }))\n    os.stdio.println(\"${r} ${log.get()}\")\n  }\n", i, strings.Join(vals, ", "), i, i, text)
	}
	b.WriteString(main.String())
	b.WriteString("}\n")
	return b.String()
}
