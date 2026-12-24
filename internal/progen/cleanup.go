package progen

import (
	"fmt"
	"math"
	"math/rand"
	"regexp"
	"slices"
	"strings"
)

// Cleanup returns a program of closures and deferred code and what it must
// print. Blocks defer changes of variables that own heap memory and are
// left by their end, `break`, `continue` (labeled ones too), `return`, `?`
// and an error; closures capture such variables and are kept in variables,
// lists and struct fields, returned, composed and passed on. The model
// knows three rules: a closure captures the values of the moment it is
// made (core 3.3), deferred code runs when its block is left, last first,
// and reads its values then (core 3.5), and a returned value is computed
// before the deferred code runs.
//
// From seed CleanupFaults on the programs fault too: by `fault`, an index
// out of range and a division by zero, also in closures and deferred code.
// The model's rules there: a fault runs the deferred code of every block it
// leaves, one in deferred code replaces it and the rest still runs (core
// 3.5), and a call that faults leaves the variable it was given by `var` as
// it was. An atomic the functions share records what ran.
//
// From seed CleanupRepeats on they also fault in sized integers and in
// small functions the compiler inlines, and an expression often repeats
// one written before, so that deferred code computes again what faulted
// or what the fault kept from being computed.
func Cleanup(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &cleanup{flt: seed >= CleanupFaults, rep: seed >= CleanupRepeats, r: rand.New(rand.NewSource(seed*5003 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/cleanup\n", "main.xo": src}, out
		}
	}
}

// CleanupFaults is the first seed of the programs that fault.
const CleanupFaults = 1000000

// CleanupRepeats is the first seed of those that repeat expressions.
const CleanupRepeats = 2000000

const cleanupRepeatFuncs = `fn deep(xs: List[Int], i: Int) -> Int {
  if i > 40 {
    deep(xs, i - 50) + 1
  } else {
    xs[i]
  }
}

fn narrow(a: Int, b: Int) -> Int {
  Int(Int8(a & 255)) ^ (b & 255).wrapping_mul(77)
}

fn after(xs: List[Int], a: Int, b: Int) -> Int {
  let p = deep(xs, a & 3)
  let q = (b & 255).wrapping_mul(77)
  p ^ q ^ Int(Int8(b & 255))
}

`

// cleNames are the variables an expression reads, or binds itself.
var cleNames = regexp.MustCompile(`\b(?:[a-z]+[0-9]+|k|h|out)\b`)

func cleSized(x, lo, hi int64) int64 {
	if x < lo || x > hi {
		panic(cleFault{})
	}
	return x
}

// again is an expression written before whose variables are all in scope.
func (g *cleanup) again() (cleE, bool) {
	if len(g.past) == 0 {
		return cleE{}, false
	}
	e := g.past[g.r.Intn(len(g.past))]
	for _, n := range cleNames.FindAllString(e.text, -1) {
		if !slices.ContainsFunc(g.vars, func(v cleVar) bool { return v.name == n }) {
			return cleE{}, false
		}
	}
	return e, true
}

// repeated is an Int expression that faults often and is written again
// often.
func (g *cleanup) repeated(d int) cleE {
	if e, ok := g.again(); ok && !g.one(3) {
		return e
	}
	a, b := g.expr("I", d-1), g.expr("I", d-1)
	num := func(e cleE, f *cleFrame) int64 { return e.ev(f).(int64) }
	narrow := func(x, y int64) int64 { return cleSized(x&255, -128, 127) ^ (y&255)*77 }
	var e cleE
	switch k := g.r.Intn(7); k {
	case 0:
		e = cleE{"Int(Int8(" + a.text + " & 255))", func(f *cleFrame) any { return cleSized(num(a, f)&255, -128, 127) }}
	case 1:
		e = cleE{"Int(Int32(" + a.text + "))", func(f *cleFrame) any { return cleSized(num(a, f), math.MinInt32, math.MaxInt32) }}
	case 2:
		e = cleE{"Int(UInt8(" + a.text + " & 15) - UInt8(" + b.text + " & 15))", func(f *cleFrame) any {
			x := num(a, f) & 15
			return cleSized(x-num(b, f)&15, 0, 255)
		}}
	case 3:
		e = cleE{"Int(Int8(" + a.text + " & 31) * Int8(" + b.text + " & 7))", func(f *cleFrame) any {
			x := num(a, f) & 31
			return cleSized(x*(num(b, f)&7), -128, 127)
		}}
	case 4:
		e = cleE{"narrow(" + a.text + ", " + b.text + ")", func(f *cleFrame) any {
			x := num(a, f)
			return narrow(x, num(b, f))
		}}
	case 5:
		e = cleE{"(" + a.text + " & 255).wrapping_mul(77)", func(f *cleFrame) any { return (num(a, f) & 255) * 77 }}
	default:
		l := g.expr("L", 0)
		e = cleE{"after(" + l.text + ", " + a.text + ", " + b.text + ")", func(f *cleFrame) any {
			xs := l.ev(f).([]int64)
			i, y := num(a, f)&3, num(b, f)
			if i >= int64(len(xs)) {
				panic(cleFault{})
			}
			return xs[i] ^ narrow(y, y)
		}}
	}
	if len(e.text) < 120 {
		g.past = append(g.past, e)
	}
	return e
}

const cleanupTypes = `enum Bad {
  Low(n: Int)
  Text(s: Str)
}

struct Rec {
  n: Int
  s: Str
  xs: List[Int]
}

struct Held {
  f: fn(Int) -> Int
  s: Str
}

fn hs(s: Str) -> Int {
  var h = s.len()
  for b in s.bytes() {
    h = h.wrapping_mul(31).wrapping_add(Int(b))
  }
  h
}

fn hl(xs: List[Int]) -> Int {
  var h = xs.len()
  for x in xs {
    h = h.wrapping_mul(31).wrapping_add(x)
  }
  h
}

fn hr(r: Rec) -> Int {
  r.n ^ hs(r.s) ^ hl(r.xs).wrapping_mul(3)
}

fn hh(h: Held) -> Int {
  let f = h.f
  f(2) ^ hs(h.s)
}

fn hf(fs: List[fn(Int) -> Int]) -> Int {
  var h = fs.len()
  for f in fs {
    h = h.wrapping_mul(31).wrapping_add(f(h & 7))
  }
  h
}

fn code(b: Bad) -> Int {
  match b {
    Low(n) => n
    Text(s) => hs(s)
  }
}

fn add_len(k: Int, xs: List[Int]) -> fn(Int) -> Int {
  fn(a: Int) -> Int { a.wrapping_add(k).wrapping_mul(xs.len() + 1) }
}

fn compose(f: fn(Int) -> Int, g: fn(Int) -> Int) -> fn(Int) -> Int {
  fn(a: Int) -> Int { f(g(a)) }
}

fn twice(f: fn(Int) -> Int, a: Int) -> Int {
  f(f(a))
}

`

// The model's values: int64, string, []int64, *cleRec, *cleHeld, cleFn and
// []cleFn. None is ever changed in place: a statement stores a new one, so
// a copy of the variables' map is a capture.
type (
	cleRec struct {
		n  int64
		s  string
		xs []int64
	}
	cleHeld struct {
		f cleFn
		s string
	}
	cleFn    func(int64) int64
	cleLong  struct{}
	cleFault struct{ msg string } // a panic of the model: empty unless fault("...")
	cleFrame struct {
		v     map[string]any
		steps *int
		log   *int64
	}
	cleOut struct { // how a statement or block was left
		how   byte // 0, 'b', 'c', 'r' or 'e' (an error, val its code)
		label string
		val   any
	}
	cleE struct {
		text string
		ev   func(*cleFrame) any
	}
	cleStmt struct {
		text  func() []string
		do    func(*cleFrame) cleOut
		later func(*cleFrame) // the deferred code, for a defer
	}
	cleVar struct {
		name, typ string
		changed   *bool // nil: a value that cannot change (a parameter, a capture)
	}
	cleFunc struct {
		name   string
		params []string
		ret    string
		fails  bool
		call   func(out *[]int64, args []any, steps *int, log *int64) cleOut
	}
	cleanup struct {
		r      *rand.Rand
		n      int
		vars   []cleVar
		funcs  []cleFunc
		acc    string
		ret    string // the type a return needs, empty where none may be
		fails  bool
		loops  []string // labels of the loops a break may leave
		clo    int      // closures around this place
		labels map[string]bool
		flt    bool // the program faults
		rep    bool // from CleanupRepeats on
		past   []cleE
		quiet  bool // in a fn(Int) -> Int, which may not use the shared atomic
	}
)

func (f *cleFrame) step() {
	if *f.steps++; *f.steps > 6000 {
		panic(cleLong{})
	}
}

func (f *cleFrame) set(name string, v any) {
	switch x := v.(type) {
	case string:
		if len(x) > 300 {
			panic(cleLong{})
		}
	case []int64:
		if len(x) > 200 {
			panic(cleLong{})
		}
	case *cleRec:
		if len(x.s) > 300 || len(x.xs) > 200 {
			panic(cleLong{})
		}
	}
	f.v[name] = v
}

func (f *cleFrame) capture() *cleFrame {
	c := &cleFrame{make(map[string]any, len(f.v)), f.steps, f.log}
	for k, v := range f.v {
		c.v[k] = v
	}
	return c
}

func cleStr(s string) int64 {
	h := int64(len(s))
	for i := 0; i < len(s); i++ {
		h = h*31 + int64(s[i])
	}
	return h
}

func cleList(xs []int64) int64 {
	h := int64(len(xs))
	for _, x := range xs {
		h = h*31 + x
	}
	return h
}

func clePush(xs []int64, x int64) []int64 { return append(append([]int64{}, xs...), x) }

// cleHash is what the program's hs, hl, hr, hh and hf return.
func cleHash(v any) int64 {
	switch x := v.(type) {
	case int64:
		return x
	case string:
		return cleStr(x)
	case []int64:
		return cleList(x)
	case *cleRec:
		return x.n ^ cleStr(x.s) ^ cleList(x.xs)*3
	case *cleHeld:
		return x.f(2) ^ cleStr(x.s)
	case cleFn:
		return x(3)
	case []cleFn:
		h := int64(len(x))
		for _, f := range x {
			h = h*31 + f(h&7)
		}
		return h
	}
	panic(fmt.Sprintf("cleHash of %T", v))
}

// cleTypes are the kinds of a variable and their types in Xo.
var cleTypes = map[string]string{"I": "Int", "S": "Str", "L": "List[Int]", "R": "Rec", "H": "Held", "F": "fn(Int) -> Int", "G": "List[fn(Int) -> Int]"}

func cleHashText(typ, x string) string {
	switch typ {
	case "I":
		return x
	case "F":
		return x + "(3)"
	}
	return map[string]string{"S": "hs", "L": "hl", "R": "hr", "H": "hh", "G": "hf"}[typ] + "(" + x + ")"
}

func (g *cleanup) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *cleanup) one(n int) bool       { return g.r.Intn(n) == 0 }
func (g *cleanup) kind() string         { return string("IISSLLLRRFFHG"[g.r.Intn(13)]) }

// pick is a variable of the kind in scope; one that may change if asked.
func (g *cleanup) pick(typ string, change bool) (cleVar, bool) {
	var vs []cleVar
	for _, v := range g.vars {
		if v.typ == typ && (!change || v.changed != nil) {
			vs = append(vs, v)
		}
	}
	if len(vs) == 0 {
		return cleVar{}, false
	}
	v := vs[g.r.Intn(len(vs))]
	if change {
		*v.changed = true
	}
	return v, true
}

func cleRead(name string) cleE { return cleE{name, func(f *cleFrame) any { return f.v[name] }} }

// expr is a value of the kind, with no effect.
func (g *cleanup) expr(typ string, d int) cleE {
	if v, ok := g.pick(typ, false); ok && (d <= 0 || g.one(3)) {
		return cleRead(v.name)
	}
	sub := func(t string) cleE { return g.expr(t, d-1) }
	num := func(e cleE) func(*cleFrame) int64 { return func(f *cleFrame) int64 { return e.ev(f).(int64) } }
	if d > 0 && typ != "I" && g.one(9) {
		c, a, b := g.cond(d-1), sub(typ), sub(typ)
		return cleE{fmt.Sprintf("(if %s { %s } else { %s })", c.text, a.text, b.text), func(f *cleFrame) any {
			if c.ev(f).(bool) {
				return a.ev(f)
			}
			return b.ev(f)
		}}
	}
	switch typ {
	case "I":
		k := int64(g.r.Intn(12))
		if d <= 0 {
			return cleE{fmt.Sprint(k), func(*cleFrame) any { return k }}
		}
		if g.rep && g.flt && g.one(5) {
			return g.repeated(d)
		}
		if g.flt && g.one(12) {
			a, b := sub("I"), sub("I")
			if v, ok := g.pick("L", false); ok && g.one(2) {
				return cleE{fmt.Sprintf("%s[%s & 1]", v.name, a.text), func(f *cleFrame) any {
					i, xs := num(a)(f)&1, f.v[v.name].([]int64)
					if i >= int64(len(xs)) {
						panic(cleFault{})
					}
					return xs[i]
				}}
			}
			return cleE{fmt.Sprintf("(%s / (%s & 7))", a.text, b.text), func(f *cleFrame) any {
				x, y := num(a)(f), num(b)(f)&7
				if y == 0 {
					panic(cleFault{})
				}
				return x / y
			}}
		}
		switch g.r.Intn(9) {
		case 0, 1:
			a, b := sub("I"), sub("I")
			return cleE{"(" + a.text + " ^ " + b.text + ")", func(f *cleFrame) any { return num(a)(f) ^ num(b)(f) }}
		case 2:
			a := sub("L")
			return cleE{"hl(" + a.text + ")", func(f *cleFrame) any { return cleHash(a.ev(f)) }}
		case 3:
			a := sub("S")
			return cleE{"hs(" + a.text + ")", func(f *cleFrame) any { return cleHash(a.ev(f)) }}
		case 4:
			a, b := sub("F"), sub("I")
			return cleE{"twice(" + a.text + ", " + b.text + ")", func(f *cleFrame) any {
				fn := a.ev(f).(cleFn)
				return fn(fn(num(b)(f)))
			}}
		case 5:
			if v, ok := g.pick("L", false); ok {
				b := sub("I")
				return cleE{fmt.Sprintf("(%s.get(%d) ?? %s)", v.name, k%4, b.text), func(f *cleFrame) any {
					if xs := f.v[v.name].([]int64); k%4 < int64(len(xs)) {
						return xs[k%4]
					}
					return b.ev(f)
				}}
			}
		case 6:
			if v, ok := g.pick("L", false); ok {
				b, acc, x := sub("I"), g.name("q"), g.name("x")
				return cleE{fmt.Sprintf("%s.fold(%d, fn(%s, %s) { %s.wrapping_mul(3).wrapping_add(%s ^ %s) })", v.name, k, acc, x, acc, x, b.text), func(f *cleFrame) any {
					h := k
					for _, x := range f.v[v.name].([]int64) {
						h = h*3 + (x ^ num(b)(f))
					}
					return h
				}}
			}
		case 7:
			if v, ok := g.pick("F", false); ok {
				a := sub("I")
				return cleE{v.name + "(" + a.text + ")", func(f *cleFrame) any { return f.v[v.name].(cleFn)(num(a)(f)) }}
			}
		}
		a := sub("I")
		return cleE{fmt.Sprintf("%s.wrapping_add(%d)", a.text, k), func(f *cleFrame) any { return num(a)(f) + k }}
	case "S":
		k := g.r.Intn(90)
		if d <= 0 || g.one(3) {
			return cleE{fmt.Sprintf("\"s%d\"", k), func(*cleFrame) any { return fmt.Sprint("s", k) }}
		}
		if v, ok := g.pick("R", false); ok && g.one(3) {
			return cleE{v.name + ".s", func(f *cleFrame) any { return f.v[v.name].(*cleRec).s }}
		}
		if v, ok := g.pick("I", false); ok && g.one(2) {
			return cleE{fmt.Sprintf("\"t${%s}\"", v.name), func(f *cleFrame) any { return fmt.Sprint("t", f.v[v.name]) }}
		}
		a := sub("S")
		return cleE{fmt.Sprintf("(%s + \"u%d\")", a.text, k), func(f *cleFrame) any { return a.ev(f).(string) + fmt.Sprint("u", k) }}
	case "L":
		if v, ok := g.pick("R", false); ok && g.one(4) {
			return cleE{v.name + ".xs", func(f *cleFrame) any { return f.v[v.name].(*cleRec).xs }}
		}
		if v, ok := g.pick("L", false); ok && d > 0 && g.one(3) {
			b, x := sub("I"), g.name("x")
			if g.one(2) {
				return cleE{fmt.Sprintf("%s.filter(fn(%s) { ((%s ^ %s) & 3) != 1 })", v.name, x, x, b.text), func(f *cleFrame) any {
					out := []int64{}
					for _, x := range f.v[v.name].([]int64) {
						if (x^num(b)(f))&3 != 1 {
							out = append(out, x)
						}
					}
					return out
				}}
			}
			return cleE{fmt.Sprintf("%s.map(fn(%s) { %s.wrapping_add(%s) })", v.name, x, x, b.text), func(f *cleFrame) any {
				out := []int64{}
				for _, x := range f.v[v.name].([]int64) {
					out = append(out, x+num(b)(f))
				}
				return out
			}}
		}
		es := make([]cleE, 1+g.r.Intn(3))
		text := make([]string, len(es))
		for i := range es {
			es[i] = g.expr("I", min(d-1, 0))
			text[i] = es[i].text
		}
		return cleE{"[" + strings.Join(text, ", ") + "]", func(f *cleFrame) any {
			var out []int64
			for _, e := range es {
				out = append(out, num(e)(f))
			}
			return out
		}}
	case "R":
		n, s, xs := g.expr("I", min(d-1, 1)), g.expr("S", min(d-1, 1)), g.expr("L", min(d-1, 1))
		return cleE{fmt.Sprintf("Rec{n: %s, s: %s, xs: %s}", n.text, s.text, xs.text), func(f *cleFrame) any {
			return &cleRec{num(n)(f), s.ev(f).(string), xs.ev(f).([]int64)}
		}}
	case "H":
		fn, s := g.expr("F", d-1), g.expr("S", min(d-1, 1))
		return cleE{fmt.Sprintf("Held{f: %s, s: %s}", fn.text, s.text), func(f *cleFrame) any {
			return &cleHeld{fn.ev(f).(cleFn), s.ev(f).(string)}
		}}
	case "G":
		a, b := g.expr("F", min(d-1, 1)), g.expr("F", min(d-1, 1))
		return cleE{"[" + a.text + ", " + b.text + "]", func(f *cleFrame) any { return []cleFn{a.ev(f).(cleFn), b.ev(f).(cleFn)} }}
	}
	// F
	if v, ok := g.pick("H", false); ok && g.one(4) {
		return cleE{v.name + ".f", func(f *cleFrame) any { return f.v[v.name].(*cleHeld).f }}
	}
	if d > 0 {
		switch g.r.Intn(5) {
		case 0:
			k, xs := sub("I"), sub("L")
			return cleE{"add_len(" + k.text + ", " + xs.text + ")", func(f *cleFrame) any {
				n, l := num(k)(f), int64(len(xs.ev(f).([]int64)))
				return cleFn(func(a int64) int64 { return (a + n) * (l + 1) })
			}}
		case 1:
			a, b := sub("F"), sub("F")
			return cleE{"compose(" + a.text + ", " + b.text + ")", func(f *cleFrame) any {
				x, y := a.ev(f).(cleFn), b.ev(f).(cleFn)
				return cleFn(func(a int64) int64 { return x(y(a)) })
			}}
		case 2:
			if v, ok := g.pick("G", false); ok {
				i, b := g.r.Intn(3), sub("F")
				return cleE{fmt.Sprintf("(%s.get(%d) ?? %s)", v.name, i, b.text), func(f *cleFrame) any {
					if fs := f.v[v.name].([]cleFn); i < len(fs) {
						return fs[i]
					}
					return b.ev(f)
				}}
			}
		}
	}
	a := g.name("a")
	saved := g.enter()
	g.vars = append(g.vars, cleVar{a, "I", nil})
	e := g.expr("I", max(d, 1))
	g.leave(saved)
	return cleE{fmt.Sprintf("fn(%s: Int) -> Int { %s ^ %s }", a, a, e.text), func(f *cleFrame) any {
		c := f.capture()
		return cleFn(func(x int64) int64 {
			in := c.capture()
			in.step()
			in.v[a] = x
			return x ^ num(e)(in)
		})
	}}
}

func (g *cleanup) cond(d int) cleE {
	a, m, k := g.expr("I", d), int64(1+2*g.r.Intn(2)), int64(g.r.Intn(2))
	op := "=="
	if g.one(2) {
		op = "!="
	}
	return cleE{fmt.Sprintf("(%s & %d) %s %d", a.text, m, op, k), func(f *cleFrame) any { return (a.ev(f).(int64)&m == k) == (op == "==") }}
}

// enter starts a closure's body, where every variable around it is a
// capture; leave ends it.
func (g *cleanup) enter() cleanup {
	saved := *g
	g.vars = nil
	for _, v := range saved.vars {
		g.vars = append(g.vars, cleVar{v.name, v.typ, nil})
	}
	g.loops, g.ret, g.fails = nil, "", false
	g.clo++
	return saved
}

func (g *cleanup) leave(s cleanup) {
	g.quiet = s.quiet // past stays: again checks the scope
	g.vars, g.loops, g.ret, g.fails, g.acc, g.clo = s.vars, s.loops, s.ret, s.fails, s.acc, s.clo
}

func cleLine(s string, do func(*cleFrame)) cleStmt {
	return cleStmt{text: func() []string { return []string{s} }, do: func(f *cleFrame) cleOut { f.step(); do(f); return cleOut{} }}
}

func cleIndent(ss []cleStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text() {
			out = append(out, "  "+l)
		}
	}
	return out
}

// cleRun runs a block. tail is its value, computed before its deferred
// code; the block's result is that value when it ends normally.
func cleRun(ss []cleStmt, tail func(*cleFrame) any, f *cleFrame) (o cleOut) {
	var later []func(*cleFrame)
	var fault *cleFault
	try := func(do func()) {
		defer func() {
			switch e := recover().(type) {
			case nil:
			case cleFault:
				fault = &e
			default:
				panic(e)
			}
		}()
		do()
	}
	try(func() {
		for _, s := range ss {
			if s.later != nil {
				f.step()
				later = append(later, s.later)
				continue
			}
			if o = s.do(f); o.how != 0 {
				return
			}
		}
		if tail != nil {
			o.val = tail(f)
		}
	})
	for i := len(later) - 1; i >= 0; i-- {
		try(func() { later[i](f) })
	}
	if fault != nil {
		panic(*fault)
	}
	return o
}

// note records a value in the atomic the program's functions share.
func (g *cleanup) note(e cleE) cleStmt {
	return cleLine("log.set(log.get().wrapping_mul(31).wrapping_add("+e.text+"))", func(f *cleFrame) {
		x := e.ev(f).(int64)
		*f.log = *f.log*31 + x
	})
}

func (g *cleanup) mix(e cleE) cleStmt {
	if g.flt && !g.quiet && g.one(3) {
		return g.note(e)
	}
	acc := g.acc
	return cleLine(fmt.Sprintf("%s = %s.wrapping_mul(31).wrapping_add(%s)", acc, acc, e.text), func(f *cleFrame) {
		x := e.ev(f).(int64)
		f.v[acc] = f.v[acc].(int64)*31 + x
	})
}

func (g *cleanup) hash(v cleVar) cleStmt {
	return g.mix(cleE{cleHashText(v.typ, v.name), func(f *cleFrame) any { return cleHash(f.v[v.name]) }})
}

// block is n statements, then every variable they declared mixed in.
func (g *cleanup) block(n, d int) []cleStmt {
	nv := len(g.vars)
	var ss []cleStmt
	for ; n > 0; n-- {
		ss = append(ss, g.stmt(d)...)
	}
	for _, v := range g.vars[nv:] {
		ss = append(ss, g.hash(v))
	}
	g.vars = g.vars[:nv:nv]
	return ss
}

func (g *cleanup) declare(prefix, typ string) cleVar {
	v := cleVar{g.name(prefix), typ, new(bool)}
	g.vars = append(g.vars, v)
	return v
}

func cleLet(v cleVar) string {
	if v.changed != nil && *v.changed {
		return "var " + v.name
	}
	return "let " + v.name
}

// change is a statement that changes a variable.
func (g *cleanup) change() (cleStmt, bool) {
	typ := string("ISLLLRRRFHG"[g.r.Intn(11)])
	v, ok := g.pick(typ, true)
	if !ok {
		return cleStmt{}, false
	}
	x := v.name
	if g.one(4) {
		e := g.expr(typ, 2)
		if e.text == x {
			return g.mix(cleE{"1", func(*cleFrame) any { return int64(1) }}), true
		}
		return cleLine(x+" = "+e.text, func(f *cleFrame) { f.set(x, e.ev(f)) }), true
	}
	i := g.expr("I", 1)
	switch typ {
	case "I":
		return cleLine(x+" = "+x+".wrapping_add("+i.text+")", func(f *cleFrame) { f.v[x] = f.v[x].(int64) + i.ev(f).(int64) }), true
	case "S":
		k := g.r.Intn(90)
		return cleLine(fmt.Sprintf("%s += \"w%d\"", x, k), func(f *cleFrame) { f.set(x, f.v[x].(string)+fmt.Sprint("w", k)) }), true
	case "L":
		if g.one(4) {
			return cleLine("let _ = "+x+".pop()", func(f *cleFrame) {
				if xs := f.v[x].([]int64); len(xs) > 0 {
					f.v[x] = append([]int64{}, xs[:len(xs)-1]...)
				}
			}), true
		}
		return cleLine(x+".push("+i.text+")", func(f *cleFrame) { f.set(x, clePush(f.v[x].([]int64), i.ev(f).(int64))) }), true
	case "R":
		upd := func(text string, do func(*cleFrame, *cleRec)) (cleStmt, bool) {
			return cleLine(text, func(f *cleFrame) { r := *f.v[x].(*cleRec); do(f, &r); f.set(x, &r) }), true
		}
		switch g.r.Intn(4) {
		case 0:
			return upd(x+".n = "+i.text, func(f *cleFrame, r *cleRec) { r.n = i.ev(f).(int64) })
		case 1:
			return upd(x+".s += \"y\"", func(f *cleFrame, r *cleRec) { r.s += "y" })
		case 2:
			e := g.expr("L", 1)
			if e.text == x+".xs" {
				break
			}
			return upd(x+".xs = "+e.text, func(f *cleFrame, r *cleRec) { r.xs = e.ev(f).([]int64) })
		}
		return upd(x+".xs.push("+i.text+")", func(f *cleFrame, r *cleRec) { r.xs = clePush(r.xs, i.ev(f).(int64)) })
	case "H":
		return cleLine(x+".s += \"z\"", func(f *cleFrame) { h := *f.v[x].(*cleHeld); h.s += "z"; f.v[x] = &h }), true
	case "G":
		e := g.expr("F", 1)
		return cleLine(x+".push("+e.text+")", func(f *cleFrame) {
			fs := f.v[x].([]cleFn)
			if len(fs) > 6 {
				panic(cleLong{})
			}
			f.v[x] = append(append([]cleFn{}, fs...), e.ev(f).(cleFn))
		}), true
	}
	e := g.expr("F", 2)
	return cleLine(x+" = compose("+x+", "+e.text+")", func(f *cleFrame) {
		a, b := f.v[x].(cleFn), e.ev(f).(cleFn)
		f.v[x] = cleFn(func(n int64) int64 { *f.steps++; return a(b(n)) })
	}), true
}

// exit leaves the block: nothing where no exit is allowed.
func (g *cleanup) exit() (cleStmt, bool) {
	var can []byte
	if g.ret != "" {
		can = append(can, 'r')
	}
	if g.fails {
		can = append(can, 'e')
	}
	if len(g.loops) > 0 {
		can = append(can, 'b', 'c')
	}
	if g.flt && g.one(3) || g.flt && len(can) == 0 {
		i := g.expr("I", 1)
		return cleStmt{text: func() []string { return []string{"fault(\"m${" + i.text + "}\")"} }, do: func(f *cleFrame) cleOut {
			f.step()
			panic(cleFault{fmt.Sprint("m", i.ev(f))})
		}}, true
	}
	if len(can) == 0 {
		return cleStmt{}, false
	}
	how := can[g.r.Intn(len(can))]
	var e cleE
	word, label := "break", ""
	switch how {
	case 'r':
		e = g.expr(g.ret, 2)
		word = "return " + e.text
	case 'e':
		i := g.expr("I", 1)
		if g.one(2) {
			e, word = i, "return Err(Bad.Low(n: "+i.text+"))"
		} else {
			s := g.expr("S", 1)
			e, word = cleE{"", func(f *cleFrame) any { return cleHash(s.ev(f)) }}, "return Err(Bad.Text(s: "+s.text+"))"
		}
	case 'c':
		word = "continue"
		fallthrough
	default:
		label = g.loops[len(g.loops)-1]
		if at := g.r.Intn(len(g.loops)); at < len(g.loops)-1 {
			label = g.loops[at]
			g.labels[label] = true
			word += " " + label
		}
	}
	return cleStmt{text: func() []string { return []string{word} }, do: func(f *cleFrame) cleOut {
		f.step()
		o := cleOut{how: how, label: label}
		if e.ev != nil {
			o.val = e.ev(f)
		}
		return o
	}}, true
}

// loop runs body as one iteration: whether the loop goes on, else its result.
func cleIter(label string, o cleOut) (bool, cleOut) {
	switch {
	case o.how == 0 || o.how == 'c' && o.label == label:
		return true, cleOut{}
	case o.how == 'b' && o.label == label:
		return false, cleOut{}
	}
	return false, o
}

func (g *cleanup) loop(d int) []cleStmt {
	label, x := g.name("l"), g.name("i")
	head, items, pops := "", func(*cleFrame) []int64 { return nil }, ""
	switch k := g.r.Intn(5); {
	case k < 2:
		n := 1 + g.r.Intn(4)
		head = fmt.Sprintf("for %s in 0..%d {", x, n)
		items = func(*cleFrame) (out []int64) {
			for i := range n {
				out = append(out, int64(i))
			}
			return out
		}
	case k == 2:
		if v, ok := g.pick("L", true); ok {
			pops, head = v.name, fmt.Sprintf("while let Some(%s) = %s.pop() {", x, v.name)
			break
		}
		fallthrough
	default:
		e := g.expr("L", 1)
		head = "for " + x + " in " + e.text + " {"
		items = func(f *cleFrame) []int64 { return e.ev(f).([]int64) }
	}
	nv, nl := len(g.vars), len(g.loops)
	g.vars = append(g.vars, cleVar{x, "I", nil})
	g.loops = append(g.loops, label)
	body := []cleStmt{g.mix(cleRead(x))}
	if g.one(2) { // before the exit, so that it runs on that way out too
		body = append(body, g.deferred(d-1))
	}
	if d > 1 && g.one(3) {
		body = append(body, g.loop(d-1)...)
	}
	if s, ok := g.exit(); ok && !g.one(3) {
		body = append(body, g.when(g.cond(1), []cleStmt{s}, nil))
	}
	body = append(body, g.block(1+g.r.Intn(2), d-1)...)
	g.vars, g.loops = g.vars[:nv:nv], g.loops[:nl:nl]
	return []cleStmt{{text: func() []string {
		h := head
		if g.labels[label] {
			h = label + ": " + h
		}
		return append(append([]string{h}, cleIndent(body)...), "}")
	}, do: func(f *cleFrame) cleOut {
		f.step()
		one := func(i int64) (bool, cleOut) {
			f.v[x] = i
			return cleIter(label, cleRun(body, nil, f))
		}
		for pops != "" {
			xs := f.v[pops].([]int64)
			if len(xs) == 0 {
				return cleOut{}
			}
			f.v[pops] = append([]int64{}, xs[:len(xs)-1]...)
			if on, o := one(xs[len(xs)-1]); !on {
				return o
			}
		}
		for _, i := range items(f) {
			if on, o := one(i); !on {
				return o
			}
		}
		return cleOut{}
	}}}
}

// deferred is a defer statement: no exit may leave its code.
func (g *cleanup) deferred(d int) cleStmt {
	loops, ret, fails := g.loops, g.ret, g.fails
	g.loops, g.ret, g.fails = nil, "", false
	defer func() { g.loops, g.ret, g.fails = loops, ret, fails }()
	if s, ok := g.change(); ok && g.one(2) {
		return cleStmt{text: func() []string { return []string{"defer { " + s.text()[0] + " }"} }, later: func(f *cleFrame) { s.do(f) }}
	}
	body := g.block(1+g.r.Intn(3), d-1)
	return cleStmt{text: func() []string { return append(append([]string{"defer {"}, cleIndent(body)...), "}") },
		later: func(f *cleFrame) { cleRun(body, nil, f) }}
}

// valued is `let v = if` or `let v = match`, its blocks with a value.
func (g *cleanup) valued(d int) []cleStmt {
	typ := g.kind()
	arm := func(n int) ([]cleStmt, cleE) {
		nv := len(g.vars)
		var ss []cleStmt
		for ; n > 0; n-- {
			ss = append(ss, g.stmt(d-1)...)
		}
		for _, v := range g.vars[nv:] {
			ss = append(ss, g.hash(v))
		}
		e := g.expr(typ, 1)
		g.vars = g.vars[:nv:nv]
		return ss, e
	}
	block := func(ss []cleStmt, e cleE) []string { return append(cleIndent(ss), "  "+e.text) }
	from, isMatch := g.pick("L", false)
	at, x := g.r.Intn(4), g.name("x")
	isMatch = isMatch && g.one(2)
	c := g.cond(1)
	nv := len(g.vars)
	if isMatch {
		g.vars = append(g.vars, cleVar{x, "I", nil})
	}
	a, ae := arm(1 + g.r.Intn(2))
	g.vars = g.vars[:nv:nv]
	b, be := arm(g.r.Intn(2))
	v := g.declare("v", typ)
	return []cleStmt{{text: func() []string {
		if isMatch {
			out := []string{fmt.Sprintf("%s: %s = match %s.get(%d) {", cleLet(v), cleTypes[typ], from.name, at), "  Some(" + x + ") => {"}
			for _, l := range append([]string{"  " + g.touch(x)}, block(a, ae)...) {
				out = append(out, "  "+l)
			}
			out = append(out, "  }", "  None => {")
			for _, l := range block(b, be) {
				out = append(out, "  "+l)
			}
			return append(out, "  }", "}")
		}
		out := append([]string{fmt.Sprintf("%s: %s = if %s {", cleLet(v), cleTypes[typ], c.text)}, block(a, ae)...)
		return append(append(append(out, "} else {"), block(b, be)...), "}")
	}, do: func(f *cleFrame) cleOut {
		f.step()
		ss, e := b, be
		if isMatch {
			if xs := f.v[from.name].([]int64); at < len(xs) {
				f.v[x] = xs[at]
				ss, e = a, ae
			}
		} else if c.ev(f).(bool) {
			ss, e = a, ae
		}
		o := cleRun(ss, e.ev, f)
		if o.how == 0 {
			f.set(v.name, o.val)
			o.val = nil
		}
		return o
	}}}
}

// touch reads a match arm's name, which may be unused.
func (g *cleanup) touch(x string) string { return "let _ = " + x }

// call calls an earlier function, whose var parameter and deferred code
// change one of our lists.
func (g *cleanup) call() []cleStmt {
	fn := g.funcs[g.r.Intn(len(g.funcs))]
	out, ok := g.pick("L", true)
	if !ok {
		return []cleStmt{g.mix(g.expr("I", 1))}
	}
	vars := g.vars // the arguments may not name the list passed by var
	g.vars = nil
	for _, v := range vars {
		if v.name != out.name {
			g.vars = append(g.vars, v)
		}
	}
	args, text := make([]cleE, len(fn.params)), []string{out.name}
	if g.flt {
		text = []string{"log", out.name}
	}
	for i, p := range fn.params {
		args[i] = g.expr(p, 1)
		text = append(text, args[i].text)
	}
	g.vars = vars
	run := func(f *cleFrame) cleOut {
		f.step()
		xs, vs := f.v[out.name].([]int64), make([]any, len(args))
		for i, a := range args {
			vs[i] = a.ev(f)
		}
		o := fn.call(&xs, vs, f.steps, f.log)
		f.set(out.name, xs)
		return o
	}
	src := fn.name + "(" + strings.Join(text, ", ") + ")"
	if fn.fails && (!g.fails || g.one(2)) {
		x, y, z := g.name("x"), g.name("y"), g.declare("v", "I")
		return []cleStmt{{text: func() []string {
			return []string{cleLet(z) + " = match " + src + " {", "  Ok(" + x + ") => " + cleHashText(fn.ret, x), "  Err(" + y + ") => code(" + y + ")", "}"}
		}, do: func(f *cleFrame) cleOut {
			f.v[z.name] = cleHash(run(f).val)
			return cleOut{}
		}}}
	}
	if fn.fails {
		src += "?"
	}
	v := g.declare("v", fn.ret)
	return []cleStmt{{text: func() []string { return []string{cleLet(v) + " = " + src} }, do: func(f *cleFrame) cleOut {
		o := run(f)
		if o.how == 'e' {
			return o
		}
		f.set(v.name, o.val)
		return cleOut{}
	}}}
}

// closure declares a closure with statements in its body: fn(Int) -> Int,
// one that can fail, or one that changes a list passed by var.
func (g *cleanup) closure(d int) []cleStmt {
	what := g.r.Intn(3)
	if what == 2 {
		if _, ok := g.pick("L", true); !ok {
			what = 0
		}
	}
	c, a, l, acc := g.name("k"), g.name("a"), g.name("o"), g.name("h")
	saved := g.enter()
	g.vars = append(g.vars, cleVar{a, "I", nil})
	if what == 2 {
		g.vars = append(g.vars, cleVar{l, "L", new(bool)})
	}
	g.acc, g.ret, g.fails, g.quiet = acc, "I", what == 1, what == 0 || saved.quiet
	body := g.block(1+g.r.Intn(3), d-1)
	g.leave(saved)
	run := func(at *cleFrame, x int64, xs *[]int64) cleOut {
		in := at.capture()
		in.step()
		in.v[a], in.v[acc] = x, x
		if xs != nil {
			in.v[l] = *xs
		}
		o := cleRun(body, func(f *cleFrame) any { return f.v[acc] }, in)
		if xs != nil {
			*xs = in.v[l].([]int64)
		}
		return o
	}
	text := func(head string) func() []string {
		return func() []string {
			return append(append([]string{head, "  var " + acc + " = " + a}, cleIndent(body)...), "  "+acc, "}")
		}
	}
	if what == 0 {
		g.vars = append(g.vars, cleVar{c, "F", nil})
		return []cleStmt{{text: text("let " + c + " = fn(" + a + ": Int) -> Int {"), do: func(f *cleFrame) cleOut {
			f.step()
			at := f.capture()
			f.v[c] = cleFn(func(x int64) int64 { return run(at, x, nil).val.(int64) })
			return cleOut{}
		}}}
	}
	head := "let " + c + " = fn(" + a + ": Int) -> Int ! Bad {"
	if what == 2 {
		head = "let " + c + " = fn(var " + l + ": List[Int], " + a + ": Int) -> Int {"
	}
	out := []cleStmt{{text: text(head), do: func(f *cleFrame) cleOut { f.step(); f.v[c] = f.capture(); return cleOut{} }}}
	for n := 1 + g.r.Intn(2); n > 0; n-- {
		if s, ok := g.change(); ok && g.one(2) {
			out = append(out, s)
		}
		k := int64(g.r.Intn(12))
		if what == 2 {
			xs, _ := g.pick("L", true)
			v := g.declare("v", "I")
			out = append(out, cleStmt{text: func() []string { return []string{fmt.Sprintf("%s = %s(%s, %d)", cleLet(v), c, xs.name, k)} }, do: func(f *cleFrame) cleOut {
				ys := f.v[xs.name].([]int64)
				v0 := run(f.v[c].(*cleFrame), k, &ys).val
				f.set(xs.name, ys)
				f.v[v.name] = v0
				return cleOut{}
			}})
			continue
		}
		v := g.declare("v", "I")
		if g.fails && g.one(2) {
			out = append(out, cleStmt{text: func() []string { return []string{fmt.Sprintf("%s = %s(%d)?", cleLet(v), c, k)} }, do: func(f *cleFrame) cleOut {
				o := run(f.v[c].(*cleFrame), k, nil)
				if o.how == 'e' {
					return o
				}
				f.v[v.name] = o.val
				return cleOut{}
			}})
			continue
		}
		x, y := g.name("x"), g.name("y")
		out = append(out, cleStmt{text: func() []string {
			return []string{fmt.Sprintf("%s = match %s(%d) {", cleLet(v), c, k), "  Ok(" + x + ") => " + x, "  Err(" + y + ") => code(" + y + ")", "}"}
		}, do: func(f *cleFrame) cleOut { f.v[v.name] = run(f.v[c].(*cleFrame), k, nil).val; return cleOut{} }})
	}
	return out
}

func (g *cleanup) stmt(d int) []cleStmt {
	k := g.r.Intn(30)
	if d <= 0 {
		k = g.r.Intn(16)
	}
	switch {
	case k < 4:
		typ := g.kind()
		e := g.expr(typ, 2)
		v := g.declare("v", typ)
		return []cleStmt{{text: func() []string { return []string{cleLet(v) + ": " + cleTypes[typ] + " = " + e.text} },
			do: func(f *cleFrame) cleOut { f.step(); f.set(v.name, e.ev(f)); return cleOut{} }}}
	case k < 10:
		if s, ok := g.change(); ok {
			return []cleStmt{s}
		}
	case k < 14 && d > 0 || k == 10:
		return []cleStmt{g.deferred(d)}
	case k == 15 && len(g.funcs) > 0 && !(g.flt && g.quiet):
		return g.call()
	case k < 16:
	case k < 19: // leave the block, sometimes after other statements
		c := g.cond(1)
		body := g.block(g.r.Intn(3), d-1)
		s, ok := g.exit()
		if !ok {
			if len(body) == 0 {
				break
			}
		} else {
			body = append(body, s)
		}
		return []cleStmt{g.when(c, body, nil)}
	case k < 21:
		c := g.cond(1)
		return []cleStmt{g.when(c, g.block(1+g.r.Intn(2), d-1), g.block(1+g.r.Intn(2), d-1))}
	case k < 24:
		return g.loop(d)
	case k < 26:
		return g.valued(d)
	case k < 28 && g.clo < 2:
		return g.closure(d)
	case k < 30 && len(g.funcs) > 0 && !(g.flt && g.quiet):
		return g.call()
	}
	return []cleStmt{g.mix(g.expr("I", 2))}
}

func (g *cleanup) when(c cleE, a, b []cleStmt) cleStmt {
	return cleStmt{text: func() []string {
		out := append([]string{"if " + c.text + " {"}, cleIndent(a)...)
		if b != nil {
			out = append(append(out, "} else {"), cleIndent(b)...)
		}
		return append(out, "}")
	}, do: func(f *cleFrame) cleOut {
		f.step()
		if c.ev(f).(bool) {
			return cleRun(a, nil, f)
		}
		return cleRun(b, nil, f)
	}}
}

// function writes one function, `fN(var out: List[Int], ...)`.
func (g *cleanup) function(b *strings.Builder) {
	fn := cleFunc{name: g.name("f"), ret: string("ISLLRRFHG"[g.r.Intn(9)]), fails: g.one(2)}
	if fn.fails && fn.ret == "F" { // `-> fn(Int) -> Int ! Bad` is a function type that fails
		fn.ret = "H"
	}
	g.vars, g.loops, g.clo = []cleVar{{"out", "L", new(bool)}}, nil, 0
	g.acc, g.ret, g.fails = "h", fn.ret, fn.fails
	params := []string{"var out: List[Int]", "k: Int"}
	names := []string{"k"}
	if g.flt {
		params = append([]string{"log: Atomic[Int]"}, params...)
	}
	fn.params = []string{"I"}
	g.vars = append(g.vars, cleVar{"k", "I", nil})
	for n := g.r.Intn(3); n > 0; n-- {
		p, typ := g.name("p"), g.kind()
		g.vars = append(g.vars, cleVar{p, typ, nil})
		params, names, fn.params = append(params, p+": "+cleTypes[typ]), append(names, p), append(fn.params, typ)
	}
	nv := len(g.vars)
	var body []cleStmt
	if !g.one(4) { // runs last: the caller sees what other deferred code did to h
		body = append(body, cleStmt{text: func() []string { return []string{"defer { out.push(h) }"} },
			later: func(f *cleFrame) { f.set("out", clePush(f.v["out"].([]int64), f.v["h"].(int64))) }})
	}
	for n := 4 + g.r.Intn(6); n > 0; n-- {
		body = append(body, g.stmt(3)...)
	}
	for _, v := range g.vars[nv:] {
		body = append(body, g.hash(v))
	}
	body = append(body, cleLine("out.push(h)", func(f *cleFrame) { f.set("out", clePush(f.v["out"].([]int64), f.v["h"].(int64))) }))
	tail := g.expr(fn.ret, 1)
	fn.call = func(out *[]int64, args []any, steps *int, log *int64) cleOut {
		f := &cleFrame{map[string]any{"out": *out}, steps, log}
		for i, a := range args {
			f.v[names[i]] = a
		}
		f.v["h"] = f.v["k"]
		o := cleRun(body, tail.ev, f)
		*out = f.v["out"].([]int64)
		return o
	}
	bad := ""
	if fn.fails {
		bad = " ! Bad"
	}
	fmt.Fprintf(b, "fn %s(%s) -> %s%s {\n  var h = k\n%s\n  %s\n}\n\n", fn.name, strings.Join(params, ", "), cleTypes[fn.ret], bad, strings.Join(cleIndent(body), "\n"), tail.text)
	g.funcs = append(g.funcs, fn)
}

// isolated writes a call whose fault main catches.
func (g *cleanup) isolated(main, out *strings.Builder, fn cleFunc, c int, text []string, args []any, f *cleFrame) {
	try, log, xs, r := "", g.name("log"), text[0], g.name("r")
	if fn.fails {
		try = "?"
	}
	fmt.Fprintf(main, `  let %s = Atomic[Int].new(%d)
  let %s = task.isolate(fn() -> Int ! Bad {
    var %s = [%d]
    defer { %s.set(%s.get().wrapping_mul(31).wrapping_add(hl(%s))) }
    let v = %s(%s, %s)%s
    %s
  })
  let %sc = match %s {
    Ok(v) => v
    Err(Faulted(info)) => if info.msg.starts_with("m") { hs(info.msg) } else { 1 }
    Err(Failed(e)) => code(e)
  }
  os.stdio.println("${%sc} ${%s.get()}")
`, log, c, r, xs, c, log, log, xs, fn.name, log, strings.Join(text, ", "), try, cleHashText(fn.ret, "v"), r, r, r, log)
	list, val := []int64{int64(c)}, int64(1)
	func() {
		defer func() {
			switch e := recover().(type) {
			case nil:
			case cleFault:
				if e.msg != "" {
					val = cleStr(e.msg)
				}
			default:
				panic(e)
			}
			*f.log = *f.log*31 + cleList(list)
		}()
		val = cleHash(fn.call(&list, args, f.steps, f.log).val)
	}()
	fmt.Fprintf(out, "%d %d\n", val, *f.log)
}

func (g *cleanup) program(seed int64) (src, want string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(cleLong); !long {
				panic(e)
			}
			ok = false
		}
	}()
	g.labels = map[string]bool{}
	var b, main, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Cleanup, seed %d\n\n", seed)
	if g.flt {
		b.WriteString("use std/task\n\n")
	}
	b.WriteString(cleanupTypes)
	if g.rep {
		b.WriteString(cleanupRepeatFuncs)
	}
	main.WriteString("fn main(os: Os) {\n")
	for n := 2 + g.r.Intn(3); n > 0; n-- {
		g.function(&b)
	}
	for _, fn := range g.funcs {
		for c := 0; c < 3; c++ {
			g.vars, g.loops, g.ret, g.fails = nil, nil, "", false
			steps := 0
			log := int64(c)
			f := &cleFrame{map[string]any{}, &steps, &log}
			xs, r := g.name("o"), g.name("r")
			text, args := []string{xs}, make([]any, len(fn.params))
			for i, p := range fn.params {
				flt := g.flt
				g.flt = false // main makes the arguments, outside the isolated call
				e := g.expr(p, 1)
				g.flt = flt
				text, args[i] = append(text, e.text), e.ev(f)
			}
			list := []int64{int64(c)}
			if g.flt {
				g.isolated(&main, &out, fn, c, text, args, f)
				continue
			}
			o := fn.call(&list, args, &steps, &log)
			call := fn.name + "(" + strings.Join(text, ", ") + ")"
			fmt.Fprintf(&main, "  var %s = [%d]\n", xs, c)
			if fn.fails {
				fmt.Fprintf(&main, "  let %s = match %s {\n    Ok(v) => %s\n    Err(e) => code(e)\n  }\n", r, call, cleHashText(fn.ret, "v"))
			} else {
				fmt.Fprintf(&main, "  let %sv = %s\n  let %s = %s\n", r, call, r, cleHashText(fn.ret, r+"v"))
			}
			fmt.Fprintf(&main, "  os.stdio.println(\"${%s} ${%s}\")\n", r, xs)
			line := make([]string, len(list))
			for i, x := range list {
				line[i] = fmt.Sprint(x)
			}
			fmt.Fprintf(&out, "%d [%s]\n", cleHash(o.val), strings.Join(line, ", "))
		}
	}
	return b.String() + main.String() + "}\n", out.String(), true
}
