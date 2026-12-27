package progen

import (
	"fmt"
	"math/rand"
	"path"
	"sort"
	"strings"
)

// ModulesWork is the first seed of Modules whose packages are modules of
// their own, built through an xo.work file. Below it they are packages of
// one module, which a release build takes too.
const ModulesWork = 1000000

// Modules returns a program of several packages and what it must print. The
// packages use the same names for different things (a struct S, a private
// mix, a constant K), import each other under aliases, and split their
// declarations over files. Types, generic functions, interfaces, computed
// constants and error enums of one package are used in the others; some
// methods are private, so that another package reaches them only through a
// bound or an interface value. The model is value semantics alone: it knows
// which package declared a type, never how a value of it is held.
func Modules(seed int64) (files map[string]string, want string) {
	_, files, want = ModulesEdit(seed)
	return files, want
}

// ModulesEdit returns Modules's program and the same program before an edit
// of one package that the others import: other constants, another private
// mix, and one more private field in the structs that have one. The other
// files are the same, so a build after the edit has to find by itself what
// of them to compile again.
func ModulesEdit(seed int64) (before, files map[string]string, want string) {
	for try := int64(0); ; try++ {
		var p [2]map[string]string
		all := true
		for i := range p {
			g := &mods{r: rand.New(rand.NewSource(seed*7019 + try)), work: seed >= ModulesWork, before: i == 0}
			var ok bool
			p[i], want, ok = g.program(seed)
			all = all && ok
		}
		if all {
			return p[0], p[1], want
		}
	}
}

// modPkg is a package: what it declares, in order, and what it imports.
type modPkg struct {
	path   string
	alias  string // the name every file of an importer gives it
	id     int
	mul    int64 // its private mix's factor
	k      int64 // its constant K
	word   string
	defs   []*modDef
	fns    []*modFn
	consts []*modConst
	sees   []*modPkg // itself first
	decls  []*modDecl
	odd    int64 // check fails when k % odd == 1
	dep    *modPkg
	open   bool // its Bad is an open enum
	old    bool // the text before the edit
}

// modDecl is a declaration's text and the packages it names.
type modDecl struct {
	text string
	uses map[*modPkg]bool
}

type modDef struct {
	pkg    *modPkg
	name   string
	kind   byte // s struct, e enum, n newtype
	np     int
	fields []modField
	hidden bool // add, sum and tag are not pub
	str    bool
	ints   bool
	closed bool // a private field: no literal outside the package
	pad    bool // a private list of one number, first
	c      int64
}

type modField struct {
	name  string
	shape byte // c the type itself, l a list, o an optional
	typ   *modType
	pub   bool
}

// modType is a type: a declared one with arguments, a type parameter, or a
// package's Cell interface.
type modType struct {
	def   *modDef
	args  []*modType
	param string
	iface *modPkg
}

type modConst struct {
	name string
	typ  *modType
	val  *modObj
}

// modObj is a value of a declared type. f holds each field's Cells.
type modObj struct {
	d    *modDef
	n    int64
	s    string
	ints []int64
	v    int // an enum's variant
	f    [][]*modObj
}

type modLong struct{}

type modFrame struct {
	o     map[string]*modObj
	h     int64
	steps *int
}

func (f *modFrame) step(n int) {
	if *f.steps += n; *f.steps > 60000 {
		panic(modLong{})
	}
}

func (o *modObj) clone() *modObj {
	c := *o
	c.ints = append([]int64(nil), o.ints...)
	c.f = make([][]*modObj, len(o.f))
	for i, xs := range o.f {
		for _, x := range xs {
			c.f[i] = append(c.f[i], x.clone())
		}
	}
	return &c
}

func (o *modObj) size() int {
	n := 1 + len(o.ints)
	for _, xs := range o.f {
		for _, x := range xs {
			n += x.size()
		}
	}
	return n
}

func (o *modObj) mix(h, x int64) int64 { return h*o.d.pkg.mul + x }

func (o *modObj) add(k int64) int64 {
	d := o.d
	switch d.kind {
	case 'n':
		return o.f[0][0].add(k + d.c)
	case 'e':
		switch o.v {
		case 0:
			return k ^ d.pkg.k
		case 1:
			return o.f[0][0].add(k)
		}
		r := o.f[1][0].add(k)
		if r&1 == 0 {
			o.n += k
		} else {
			o.v, o.n = 1, 0
		}
		return r
	}
	o.n += k
	r := o.n
	if d.str {
		o.s = fmt.Sprintf("%s%d", d.pkg.word, k)
	}
	if d.ints && len(o.ints) < 6 {
		o.ints = append(o.ints, k)
	}
	for i, f := range d.fields {
		switch f.shape {
		case 'c':
			r = o.mix(r, o.f[i][0].add(k+int64(i)))
		case 'l':
			j := (o.n & 255) % int64(len(o.f[i]))
			r = o.mix(r, o.f[i][j].add(k))
			if len(o.f[i]) < 3 {
				o.f[i] = append(o.f[i], o.f[i][0].clone())
			}
		case 'o':
			if len(o.f[i]) > 0 {
				r = o.mix(r, o.f[i][0].add(k))
				if r&3 == 0 {
					o.f[i] = nil
				}
			}
		}
	}
	return r
}

func (o *modObj) sum() int64 {
	d := o.d
	switch d.kind {
	case 'n':
		return o.f[0][0].sum() ^ d.c
	case 'e':
		switch o.v {
		case 0:
			return d.c
		case 1:
			return o.mix(1, o.f[0][0].sum())
		}
		return o.mix(o.mix(o.n, o.f[0][0].sum()), o.f[1][0].sum())
	}
	h := o.n ^ d.c
	if d.pad {
		h = o.mix(h, 1)
	}
	if d.str {
		h = o.mix(h, int64(len(o.s)))
	}
	for _, x := range o.ints {
		h = o.mix(h, x)
	}
	for _, xs := range o.f {
		for _, x := range xs {
			h = o.mix(h, x.sum())
		}
	}
	return h
}

func (o *modObj) tag() string {
	d := o.d
	switch d.kind {
	case 'n':
		return d.pkg.word + o.f[0][0].tag()
	case 'e':
		switch o.v {
		case 0:
			return d.pkg.word + "0"
		case 1:
			return "<" + o.f[0][0].tag() + ">"
		}
		return "<" + o.f[0][0].tag() + "," + o.f[1][0].tag() + ">"
	}
	t := d.pkg.word + d.name
	if d.str {
		t += o.s
	}
	for _, xs := range o.f {
		for _, x := range xs {
			t += "." + x.tag()
		}
	}
	return t
}

type mods struct {
	r      *rand.Rand
	n      int
	work   bool
	before bool     // the edited package as it was
	pkg    *modPkg  // the package being written
	cur    *modDecl // the declaration being written
	calls  int
}

func (g *mods) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }

func (g *mods) one(n int) bool { return g.r.Intn(n) == 0 }

// begin starts a declaration of the package being written; end keeps it.
func (g *mods) begin() { g.cur = &modDecl{uses: map[*modPkg]bool{}} }

func (g *mods) end(text string) {
	g.cur.text = text
	g.pkg.decls = append(g.pkg.decls, g.cur)
}

// q is a name of package p as the package being written says it.
func (g *mods) q(p *modPkg, name string) string {
	if p == g.pkg {
		return name
	}
	g.cur.uses[p] = true
	return p.alias + "." + name
}

func (g *mods) see() *modPkg { return g.pkg.sees[g.r.Intn(len(g.pkg.sees))] }

// text is t as the package being written says it.
func (g *mods) text(t *modType) string {
	switch {
	case t.param != "":
		return t.param
	case t.iface != nil:
		return g.q(t.iface, "Cell")
	case len(t.args) == 0:
		return g.q(t.def.pkg, t.def.name)
	}
	var as []string
	for _, a := range t.args {
		as = append(as, g.text(a))
	}
	return g.q(t.def.pkg, t.def.name) + "[" + strings.Join(as, ", ") + "]"
}

func (t *modType) depth() int {
	n := 0
	for _, a := range t.args {
		n = max(n, a.depth())
	}
	if t.def != nil {
		for _, f := range t.def.fields {
			if f.typ.param == "" {
				n = max(n, f.typ.depth())
			}
		}
	}
	return n + 1
}

func (t *modType) boxed() bool {
	if t.iface != nil {
		return true
	}
	for _, a := range t.args {
		if a.boxed() {
			return true
		}
	}
	if t.def != nil {
		for _, f := range t.def.fields {
			if f.typ.boxed() {
				return true
			}
		}
	}
	return false
}

func (t *modType) same(u *modType) bool {
	if t.def != u.def || t.param != u.param || t.iface != u.iface || len(t.args) != len(u.args) {
		return false
	}
	for i := range t.args {
		if !t.args[i].same(u.args[i]) {
			return false
		}
	}
	return true
}

var modParams = []string{"X", "Y"}

// subst puts args in place of a definition's own parameters.
func (t *modType) subst(args []*modType) *modType {
	for i, p := range modParams {
		if t.param == p && i < len(args) {
			return args[i]
		}
	}
	if len(t.args) == 0 {
		return t
	}
	c := *t
	c.args = nil
	for _, a := range t.args {
		c.args = append(c.args, a.subst(args))
	}
	return &c
}

// typ is a random type the package being written can name, with params as
// leaves besides the types without parameters.
func (g *mods) typ(d int, params []string) *modType {
	if len(params) > 0 && g.one(3) {
		return &modType{param: params[g.r.Intn(len(params))]}
	}
	p := g.see()
	if len(p.defs) == 0 {
		p = g.pkg.sees[len(g.pkg.sees)-1]
	}
	def := p.defs[g.r.Intn(len(p.defs))]
	if d == 0 && def.np > 0 {
		def = p.defs[0]
	}
	t := &modType{def: def}
	for range def.np {
		t.args = append(t.args, g.typ(d-1, params))
	}
	return t
}

// helper reports whether a call of a method of t is written as a call of
// some package's generic function: always when the method is private there.
func (g *mods) helper(t *modType) bool {
	return t.def != nil && t.def.hidden && t.def.pkg != g.pkg || g.one(4)
}

func (g *mods) add(t *modType, place, k string) string {
	if g.helper(t) {
		return g.q(g.see(), "add_to") + "(" + place + ", " + k + ")"
	}
	return place + ".add(" + k + ")"
}

func (g *mods) sum(t *modType, x string) string {
	if g.helper(t) {
		return g.q(g.see(), []string{"sum_of", "sum_dyn"}[g.r.Intn(2)]) + "(" + x + ")"
	}
	return x + ".sum()"
}

func (g *mods) tag(t *modType, x string) string {
	if g.helper(t) {
		return g.q(g.see(), "tag_of") + "(" + x + ")"
	}
	return x + ".tag()"
}

// define writes the package's next type.
func (g *mods) define(name string) {
	g.begin()
	p := g.pkg
	d := &modDef{pkg: p, name: name, c: int64(g.r.Intn(90) + 3), hidden: g.one(3)}
	if p.old {
		d.c += 100
	}
	first := len(p.defs) == 0
	kind := g.r.Intn(5)
	if first {
		kind = 0
	}
	if kind > 0 || !first && g.one(2) {
		d.np = g.r.Intn(3)
	}
	if kind == 4 {
		d.np = min(d.np, 1)
	}
	params := modParams[:d.np]
	field := func(i int) *modType {
		if i < d.np {
			return &modType{param: params[i]}
		}
		t := g.typ(1, params)
		if kind < 3 && g.one(5) {
			t = &modType{iface: g.see()}
		}
		return t
	}
	pub := func(yes bool) string {
		if yes {
			return "pub "
		}
		return ""
	}
	m := pub(!d.hidden)
	self := name
	head := name
	if d.np > 0 {
		self += "[" + strings.Join(params, ", ") + "]"
		var ps []string
		for _, x := range params {
			ps = append(ps, x+": "+g.q(g.see(), "Cell"))
		}
		head += "[" + strings.Join(ps, ", ") + "]"
	}
	var b strings.Builder
	w := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	mk := func(params, body string) {
		if params != "" {
			params = ", " + params
		}
		w("pub fn mk_%s%s(n: Int%s) -> %s {", strings.ToLower(name), strings.TrimPrefix(head, name), params, self)
		w("%s\n}", body)
	}
	switch kind {
	case 3: // an enum
		d.kind = 'e'
		d.fields = []modField{{name: "x", shape: 'c', typ: field(0)}, {name: "y", shape: 'c', typ: field(1)}}
		x, y := d.fields[0].typ, d.fields[1].typ
		w("pub enum %s {\n  Nil\n  One(x: %s)\n  Pair(x: %s, y: %s, n: Int)\n}", head, g.text(x), g.text(x), g.text(y))
		w("%sfn (var e: %s) add(k: Int) -> Int {\n  match e {\n    Nil => k ^ K", m, self)
		w("    One(x) => {\n      var z = x\n      let r = %s\n      e = %s.One(x: z)\n      r\n    }", g.add(x, "z", "k"), name)
		w("    Pair(x, y, n) => {\n      var z = y\n      let r = %s", g.add(y, "z", "k"))
		w("      e = if r & 1 == 0 { %s.Pair(x: x, y: z, n: n.wrapping_add(k)) } else { %s.One(x: x) }\n      r\n    }\n  }\n}", name, name)
		w("%sfn (e: %s) sum() -> Int {\n  match e {\n    Nil => %d\n    One(x) => mix(1, %s)", m, self, d.c, g.sum(x, "x"))
		w("    Pair(x, y, n) => mix(mix(n, %s), %s)\n  }\n}", g.sum(x, "x"), g.sum(y, "y"))
		w("%sfn (e: %s) tag() -> Str {\n  match e {\n    Nil => WORD + \"0\"\n    One(x) => \"<\" + %s + \">\"", m, self, g.tag(x, "x"))
		w("    Pair(x, y, _) => \"<${%s},${%s}>\"\n  }\n}", g.tag(x, "x"), g.tag(y, "y"))
		mk("x: "+g.text(x)+", y: "+g.text(y), fmt.Sprintf("  if n & 3 == 0 { %s.Nil } else if n & 3 == 1 { %s.One(x: x) } else { %s.Pair(x: x, y: y, n: n) }", name, name, name))
	case 4: // a newtype
		d.kind = 'n'
		d.fields = []modField{{name: "0", shape: 'c', typ: field(0)}}
		x := d.fields[0].typ
		w("pub type %s struct(%s)", head, g.text(x))
		w("%sfn (var x: %s) add(k: Int) -> Int { %s }", m, self, g.add(x, "x.0", fmt.Sprintf("k + %d", d.c)))
		w("%sfn (x: %s) sum() -> Int { %s ^ %d }", m, self, g.sum(x, "x.0"), d.c)
		w("%sfn (x: %s) tag() -> Str { WORD + %s }", m, self, g.tag(x, "x.0"))
		mk("x: "+g.text(x), "  let _ = n\n  "+name+"(x)")
	default:
		d.kind, d.str, d.ints = 's', g.one(2), g.one(2)
		n := d.np
		if !first {
			n += g.r.Intn(2)
			if n == 0 {
				n = 1
			}
		}
		var adds, sums, tags, args, inits []string
		w("pub struct %s {\n  pub n: Int", head)
		if d.str {
			w("  pub s: Str")
			adds = append(adds, `x.s = "${WORD}${k}"`)
			sums = append(sums, "h = mix(h, x.s.len())")
			tags = append(tags, "t += x.s")
			inits = append(inits, `s: "${WORD}${n}"`)
		}
		if d.ints {
			w("  pub ks: List[Int]")
			adds = append(adds, "if x.ks.len() < 6 {\n    x.ks.push(k)\n  }")
			sums = append(sums, "h = x.ks.fold(h, fn(a, b) { mix(a, b) })")
			inits = append(inits, "ks: [n]")
		}
		for i := range n {
			f := modField{name: fmt.Sprintf("f%d", i), shape: "cclo"[g.r.Intn(4)], typ: field(i), pub: !g.one(4)}
			d.closed = d.closed || !f.pub
			at, tt := "x."+f.name, g.text(f.typ)
			args = append(args, f.name+": "+tt)
			switch f.shape {
			case 'c':
				w("  %s%s: %s", pub(f.pub), f.name, tt)
				adds = append(adds, fmt.Sprintf("r = mix(r, %s)", g.add(f.typ, at, fmt.Sprintf("k + %d", i))))
				sums = append(sums, fmt.Sprintf("h = mix(h, %s)", g.sum(f.typ, at)))
				tags = append(tags, `t += "." + `+g.tag(f.typ, at))
				inits = append(inits, f.name+": "+f.name)
			case 'l':
				w("  %s%s: List[%s]", pub(f.pub), f.name, tt)
				j := fmt.Sprintf("j%d", i)
				adds = append(adds, fmt.Sprintf("let %s = (x.n & 255) %% %s.len()", j, at))
				if g.one(2) {
					adds = append(adds, fmt.Sprintf("r = mix(r, %s)", g.add(f.typ, at+"["+j+"]", "k")))
				} else {
					v := fmt.Sprintf("v%d", i)
					adds = append(adds, fmt.Sprintf("var %s = %s[%s]", v, at, j), fmt.Sprintf("r = mix(r, %s)", g.add(f.typ, v, "k")), fmt.Sprintf("%s[%s] = %s", at, j, v))
				}
				adds = append(adds, fmt.Sprintf("if %s.len() < 3 {\n    %s.push(%s[0])\n  }", at, at, at))
				sums = append(sums, fmt.Sprintf("for v in %s {\n    h = mix(h, %s)\n  }", at, g.sum(f.typ, "v")))
				tags = append(tags, fmt.Sprintf("for v in %s {\n    t += \".\" + %s\n  }", at, g.tag(f.typ, "v")))
				inits = append(inits, fmt.Sprintf("%s: [%s, %s]", f.name, f.name, f.name))
			case 'o':
				w("  %s%s: %s?", pub(f.pub), f.name, tt)
				adds = append(adds, fmt.Sprintf("if let Some(v) = %s {\n    var y = v\n    r = mix(r, %s)\n    %s = if r & 3 == 0 { None } else { Some(y) }\n  }", at, g.add(f.typ, "y", "k"), at))
				sums = append(sums, fmt.Sprintf("if let Some(v) = %s {\n    h = mix(h, %s)\n  }", at, g.sum(f.typ, "v")))
				tags = append(tags, fmt.Sprintf("if let Some(v) = %s {\n    t += \".\" + %s\n  }", at, g.tag(f.typ, "v")))
				inits = append(inits, f.name+": Some("+f.name+")")
			}
			d.fields = append(d.fields, f)
		}
		w("}")
		if d.closed && !p.old {
			d.pad = true
			text := strings.Replace(b.String(), "  pub n: Int", "  pad: List[Int]\n  pub n: Int", 1)
			b.Reset()
			b.WriteString(text)
			sums = append([]string{"h = mix(h, x.pad.len())"}, sums...)
			inits = append([]string{"pad: [n]"}, inits...)
		}
		v, r := "var", "r"
		if n == 0 {
			v = "let"
		}
		w("%sfn (var x: %s) add(k: Int) -> Int {\n  x.n = x.n.wrapping_add(k)\n  %s r = x.n\n  %s\n  %s\n}", m, self, v, strings.Join(adds, "\n  "), r)
		v = "var"
		if len(sums) == 0 {
			v = "let"
		}
		w("%sfn (x: %s) sum() -> Int {\n  %s h = x.n ^ %d\n  %s\n  h\n}", m, self, v, d.c, strings.Join(sums, "\n  "))
		v = "var"
		if len(tags) == 0 {
			v = "let"
		}
		w("%sfn (x: %s) tag() -> Str {\n  %s t = WORD + \"%s\"\n  %s\n  t\n}", m, self, v, name, strings.Join(tags, "\n  "))
		mk(strings.Join(args, ", "), "  "+name+"{"+strings.Join(append([]string{"n: n"}, inits...), ", ")+"}")
	}
	p.defs = append(p.defs, d)
	g.end(b.String())
}

// modVar is a variable in scope.
type modVar struct {
	name string
	typ  *modType
}

type modVal func(*modFrame) *modObj

// value is an expression of type t: a variable of it, or one built from
// smaller ones. Only an interface's value may be of another type.
func (g *mods) value(t *modType, vs []modVar) (string, modVal) {
	if t.iface != nil && len(vs) > 0 && g.one(2) {
		v := vs[g.r.Intn(len(vs))]
		return v.name, func(f *modFrame) *modObj { return f.get(v.name) }
	}
	if t.iface != nil { // a package's first type, which holds no other
		p := g.pkg.sees[len(g.pkg.sees)-1]
		if q := g.see(); len(q.defs) > 0 {
			p = q
		}
		return g.value(&modType{def: p.defs[0]}, vs)
	}
	var same []modVar
	for _, v := range vs {
		if v.typ.same(t) {
			same = append(same, v)
		}
	}
	if len(same) > 0 && (t.param != "" || g.one(2)) {
		v := same[g.r.Intn(len(same))]
		return v.name, func(f *modFrame) *modObj { return f.get(v.name) }
	}
	n := int64(g.r.Intn(40))
	return g.build(t, vs, fmt.Sprint(n), func(*modFrame) int64 { return n })
}

func (f *modFrame) get(n string) *modObj {
	o := f.o[n]
	f.step(o.size())
	return o.clone()
}

// build is a new value of the declared type t whose first argument is n.
func (g *mods) build(t *modType, vs []modVar, n string, nv func(*modFrame) int64) (string, modVal) {
	d := t.def
	var texts []string
	var vals []modVal
	for _, f := range d.fields {
		x, v := g.value(f.typ.subst(t.args), vs)
		texts, vals = append(texts, x), append(vals, v)
	}
	val := func(f *modFrame) *modObj {
		f.step(1)
		o := &modObj{d: d, n: nv(f), f: make([][]*modObj, len(vals))}
		for i, v := range vals {
			x := v(f)
			o.f[i] = []*modObj{x}
			if d.fields[i].shape == 'l' {
				o.f[i] = append(o.f[i], x.clone())
			}
		}
		switch d.kind {
		case 'n':
			o.n = 0
		case 'e':
			o.v = int(min(o.n&3, 2))
			if o.v < 2 {
				o.n = 0
			}
		default:
			if d.str {
				o.s = fmt.Sprintf("%s%d", d.pkg.word, o.n)
			}
			if d.ints {
				o.ints = []int64{o.n}
			}
		}
		return o
	}
	if d.kind == 's' && (!d.closed || d.pkg == g.pkg) && g.one(2) { // a literal
		in := []string{"n: " + n}
		if d.pad {
			in = append(in, "pad: ["+n+"]")
		}
		if d.str {
			in = append(in, fmt.Sprintf("s: \"${%s}${%s}\"", g.q(d.pkg, "WORD"), n))
		}
		if d.ints {
			in = append(in, "ks: ["+n+"]")
		}
		for i, f := range d.fields {
			x := texts[i]
			switch f.shape {
			case 'l':
				x = "[" + x + ", " + x + "]"
			case 'o':
				x = "Some(" + x + ")"
			}
			in = append(in, f.name+": "+x)
		}
		return g.q(d.pkg, d.name) + "{" + strings.Join(in, ", ") + "}", val
	}
	if d.kind == 'n' && g.one(2) {
		return g.q(d.pkg, d.name) + "(" + texts[0] + ")", val
	}
	return g.q(d.pkg, "mk_"+strings.ToLower(d.name)) + "(" + strings.Join(append([]string{n}, texts...), ", ") + ")", val
}

type modStmt struct {
	text []string
	run  func(*modFrame)
}

type modFn struct {
	pkg  *modPkg
	name string
	pub  bool
	body []modStmt
	ret  *modType // of X and Y, or nil for an Int
	retv modVal
}

func modRun(ss []modStmt, f *modFrame) {
	for _, s := range ss {
		f.step(1)
		s.run(f)
	}
}

func modText(ss []modStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text {
			out = append(out, "  "+l)
		}
	}
	return out
}

// check is package p's check(k): its value, or the code of its error (which
// can be 0) and true.
func (p *modPkg) check(k int64) (v int64, failed bool) {
	if k%p.odd == 1 {
		return k + p.k, true
	}
	if p.dep != nil {
		v, failed := p.dep.check(k + 1)
		if failed {
			return v*3 + 1, true
		}
		return v*2 + k, false
	}
	return k + 5, false
}

func (g *mods) block(vs []modVar, n, d int) []modStmt {
	vs = append([]modVar(nil), vs...)
	outer := len(vs)
	var out []modStmt
	add := func(run func(*modFrame), text ...string) { out = append(out, modStmt{text, run}) }
	p := g.pkg
	hm := func(e string) string { return "h = mix(h, " + e + ")" }
	mix := func(f *modFrame, x int64) { f.h = f.h*p.mul + x }
	for ; n > 0; n-- {
		a, b := vs[g.r.Intn(len(vs))], vs[g.r.Intn(len(vs))]
		x, y, c := a.name, b.name, int64(g.r.Intn(40))
		cs := fmt.Sprint(c)
		switch g.r.Intn(15) {
		case 0, 1:
			add(func(f *modFrame) { mix(f, f.o[x].add(c)) }, hm(g.add(a.typ, x, cs)))
		case 2:
			add(func(f *modFrame) { f.step(f.o[x].size()); mix(f, f.o[x].sum()^int64(len(f.o[y].tag()))) },
				hm(g.sum(a.typ, x)+" ^ "+g.tag(b.typ, y)+".len()"))
		case 3: // a copy, then both change
			v := modVar{g.name("c"), a.typ}
			add(func(f *modFrame) {
				f.o[v.name] = f.get(x)
				mix(f, f.o[x].add(c))
				mix(f, f.o[v.name].add(c+1))
			}, "var "+v.name+" = "+x, hm(g.add(a.typ, x, cs)), hm(g.add(a.typ, v.name, fmt.Sprint(c+1))))
			vs = append(vs, v)
		case 4, 5, 6: // a value of a type built from those of a and b
			q := g.see()
			def := q.defs[g.r.Intn(len(q.defs))]
			t := &modType{def: def, args: []*modType{a.typ, b.typ}[:def.np]}
			if t.depth() > 4 {
				n++
				if g.one(4) {
					n--
				}
				continue
			}
			v := modVar{g.name("w"), t}
			text, val := g.build(t, vs, cs, func(*modFrame) int64 { return c })
			add(func(f *modFrame) { f.o[v.name] = val(f) }, "var "+v.name+": "+g.text(t)+" = "+text)
			vs = append(vs, v)
		case 7: // boxed as some package's interface, and perhaps as another's
			v := modVar{g.name("b"), &modType{iface: g.see()}}
			add(func(f *modFrame) { f.o[v.name] = f.get(x) }, "var "+v.name+": "+g.text(v.typ)+" = "+x)
			vs = append(vs, v)
		case 8:
			c1, z := g.name("f"), g.name("z")
			add(func(f *modFrame) {
				kept := f.get(x)
				mix(f, f.o[x].add(c))
				for _, k := range []int64{c, c + 3} {
					f.step(kept.size())
					o := kept.clone()
					r := o.add(k)
					mix(f, r^o.sum())
				}
			}, "let "+c1+" = fn(k: Int) -> Int {", "  var "+z+" = "+x, "  let r = "+g.add(a.typ, z, "k"), "  r ^ "+g.sum(a.typ, z), "}",
				hm(g.add(a.typ, x, cs)), hm(c1+"("+cs+")"), hm(fmt.Sprintf("%s(%d)", c1, c+3)))
		case 9:
			if d == 0 {
				n++
				continue
			}
			times, i := 1+g.r.Intn(4), g.name("i")
			head := hm(g.add(a.typ, x, i))
			in := g.block(vs, g.r.Intn(2)+1, d-1)
			add(func(f *modFrame) {
				for i := range times {
					mix(f, f.o[x].add(int64(i)))
					modRun(in, f)
				}
			}, append(append([]string{fmt.Sprintf("for %s in 0..%d {", i, times), "  " + head}, modText(in)...), "}")...)
		case 10:
			if d == 0 {
				n++
				continue
			}
			head := "if " + g.sum(a.typ, x) + " & 1 == 0 {"
			t, e := g.block(vs, g.r.Intn(2)+1, d-1), g.block(vs, g.r.Intn(2)+1, d-1)
			text := append([]string{head}, modText(t)...)
			text = append(append(text, "} else {"), modText(e)...)
			add(func(f *modFrame) {
				if f.o[x].sum()&1 == 0 {
					modRun(t, f)
				} else {
					modRun(e, f)
				}
			}, append(text, "}")...)
		case 11: // a computed constant, read and copied
			q := g.see()
			if len(q.consts) == 0 || g.one(3) {
				add(func(f *modFrame) { mix(f, q.k+int64(len(q.word))) }, hm(g.q(q, "K")+" + "+g.q(q, "WORD")+".len()"))
				continue
			}
			k := q.consts[g.r.Intn(len(q.consts))]
			v := modVar{g.name("k"), k.typ}
			add(func(f *modFrame) {
				f.step(2 * k.val.size())
				f.o[v.name] = k.val.clone()
				mix(f, f.o[v.name].add(c))
				mix(f, k.val.sum())
			}, "var "+v.name+" = "+g.q(q, k.name), hm(g.add(k.typ, v.name, cs)), hm(g.sum(k.typ, g.q(q, k.name))))
			vs = append(vs, v)
		case 12: // a function that fails with its package's error
			q := g.see()
			e := g.name("e")
			run := func(f *modFrame) {
				v, failed := q.check(c)
				if failed {
					v ^= 77
				}
				mix(f, v)
			}
			if g.one(2) {
				add(run, hm(g.q(q, "check")+"("+cs+") ?? "+e+" => "+e+".code() ^ 77"))
				continue
			}
			text := []string{"match " + g.q(q, "check") + "(" + cs + ") {", "  Ok(v) => { " + hm("v") + " }",
				"  Err(Odd(n)) => { " + hm(g.q(q, "Bad")+".Odd(n: n).code() ^ 77") + " }"}
			if q.dep != nil {
				text = append(text, "  Err(Dep(x)) => { "+hm(g.q(q, "Bad")+".Dep(x).code() ^ 77")+" }")
			}
			if q.open && q != p && g.work {
				text = append(text, "  Err(_) => { h = 0 }")
			}
			add(run, append(text, "}")...)
		default:
			var fs []*modFn
			for _, q := range p.sees {
				for _, f := range q.fns {
					if f.pub || q == p {
						fs = append(fs, f)
					}
				}
			}
			if len(fs) == 0 || g.calls == 0 {
				n++
				if g.one(4) {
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
			if a.typ.depth()+b.typ.depth() > 5 {
				a, b = vs[0], vs[1]
				x, y = a.name, b.name
			}
			g.calls--
			callee := fs[g.r.Intn(len(fs))]
			call := func(f *modFrame) *modFrame {
				in := &modFrame{o: map[string]*modObj{"t": f.o[x], "u": f.get(y)}, h: c, steps: f.steps}
				f.step(f.o[x].size())
				modRun(callee.body, in)
				return in
			}
			text := fmt.Sprintf("%s(%s, %s, %d)", g.q(callee.pkg, callee.name), x, y, c)
			if callee.ret == nil {
				add(func(f *modFrame) { mix(f, call(f).h) }, hm(text))
				continue
			}
			v := modVar{g.name("r"), callee.ret.subst([]*modType{a.typ, b.typ})}
			add(func(f *modFrame) { f.o[v.name] = callee.retv(call(f)) }, "var "+v.name+" = "+text)
			vs = append(vs, v)
		}
	}
	for _, v := range vs[outer:] {
		add(func(f *modFrame) { f.step(f.o[v.name].size()); mix(f, f.o[v.name].sum()) }, hm(g.sum(v.typ, v.name)))
	}
	return out
}

// function writes the package's next generic function.
func (g *mods) function(i int) {
	g.begin()
	fn := &modFn{pkg: g.pkg, name: fmt.Sprintf("run%d", i), pub: !g.one(4)}
	g.calls = 2
	x, y := &modType{param: "X"}, &modType{param: "Y"}
	vs := []modVar{{"t", x}, {"u", y}}
	fn.body = g.block(vs, 2+g.r.Intn(4), 2)
	sig, last := "Int", "h"
	if q := g.see(); g.one(2) {
		def := q.defs[g.r.Intn(len(q.defs))]
		fn.ret = &modType{def: def, args: []*modType{y, x}[:def.np]}
		last, fn.retv = g.build(fn.ret, vs, "h & 7", func(f *modFrame) int64 { return f.h & 7 })
		sig = g.text(fn.ret)
	}
	pub := ""
	if fn.pub {
		pub = "pub "
	}
	text := fmt.Sprintf("%sfn %s[X: %s, Y: %s](var t: X, u0: Y, k: Int) -> %s {\n  var h = k\n  var u = u0\n%s\n  %s\n}\n", pub, fn.name,
		g.q(g.see(), "Cell"), g.q(g.see(), "Cell"), sig, strings.Join(modText(fn.body), "\n"), last)
	g.end(text)
	g.pkg.fns = append(g.pkg.fns, fn)
}

// library writes a package other than main.
func (g *mods) library(p *modPkg) {
	g.pkg = p
	g.begin()
	if len(p.sees) > 1 && g.one(3) {
		g.end("pub type Cell = " + g.q(p.sees[1], "Cell") + "\n")
	} else {
		g.end("pub interface Cell {\n  fn add(var self, k: Int) -> Int\n  fn sum(self) -> Int\n  fn tag(self) -> Str\n}\n")
	}
	g.begin()
	g.end(fmt.Sprintf(`fn mix(h: Int, x: Int) -> Int { h.wrapping_mul(%d).wrapping_add(x) }
pub fn add_to[T: Cell](var x: T, k: Int) -> Int { x.add(k) }
pub fn sum_of[T: Cell](x: T) -> Int { x.sum() }
pub fn sum_dyn(x: Cell) -> Int { x.sum() }
pub fn tag_of[T: Cell](x: T) -> Str { x.tag() }
`, p.mul))
	g.begin()
	base := int64(g.r.Intn(50))
	k, kt := base*p.mul+7, fmt.Sprintf("mix(%d, 7)", base)
	if len(p.sees) > 1 {
		q := p.sees[1+g.r.Intn(len(p.sees)-1)]
		k, kt = k^q.k, kt+" ^ "+g.q(q, "K")
	}
	p.k = k
	g.end(fmt.Sprintf("pub const K: Int = %s\npub const WORD = \"%s\"\n", kt, p.word))

	g.begin()
	dep, code, open := "", "", ""
	if p.open {
		open = "open "
	}
	tail := "k + 5"
	if p.dep != nil {
		dep = "\n  Dep(from " + g.q(p.dep, "Bad") + ")"
		code = "\n    Dep(x) => x.code() * 3 + 1"
		tail = g.q(p.dep, "check") + "(k + 1)? * 2 + k"
	}
	g.end(fmt.Sprintf(`pub %senum Bad {
  Odd(n: Int)%s
}
pub fn (e: Bad) code() -> Int {
  match e {
    Odd(n) => n + K%s
  }
}
pub fn check(k: Int) -> Int ! Bad {
  if k %% %d == 1 {
    return Err(Bad.Odd(n: k))
  }
  %s
}
`, open, dep, code, p.odd, tail))
	names := []string{"S", "T", "E", "Box"}
	for i := range 2 + g.r.Intn(3) {
		g.define(names[i])
	}
	for i := range g.r.Intn(3) {
		g.begin()
		t := g.typ(1, nil)
		if t.boxed() {
			continue
		}
		text, val := g.value(t, nil)
		c := &modConst{name: fmt.Sprintf("C%d", i), typ: t}
		steps := 0
		c.val = val(&modFrame{o: map[string]*modObj{}, steps: &steps})
		g.end(fmt.Sprintf("pub const %s: %s = %s\n", c.name, g.text(t), text))
		p.consts = append(p.consts, c)
	}
	for i := range 1 + g.r.Intn(3) {
		g.function(i)
	}
}

// files puts p's declarations into one to three files, each with the
// imports it needs.
func (g *mods) files(p *modPkg, dir string, names []string, out map[string]string) {
	in := make([][]*modDecl, len(names))
	for _, d := range p.decls {
		i := g.r.Intn(len(names))
		in[i] = append(in[i], d)
	}
	for i, ds := range in {
		if len(ds) == 0 {
			continue
		}
		g.r.Shuffle(len(ds), func(a, b int) { ds[a], ds[b] = ds[b], ds[a] })
		uses := map[*modPkg]bool{}
		var b strings.Builder
		for _, d := range ds {
			for q := range d.uses {
				uses[q] = true
			}
		}
		var lines []string
		for q := range uses {
			l := "use " + q.path
			if path.Base(q.path) != q.alias {
				l += " as " + q.alias
			}
			lines = append(lines, l+"\n")
		}
		sort.Strings(lines)
		b.WriteString(strings.Join(lines, "") + "\n")
		for _, d := range ds {
			b.WriteString(d.text + "\n")
		}
		out[path.Join(dir, names[i])] = b.String()
	}
}

func (g *mods) program(seed int64) (files map[string]string, want string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(modLong); !long {
				panic(e)
			}
		}
	}()
	const root = "example.com/mods"
	n := 2 + g.r.Intn(3)
	words := []string{"a", "bc", "def", "g"}
	files = map[string]string{}
	aliased := map[string]bool{}
	work := "xo preview\nuse .\n"
	var pkgs []*modPkg
	edited := g.r.Intn(n - 1)
	for i := range n {
		base := []string{"core", "util", "core", "lib"}[g.r.Intn(4)]
		p := &modPkg{path: fmt.Sprintf("%s/m%d/%s", root, i, base), alias: base, id: i,
			mul: []int64{31, 7, 1000003, -5}[i] + int64(g.r.Intn(3))*2, word: words[i], odd: int64(2 + g.r.Intn(3)), open: g.one(3)}
		if g.work {
			p.path = fmt.Sprintf("example.org/m%d/%s", i, base)
		}
		if aliased[base] || g.one(3) {
			p.alias = fmt.Sprintf("%s_%d", base, i)
		}
		aliased[base] = true
		if i == edited && g.before {
			p.old = true
			p.mul, p.word, p.odd = p.mul+10, "old"+p.word, p.odd+1
		}
		p.sees = []*modPkg{p}
		for _, q := range pkgs {
			if !g.one(4) || len(p.sees) == 1 && q == pkgs[len(pkgs)-1] {
				p.sees = append(p.sees, q)
			}
		}
		if len(p.sees) > 1 && g.one(2) {
			p.dep = p.sees[1+g.r.Intn(len(p.sees)-1)]
		}
		g.library(p)
		pkgs = append(pkgs, p)
		dir := fmt.Sprintf("m%d/%s", i, base)
		g.files(p, dir, []string{"a.xo", "b.xo", "c.xo"}[:1+g.r.Intn(3)], files)
		if g.work {
			mod := "module " + p.path + "\nedition preview\n"
			for _, q := range p.sees[1:] {
				mod += "\nrequire " + q.path + " v1.0.0"
			}
			files[dir+"/xo.mod"] = mod + "\n"
			work += "use ./" + dir + "\n"
		}
	}
	mod := "module " + root + "\nedition preview\n"
	if g.work {
		for _, p := range pkgs {
			mod += "\nrequire " + p.path + " v1.0.0"
		}
		files["xo.work"] = work
	}
	files["xo.mod"] = mod + "\n"

	m := &modPkg{id: n, mul: 131, sees: append([]*modPkg(nil), pkgs...)}
	g.pkg = m
	g.begin()
	g.end("fn mix(h: Int, x: Int) -> Int { h.wrapping_mul(131).wrapping_add(x) }\n")
	steps := 0
	f := &modFrame{o: map[string]*modObj{}, h: 1, steps: &steps}
	g.begin()
	var body []modStmt
	var vs []modVar
	for range 3 {
		v := modVar{g.name("v"), g.typ(1, nil)}
		text, val := g.value(v.typ, vs)
		body = append(body, modStmt{[]string{"var " + v.name + ": " + g.text(v.typ) + " = " + text}, func(f *modFrame) { f.o[v.name] = val(f) }})
		vs = append(vs, v)
	}
	g.calls = 5
	body = append(body, g.block(vs, 7, 2)...)
	var out strings.Builder
	lines := modText(body)
	for _, v := range vs {
		lines = append(lines, fmt.Sprintf(`  os.stdio.println("%s ${%s} ${%s}")`, v.name, g.sum(v.typ, v.name), g.tag(v.typ, v.name)))
	}
	g.end("// seed " + fmt.Sprint(seed) + "\nfn main(os: Os) {\n  var h = 1\n" + strings.Join(lines, "\n") + "\n  os.stdio.println(\"h ${h}\")\n}\n")
	modRun(body, f)
	for _, v := range vs {
		fmt.Fprintf(&out, "%s %d %s\n", v.name, f.o[v.name].sum(), f.o[v.name].tag())
	}
	fmt.Fprintf(&out, "h %d\n", f.h)
	g.files(m, "", []string{"main.xo"}, files)
	return files, out.String(), out.Len() < 20000
}
