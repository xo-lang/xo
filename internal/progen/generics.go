package progen

import (
	"fmt"
	"math/rand"
	"strings"
)

// Generics returns a program of generic functions over a bound, generic
// structs, enums and newtypes that implement the bound themselves, and
// interface values of it, and what it must print. Each function takes two
// type parameters, builds larger types from them and calls the functions
// before it with those, so one body runs as many instances: over words,
// heap values, enums and boxed values. The model is value semantics (core
// 5.1) alone: it does not know which instance or which box a value is in.
func Generics(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &gens{r: rand.New(rand.NewSource(seed*6029 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/generics\n", "main.xo": src}, out
		}
	}
}

const genTypes = `interface Cell {
  fn add(var self, k: Int) -> Int
  fn sum(self) -> Int
  fn tag(self) -> Str
}

struct A {
  n: Int
}
fn (var x: A) add(k: Int) -> Int {
  x.n = x.n.wrapping_add(k)
  x.n
}
fn (x: A) sum() -> Int { x.n }
fn (x: A) tag() -> Str { "A" }

struct B {
  s: Str
  xs: List[Int]
}
fn (var x: B) add(k: Int) -> Int {
  x.xs.push(k)
  x.s = "b${k}"
  x.xs.len()
}
fn (x: B) sum() -> Int { x.xs.fold(x.s.len(), fn(h, v) { h.wrapping_mul(31).wrapping_add(v) }) }
fn (x: B) tag() -> Str { "B${x.xs.len()}" }

enum E {
  Off
  On(n: Int)
  Txt(s: Str, n: Int)
}
fn (var x: E) add(k: Int) -> Int {
  x = match x {
    Off => E.On(n: k)
    On(n) => if k & 1 == 0 { E.Off } else { E.Txt(s: "t${n}", n: n.wrapping_add(k)) }
    Txt(_, n) => E.On(n: n ^ k)
  }
  x.sum()
}
fn (x: E) sum() -> Int {
  match x {
    Off => 3
    On(n) => n
    Txt(s, n) => n.wrapping_mul(2).wrapping_add(s.len())
  }
}
fn (x: E) tag() -> Str {
  match x {
    Off => "off"
    On(_) => "on"
    Txt(s, _) => s
  }
}

struct Two[X: Cell, Y: Cell] {
  a: X
  b: Y
  n: Int
}
fn (var x: Two[X, Y]) add(k: Int) -> Int {
  x.n += 1
  if x.n & 1 == 1 { x.a.add(k) } else { x.b.add(k ^ x.n) }
}
fn (x: Two[X, Y]) sum() -> Int { x.a.sum().wrapping_mul(31).wrapping_add(x.b.sum()) ^ x.n }
fn (x: Two[X, Y]) tag() -> Str { "(${x.a.tag()}|${x.b.tag()})" }

struct Many[X: Cell] {
  xs: List[X]
  n: Int
}
fn (var x: Many[X]) add(k: Int) -> Int {
  let i = x.n % x.xs.len()
  x.n += 1
  let r = x.xs[i].add(k)
  if x.xs.len() < 4 {
    x.xs.push(x.xs[i])
  }
  r
}
fn (x: Many[X]) sum() -> Int { x.xs.fold(x.n, fn(h, v) { h.wrapping_mul(31).wrapping_add(v.sum()) }) }
fn (x: Many[X]) tag() -> Str { "[" + x.xs.map(fn(v) { v.tag() }).join(",") + "]" }

struct May[X: Cell] {
  v: X?
  spare: X
}
fn (var x: May[X]) add(k: Int) -> Int {
  match x.v {
    Some(v) => {
      var y = v
      let r = y.add(k)
      x.v = if r & 3 == 0 { None } else { Some(y) }
      r
    }
    None => {
      x.v = Some(x.spare)
      x.spare.add(k)
    }
  }
}
fn (x: May[X]) sum() -> Int {
  match x.v {
    Some(v) => v.sum() ^ x.spare.sum().wrapping_mul(5)
    None => x.spare.sum()
  }
}
fn (x: May[X]) tag() -> Str {
  match x.v {
    Some(v) => "?" + v.tag()
    None => "?"
  }
}

enum Ei[X: Cell, Y: Cell] {
  L(x: X)
  R(y: Y, x: X)
}
fn (var e: Ei[X, Y]) add(k: Int) -> Int {
  match e {
    L(x) => {
      var z = x
      let r = z.add(k)
      e = Ei.L(x: z)
      r
    }
    R(y, x) => {
      var z = y
      let r = z.add(k)
      e = if r & 1 == 0 { Ei.R(y: z, x: x) } else { Ei.L(x: x) }
      r
    }
  }
}
fn (e: Ei[X, Y]) sum() -> Int {
  match e {
    L(x) => x.sum()
    R(y, x) => y.sum().wrapping_mul(7) ^ x.sum()
  }
}
fn (e: Ei[X, Y]) tag() -> Str {
  match e {
    L(x) => "l" + x.tag()
    R(y, _) => "r" + y.tag()
  }
}

type Nt[X: Cell] struct(X)
fn (var x: Nt[X]) add(k: Int) -> Int { x.0.add(k + 1) }
fn (x: Nt[X]) sum() -> Int { x.0.sum() ^ 9 }
fn (x: Nt[X]) tag() -> Str { "n" + x.0.tag() }

struct Dyn {
  c: Cell
}
fn (var x: Dyn) add(k: Int) -> Int { x.c.add(k) ^ 1 }
fn (x: Dyn) sum() -> Int { x.c.sum().wrapping_add(1) }
fn (x: Dyn) tag() -> Str { "d" + x.c.tag() }

`

// genObj is a value of a Cell type; kind is the first letters of its type.
type genObj struct {
	kind string
	n    int64
	s    string
	xs   []int64
	sub  []*genObj
	some bool // May's v, Ei's R
}

type genLong struct{}

func (o *genObj) clone() *genObj {
	c := *o
	c.xs = append([]int64(nil), o.xs...)
	c.sub = make([]*genObj, len(o.sub))
	for i, s := range o.sub {
		c.sub[i] = s.clone()
	}
	return &c
}

func (o *genObj) size() int {
	n := 1 + len(o.xs)
	for _, s := range o.sub {
		n += s.size()
	}
	return n
}

func (o *genObj) add(k int64) int64 {
	switch o.kind {
	case "A":
		o.n += k
		return o.n
	case "B":
		o.xs = append(o.xs, k)
		o.s = fmt.Sprintf("b%d", k)
		return int64(len(o.xs))
	case "Off":
		o.kind, o.n = "On", k
		return o.sum()
	case "On":
		if k&1 == 0 {
			o.kind = "Off"
		} else {
			o.kind, o.s, o.n = "Txt", fmt.Sprintf("t%d", o.n), o.n+k
		}
		return o.sum()
	case "Txt":
		o.kind, o.n = "On", o.n^k
		return o.sum()
	case "Two":
		o.n++
		if o.n&1 == 1 {
			return o.sub[0].add(k)
		}
		return o.sub[1].add(k ^ o.n)
	case "Many":
		i := o.n % int64(len(o.sub))
		o.n++
		r := o.sub[i].add(k)
		if len(o.sub) < 4 {
			o.sub = append(o.sub, o.sub[i].clone())
		}
		return r
	case "May":
		if o.some {
			r := o.sub[0].add(k)
			o.some = r&3 != 0
			return r
		}
		o.some, o.sub[0] = true, o.sub[1].clone()
		return o.sub[1].add(k)
	case "Ei":
		if !o.some {
			return o.sub[0].add(k)
		}
		r := o.sub[1].add(k)
		o.some = r&1 == 0
		return r
	case "Nt":
		return o.sub[0].add(k + 1)
	}
	return o.sub[0].add(k) ^ 1
}

func (o *genObj) sum() int64 {
	switch o.kind {
	case "A", "On":
		return o.n
	case "B":
		h := int64(len(o.s))
		for _, x := range o.xs {
			h = h*31 + x
		}
		return h
	case "Off":
		return 3
	case "Txt":
		return o.n*2 + int64(len(o.s))
	case "Two":
		return (o.sub[0].sum()*31 + o.sub[1].sum()) ^ o.n
	case "Many":
		h := o.n
		for _, x := range o.sub {
			h = h*31 + x.sum()
		}
		return h
	case "May":
		if o.some {
			return o.sub[0].sum() ^ o.sub[1].sum()*5
		}
		return o.sub[1].sum()
	case "Ei":
		if o.some {
			return o.sub[1].sum()*7 ^ o.sub[0].sum()
		}
		return o.sub[0].sum()
	case "Nt":
		return o.sub[0].sum() ^ 9
	}
	return o.sub[0].sum() + 1
}

func (o *genObj) tag() string {
	switch o.kind {
	case "A":
		return "A"
	case "B":
		return fmt.Sprintf("B%d", len(o.xs))
	case "Off":
		return "off"
	case "On":
		return "on"
	case "Txt":
		return o.s
	case "Two":
		return "(" + o.sub[0].tag() + "|" + o.sub[1].tag() + ")"
	case "Many":
		var ts []string
		for _, x := range o.sub {
			ts = append(ts, x.tag())
		}
		return "[" + strings.Join(ts, ",") + "]"
	case "May":
		if o.some {
			return "?" + o.sub[0].tag()
		}
		return "?"
	case "Ei":
		if o.some {
			return "r" + o.sub[1].tag()
		}
		return "l" + o.sub[0].tag()
	case "Nt":
		return "n" + o.sub[0].tag()
	}
	return "d" + o.sub[0].tag()
}

type genFrame struct {
	o     map[string]*genObj
	h, k  int64
	steps *int
}

func (f *genFrame) step(n int) {
	if *f.steps += n; *f.steps > 60000 {
		panic(genLong{})
	}
}

func (f *genFrame) mix(x int64) { f.h = f.h*31 + x }

// genVar is a variable: its type's text, how deep that is, and the paths of
// its fields that are Cells themselves.
type genVar struct {
	name, typ string
	depth     int
}

type genStmt struct {
	text []string
	run  func(*genFrame)
}

type genFn struct {
	body []genStmt
	ret  bool // returns a Two[U, T] in place of an Int
}

type gens struct {
	r     *rand.Rand
	n     int
	fns   []*genFn
	calls int
	boxed bool // value: only a Cell is expected here
}

func (g *gens) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }

func genRun(ss []genStmt, f *genFrame) {
	for _, s := range ss {
		f.step(1)
		s.run(f)
	}
}

func genText(ss []genStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text {
			out = append(out, "  "+l)
		}
	}
	return out
}

func genMix(e string) string { return "h = h.wrapping_mul(31).wrapping_add(" + e + ")" }

// wrap makes a new variable of a type built from those of a and b.
func (g *gens) wrap(a, b genVar) (genVar, genStmt) {
	v := genVar{name: g.name("w"), depth: max(a.depth, b.depth) + 1}
	x, y := a.name, b.name
	at := func(f *genFrame, n string) *genObj { o := f.o[n]; f.step(o.size()); return o.clone() }
	var lit string
	var mk func(*genFrame) *genObj
	one := func(kind string, some bool, n int64, names ...string) func(*genFrame) *genObj {
		return func(f *genFrame) *genObj {
			o := &genObj{kind: kind, some: some, n: n}
			for _, s := range names {
				o.sub = append(o.sub, at(f, s))
			}
			return o
		}
	}
	switch g.r.Intn(9) {
	case 0, 1:
		v.typ, lit, mk = "Two["+a.typ+", "+b.typ+"]", "Two{a: "+x+", b: "+y+", n: 0}", one("Two", false, 0, x, y)
	case 2:
		v.typ, lit, mk = "Many["+a.typ+"]", "Many{xs: ["+x+", "+x+"], n: 1}", one("Many", false, 1, x, x)
	case 3:
		v.typ, lit, mk = "May["+a.typ+"]", "May{v: Some("+x+"), spare: "+x+"}", one("May", true, 0, x, x)
	case 4:
		v.typ, lit, mk = "Ei["+a.typ+", "+b.typ+"]", "Ei.R(y: "+y+", x: "+x+")", one("Ei", true, 0, x, y)
	case 5:
		v.typ, lit, mk = "Ei["+a.typ+", "+b.typ+"]", "Ei.L(x: "+x+")", one("Ei", false, 0, x)
		// L holds no Y; the model keeps sub[1] unused
	case 6:
		v.typ, lit, mk = "Nt["+a.typ+"]", "Nt("+x+")", one("Nt", false, 0, x)
	case 7:
		v.typ, lit, mk, v.depth = "Dyn", "Dyn{c: "+x+"}", one("Dyn", false, 0, x), 1
	case 8:
		v.typ, lit, mk, v.depth = "Cell", x, func(f *genFrame) *genObj { return at(f, x) }, 1
	}
	return v, genStmt{[]string{"var " + v.name + ": " + v.typ + " = " + lit}, func(f *genFrame) { f.o[v.name] = mk(f) }}
}

func (g *gens) block(vs []genVar, n, d, fn int) []genStmt {
	vs = append([]genVar(nil), vs...)
	outer := len(vs)
	var out []genStmt
	add := func(run func(*genFrame), text ...string) { out = append(out, genStmt{text, run}) }
	for ; n > 0; n-- {
		a, b := vs[g.r.Intn(len(vs))], vs[g.r.Intn(len(vs))]
		x, y, c := a.name, b.name, int64(g.r.Intn(40))
		switch g.r.Intn(13) {
		case 0, 1:
			add(func(f *genFrame) { f.mix(f.o[x].add(c)) }, genMix(fmt.Sprintf("%s.add(%d)", x, c)))
		case 2:
			add(func(f *genFrame) { f.step(f.o[x].size()); f.mix(f.o[x].sum() ^ int64(len(f.o[y].tag()))) },
				genMix(x+".sum() ^ "+y+".tag().len()"))
		case 3: // a copy, then both change
			v := genVar{g.name("c"), a.typ, a.depth}
			add(func(f *genFrame) {
				f.step(f.o[x].size())
				f.o[v.name] = f.o[x].clone()
				f.mix(f.o[x].add(c))
				f.mix(f.o[v.name].add(c + 1))
			}, "var "+v.name+" = "+x, genMix(fmt.Sprintf("%s.add(%d)", x, c)), genMix(fmt.Sprintf("%s.add(%d)", v.name, c+1)))
			vs = append(vs, v)
		case 4, 5, 6:
			if max(a.depth, b.depth) >= 2 {
				n++ // another try: small variables are always there
				a, b = vs[0], vs[1]
			}
			v, s := g.wrap(a, b)
			out = append(out, s)
			vs = append(vs, v)
		case 7: // a closure over a copy, called after the original changed
			c1, z := g.name("f"), g.name("z")
			add(func(f *genFrame) {
				f.step(3 * f.o[x].size())
				kept := f.o[x].clone()
				f.mix(f.o[x].add(c))
				for _, k := range []int64{c, c + 3} {
					o := kept.clone()
					f.mix(o.add(k) ^ o.sum())
				}
			}, "let "+c1+" = fn(k: Int) -> Int {", "  var "+z+" = "+x, "  "+z+".add(k) ^ "+z+".sum()", "}",
				genMix(fmt.Sprintf("%s.add(%d)", x, c)), genMix(fmt.Sprintf("%s(%d)", c1, c)), genMix(fmt.Sprintf("%s(%d)", c1, c+3)))
		case 8:
			if d == 0 {
				n++
				continue
			}
			in, times := g.block(vs, g.r.Intn(2)+1, d-1, fn), 1+g.r.Intn(4)
			i := g.name("i")
			add(func(f *genFrame) {
				for i := range times {
					f.mix(f.o[x].add(int64(i)))
					genRun(in, f)
				}
			}, append(append([]string{fmt.Sprintf("for %s in 0..%d {", i, times), "  " + genMix(x+".add("+i+")")}, genText(in)...), "}")...)
		case 9:
			if d == 0 {
				n++
				continue
			}
			p, q := g.block(vs, g.r.Intn(2)+1, d-1, fn), g.block(vs, g.r.Intn(2)+1, d-1, fn)
			text := append([]string{"if " + x + ".sum() & 1 == 0 {"}, genText(p)...)
			text = append(append(text, "} else {"), genText(q)...)
			add(func(f *genFrame) {
				if f.o[x].sum()&1 == 0 {
					genRun(p, f)
				} else {
					genRun(q, f)
				}
			}, append(text, "}")...)
		case 10: // through a list and a map of the type
			l, z := g.name("l"), g.name("v")
			add(func(f *genFrame) {
				f.step(4 * f.o[x].size())
				p, q := f.o[x].clone(), f.o[x].clone()
				f.mix(p.add(c))
				f.mix(p.sum() ^ q.sum())
				f.mix(q.add(c + 2))
				f.o[x] = q
			}, "var "+l+" = ["+x+", "+x+"]", genMix(fmt.Sprintf("%s[0].add(%d)", l, c)), genMix(l+"[0].sum() ^ "+l+"[1].sum()"),
				"if let Some("+z+") = "+l+".pop() {", "  var o = "+z, "  "+genMix(fmt.Sprintf("o.add(%d)", c+2)), "  "+x+" = o", "}")
		default:
			if fn == 0 || g.calls == 0 {
				n++
				if d == 0 && g.r.Intn(3) == 0 {
					n--
				}
				continue
			}
			if x == y {
				b = vs[0]
				if x == b.name {
					b = vs[1]
				}
				y = b.name
			}
			if a.depth+b.depth > 3 {
				a, b = vs[0], vs[1]
				x, y = a.name, b.name
			}
			g.calls--
			k := g.r.Intn(fn)
			callee := g.fns[k]
			call := func(f *genFrame) *genFrame {
				f.step(f.o[x].size() + f.o[y].size())
				in := &genFrame{o: map[string]*genObj{"t": f.o[x], "u": f.o[y].clone()}, k: c, steps: f.steps}
				in.h = c
				genRun(callee.body, in)
				f.o[x] = in.o["t"]
				return in
			}
			if callee.ret {
				v := genVar{g.name("r"), "Two[" + b.typ + ", " + a.typ + "]", max(a.depth, b.depth) + 1}
				add(func(f *genFrame) {
					in := call(f)
					f.step(in.o["t"].size())
					f.o[v.name] = &genObj{kind: "Two", n: in.h & 7, sub: []*genObj{in.o["u"], in.o["t"].clone()}}
				}, fmt.Sprintf("var %s = g%d(%s, %s, %d)", v.name, k, x, y, c))
				vs = append(vs, v)
			} else {
				add(func(f *genFrame) { f.mix(call(f).h) }, genMix(fmt.Sprintf("g%d(%s, %s, %d)", k, x, y, c)))
			}
		}
	}
	for _, v := range vs[outer:] {
		add(func(f *genFrame) { f.step(f.o[v.name].size()); f.mix(f.o[v.name].sum()) }, genMix(v.name+".sum()"))
	}
	return out
}

// value is a literal of a random type for main, with its type.
func (g *gens) value(d int) (typ, lit string, o *genObj) {
	c := int64(g.r.Intn(50))
	k := g.r.Intn(11)
	if g.boxed && k == 8 {
		k = 4 // nothing says what an L's Y is where only a Cell is expected
	}
	if d == 0 {
		k %= 4
	}
	sub := func() (string, string, *genObj) { return g.value(d - 1) }
	switch k {
	case 0:
		return "A", fmt.Sprintf("A{n: %d}", c), &genObj{kind: "A", n: c}
	case 1:
		return "B", fmt.Sprintf("B{s: \"s%d\", xs: [%d]}", c, c), &genObj{kind: "B", s: fmt.Sprintf("s%d", c), xs: []int64{c}}
	case 2:
		return "E", fmt.Sprintf("E.Txt(s: \"e%d\", n: %d)", c, c), &genObj{kind: "Txt", s: fmt.Sprintf("e%d", c), n: c}
	case 3:
		return "E", "E.Off", &genObj{kind: "Off"}
	case 4, 5:
		t, l, a := sub()
		u, m, b := sub()
		return "Two[" + t + ", " + u + "]", "Two{a: " + l + ", b: " + m + ", n: 0}", &genObj{kind: "Two", sub: []*genObj{a, b}}
	case 6:
		t, l, a := sub()
		return "Many[" + t + "]", "Many{xs: [" + l + "], n: 0}", &genObj{kind: "Many", sub: []*genObj{a}}
	case 7:
		t, l, a := sub()
		// v is None: the model's sub[0] waits for the first add
		return "May[" + t + "]", "May{v: None, spare: " + l + "}", &genObj{kind: "May", sub: []*genObj{a.clone(), a}}
	case 8:
		t, l, a := sub()
		u, _, _ := sub()
		return "Ei[" + t + ", " + u + "]", "Ei.L(x: " + l + ")", &genObj{kind: "Ei", sub: []*genObj{a}}
	case 9:
		t, l, a := sub()
		return "Nt[" + t + "]", "Nt(" + l + ")", &genObj{kind: "Nt", sub: []*genObj{a}}
	}
	was := g.boxed
	g.boxed = true
	_, l, a := sub()
	g.boxed = was
	return "Dyn", "Dyn{c: " + l + "}", &genObj{kind: "Dyn", sub: []*genObj{a}}
}

func (g *gens) program(seed int64) (src, want string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(genLong); !long {
				panic(e)
			}
			ok = false
		}
	}()
	var b, main, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Generics, seed %d\n\n%s", seed, genTypes)
	main.WriteString("fn main(os: Os) {\n")
	n := 2 + g.r.Intn(3)
	for i := range n {
		g.calls = 2
		fn := &genFn{ret: g.r.Intn(3) == 0}
		fn.body = g.block([]genVar{{"t", "T", 0}, {"u", "U", 0}}, 4+g.r.Intn(6), 2, i)
		fn.body = append(fn.body, genStmt{[]string{genMix("u.sum()")}, func(f *genFrame) { f.mix(f.o["u"].sum()) }})
		g.fns = append(g.fns, fn)
		ret, last := "Int", "h"
		if fn.ret {
			ret, last = "Two[U, T]", "Two{a: u, b: t, n: h & 7}"
		}
		fmt.Fprintf(&b, "fn g%d[T: Cell, U: Cell](var t: T, u0: U, k: Int) -> %s {\n  var u = u0\n  var h = k\n%s\n  %s\n}\n\n", i, ret, strings.Join(genText(fn.body), "\n"), last)
	}
	for i := range n {
		for range 2 {
			g.boxed = g.r.Intn(4) == 0
			t, l, o := g.value(2)
			if g.boxed {
				t = "Cell"
			}
			g.boxed = false
			u, m, p := g.value(1)
			x, y, r, k := g.name("a"), g.name("b"), g.name("r"), int64(g.r.Intn(30))
			steps := 0
			f := &genFrame{o: map[string]*genObj{"t": o.clone(), "u": p.clone()}, h: k, steps: &steps}
			genRun(g.fns[i].body, f)
			h := f.h
			show := r
			if g.fns[i].ret {
				show = r + ".sum()"
				h = (&genObj{kind: "Two", n: f.h & 7, sub: []*genObj{f.o["u"], f.o["t"]}}).sum()
			}
			if len(f.o["t"].tag()) > 4000 {
				return "", "", false
			}
			fmt.Fprintf(&main, "  var %s: %s = %s\n  let %s: %s = %s\n  let %s = g%d(%s, %s, %d)\n  os.stdio.println(\"${%s} ${%s.sum()} ${%s.tag()} ${%s.sum()}\")\n",
				x, t, l, y, u, m, r, i, x, y, k, show, x, x, y)
			fmt.Fprintf(&out, "%d %d %s %d\n", h, f.o["t"].sum(), f.o["t"].tag(), p.sum())
		}
	}
	return b.String() + main.String() + "}\n", out.String(), true
}
