package progen

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
)

// Collections returns a program over the prelude's List, Map and Set (std
// 2.3, 2.4) of random element types (words, text, structs, enums, tuples,
// options and collections of those), and what it must print. Functions
// call most of the three types' methods on their parameters and locals,
// copy them, change the copies, change them while a loop reads them, and
// print every result's whole Debug text. The model is the spec's: values
// (core 5.1), insertion order, stable sorts, structural Eq, Hash and Ord.
// Coll covers the loop shapes of four fixed types; this covers the API.
func Collections(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &colg{r: rand.New(rand.NewSource(seed*7127 + try)), ids: map[string]int{}}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/collections\n", "main.xo": src}, out
		}
	}
}

type colKind int

const (
	colInt colKind = iota
	colStr
	colP
	colC
	colTup
	colOpt
	colList
	colMap
	colSet
	colAbs // a function's type parameter
)

// colT is a type of the program: a's and b's meaning depends on the kind.
type colT struct {
	k    colKind
	a, b *colT
	name string // of a type parameter
}

// has reports whether a type parameter is in t.
func (t *colT) has() bool { return t != nil && (t.k == colAbs || t.a.has() || t.b.has()) }

// subst is t with its type parameters replaced.
func (t *colT) subst(b map[string]*colT) *colT {
	if !t.has() {
		return t
	}
	if t.k == colAbs {
		return b[t.name]
	}
	o := &colT{k: t.k, a: t.a.subst(b)}
	if t.b != nil {
		o.b = t.b.subst(b)
	}
	return o
}

// unify binds t's type parameters so that t is v; one is bound to a type
// with an order, its bound.
func (t *colT) unify(v *colT, b map[string]*colT) bool {
	if t == nil || v == nil {
		return t == v
	}
	if t.k == colAbs {
		if o := b[t.name]; o != nil {
			return o.String() == v.String()
		}
		b[t.name] = v
		return v.ord()
	}
	return t.k == v.k && t.a.unify(v.a, b) && t.b.unify(v.b, b)
}

func (t *colT) String() string {
	switch t.k {
	case colAbs:
		return t.name
	case colInt:
		return "Int"
	case colStr:
		return "Str"
	case colP:
		return "P"
	case colC:
		return "C"
	case colTup:
		return "(" + t.a.String() + ", " + t.b.String() + ")"
	case colOpt:
		return t.a.String() + "?"
	case colList:
		return "List[" + t.a.String() + "]"
	case colMap:
		return "Map[" + t.a.String() + ", " + t.b.String() + "]"
	}
	return "Set[" + t.a.String() + "]"
}

// ord reports whether the type has an order: a Map and a Set have none.
func (t *colT) ord() bool {
	return t == nil || t.k != colMap && t.k != colSet && t.a.ord() && t.b.ord()
}

// colV is a value, never changed once made: a copy is the same pointer.
// sub holds a P's s, a C's payload, a tuple's parts, an option's payload,
// a list's or set's elements, or a map's keys, whose values are in val.
type colV struct {
	k        colKind
	n        int64 // an Int, a P's a, a C's variant
	s        string
	sub, val []*colV
}

func colI(n int64) *colV  { return &colV{k: colInt, n: n} }
func colB(b bool) *colV   { return &colV{k: colStr, n: 1, s: fmt.Sprint(b)} } // Debug text only
func colS(s string) *colV { return &colV{k: colStr, s: s} }
func colTu(a, b *colV) *colV {
	return &colV{k: colTup, sub: []*colV{a, b}}
}
func colSome(v *colV) *colV  { return &colV{k: colOpt, sub: []*colV{v}} }
func colL(vs ...*colV) *colV { return &colV{k: colList, sub: vs} }
func colNone() *colV         { return &colV{k: colOpt} }
func colAt(ok bool, f func() *colV) *colV {
	if !ok {
		return colNone()
	}
	return colSome(f())
}

func (v *colV) debug(b *strings.Builder) {
	seq := func(open string, vs []*colV, end string) {
		b.WriteString(open)
		for i, x := range vs {
			if i > 0 {
				b.WriteString(", ")
			}
			x.debug(b)
			if v.k == colMap {
				b.WriteString(": ")
				v.val[i].debug(b)
			}
		}
		b.WriteString(end)
	}
	switch v.k {
	case colInt:
		fmt.Fprint(b, v.n)
	case colStr:
		if v.n == 1 {
			b.WriteString(v.s)
		} else {
			b.WriteString(`"` + v.s + `"`)
		}
	case colP:
		fmt.Fprintf(b, `P{a: %d, s: "%s"}`, v.n, v.s)
	case colC:
		switch v.n {
		case 0:
			b.WriteString("Red")
		case 1:
			seq("Num(n: ", v.sub, ")")
		default:
			fmt.Fprintf(b, `Txt(s: "%s", n: %d)`, v.sub[0].s, v.sub[1].n)
		}
	case colTup:
		seq("(", v.sub, ")")
	case colOpt:
		if len(v.sub) == 0 {
			b.WriteString("None")
		} else {
			seq("Some(", v.sub, ")")
		}
	case colList:
		seq("[", v.sub, "]")
	case colMap:
		seq("{", v.sub, "}")
	case colSet:
		seq("#{", v.sub, "}")
	}
}

func (v *colV) text() string {
	var b strings.Builder
	v.debug(&b)
	return b.String()
}

// find is the index of an element or key equal to x, or -1.
func (v *colV) find(x *colV) int {
	return slices.IndexFunc(v.sub, func(y *colV) bool { return y.eq(x) })
}

func (v *colV) eq(o *colV) bool {
	if v == o {
		return true
	}
	if v.n != o.n || v.s != o.s || len(v.sub) != len(o.sub) {
		return false
	}
	for i, x := range v.sub {
		switch v.k {
		case colMap:
			j := o.find(x)
			if j < 0 || !v.val[i].eq(o.val[j]) {
				return false
			}
		case colSet:
			if o.find(x) < 0 {
				return false
			}
		default:
			if !x.eq(o.sub[i]) {
				return false
			}
		}
	}
	return true
}

func (v *colV) cmp(o *colV) int {
	if v.n != o.n {
		if v.n < o.n {
			return -1
		}
		return 1
	}
	if c := strings.Compare(v.s, o.s); c != 0 {
		return c
	}
	return slices.CompareFunc(v.sub, o.sub, (*colV).cmp)
}

func (v *colV) size() int {
	n := 1 + len(v.s)/8
	for _, x := range v.sub {
		n += x.size()
	}
	for _, x := range v.val {
		n += x.size()
	}
	return n
}

// colMk is a set (a map's keys) of vs in order, the first of equals kept.
func colMk(k colKind, vs []*colV) *colV {
	o := &colV{k: k}
	for _, x := range vs {
		if o.find(x) < 0 {
			o.sub = append(o.sub, x)
		}
	}
	return o
}

func (v *colV) put(k, x *colV) *colV {
	o := &colV{k: colMap, sub: slices.Clone(v.sub), val: slices.Clone(v.val)}
	if i := o.find(k); i >= 0 {
		o.val[i] = x
	} else {
		o.sub, o.val = append(o.sub, k), append(o.val, x)
	}
	return o
}

func (v *colV) del(i int) *colV {
	o := &colV{k: v.k, sub: slices.Delete(slices.Clone(v.sub), i, i+1)}
	if v.k == colMap {
		o.val = slices.Delete(slices.Clone(v.val), i, i+1)
	}
	return o
}

func (v *colV) keep(f func(i int) bool) *colV {
	o := &colV{k: v.k}
	for i, x := range v.sub {
		if f(i) {
			o.sub = append(o.sub, x)
			if v.k == colMap {
				o.val = append(o.val, v.val[i])
			}
		}
	}
	return o
}

const colTypes = `struct P {
  a: Int
  s: Str
} derive Eq, Ord, Hash

enum C {
  Red
  Num(n: Int)
  Txt(s: Str, n: Int)
} derive Eq, Ord, Hash

fn show(s: Str) -> Str {
  if s.len() <= 240 {
    return s
  }
  var h = 7
  for b in s.bytes() {
    h = h.wrapping_mul(31).wrapping_add(Int(b))
  }
  "#${s.len()} ${h}"
}

fn text(n: Int) -> Str {
  if n & 7 == 5 { "long text of number ${n}, over a word" } else if n & 3 == 0 { "" } else { "t${n}" }
}

`

func colText(n int64) string {
	if n&7 == 5 {
		return fmt.Sprintf("long text of number %d, over a word", n)
	}
	if n&3 == 0 {
		return ""
	}
	return fmt.Sprintf("t%d", n)
}

func colShow(s string) string {
	if len(s) <= 240 {
		return s
	}
	h := int64(7)
	for _, b := range []byte(s) {
		h = h*31 + int64(b)
	}
	return fmt.Sprintf("#%d %d", len(s), h)
}

// colFrame is one run of a function: its values, its words and its lines.
type colFrame struct {
	v     map[string]*colV
	n     map[string]int64
	out   *[]string
	steps *int
	b     map[string]*colT // this call's type arguments
}

// of is mkN(n) of t in this call.
func (f *colFrame) of(t *colT, n int64) *colV { return colOf(t.subst(f.b), n) }

func (f *colFrame) set(name string, v *colV) {
	*f.steps += v.size()
	if v.size() > 1500 || *f.steps > 60000 {
		panic(genLong{})
	}
	f.v[name] = v
}

func (f *colFrame) print(v *colV) {
	*f.out = append(*f.out, colShow(v.text()))
	if len(*f.out) > 600 {
		panic(genLong{})
	}
}

type colStmt struct {
	text []string
	run  func(*colFrame)
}

type colVar struct {
	name string
	t    *colT
}

type colFn struct {
	abs  []*colT // its type parameters
	t, u *colT
	body []colStmt
}

type colg struct {
	r       *rand.Rand
	ids     map[string]int // a type's helpers, by its text
	helpers strings.Builder
	n       int
	fns     []*colFn
	calls   int
	words   []string // the Int names in scope

	mix  bool // Mixed: the rest is used
	abs  []*colT
	loc  map[string]int // the function's own helpers, as ids
	lets []colLet
	nloc int
}

// colLet is a helper closure of a generic function.
type colLet struct{ name, text string }

// Mixed returns Collections' programs with generic functions, whose
// parameters' and locals' types hold the type parameters and which call
// each other, collections in fields of a generic struct and in elements
// of a list, and tasks that share one. The model does not change: none of
// this may be visible in what is printed.
func Mixed(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &colg{r: rand.New(rand.NewSource(seed*7369 + try)), ids: map[string]int{}, mix: true, nloc: 1000}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/mixed\n", "main.xo": src}, out
		}
	}
}

func (g *colg) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }

// typ is a random type; d bounds its depth.
func (g *colg) typ(d int) *colT {
	if len(g.abs) > 0 && g.r.Intn(2) == 0 {
		return g.abs[g.r.Intn(len(g.abs))]
	}
	k := colKind(g.r.Intn(9))
	if d == 0 || g.r.Intn(3) == 0 {
		k = colKind(g.r.Intn(4))
	}
	t := &colT{k: k}
	if k == colMap || k == colSet {
		t.a = g.key(d - 1)
	} else if k >= colTup {
		t.a = g.typ(d - 1)
		if k == colOpt && t.a.k == colOpt {
			t.a = &colT{k: colInt}
		}
	}
	if k == colTup || k == colMap {
		t.b = g.typ(d - 1)
	}
	return t
}

// key is a random type a Map or Set can hold as its key: one that holds a
// Map or Set itself is XO1201 on the native backends (planned).
func (g *colg) key(d int) *colT {
	for {
		if t := g.typ(d); t.ord() {
			return t
		}
	}
}

// coll is a random collection type.
func (g *colg) coll() *colT {
	t := &colT{k: []colKind{colList, colList, colMap, colSet}[g.r.Intn(4)], a: g.key(1)}
	if t.k == colList {
		t.a = g.typ(1)
	}
	if t.k == colMap {
		t.b = g.typ(1)
	}
	return t
}

// id is the number of t's two helpers: kN(x) is a word of the value, mkN(n)
// a value of a word, few enough that equal ones meet.
func (g *colg) id(t *colT) int {
	s := t.String()
	ids, own := g.ids, t.has()
	if own {
		ids = g.loc
	}
	if i, ok := ids[s]; ok {
		return i
	}
	var a, b int
	if t.a != nil {
		a = g.id(t.a)
	}
	if t.b != nil {
		b = g.id(t.b)
	}
	i := len(g.ids)
	if own {
		g.nloc++
		i = g.nloc
	}
	ids[s] = i
	var k, mk string
	switch t.k {
	case colInt:
		k, mk = "x", "(n & 31) - 8"
	case colStr:
		k, mk = "x.len()", "text(n & 15)"
	case colP:
		k, mk = "x.a * 31 + x.s.len()", "P{a: n & 3, s: text((n >> 2) & 3)}"
	case colC:
		k = "match x {\n    Red => 1\n    Num(n) => n * 3\n    Txt(s, n) => s.len() * 7 + n\n  }"
		mk = "if n & 3 == 0 { C.Red } else if n & 3 == 1 { C.Num(n: (n >> 2) & 3) } else { C.Txt(s: text(n & 7), n: (n >> 3) & 1) }"
	case colTup:
		k = fmt.Sprintf("k%d(x.0).wrapping_mul(31).wrapping_add(k%d(x.1))", a, b)
		mk = fmt.Sprintf("(mk%d(n), mk%d(n >> 1))", a, b)
	case colOpt:
		k = fmt.Sprintf("match x {\n    Some(v) => k%d(v).wrapping_mul(5)\n    None => 11\n  }", a)
		mk = fmt.Sprintf("if n & 3 == 0 { None } else { Some(mk%d(n >> 2)) }", a)
	case colList:
		k = fmt.Sprintf("x.fold(x.len(), fn(h, v) { h.wrapping_mul(31).wrapping_add(k%d(v)) })", a)
		mk = fmt.Sprintf("(0..(n & 3)).to_list().map(fn(i) { mk%d(n + i) })", a)
	case colSet:
		k = fmt.Sprintf("x.to_list().fold(x.len(), fn(h, v) { h.wrapping_mul(31).wrapping_add(k%d(v)) })", a)
		mk = fmt.Sprintf("(0..(n & 3)).to_list().map(fn(i) { mk%d(n + i) }).to_set()", a)
	case colMap:
		k = fmt.Sprintf("x.entries().fold(x.len(), fn(h, e) { h.wrapping_mul(31).wrapping_add(k%d(e.0) ^ k%d(e.1)) })", a, b)
		mk = fmt.Sprintf("{\n  var m: %s = {}\n  for i in 0..(n & 3) {\n    m.put(mk%d(n + i), mk%d(n - i))\n  }\n  m\n}", s, a, b)
	}
	if own {
		if t.k != colMap {
			mk = "{\n  " + mk + "\n}"
		}
		g.lets = append(g.lets, colLet{fmt.Sprintf("k%d", i), fmt.Sprintf("let k%d = fn(x: %s) -> Int {\n  %s\n}", i, s, k)},
			colLet{fmt.Sprintf("mk%d", i), fmt.Sprintf("let mk%d = fn(n: Int) -> %s %s", i, s, mk)})
		return i
	}
	fmt.Fprintf(&g.helpers, "fn k%d(x: %s) -> Int {\n  %s\n}\n\n", i, s, k)
	if t.k == colMap {
		fmt.Fprintf(&g.helpers, "fn mk%d(n: Int) -> %s %s\n\n", i, s, mk)
	} else {
		fmt.Fprintf(&g.helpers, "fn mk%d(n: Int) -> %s {\n  %s\n}\n\n", i, s, mk)
	}
	return i
}

// colK and colOf are the helpers' models.
func colK(v *colV) int64 {
	switch v.k {
	case colInt:
		return v.n
	case colStr:
		return int64(len(v.s))
	case colP:
		return v.n*31 + int64(len(v.s))
	case colC:
		switch v.n {
		case 0:
			return 1
		case 1:
			return v.sub[0].n * 3
		}
		return int64(len(v.sub[0].s))*7 + v.sub[1].n
	case colTup:
		return colK(v.sub[0])*31 + colK(v.sub[1])
	case colOpt:
		if len(v.sub) == 0 {
			return 11
		}
		return colK(v.sub[0]) * 5
	}
	h := int64(len(v.sub))
	for i, x := range v.sub {
		w := colK(x)
		if v.k == colMap {
			w ^= colK(v.val[i])
		}
		h = h*31 + w
	}
	return h
}

func colOf(t *colT, n int64) *colV {
	switch t.k {
	case colInt:
		return colI(n&31 - 8)
	case colStr:
		return colS(colText(n & 15))
	case colP:
		return &colV{k: colP, n: n & 3, s: colText(n >> 2 & 3)}
	case colC:
		switch n & 3 {
		case 0:
			return &colV{k: colC}
		case 1:
			return &colV{k: colC, n: 1, sub: []*colV{colI(n >> 2 & 3)}}
		}
		return &colV{k: colC, n: 2, sub: []*colV{colS(colText(n & 7)), colI(n >> 3 & 1)}}
	case colTup:
		return colTu(colOf(t.a, n), colOf(t.b, n>>1))
	case colOpt:
		return colAt(n&3 != 0, func() *colV { return colOf(t.a, n>>2) })
	}
	var vs []*colV
	m := &colV{k: colMap}
	for i := int64(0); i < n&3; i++ {
		if t.k == colMap {
			m = m.put(colOf(t.a, n+i), colOf(t.b, n-i))
		} else {
			vs = append(vs, colOf(t.a, n+i))
		}
	}
	switch t.k {
	case colMap:
		return m
	case colSet:
		return colMk(colSet, vs)
	}
	return colL(vs...)
}

// word is an Int expression over the names in scope.
func (g *colg) word() (string, func(*colFrame) int64) {
	c := int64(g.r.Intn(64))
	if len(g.words) == 0 || g.r.Intn(3) == 0 {
		return fmt.Sprint(c), func(*colFrame) int64 { return c }
	}
	w := g.words[g.r.Intn(len(g.words))]
	return fmt.Sprintf("%s + %d", w, c), func(f *colFrame) int64 { return f.n[w] + c }
}

// elem is an expression of type t.
func (g *colg) elem(t *colT) (string, func(*colFrame) *colV) {
	s, w := g.word()
	return fmt.Sprintf("mk%d(%s)", g.id(t), s), func(f *colFrame) *colV { return f.of(t, w(f)) }
}

// colE is an expression, its type and its value.
type colE struct {
	text string
	t    *colT // nil: only its Debug text is used
	val  func(*colFrame) *colV
}
