package progen

import (
	"fmt"
	"math/rand"
	"strings"
)

// Flow returns a program over interface values and what it must print:
// `var self` methods called on values that are copied, nested, kept in
// lists and struct fields, passed as `var` arguments and to generic
// functions, sent on channels and captured by closures and tasks, with
// contracts, errors and defers in the methods. A copy never sees a later
// change of the original (core 5.1), which is all the model knows. A
// task's result does not depend on how the tasks interleave.
func Flow(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &flow{r: rand.New(rand.NewSource(seed*4001 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/flow\n", "main.xo": src}, out
		}
	}
}

const flowTypes = `enum Bad {
  Low(n: Int)
  Other(s: Str)
}

interface Shape {
  fn bump(var self, k: Int) -> Int
  fn total(self) -> Int
  fn absorb(var self, o: Shape)
  fn check(var self, k: Int) -> Int ! Bad
}

struct A {
  n: Int
  log: List[Int]
}

struct B {
  a: Int
  b: Int
  c: Int
  d: Int
  s: Str
}

struct C {
  inner: Shape
  w: Int
}

struct D {
  x: Int
}

struct Box {
  s: Shape
  n: Int
  t: Shape
}

fn (var x: A) bump(k: Int) -> Int
  ensures x.n == old(x.n).wrapping_add(k)
{
  x.n = x.n.wrapping_add(k)
  x.log.push(k)
  x.n
}

fn (x: A) total() -> Int {
  x.log.fold(x.n, fn(h, v) { h.wrapping_mul(31).wrapping_add(v) })
}

fn (var x: A) absorb(o: Shape) {
  x.log.push(o.total())
}

fn (var x: A) check(k: Int) -> Int ! Bad
  requires k > 3 else Bad.Low(n: k)
{
  x.n = x.n.wrapping_add(1)
  if k > 8 {
    return Err(Bad.Other(s: "k${k}"))
  }
  x.bump(k)
}

fn (var x: B) bump(k: Int) -> Int {
  x.a = x.b
  x.b = x.c
  x.c = x.d
  x.d = k
  x.a
}

fn (x: B) total() -> Int {
  x.a ^ x.b.wrapping_mul(3) ^ x.c.wrapping_mul(5) ^ x.d.wrapping_mul(7) ^ x.s.len()
}

fn (var x: B) absorb(o: Shape) {
  x.s += "${o.total()}"
}

fn (var x: B) check(k: Int) -> Int ! Bad {
  defer { x.c = x.c.wrapping_add(1) }
  if k < 5 {
    return Err(Bad.Low(n: x.c))
  }
  x.bump(k)
}

fn (var x: C) bump(k: Int) -> Int
  ensures x.w == old(x.w).wrapping_add(1)
{
  x.w = x.w.wrapping_add(1)
  x.inner.bump(k.wrapping_add(x.w))
}

fn (x: C) total() -> Int {
  x.inner.total().wrapping_mul(17) ^ x.w
}

fn (var x: C) absorb(o: Shape) {
  x.inner = o
}

fn (var x: C) check(k: Int) -> Int ! Bad {
  let r = x.inner.check(k)?
  x.w = x.w.wrapping_add(r)
  r
}

fn (var x: D) bump(k: Int) -> Int {
  x.x = x.x ^ k
  x.x
}

fn (x: D) total() -> Int { x.x }

fn (var x: D) absorb(o: Shape) {
  x.x = o.total()
}

fn (var x: D) check(k: Int) -> Int ! Bad
  requires k != 6 else Bad.Other(s: "six")
{
  x.x
}

// keep copies a value: a change after it is stored is then no lost update
fn keep(x: Shape) -> Shape { x }

fn twice[T: Shape](var t: T, k: Int) -> Int {
  t.bump(k) ^ t.bump(k.wrapping_add(1)).wrapping_mul(3)
}

fn swap(var a: Shape, var b: Shape) {
  let t = a
  a = b
  b = t
}

fn checked(var a: Shape, b: Shape, k: Int) -> Int ! Bad {
  let before = a
  a.absorb(b)
  let r = a.check(k)?
  defer { a = before }
  let q = a.check(k.wrapping_add(1))?
  r ^ q ^ a.total()
}

fn code(e: Bad) -> Int {
  match e {
    Low(n) => n.wrapping_mul(3)
    Other(s) => s.len()
  }
}

`

type flowObj struct {
	kind  byte // 'A' to 'D'
	n     [5]int64
	log   []int64
	s     string
	inner *flowObj
}

type flowLong struct{}

func (o *flowObj) clone() *flowObj {
	c := *o
	c.log = append([]int64(nil), o.log...)
	if o.inner != nil {
		c.inner = o.inner.clone()
	}
	return &c
}

func (o *flowObj) bump(k int64) int64 {
	switch o.kind {
	case 'A':
		o.n[0] += k
		if o.log = append(o.log, k); len(o.log) > 400 {
			panic(flowLong{})
		}
		return o.n[0]
	case 'B':
		o.n[0], o.n[1], o.n[2], o.n[3] = o.n[1], o.n[2], o.n[3], k
		return o.n[0]
	case 'C':
		o.n[0]++
		return o.inner.bump(k + o.n[0])
	}
	o.n[0] ^= k
	return o.n[0]
}

func (o *flowObj) total() int64 {
	switch o.kind {
	case 'A':
		h := o.n[0]
		for _, v := range o.log {
			h = h*31 + v
		}
		return h
	case 'B':
		return o.n[0] ^ o.n[1]*3 ^ o.n[2]*5 ^ o.n[3]*7 ^ int64(len(o.s))
	case 'C':
		return o.inner.total()*17 ^ o.n[0]
	}
	return o.n[0]
}

func (o *flowObj) absorb(p *flowObj) {
	switch o.kind {
	case 'A':
		o.log = append(o.log, p.total())
	case 'B':
		if o.s += fmt.Sprint(p.total()); len(o.s) > 2000 {
			panic(flowLong{})
		}
	case 'C':
		o.inner = p.clone()
		d := 0
		for q := o; q.inner != nil; q = q.inner {
			if d++; d > 12 {
				panic(flowLong{})
			}
		}
	default:
		o.n[0] = p.total()
	}
}

// check returns the result, or the code of its error and false.
func (o *flowObj) check(k int64) (int64, bool) {
	switch o.kind {
	case 'A':
		if k <= 3 {
			return k * 3, false
		}
		o.n[0]++
		if k > 8 {
			return int64(len(fmt.Sprint("k", k))), false
		}
		return o.bump(k), true
	case 'B':
		defer func() { o.n[2]++ }()
		if k < 5 {
			return o.n[2] * 3, false
		}
		return o.bump(k), true
	case 'C':
		r, ok := o.inner.check(k)
		if ok {
			o.n[0] += r
		}
		return r, ok
	}
	if k == 6 {
		return 3, false
	}
	return o.n[0], true
}

type flowFrame struct {
	o     map[string]*flowObj
	n     map[string]int64
	l     map[string][]*flowObj
	steps *int
}

func (f *flowFrame) step() {
	if *f.steps++; *f.steps > 3000 {
		panic(flowLong{})
	}
}

type (
	flowE struct {
		text string
		ev   func(*flowFrame) *flowObj // a value of its own
	}
	flowI struct {
		text string
		ev   func(*flowFrame) int64
	}
	flowPlace struct {
		text    string
		typ     string // Shape, or the struct's name
		changed *bool
		at      func(*flowFrame) *flowObj
		set     func(*flowFrame, *flowObj)
	}
	flowStmt struct {
		text func() []string
		do   func(*flowFrame)
	}
)

type flow struct {
	r      *rand.Rand
	n      int
	places []flowPlace
	lists  []flowPlace
	ints   []string
	loops  int
	inTask bool
}

func (g *flow) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *flow) one(n int) bool       { return g.r.Intn(n) == 0 }

func (g *flow) num() flowI {
	if len(g.ints) > 0 && g.one(2) {
		x := g.ints[g.r.Intn(len(g.ints))]
		return flowI{x, func(f *flowFrame) int64 { return f.n[x] }}
	}
	k := int64(g.r.Intn(12))
	return flowI{fmt.Sprint(k), func(*flowFrame) int64 { return k }}
}

func (g *flow) literal(kind byte, d int) flowE {
	var n [5]int64
	for i := range n {
		n[i] = int64(g.r.Intn(20))
	}
	switch kind {
	case 'A':
		m := g.num()
		return flowE{fmt.Sprintf("A{n: %s, log: [%d, %d]}", m.text, n[1], n[2]), func(f *flowFrame) *flowObj {
			return &flowObj{kind: 'A', n: [5]int64{m.ev(f)}, log: []int64{n[1], n[2]}}
		}}
	case 'B':
		m := g.num()
		return flowE{fmt.Sprintf("B{a: %d, b: %s, c: %d, d: %d, s: \"b%d\"}", n[0], m.text, n[2], n[3], n[4]), func(f *flowFrame) *flowObj {
			return &flowObj{kind: 'B', n: [5]int64{n[0], m.ev(f), n[2], n[3]}, s: fmt.Sprint("b", n[4])}
		}}
	case 'C':
		in := g.shape(d - 1)
		return flowE{fmt.Sprintf("C{inner: %s, w: %d}", in.text, n[0]), func(f *flowFrame) *flowObj {
			return &flowObj{kind: 'C', n: [5]int64{n[0]}, inner: in.ev(f)}
		}}
	}
	m := g.num()
	return flowE{"D{x: " + m.text + "}", func(f *flowFrame) *flowObj { return &flowObj{kind: 'D', n: [5]int64{m.ev(f)}} }}
}

// shape is a value of type Shape, made or copied.
func (g *flow) shape(d int) flowE {
	if len(g.lists) > 0 && g.one(4) {
		l, i, e := g.lists[g.r.Intn(len(g.lists))].text, g.r.Intn(3), g.literal('D', 0)
		return flowE{fmt.Sprintf("keep(%s.get(%d) ?? %s)", l, i, e.text), func(f *flowFrame) *flowObj {
			if x := f.l[l]; i < len(x) {
				return x[i].clone()
			}
			return e.ev(f)
		}}
	}
	if len(g.places) > 0 && !g.one(3) {
		p := g.places[g.r.Intn(len(g.places))]
		return flowE{"keep(" + p.text + ")", func(f *flowFrame) *flowObj { return p.at(f).clone() }}
	}
	kind := "ABCD"[g.r.Intn(4)]
	if d <= 0 && kind == 'C' {
		kind = 'B'
	}
	e := g.literal(kind, d)
	return flowE{"keep(" + e.text + ")", e.ev}
}

func flowLine(s string, do func(*flowFrame)) flowStmt {
	return flowStmt{func() []string { return []string{s} }, func(f *flowFrame) { f.step(); do(f) }}
}

func flowIndent(ss []flowStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text() {
			out = append(out, "  "+l)
		}
	}
	return out
}

func flowRun(ss []flowStmt, f *flowFrame) {
	for _, s := range ss {
		s.do(f)
	}
}

func (g *flow) mix(e flowI) flowStmt {
	return flowLine("h = h.wrapping_mul(31).wrapping_add("+e.text+")", func(f *flowFrame) { x := e.ev(f); f.n["h"] = f.n["h"]*31 + x })
}

func flowTotal(p flowPlace) flowI {
	return flowI{p.text + ".total()", func(f *flowFrame) int64 { return p.at(f).total() }}
}

func flowVar(name, typ string) flowPlace {
	return flowPlace{name, typ, new(bool), func(f *flowFrame) *flowObj { return f.o[name] }, func(f *flowFrame, x *flowObj) { f.o[name] = x }}
}

func (g *flow) declare(prefix, typ string, e flowE) (flowPlace, flowStmt) {
	p := flowVar(g.name(prefix), typ)
	return p, flowStmt{func() []string {
		k := "let"
		if *p.changed {
			k = "var"
		}
		return []string{k + " " + p.text + ": " + typ + " = " + e.text}
	}, func(f *flowFrame) { f.step(); p.set(f, e.ev(f)) }}
}

// place is a place to change; shape asks for one of type Shape.
func (g *flow) place(shape bool) (flowPlace, bool) {
	for try := 0; try < 8 && len(g.places) > 0; try++ {
		if p := g.places[g.r.Intn(len(g.places))]; !shape || p.typ == "Shape" {
			*p.changed = true
			return p, true
		}
	}
	return flowPlace{}, false
}

func (g *flow) block(n, d int) []flowStmt {
	np, nl, ni := len(g.places), len(g.lists), len(g.ints)
	var ss []flowStmt
	for ; n > 0; n-- {
		ss = append(ss, g.stmt(d)...)
	}
	for _, p := range g.places[np:] {
		ss = append(ss, g.mix(flowTotal(p)))
	}
	for _, p := range g.lists[nl:] {
		ss = append(ss, g.sum(p.text))
	}
	g.places, g.lists, g.ints = g.places[:np], g.lists[:nl], g.ints[:ni]
	return ss
}

func (g *flow) sum(l string) flowStmt {
	x := g.name("x")
	return flowStmt{func() []string {
		return []string{"for " + x + " in " + l + " {", "  h = h.wrapping_mul(31).wrapping_add(" + x + ".total())", "}"}
	}, func(f *flowFrame) {
		for _, y := range f.l[l] {
			f.n["h"] = f.n["h"]*31 + y.total()
		}
	}}
}

func (g *flow) stmt(d int) []flowStmt {
	switch k := g.r.Intn(24); {
	case k < 2:
		p, s := g.declare("v", "Shape", g.shape(2))
		g.places = append(g.places, p)
		return []flowStmt{s}
	case k == 2:
		kind := "ABCD"[g.r.Intn(4)]
		p, s := g.declare("c", string(kind), g.literal(kind, 2))
		g.places = append(g.places, p)
		return []flowStmt{s}
	case k == 3:
		return g.box()
	case k == 4 && len(g.lists) < 3:
		l, a, b := flowVar(g.name("l"), "List[Shape]"), g.shape(1), g.shape(1)
		g.lists = append(g.lists, l)
		return []flowStmt{{func() []string {
			w := "let"
			if *l.changed {
				w = "var"
			}
			return []string{fmt.Sprintf("%s %s: List[Shape] = [%s, %s]", w, l.text, a.text, b.text)}
		}, func(f *flowFrame) { f.step(); x := a.ev(f); f.l[l.text] = []*flowObj{x, b.ev(f)} }}}
	case k < 8:
		if p, ok := g.place(false); ok {
			e := g.num()
			return []flowStmt{g.mix(flowI{p.text + ".bump(" + e.text + ")", func(f *flowFrame) int64 { return p.at(f).bump(e.ev(f)) }})}
		}
	case k < 10:
		if p, ok := g.place(false); ok {
			e := g.shape(1)
			return []flowStmt{flowLine(p.text+".absorb("+e.text+")", func(f *flowFrame) { x := e.ev(f); p.at(f).absorb(x) })}
		}
	case k == 10:
		if p, ok := g.place(true); ok {
			e := g.shape(2)
			return []flowStmt{flowLine(p.text+" = "+e.text, func(f *flowFrame) { p.set(f, e.ev(f)) })}
		}
	case k < 13:
		if p, ok := g.place(false); ok {
			e := g.num()
			return []flowStmt{g.caught(p.text+".check("+e.text+")", func(f *flowFrame) int64 { r, _ := p.at(f).check(e.ev(f)); return r })}
		}
	case k == 13:
		if p, ok := g.place(true); ok {
			e, b := g.num(), g.shape(1)
			return []flowStmt{g.caught("checked("+p.text+", "+b.text+", "+e.text+")", func(f *flowFrame) int64 {
				y := b.ev(f)
				k := e.ev(f)
				a := p.at(f)
				before := a.clone()
				a.absorb(y)
				r, ok := a.check(k)
				if !ok {
					return r
				}
				defer func() { p.set(f, before) }()
				q, ok := a.check(k + 1)
				if !ok {
					return q
				}
				return r ^ q ^ a.total()
			})}
		}
	case k == 14:
		if p, ok := g.place(false); ok {
			e := g.num()
			return []flowStmt{g.mix(flowI{"twice(" + p.text + ", " + e.text + ")", func(f *flowFrame) int64 {
				k := e.ev(f)
				a := p.at(f).bump(k)
				return a ^ p.at(f).bump(k+1)*3
			}})}
		}
	case k == 15:
		if p, ok := g.place(true); ok {
			if q, ok := g.place(true); ok && strings.SplitN(p.text, ".", 2)[0] != strings.SplitN(q.text, ".", 2)[0] {
				return []flowStmt{flowLine("swap("+p.text+", "+q.text+")", func(f *flowFrame) { a, b := p.at(f), q.at(f); p.set(f, b); q.set(f, a) })}
			}
		}
	case k == 16 && len(g.lists) > 0:
		l := g.lists[g.r.Intn(len(g.lists))]
		*l.changed = true
		if g.one(2) {
			e := g.shape(1)
			return []flowStmt{flowLine(l.text+".push("+e.text+")", func(f *flowFrame) {
				x := e.ev(f)
				if f.l[l.text] = append(append([]*flowObj(nil), f.l[l.text]...), x); len(f.l[l.text]) > 20 {
					panic(flowLong{})
				}
			})}
		}
		i, e := g.r.Intn(2), g.num()
		return []flowStmt{g.mix(flowI{fmt.Sprintf("%s[%d].bump(%s)", l.text, i, e.text), func(f *flowFrame) int64 { return f.l[l.text][i].bump(e.ev(f)) }})}
	case k == 17 && d > 0 && g.loops < 2:
		g.loops++
		defer func() { g.loops-- }()
		i, n := g.name("i"), int64(1+g.r.Intn(5))
		g.ints = append(g.ints, i)
		body := append([]flowStmt{g.mix(flowI{i, func(f *flowFrame) int64 { return f.n[i] }})}, g.block(1+g.r.Intn(3), d-1)...)
		g.ints = g.ints[:len(g.ints)-1]
		return []flowStmt{{func() []string {
			return append(append([]string{fmt.Sprintf("for %s in 0..%d {", i, n)}, flowIndent(body)...), "}")
		}, func(f *flowFrame) {
			for k := int64(0); k < n; k++ {
				f.n[i] = k
				flowRun(body, f)
			}
		}}}
	case k == 18 && d > 0:
		p := g.places[g.r.Intn(len(g.places))]
		m := int64(1 + g.r.Intn(3))
		a, b := g.block(1+g.r.Intn(2), d-1), g.block(1, d-1)
		return []flowStmt{{func() []string {
			o := append([]string{fmt.Sprintf("if %s.total() & %d == 0 {", p.text, m)}, flowIndent(a)...)
			return append(append(append(o, "} else {"), flowIndent(b)...), "}")
		}, func(f *flowFrame) {
			f.step()
			if p.at(f).total()&m == 0 {
				flowRun(a, f)
			} else {
				flowRun(b, f)
			}
		}}}
	case k < 21:
		return g.closure(d)
	case k == 21 && len(g.lists) > 0:
		return g.channel()
	}
	return []flowStmt{g.mix(flowTotal(g.places[g.r.Intn(len(g.places))]))}
}

func (g *flow) caught(call string, ev func(*flowFrame) int64) flowStmt {
	n, e := g.name("n"), g.name("e")
	return flowStmt{func() []string {
		return []string{"let " + n + " = match " + call + " {", "  Ok(" + e + ") => " + e, "  Err(" + e + ") => code(" + e + ")", "}",
			"h = h.wrapping_mul(31).wrapping_add(" + n + ")"}
	}, func(f *flowFrame) { f.step(); x := ev(f); f.n["h"] = f.n["h"]*31 + x }}
}

// box declares a struct with two Shape fields, which are places too.
func (g *flow) box() []flowStmt {
	a, b, n := g.shape(1), g.shape(1), int64(g.r.Intn(9))
	name, changed := g.name("b"), new(bool)
	field := func(x string) flowPlace {
		p := flowVar(name+"."+x, "Shape")
		p.changed = changed
		return p
	}
	s, t := field("s"), field("t")
	g.places = append(g.places, s, t)
	return []flowStmt{{func() []string {
		k := "let"
		if *changed {
			k = "var"
		}
		return []string{fmt.Sprintf("%s %s = Box{s: %s, n: %d, t: %s}", k, name, a.text, n, b.text)}
	}, func(f *flowFrame) { f.step(); x := a.ev(f); y := b.ev(f); s.set(f, x); t.set(f, y) }},
		g.mix(flowI{name + ".n", func(*flowFrame) int64 { return n }})}
}

// closure is a closure or a task that copies a captured value and changes
// the copy, while the function changes the original.
func (g *flow) closure(d int) []flowStmt {
	p := g.places[g.r.Intn(len(g.places))]
	c, mine := g.name("k"), flowVar(g.name("m"), "Shape")
	*mine.changed = true
	saved, all, lists := g.places, g.ints, g.lists
	ints := append([]string(nil), all...) // its own array: a later loop writes to that of g.ints
	g.places, g.lists = []flowPlace{mine}, nil
	first := flowStmt{func() []string { return []string{"var " + mine.text + ": Shape = " + p.text} }, nil}
	body := []flowStmt{g.mix(flowI{mine.text + ".bump(3)", func(f *flowFrame) int64 { return mine.at(f).bump(3) }})}
	task := g.one(2) && !g.inTask
	was := g.inTask
	g.inTask = true
	body = append(body, g.block(1+g.r.Intn(2), min(d-1, 1))...)
	g.inTask = was
	body = append(body, g.mix(flowTotal(mine)))
	g.places, g.ints, g.lists = saved, all, lists
	run := func(captured *flowObj, f *flowFrame) int64 {
		in := &flowFrame{map[string]*flowObj{mine.text: captured.clone()}, map[string]int64{"h": 5}, map[string][]*flowObj{}, f.steps}
		for _, i := range ints {
			in.n[i] = f.n["@"+c+i]
		}
		flowRun(body, in)
		return in.n["h"]
	}
	capture := func(f *flowFrame) {
		f.step()
		f.o[c] = p.at(f).clone()
		for _, i := range ints {
			f.n["@"+c+i] = f.n[i]
		}
	}
	fn := func(head, tail string) []string {
		o := append([]string{head, "  var h = 5"}, "  "+first.text()[0])
		return append(append(o, flowIndent(body)...), "  h", tail)
	}
	if !task {
		out := []flowStmt{{func() []string { return fn("let "+c+" = fn() -> Int {", "}") }, capture}}
		out = append(out, g.stmt(0)...)
		for n := 1 + g.r.Intn(2); n > 0; n-- {
			out = append(out, g.mix(flowI{c + "()", func(f *flowFrame) int64 { return run(f.o[c], f) }}))
		}
		return out
	}
	mid := g.block(2, 0)
	var in []flowStmt
	in = append(in, flowStmt{func() []string { return fn("let "+c+" = s.spawn(fn() -> Int {", "})") }, capture})
	in = append(append(in, mid...), g.mix(flowI{c + ".await", func(f *flowFrame) int64 { return run(f.o[c], f) }}))
	return []flowStmt{{func() []string { return append(append([]string{"scope s {"}, flowIndent(in)...), "}") }, func(f *flowFrame) { flowRun(in, f) }}}
}

// channel sends a list's values from a task and changes what arrives.
func (g *flow) channel() []flowStmt {
	l := g.lists[g.r.Intn(len(g.lists))].text
	ch, x, y, n := g.name("ch"), g.name("x"), g.name("y"), 1+g.r.Intn(3)
	if g.inTask {
		return []flowStmt{g.sum(l)}
	}
	return []flowStmt{{func() []string {
		return []string{
			fmt.Sprintf("let %s = Chan[Shape].new(cap: %d)", ch, n),
			"scope s {",
			"  s.spawn(fn() {",
			"    for " + x + " in " + l + " {",
			"      " + ch + ".send(" + x + ")",
			"    }",
			"    " + ch + ".close()",
			"  })",
			"  for " + x + " in " + ch + " {",
			"    var " + y + " = " + x,
			"    h = h.wrapping_mul(31).wrapping_add(" + y + ".bump(2) ^ " + x + ".total())",
			"  }",
			"}"}
	}, func(f *flowFrame) {
		for _, o := range f.l[l] {
			f.step()
			f.n["h"] = f.n["h"]*31 + (o.clone().bump(2) ^ o.total())
		}
	}}, g.sum(l)}
}

func (g *flow) program(seed int64) (src, want string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(flowLong); !long {
				panic(e)
			}
			ok = false
		}
	}()
	var b, main, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Flow, seed %d\n\n", seed)
	b.WriteString(flowTypes)
	main.WriteString("fn main(os: Os) {\n")
	for n := 2 + g.r.Intn(3); n > 0; n-- {
		fn := g.name("f")
		p, q := flowVar("p", "Shape"), flowVar("q", "Shape")
		cp, cs := g.declare("v", "Shape", flowE{"q", func(f *flowFrame) *flowObj { return q.at(f).clone() }})
		g.places, g.lists, g.ints = []flowPlace{p, cp}, nil, []string{"k"}
		body := append([]flowStmt{cs}, g.block(4+g.r.Intn(6), 2)...)
		body = append(body, g.mix(flowTotal(cp)))
		fmt.Fprintf(&b, "fn %s(var p: Shape, q: Shape, k: Int) -> Int {\n  var h = p.bump(k)\n%s\n  h ^ q.total()\n}\n\n", fn, strings.Join(flowIndent(body), "\n"))
		for c := 0; c < 3; c++ {
			g.places, g.lists, g.ints = nil, nil, nil
			x, y, k := g.shape(2), g.shape(2), int64(g.r.Intn(12))
			xs, ys, r := g.name("a"), g.name("b"), g.name("r")
			fmt.Fprintf(&main, "  var %s = %s\n  let %s = %s\n  let %s = %s(%s, %s, %d)\n  os.stdio.println(\"${%s} ${%s.total()} ${%s.total()}\")\n", xs, x.text, ys, y.text, r, fn, xs, ys, k, r, xs, ys)
			steps := 0
			f := &flowFrame{map[string]*flowObj{"p": x.ev(nil), "q": y.ev(nil)}, map[string]int64{"k": k}, map[string][]*flowObj{}, &steps}
			f.n["h"] = f.o["p"].bump(k)
			flowRun(body, f)
			fmt.Fprintf(&out, "%d %d %d\n", f.n["h"]^f.o["q"].total(), f.o["p"].total(), f.o["q"].total())
		}
	}
	return b.String() + main.String() + "}\n", out.String(), true
}
