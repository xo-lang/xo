package progen

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
)

// Ifaces returns a program over interface values where Flow does not keep
// them, and what it must print: values of ten types (a word, lists, a map,
// a wide struct, a shared Atomic, a function value, a nested interface
// value, a generic struct and an enum) as map values, in Options, tuples,
// enum payloads, a Mutex, generic structs and generic functions, converted
// to a narrower interface, sorted, mapped and folded by std's functions,
// sent to tasks, and changed by methods that fault half way through under
// task.isolate. A copy never sees a later change of the original (core
// 5.1), but for the shared Atomic. In half the programs the values are
// locals, in the others fields of one struct that functions change.
func Ifaces(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &ifaces{r: rand.New(rand.NewSource(seed*7919 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/ifaces\n", "main.xo": src}, out
		}
	}
}

const ifcTypes = `use std/task

interface Cell {
  fn add(var self, k: Int) -> Int
  fn sum(self) -> Int
  fn risky(var self, k: Int) -> Int
  fn twin(self) -> Cell
}

interface Adder {
  fn add(var self, k: Int) -> Int
}

interface Reader {
  fn sum(self) -> Int
}

struct P {
  n: Int
}

fn (var x: P) add(k: Int) -> Int {
  x.n = x.n.wrapping_add(k)
  x.n
}

fn (x: P) sum() -> Int { x.n }

fn (var x: P) risky(k: Int) -> Int {
  x.n = x.n.wrapping_add(1)
  if k % 2 == 0 {
    fault("p${x.n}")
  }
  x.n
}

fn (x: P) twin() -> Cell { P{n: x.n ^ 5} }

struct Q {
  n: Int
  l: List[Int]
}

fn (var x: Q) add(k: Int) -> Int {
  x.l.push(k)
  x.n = x.n ^ k
  x.l.len()
}

fn (x: Q) sum() -> Int { x.l.fold(x.n, fn(h, v) { h.wrapping_mul(31).wrapping_add(v) }) }

fn (var x: Q) risky(k: Int) -> Int {
  x.l.push(k)
  x.l[k]
}

fn (x: Q) twin() -> Cell { x with {n: x.n.wrapping_add(1)} }

struct S {
  s: Str
  m: Map[Str, Int]
}

fn (var x: S) add(k: Int) -> Int {
  x.s += "${k}"
  x.m.update("k${k % 3}", 0, fn(var v) { v += 1 })
  x.s.len()
}

fn (x: S) sum() -> Int { (x.s.len() * 7) ^ x.m.len() ^ ((x.m.get("k0") ?? 0) * 11) }

fn (var x: S) risky(k: Int) -> Int {
  x.s += "!"
  if k > 4 {
    fault("s${x.s.len()}")
  }
  k
}

fn (x: S) twin() -> Cell { S{s: x.s + "t", m: x.m} }

struct W {
  a: Int
  b: Int
  c: Int
  d: Int
  e: Int
  t: Str
}

fn (var x: W) add(k: Int) -> Int {
  x.a = x.b
  x.b = x.c
  x.c = x.d
  x.d = x.e
  x.e = k
  x.a
}

fn (x: W) sum() -> Int {
  x.a ^ x.b.wrapping_mul(3) ^ x.c.wrapping_mul(5) ^ x.d.wrapping_mul(7) ^ x.e.wrapping_mul(9) ^ x.t.len()
}

fn (var x: W) risky(k: Int) -> Int {
  x.d = k
  100 / (k - 3)
}

fn (x: W) twin() -> Cell { W{a: x.e, b: x.b, c: x.c, d: x.d, e: x.a, t: x.t} }

struct H {
  sh: Atomic[Int]
  n: Int
}

fn (var x: H) add(k: Int) -> Int {
  x.n = x.n.wrapping_add(1)
  x.sh.set(x.sh.get().wrapping_add(k))
  x.sh.get()
}

fn (x: H) sum() -> Int { x.sh.get() ^ x.n }

fn (var x: H) risky(k: Int) -> Int {
  x.sh.set(x.sh.get().wrapping_add(1))
  if k > 5 {
    fault("h${x.n}")
  }
  x.n
}

fn (x: H) twin() -> Cell { H{sh: x.sh, n: 0} }

struct F {
  f: fn(Int) -> Int
  n: Int
}

fn (var x: F) add(k: Int) -> Int {
  let f = x.f
  x.n = f(x.n.wrapping_add(k))
  x.n
}

fn (x: F) sum() -> Int {
  let f = x.f
  f(x.n)
}

fn (var x: F) risky(k: Int) -> Int {
  x.n = x.n.wrapping_add(1)
  if k > 6 {
    fault("f${k}")
  }
  x.sum()
}

fn (x: F) twin() -> Cell { F{f: x.f, n: 1} }

fn mkf(base: Int, n: Int) -> Cell {
  let l = [base, 3]
  F{f: fn(v) { v.wrapping_mul(l[0]) ^ l[1] }, n: n}
}

struct N {
  inner: Cell
  w: Int
}

fn (var x: N) add(k: Int) -> Int {
  x.w = x.w.wrapping_add(1)
  x.inner.add(k + 1)
}

fn (x: N) sum() -> Int { x.inner.sum().wrapping_mul(17) ^ x.w }

fn (var x: N) risky(k: Int) -> Int {
  x.w = x.w.wrapping_add(1)
  x.inner.risky(k)
}

fn (x: N) twin() -> Cell { N{inner: x.inner.twin(), w: x.w} }

struct G[T] {
  v: List[T]
  n: Int
}

fn (var x: G[T]) add(k: Int) -> Int {
  let t = x.v[0]
  x.v.push(t)
  x.n = x.n.wrapping_add(k)
  x.n
}

fn (x: G[T]) sum() -> Int { (x.v.len() * 13) ^ x.n }

fn (var x: G[T]) risky(k: Int) -> Int {
  x.n = x.n.wrapping_add(1)
  let t = x.v[k]
  x.v.push(t)
  x.v.len()
}

fn (x: G[T]) twin() -> Cell { G[Str]{v: ["a", "b"], n: x.n} }

enum U {
  Lo(n: Int)
  Hi(l: List[Int])
  Cel(c: Cell)
}

fn (var x: U) add(k: Int) -> Int {
  match x {
    Lo(n) => {
      x = U.Hi(l: [n, k])
      n
    }
    Hi(l) => {
      var m = l
      m.push(k)
      x = if m.len() > 3 { U.Lo(n: m[1]) } else { U.Hi(l: m) }
      m.len()
    }
    Cel(c) => {
      var d = c
      let r = d.add(k)
      x = U.Cel(c: d)
      r
    }
  }
}

fn (x: U) sum() -> Int {
  match x {
    Lo(n) => n ^ 1
    Hi(l) => l.fold(2, fn(h, v) { h.wrapping_mul(31).wrapping_add(v) })
    Cel(c) => c.sum() ^ 4
  }
}

fn (var x: U) risky(k: Int) -> Int {
  match x {
    Lo(n) => {
      x = U.Lo(n: n.wrapping_add(1))
      if k > 2 {
        fault("u${k}")
      }
      k
    }
    Hi(l) => l[k]
    Cel(c) => {
      var d = c
      d.risky(k)
    }
  }
}

fn (x: U) twin() -> Cell { U.Cel(c: x) }

enum Slot {
  One(c: Cell)
  Two(a: Cell, n: Int, b: Cell)
}

struct Hold[T] {
  v: T
  n: Int
}

fn (var h: Hold[T]) swap(o: T) -> T {
  let t = h.v
  h.v = o
  h.n += 1
  t
}

fn cell(x: Cell) -> Cell { x }

fn pick(f: Bool, a: Cell, b: Cell) -> Cell { if f { a } else { b } }

fn twice[T: Cell](var t: T, k: Int) -> Int { t.add(k) ^ t.add(k + 1).wrapping_mul(3) }

fn all[T: Cell](var l: List[T], k: Int) -> Int {
  var r = 0
  for i in 0..l.len() {
    r = r.wrapping_mul(7).wrapping_add(l[i].add(k + i))
  }
  r
}

fn narrow(c: Cell, k: Int) -> Int {
  var a: Adder = c
  let b = a
  a.add(k) ^ a.add(1) ^ (var_add(b, k)).wrapping_mul(5)
}

fn var_add(a: Adder, k: Int) -> Int {
  var b = a
  b.add(k)
}

fn read(r: Reader) -> Int { r.sum() }

fn last(s: Slot) -> Cell {
  match s {
    One(c) => c
    Two(_, _, b) => b
  }
}

fn exchange(var a: Cell, var b: Cell) {
  let t = a
  a = b
  b = t
}

fn try_risky(c: Cell, k: Int) -> Str {
  let r = task.isolate(fn() -> Int ! () {
    var x = c
    defer { let _ = x.twin() }
    x.risky(k)
  })
  match r {
    Ok(v) => "ok ${v}"
    Err(Faulted(info)) => info.msg
    Err(Failed(_)) => "failed"
  }
}

`

// ifcObj is a value of one of the types.
type ifcObj struct {
	kind  byte // P Q S W H F N G and U, whose variant is n[1]
	n     [5]int64
	l     []int64
	s     string
	m     map[string]int64
	sh    *int64
	inner *ifcObj
}

// ifcFault is a fault raised by risky.
type ifcFault string

func (o *ifcObj) clone() *ifcObj {
	c := *o
	c.l = append([]int64(nil), o.l...)
	if o.m != nil {
		c.m = map[string]int64{}
		for k, v := range o.m {
			c.m[k] = v
		}
	}
	if o.inner != nil {
		c.inner = o.inner.clone()
	}
	return &c
}

func (o *ifcObj) depth() int {
	if o.inner == nil {
		return 1
	}
	return 1 + o.inner.depth()
}

func ifcFold(h int64, l []int64) int64 {
	for _, v := range l {
		h = h*31 + v
	}
	return h
}

func (o *ifcObj) f(v int64) int64 { return v*o.n[1] ^ 3 }

func (o *ifcObj) add(k int64) int64 {
	switch o.kind {
	case 'P':
		o.n[0] += k
		return o.n[0]
	case 'Q':
		o.l = append(o.l, k)
		o.n[0] ^= k
		return int64(len(o.l))
	case 'S':
		o.s += fmt.Sprint(k)
		o.m[fmt.Sprint("k", k%3)]++
		return int64(len(o.s))
	case 'W':
		o.n = [5]int64{o.n[1], o.n[2], o.n[3], o.n[4], k}
		return o.n[0]
	case 'H':
		o.n[0]++
		*o.sh += k
		return *o.sh
	case 'F':
		o.n[0] = o.f(o.n[0] + k)
		return o.n[0]
	case 'N':
		o.n[0]++
		return o.inner.add(k + 1)
	case 'G':
		o.l = append(o.l, 0)
		o.n[0] += k
		return o.n[0]
	}
	switch o.n[1] {
	case 0:
		n := o.n[0]
		o.l, o.n = []int64{n, k}, [5]int64{0, 1}
		return n
	case 1:
		o.l = append(o.l, k)
		n := int64(len(o.l))
		if n > 3 {
			o.n, o.l = [5]int64{o.l[1], 0}, nil
		}
		return n
	}
	return o.inner.add(k)
}

func (o *ifcObj) sum() int64 {
	switch o.kind {
	case 'P':
		return o.n[0]
	case 'Q':
		return ifcFold(o.n[0], o.l)
	case 'S':
		return int64(len(o.s))*7 ^ int64(len(o.m)) ^ o.m["k0"]*11
	case 'W':
		return o.n[0] ^ o.n[1]*3 ^ o.n[2]*5 ^ o.n[3]*7 ^ o.n[4]*9 ^ int64(len(o.s))
	case 'H':
		return *o.sh ^ o.n[0]
	case 'F':
		return o.f(o.n[0])
	case 'N':
		return o.inner.sum()*17 ^ o.n[0]
	case 'G':
		return int64(len(o.l))*13 ^ o.n[0]
	}
	switch o.n[1] {
	case 0:
		return o.n[0] ^ 1
	case 1:
		return ifcFold(2, o.l)
	}
	return o.inner.sum() ^ 4
}

func ifcIndex(k int64, l []int64) int64 {
	if k >= int64(len(l)) {
		panic(ifcFault(fmt.Sprintf("index %d out of range for List of length %d", k, len(l))))
	}
	return l[k]
}

func (o *ifcObj) risky(k int64) int64 {
	switch o.kind {
	case 'P':
		if o.n[0]++; k%2 == 0 {
			panic(ifcFault(fmt.Sprint("p", o.n[0])))
		}
		return o.n[0]
	case 'Q':
		o.l = append(o.l, k)
		return ifcIndex(k, o.l)
	case 'S':
		if o.s += "!"; k > 4 {
			panic(ifcFault(fmt.Sprint("s", len(o.s))))
		}
		return k
	case 'W':
		if o.n[3] = k; k == 3 {
			panic(ifcFault("division by zero: 100 / 0"))
		}
		return 100 / (k - 3)
	case 'H':
		if *o.sh++; k > 5 {
			panic(ifcFault(fmt.Sprint("h", o.n[0])))
		}
		return o.n[0]
	case 'F':
		if o.n[0]++; k > 6 {
			panic(ifcFault(fmt.Sprint("f", k)))
		}
		return o.sum()
	case 'N':
		o.n[0]++
		return o.inner.risky(k)
	case 'G':
		o.n[0]++
		o.l = append(o.l, ifcIndex(k, o.l))
		return int64(len(o.l))
	}
	switch o.n[1] {
	case 0:
		if o.n[0]++; k > 2 {
			panic(ifcFault(fmt.Sprint("u", k)))
		}
		return k
	case 1:
		return ifcIndex(k, o.l)
	}
	return o.inner.clone().risky(k)
}

func (o *ifcObj) twin() *ifcObj {
	c := o.clone()
	switch o.kind {
	case 'P':
		c.n[0] ^= 5
	case 'Q':
		c.n[0]++
	case 'S':
		c.s += "t"
	case 'W':
		c.n[0], c.n[4] = c.n[4], c.n[0]
	case 'H':
		c.n[0] = 0
	case 'F':
		c.n[0] = 1
	case 'N':
		c.inner = o.inner.twin()
	case 'G':
		c.l = []int64{0, 0}
	default:
		c = &ifcObj{kind: 'U', n: [5]int64{0, 2}, inner: c}
	}
	return c
}

func (o *ifcObj) try(k int64) (msg string) {
	defer func() {
		if e := recover(); e != nil {
			msg = string(e.(ifcFault))
		}
	}()
	return fmt.Sprint("ok ", o.clone().risky(k))
}

// ifcState holds the program's values.
type ifcState struct {
	c     [3]*ifcObj
	l     []*ifcObj
	m     map[string]*ifcObj
	o     *ifcObj // None when nil
	slot  []*ifcObj
	slotN int64
	t     [2]*ifcObj
	tn    int64
	mx    *ifcObj
	h     *ifcObj
	hn    int64
	i     int64 // the loop's variable
	out   *strings.Builder
}

type (
	ifcExpr struct {
		text string
		ev   func(*ifcState) *ifcObj // a value of its own
	}
	ifcInt struct {
		text string
		ev   func(*ifcState) int64
	}
	ifcStmt struct {
		text []string
		do   func(*ifcState)
	}
)

type ifaces struct {
	r    *rand.Rand
	n    int
	w    string // "w." when the values are a struct's fields
	loop bool
}

func (g *ifaces) name(p string) string {
	g.n++
	return fmt.Sprint(p, g.n)
}

// k is an Int from 0 to 11.
func (g *ifaces) k() ifcInt {
	n := g.r.Int63n(10)
	if g.loop && g.r.Intn(2) == 0 {
		return ifcInt{fmt.Sprintf("(i + %d)", n), func(s *ifcState) int64 { return s.i + n }}
	}
	return ifcInt{fmt.Sprint(n), func(*ifcState) int64 { return n }}
}

// place is a `var` place of type Cell.
func (g *ifaces) place() (string, func(*ifcState) **ifcObj) {
	i := g.r.Intn(3)
	switch g.r.Intn(6) {
	case 0:
		return fmt.Sprintf("%sl[%d]", g.w, i), func(s *ifcState) **ifcObj { return &s.l[i] }
	case 1:
		return g.w + "h.v", func(s *ifcState) **ifcObj { return &s.h }
	}
	return fmt.Sprintf("%sc%d", g.w, i), func(s *ifcState) **ifcObj { return &s.c[i] }
}

// value is an expression of type Cell.
func (g *ifaces) value(depth int) ifcExpr {
	if depth == 0 || g.r.Intn(3) == 0 {
		if g.r.Intn(2) == 0 {
			p, at := g.place()
			// cell(): a change of the place after its value is stored is then no
			// lost update (XO0520)
			return ifcExpr{"cell(" + p + ")", func(s *ifcState) *ifcObj { return (*at(s)).clone() }}
		}
		return g.fresh(depth)
	}
	a := g.value(depth - 1)
	key := string("abc"[g.r.Intn(3)])
	switch g.r.Intn(9) {
	case 0:
		p, at := g.place()
		return ifcExpr{p + ".twin()", func(s *ifcState) *ifcObj { return (*at(s)).twin() }}
	case 1:
		return ifcExpr{fmt.Sprintf("(%sm.get(%q) ?? %s)", g.w, key, a.text), func(s *ifcState) *ifcObj {
			d := s.m[key]
			if d == nil {
				return a.ev(s)
			}
			return d.clone()
		}}
	case 2:
		return ifcExpr{fmt.Sprintf("(%so ?? %s)", g.w, a.text), func(s *ifcState) *ifcObj {
			if s.o == nil {
				return a.ev(s)
			}
			return s.o.clone()
		}}
	case 3:
		return ifcExpr{g.w + "t.0", func(s *ifcState) *ifcObj { return s.t[0].clone() }}
	case 4:
		return ifcExpr{g.w + "mx.with(fn(var v) { v })", func(s *ifcState) *ifcObj { return s.mx.clone() }}
	case 5:
		b, p := g.value(depth-1), g.r.Intn(3)
		q := g.k()
		return ifcExpr{fmt.Sprintf("pick(%sc%d.sum() %% 2 == 0 && %s < 8, %s, %s)", g.w, p, q.text, a.text, b.text), func(s *ifcState) *ifcObj {
			x, y := a.ev(s), b.ev(s)
			if s.c[p].sum()%2 == 0 && q.ev(s) < 8 {
				return x
			}
			return y
		}}
	case 6:
		return ifcExpr{"last(" + g.w + "slot)", func(s *ifcState) *ifcObj {
			return s.slot[len(s.slot)-1].clone()
		}}
	}
	return g.fresh(depth)
}

// fresh is a new value of one of the types, as a Cell.
func (g *ifaces) fresh(depth int) ifcExpr {
	n, k := g.r.Int63n(2000)-1000, g.r.Int63n(9)
	lit := func(text string, o ifcObj) ifcExpr {
		return ifcExpr{"cell(" + text + ")", func(*ifcState) *ifcObj { return o.clone() }}
	}
	kinds := 8
	if depth > 0 {
		kinds = 11
	}
	switch g.r.Intn(kinds) {
	case 0:
		return lit(fmt.Sprintf("P{n: %d}", n), ifcObj{kind: 'P', n: [5]int64{n}})
	case 1:
		return lit(fmt.Sprintf("Q{n: %d, l: [%d, 7]}", n, k), ifcObj{kind: 'Q', n: [5]int64{n}, l: []int64{k, 7}})
	case 2:
		return lit(fmt.Sprintf("S{s: \"s%d\", m: {\"k0\": %d}}", n, k), ifcObj{kind: 'S', s: fmt.Sprint("s", n), m: map[string]int64{"k0": k}})
	case 3:
		return lit(fmt.Sprintf("W{a: %d, b: %d, c: 3, d: 4, e: 5, t: \"w%d\"}", n, k, n), ifcObj{kind: 'W', n: [5]int64{n, k, 3, 4, 5}, s: fmt.Sprint("w", n)})
	case 4:
		return ifcExpr{fmt.Sprintf("cell(H{sh: Atomic[Int].new(%d), n: %d})", n, k), func(*ifcState) *ifcObj {
			sh := n
			return &ifcObj{kind: 'H', n: [5]int64{k}, sh: &sh}
		}}
	case 5:
		o := ifcObj{kind: 'F', n: [5]int64{n, k + 2}}
		return ifcExpr{fmt.Sprintf("mkf(%d, %d)", k+2, n), func(*ifcState) *ifcObj { return o.clone() }}
	case 6:
		return lit(fmt.Sprintf("G[Int]{v: [%d, 2, 3], n: %d}", n, k), ifcObj{kind: 'G', n: [5]int64{k}, l: []int64{0, 0, 0}})
	case 7:
		return lit(fmt.Sprintf("U.Lo(n: %d)", n), ifcObj{kind: 'U', n: [5]int64{n, 0}})
	}
	a := g.value(depth - 1)
	in := func(s *ifcState, o ifcObj) *ifcObj {
		if o.inner = a.ev(s); o.inner.depth() > 8 {
			panic(flowLong{})
		}
		return &o
	}
	switch g.r.Intn(3) {
	case 0:
		return ifcExpr{fmt.Sprintf("cell(U.Cel(c: %s))", a.text), func(s *ifcState) *ifcObj {
			return in(s, ifcObj{kind: 'U', n: [5]int64{0, 2}})
		}}
	case 1:
		return ifcExpr{fmt.Sprintf("cell(G[Cell]{v: [%s], n: %d})", a.text, k), func(s *ifcState) *ifcObj {
			a.ev(s)
			return &ifcObj{kind: 'G', n: [5]int64{k}, l: []int64{0}}
		}}
	}
	return ifcExpr{fmt.Sprintf("cell(N{inner: %s, w: %d})", a.text, k), func(s *ifcState) *ifcObj {
		return in(s, ifcObj{kind: 'N', n: [5]int64{k}})
	}}
}

// show prints the Int or Str that text gives and ev models.
func (g *ifaces) show(before []string, text string, ev func(*ifcState) any) ifcStmt {
	tag := g.name("r")
	return ifcStmt{append(before, fmt.Sprintf("os.stdio.println(\"%s ${%s}\")", tag, text)), func(s *ifcState) {
		v := ev(s)
		if fmt.Fprintln(s.out, tag, v); s.out.Len() > 60000 {
			panic(flowLong{})
		}
	}}
}

func (g *ifaces) stmt(depth int) ifcStmt {
	w, k := g.w, g.k()
	key := string("abc"[g.r.Intn(3)])
	switch c := g.r.Intn(27); c {
	case 0, 1:
		p, at := g.place()
		return g.show(nil, fmt.Sprintf("%s.add(%s)", p, k.text), func(s *ifcState) any { return (*at(s)).add(k.ev(s)) })
	case 2, 3:
		p, at := g.place()
		v := g.value(2)
		return ifcStmt{[]string{p + " = " + v.text}, func(s *ifcState) { x := v.ev(s); *at(s) = x }}
	case 4:
		v := g.value(1)
		return g.show(nil, fmt.Sprintf("%sm.update(%q, %s, fn(var v) { v.add(%s) })", w, key, v.text, k.text), func(s *ifcState) any {
			x := v.ev(s)
			if s.m[key] == nil {
				s.m[key] = x
			}
			return s.m[key].add(k.ev(s))
		})
	case 5:
		v := g.value(1)
		return ifcStmt{[]string{fmt.Sprintf("%sm.put(%q, %s)", w, key, v.text)}, func(s *ifcState) { s.m[key] = v.ev(s) }}
	case 6:
		n := g.name("x")
		return g.show([]string{fmt.Sprintf("var %s = %so", n, w), fmt.Sprintf("%so = None", w)},
			fmt.Sprintf("%s.map(fn(x) { read(x) }) ?? -1", n), func(s *ifcState) any {
				o := s.o
				if s.o = nil; o == nil {
					return -1
				}
				return o.sum()
			})
	case 7:
		v := g.value(1)
		return ifcStmt{[]string{fmt.Sprintf("%so = Some(%s)", w, v.text)}, func(s *ifcState) { s.o = v.ev(s) }}
	case 8:
		n := g.name("x")
		return g.show([]string{
			"var " + n + " = 0",
			fmt.Sprintf("if let Some(c) = %so {", w),
			"  var d = c",
			fmt.Sprintf("  %s = d.add(%s)", n, k.text),
			fmt.Sprintf("  %so = Some(d)", w),
			"}"}, n, func(s *ifcState) any {
			if s.o == nil {
				return 0
			}
			return s.o.add(k.ev(s))
		})
	case 9:
		v := g.value(1)
		n := g.name("x")
		return g.show([]string{
			fmt.Sprintf("let %s = match %sslot {", n, w),
			"  One(c) => {",
			"    var d = c",
			fmt.Sprintf("    let r = d.add(%s)", k.text),
			fmt.Sprintf("    %sslot = Slot.Two(a: c, n: r, b: d)", w),
			"    r",
			"  }",
			"  Two(a, n, b) => {",
			fmt.Sprintf("    %sslot = if n %% 2 == 0 { Slot.One(c: a) } else { Slot.Two(a: b, n: n + 1, b: %s) }", w, v.text),
			"    a.sum() ^ b.sum()",
			"  }",
			"}"}, n, func(s *ifcState) any {
			if len(s.slot) == 1 {
				c := s.slot[0]
				d := c.clone()
				r := d.add(k.ev(s))
				s.slot, s.slotN = []*ifcObj{c, d}, r
				return r
			}
			a, b := s.slot[0], s.slot[1]
			if s.slotN%2 == 0 {
				s.slot = []*ifcObj{a}
			} else {
				s.slot = []*ifcObj{b, v.ev(s)}
				s.slotN++
			}
			return a.sum() ^ b.sum()
		})
	case 10:
		a, b := g.name("a"), g.name("b")
		return g.show([]string{
			fmt.Sprintf("var (%s, n%s, %s) = %st", a, a, b, w),
			fmt.Sprintf("n%s = n%s.wrapping_add(%s.add(%s))", a, a, a, k.text),
			fmt.Sprintf("%st = (%s, n%s, %s)", w, b, a, a)},
			fmt.Sprintf("n%s ^ %st.0.sum()", a, w), func(s *ifcState) any {
				s.tn += s.t[0].add(k.ev(s))
				s.t[0], s.t[1] = s.t[1], s.t[0]
				return s.tn ^ s.t[0].sum()
			})
	case 11:
		return g.show(nil, fmt.Sprintf("%smx.with(fn(var v) { v.add(%s) })", w, k.text), func(s *ifcState) any { return s.mx.add(k.ev(s)) })
	case 12:
		v, n := g.value(1), g.name("x")
		u := g.name("y")
		return g.show([]string{
			fmt.Sprintf("let %s = %s", n, v.text),
			fmt.Sprintf("let %s = %smx.with(fn(var v) {", u, w),
			"  let old = v",
			"  v = " + n,
			"  old",
			"})"}, u+".sum()", func(s *ifcState) any {
			x, old := v.ev(s), s.mx
			s.mx = x
			return old.sum()
		})
	case 13:
		v := g.value(1)
		return g.show(nil, fmt.Sprintf("%sh.swap(%s).sum() ^ %sh.n", w, v.text, w), func(s *ifcState) any {
			x, old := v.ev(s), s.h
			s.h = x
			s.hn++
			return old.sum() ^ s.hn
		})
	case 14:
		p, at := g.place()
		return g.show(nil, fmt.Sprintf("twice(%s, %s)", p, k.text), func(s *ifcState) any {
			o, n := *at(s), k.ev(s)
			x := o.add(n)
			return x ^ o.add(n+1)*3
		})
	case 15:
		return g.show(nil, fmt.Sprintf("all(%sl, %s)", w, k.text), func(s *ifcState) any { return ifcAll(s.l, k.ev(s)) })
	case 16:
		// a list of one struct type, by the same generic function
		n, a := g.name("q"), g.r.Int63n(50)
		return g.show([]string{fmt.Sprintf("var %s = [Q{n: %d, l: [1]}, Q{n: 2, l: []}]", n, a)},
			fmt.Sprintf("all(%s, %s) ^ %s[0].sum()", n, k.text, n), func(s *ifcState) any {
				l := []*ifcObj{{kind: 'Q', n: [5]int64{a}, l: []int64{1}}, {kind: 'Q', n: [5]int64{2}}}
				r := ifcAll(l, k.ev(s))
				return r ^ l[0].sum()
			})
	case 17:
		v := g.value(1)
		return g.show(nil, fmt.Sprintf("narrow(%s, %s)", v.text, k.text), func(s *ifcState) any {
			a, n := v.ev(s), k.ev(s)
			b := a.clone()
			x := a.add(n)
			y := a.add(1)
			return x ^ y ^ b.add(n)*5
		})
	case 18, 19, 20:
		p, at := g.place()
		return g.show(nil, fmt.Sprintf("try_risky(%s, %s)} ${%s.sum()", p, k.text, p), func(s *ifcState) any {
			msg := (*at(s)).try(k.ev(s))
			return fmt.Sprint(msg, " ", (*at(s)).sum())
		})
	case 21:
		n := g.name("s")
		return g.show([]string{
			fmt.Sprintf("let %s = %sl.sort_by(fn(c) { c.sum() })", n, w)},
			fmt.Sprintf("%s.map(fn(c) { c.sum() })", n), func(s *ifcState) any {
				var l []int64
				for _, o := range s.l {
					l = append(l, o.sum())
				}
				sort.Slice(l, func(i, j int) bool { return l[i] < l[j] })
				return strings.ReplaceAll(fmt.Sprint(l), " ", ", ")
			})
	case 22:
		n := g.name("s")
		return g.show([]string{fmt.Sprintf("let %s = %sl.map(fn(c) { c.twin() }).filter(fn(c) { c.sum() %% 2 == 0 })", n, w)},
			fmt.Sprintf("%s.fold(%s.len(), fn(h, c) { h.wrapping_mul(5) ^ c.sum() })", n, n), func(s *ifcState) any {
				var l []int64
				for _, o := range s.l {
					if v := o.twin().sum(); v%2 == 0 {
						l = append(l, v)
					}
				}
				h := int64(len(l))
				for _, v := range l {
					h = h*5 ^ v
				}
				return h
			})
	case 23:
		p, at := g.place()
		n, x := g.name("z"), g.name("x")
		return g.show([]string{
			fmt.Sprintf("let %s = %s", n, p),
			fmt.Sprintf("var %s = 0", x),
			"scope s {",
			"  let t = s.spawn(fn() -> (Int, Cell) {",
			fmt.Sprintf("    var y = %s", n),
			fmt.Sprintf("    (y.add(%s), y)", k.text),
			"  })",
			"  let (r, y) = t.await",
			fmt.Sprintf("  %s = r", x),
			fmt.Sprintf("  %s = y", p),
			"}"}, fmt.Sprintf("%s ^ %s.sum()", x, n), func(s *ifcState) any {
			z := (*at(s)).clone()
			r := (*at(s)).add(k.ev(s))
			return r ^ z.sum()
		})
	case 24:
		v, c, x := g.value(1), g.name("ch"), g.name("x")
		return g.show([]string{
			fmt.Sprintf("let %s = Chan[Cell].new(cap: 2)", c),
			fmt.Sprintf("%s.send(%s)", c, v.text),
			fmt.Sprintf("%s.send(%sc0)", c, w),
			fmt.Sprintf("%s.close()", c),
			fmt.Sprintf("var %s = 0", x),
			fmt.Sprintf("for e in %s {", c),
			"  var d = e",
			fmt.Sprintf("  %s = %s.wrapping_mul(3) ^ d.add(%s) ^ d.sum()", x, x, k.text),
			"}"}, x, func(s *ifcState) any {
			r := int64(0)
			for _, d := range []*ifcObj{v.ev(s), s.c[0].clone()} {
				a := d.add(k.ev(s))
				r = r*3 ^ a ^ d.sum()
			}
			return r
		})
	case 25:
		i := g.r.Intn(3)
		j := (i + 1 + g.r.Intn(2)) % 3
		return ifcStmt{[]string{fmt.Sprintf("exchange(%sc%d, %sc%d)", w, i, w, j)}, func(s *ifcState) { s.c[i], s.c[j] = s.c[j], s.c[i] }}
	}
	if depth == 0 || g.loop {
		return g.show(nil, w+"c1.sum()", func(s *ifcState) any { return s.c[1].sum() })
	}
	g.loop = true
	body := []ifcStmt{g.stmt(0), g.stmt(0), g.stmt(0)}
	g.loop = false
	text := []string{"for i in 0..3 {", "  let _ = i"}
	for _, b := range body {
		text = append(text, ifcIndent(b.text)...)
	}
	return ifcStmt{append(text, "}"), func(s *ifcState) {
		for s.i = 0; s.i < 3; s.i++ {
			for _, b := range body {
				b.do(s)
			}
		}
	}}
}

func ifcAll(l []*ifcObj, k int64) int64 {
	r := int64(0)
	for i, o := range l {
		r = r*7 + o.add(k+int64(i))
	}
	return r
}

func ifcIndent(l []string) []string {
	var out []string
	for _, s := range l {
		out = append(out, "  "+s)
	}
	return out
}

func (g *ifaces) program(seed int64) (src, out string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(flowLong); !long {
				panic(e)
			}
			ok = false
		}
	}()
	s := &ifcState{m: map[string]*ifcObj{}, out: &strings.Builder{}}
	var names, vals []string
	field := func(name, typ, text string) {
		names = append(names, name+": "+typ)
		vals = append(vals, text)
	}
	one := func() (string, *ifcObj) {
		v := g.fresh(0)
		return v.text, v.ev(s)
	}
	for i := range s.c {
		t, o := one()
		s.c[i] = o
		field(fmt.Sprint("c", i), "Cell", t)
	}
	var l []string
	for i := 0; i < 3; i++ {
		t, o := one()
		l, s.l = append(l, t), append(s.l, o)
	}
	field("l", "List[Cell]", "["+strings.Join(l, ", ")+"]")
	t, o := one()
	s.m["a"] = o
	field("m", "Map[Str, Cell]", fmt.Sprintf("{\"a\": %s}", t))
	field("o", "Cell?", "None")
	t, o = one()
	s.slot = []*ifcObj{o}
	field("slot", "Slot", "Slot.One(c: "+t+")")
	t, s.t[0] = one()
	u, o := one()
	s.t[1] = o
	field("t", "(Cell, Int, Cell)", fmt.Sprintf("(%s, 0, %s)", t, u))
	t, s.mx = one()
	field("mx", "Mutex[Cell]", "Mutex[Cell].new("+t+")")
	t, s.h = one()
	field("h", "Hold[Cell]", "Hold[Cell]{v: "+t+", n: 0}")

	var b strings.Builder
	fmt.Fprintf(&b, "// progen.Ifaces seed %d\n%s", seed, ifcTypes)
	end := func(w string) ifcStmt {
		g.w = w
		return g.show(nil, fmt.Sprintf("%sl.map(fn(c) { c.sum() })} ${%sc0.sum()} ${%sc1.sum()} ${%sc2.sum()} ${%smx.with(fn(var v) { v.sum() })} ${last(%sslot).sum()} ${%st.1} ${%st.0.sum()} ${%st.2.sum()} ${%sh.v.sum()} ${%sm.len()} ${read(%so ?? %sc0)", w, w, w, w, w, w, w, w, w, w, w, w, w), func(s *ifcState) any {
			var l []int64
			for _, o := range s.l {
				l = append(l, o.sum())
			}
			o := s.o
			if o == nil {
				o = s.c[0]
			}
			return fmt.Sprint(strings.ReplaceAll(fmt.Sprint(l), " ", ", "), " ", s.c[0].sum(), " ", s.c[1].sum(), " ", s.c[2].sum(), " ", s.mx.sum(), " ",
				s.slot[len(s.slot)-1].sum(), " ", s.tn, " ", s.t[0].sum(), " ", s.t[1].sum(), " ", s.h.sum(), " ", len(s.m), " ", o.sum())
		})
	}
	body := func(n int, w string) []string {
		g.w = w
		var text []string
		for i := 0; i < n; i++ {
			st := g.stmt(1)
			text = append(text, ifcIndent(st.text)...)
			st.do(s)
		}
		st := end(w)
		st.do(s)
		return append(text, ifcIndent(st.text)...)
	}
	if g.r.Intn(2) == 0 {
		b.WriteString("fn main(os: Os) {\n")
		for i, n := range names {
			fmt.Fprintf(&b, "  var %s = %s\n", n, vals[i])
		}
		b.WriteString(strings.Join(body(26, ""), "\n") + "\n}\n")
		return b.String(), s.out.String(), true
	}
	b.WriteString("struct World {\n  " + strings.Join(names, "\n  ") + "\n}\n\n")
	var calls []string
	for i := 0; i < 4; i++ {
		fmt.Fprintf(&b, "fn step%d(var w: World, os: Os) {\n%s\n}\n\n", i, strings.Join(body(7, "w."), "\n"))
		calls = append(calls, fmt.Sprintf("  step%d(w, os)", i))
	}
	b.WriteString("fn main(os: Os) {\n  var w = World{\n")
	for i, n := range names {
		fmt.Fprintf(&b, "    %s: %s,\n", strings.SplitN(n, ":", 2)[0], vals[i])
	}
	b.WriteString("  }\n" + strings.Join(calls, "\n") + "\n}\n")
	return b.String(), s.out.String(), true
}
