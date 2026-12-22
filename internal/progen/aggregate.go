package progen

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// Aggregate writes a program of seed over random value types, and the
// output it must print. The types are structs of 1 to about 30 words that
// nest each other, enums with payloads, options, lists of all of them and
// a generic struct; the code copies, compares, updates in place and passes
// them (by value and as var parameters, through methods, generic functions
// and interface values), under loops, matches, early returns and deferred
// blocks.
//
// Each construct is built as text and as a Go function that does the same
// to a model of the values, where every read is a deep copy: want is what
// value semantics (core 2.2, 3.4, 5.2) say, from no backend. One backend is
// so enough to find a miscompile, also one that all backends share.
//
// files is the program's module: main.xo and xo.mod, and for half of the
// seeds a second package, lib/lib.xo, that holds the generic code.
func Aggregate(seed int64) (files map[string]string, want string) {
	r := rand.New(rand.NewSource(seed ^ 0x2545f4914f6cdd1d))
	for {
		g := &agg{r: r, seed: seed, wide: seed >= AggregateWide}
		if f, w, ok := g.program(); ok {
			return f, w
		}
	}
}

// aggMaxSteps bounds the statements a program runs, aggMaxOut its output;
// a program past either is dropped for the next one of the seed.
const (
	aggMaxSteps = 20000
	aggMaxOut   = 64 << 10
)

type aggKind int

const (
	aggInt aggKind = iota
	aggStr
	aggFloat
	aggList
	aggOpt
	aggEnum
	aggStruct
	aggBox
	aggMap   // Map[Int, elem]
	aggTuple // a local only; its fields are "0", "1"
)

type aggField struct {
	name string
	t    *aggType
}

type aggVariant struct {
	name   string
	fields []aggField
}

// aggType is a type; rank orders the structs (a struct holds and calls only
// those of a lower rank, so types and calls end).
type aggType struct {
	kind     aggKind
	name     string // as main.xo spells it
	show     string // as Debug prints it
	rank     int
	elem     *aggType
	fields   []aggField
	variants []aggVariant
	bump     func(*aggRun, *any, int64) // the struct's var method
}

// The model's values: int64, string, float64, []any (a list), *aggSome or
// nil (an option), *aggRec (a struct) and *aggCase (an enum).
type (
	aggSome struct{ v any }
	aggRec  struct{ f []any }
	aggCase struct {
		v int
		f []any
	}
)

func aggClone(v any) any {
	all := func(xs []any) []any {
		out := make([]any, len(xs))
		for i, x := range xs {
			out[i] = aggClone(x)
		}
		return out
	}
	switch v := v.(type) {
	case []any:
		return all(v)
	case *aggSome:
		return &aggSome{aggClone(v.v)}
	case *aggRec:
		return &aggRec{all(v.f)}
	case *aggCase:
		return &aggCase{v.v, all(v.f)}
	case *aggDict:
		return &aggDict{append([]int64(nil), v.keys...), all(v.vals)}
	}
	return v
}

// aggDebug is `${v:?}`.
func aggDebug(t *aggType, v any) string {
	fields := func(fs []aggField, vs []any) string {
		parts := make([]string, len(fs))
		for i, f := range fs {
			parts[i] = f.name + ": " + aggDebug(f.t, vs[i])
		}
		return strings.Join(parts, ", ")
	}
	switch t.kind {
	case aggInt:
		return strconv.FormatInt(v.(int64), 10)
	case aggStr:
		return `"` + v.(string) + `"`
	case aggFloat:
		return strconv.FormatFloat(v.(float64), 'f', -1, 64)
	case aggList:
		parts := []string{}
		for _, x := range v.([]any) {
			parts = append(parts, aggDebug(t.elem, x))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case aggOpt:
		if v == nil {
			return "None"
		}
		return "Some(" + aggDebug(t.elem, v.(*aggSome).v) + ")"
	case aggEnum:
		c := v.(*aggCase)
		vr := t.variants[c.v]
		if len(vr.fields) == 0 {
			return vr.name
		}
		return vr.name + "(" + fields(vr.fields, c.f) + ")"
	}
	if t.kind == aggMap || t.kind == aggTuple {
		return aggDebugWide(t, v)
	}
	return t.show + "{" + fields(t.fields, v.(*aggRec).f) + "}"
}

// aggRun is one run of the model; aggFrame a call's variables.
type aggRun struct {
	steps int
	out   strings.Builder
}

type aggTooLong struct{}

func (m *aggRun) step() {
	if m.steps++; m.steps > aggMaxSteps || m.out.Len() > aggMaxOut {
		panic(aggTooLong{})
	}
}

type aggFrame struct {
	m    *aggRun
	vars map[string]*any
	ret  any
}

func (f *aggFrame) set(name string, v any) { f.vars[name] = &v }

// aggCtl is how a statement ends.
type aggCtl int

const (
	aggNext aggCtl = iota
	aggBreak
	aggContinue
	aggReturn
)

type aggStmt struct {
	text []string
	run  func(*aggFrame) aggCtl
	// deferred: run at the end of the block instead
	deferred bool
}

// aggExpr is an expression without side effects. guard is a condition
// ("" for none) that must hold before it is evaluated: the lists it
// indexes are long enough.
type aggExpr struct {
	text  string
	t     *aggType
	guard []aggGuard
	ev    func(*aggFrame) any
}

type aggGuard struct {
	text string
	ok   func(*aggFrame) bool
}

// aggPlace is a variable or a path into one.
type aggPlace struct {
	aggExpr
	root string
	ref  func(*aggFrame) *any
}

type aggLocal struct {
	name string
	t    *aggType
	mut  bool
}

type aggFn struct {
	name   string
	params []aggLocal // mut: a var parameter
	ret    *aggType
	opt    bool // returns ret? (wide)
	fail   bool // returns ret ! Str (wide)
	body   aggBlock
}

type aggBlock struct {
	text []string
	run  func(*aggFrame) aggCtl
}

type agg struct {
	r       *rand.Rand
	seed    int64
	wide    bool // maps, closures, tuples, `?` (aggregate_wide.go)
	lib     bool
	q       string // the generic code's prefix in main.xo: "lib." or ""
	intT    *aggType
	strT    *aggType
	floatT  *aggType
	enums   []*aggType
	structs []*aggType
	boxes   []*aggType
	boxPad  int
	deferIn [4]bool // which generic bodies defer
	fns     []*aggFn

	// of the function being written
	locals []aggLocal
	rank   int // structs below it may be called
	nfn    int // functions below it may be called
	ret    *aggType
	loops  int
	inDef  bool
	names  int
	entry  bool
	opt    bool // the function returns ret? (wide)
	fail   bool // the function returns ret ! Str (wide)
	budget int
}

func (g *agg) name(p string) string {
	g.names++
	return fmt.Sprintf("%s%d", p, g.names)
}

func (g *agg) one(n int) bool { return g.r.Intn(n) == 0 }

// ---------------------------------------------------------------------------
// Types

func (g *agg) listOf(t *aggType) *aggType {
	return &aggType{kind: aggList, name: "List[" + t.name + "]", elem: t}
}

func aggSame(a, b *aggType) bool { return a.name == b.name }

func aggWords(t *aggType) int {
	switch t.kind {
	case aggStruct, aggBox, aggTuple:
		n := 0
		for _, f := range t.fields {
			n += aggWords(f.t)
		}
		return n
	case aggOpt, aggEnum, aggStr:
		return 2
	}
	return 1
}

// fieldType is a type for a field of the struct of rank n.
func (g *agg) fieldType(n int) *aggType {
	for {
		var t *aggType
		if g.wide && g.one(6) {
			return g.mapType(n)
		}
		switch k := g.r.Intn(20); {
		case k < 6:
			t = g.intT
		case k < 8:
			t = g.strT
		case k < 9:
			t = g.floatT
		case k < 12:
			t = g.listOf(g.intT)
		case k < 13:
			t = &aggType{kind: aggOpt, name: "Int?", elem: g.intT}
		case k < 15:
			t = g.enums[g.r.Intn(len(g.enums))]
		case k < 18 && n > 0:
			t = g.structs[g.r.Intn(n)]
		case n > 0:
			t = g.listOf(g.structs[g.r.Intn(n)])
		default:
			continue
		}
		if aggWords(t) <= 14 {
			return t
		}
	}
}

func (g *agg) types() {
	g.intT = &aggType{kind: aggInt, name: "Int"}
	g.strT = &aggType{kind: aggStr, name: "Str"}
	g.floatT = &aggType{kind: aggFloat, name: "Float"}
	for i := 0; i < 1+g.r.Intn(2); i++ {
		t := &aggType{kind: aggEnum, name: fmt.Sprintf("E%d", i)}
		t.variants = append(t.variants, aggVariant{name: fmt.Sprintf("Nil%d", i)})
		for v := 0; v < 1+g.r.Intn(3); v++ {
			vr := aggVariant{name: fmt.Sprintf("V%d%c", i, 'a'+v)}
			for f := 0; f < 1+g.r.Intn(3); f++ {
				ft := []*aggType{g.intT, g.strT, g.listOf(g.intT)}[g.r.Intn(3)]
				vr.fields = append(vr.fields, aggField{fmt.Sprintf("p%d", f), ft})
			}
			t.variants = append(t.variants, vr)
		}
		g.enums = append(g.enums, t)
	}
	for i := 0; i < 2+g.r.Intn(3); i++ {
		t := &aggType{kind: aggStruct, name: fmt.Sprintf("S%d", i), rank: i}
		t.show = t.name
		// a is always an Int: results carry acc in it
		t.fields = []aggField{{"a", g.intT}}
		for f := 0; f < g.r.Intn(8); f++ {
			t.fields = append(t.fields, aggField{fmt.Sprintf("f%d", f), g.fieldType(i)})
		}
		g.r.Shuffle(len(t.fields), func(a, b int) { t.fields[a], t.fields[b] = t.fields[b], t.fields[a] })
		g.structs = append(g.structs, t)
	}
	g.boxPad = g.r.Intn(6)
	for _, e := range []*aggType{g.intT, g.strT, g.structs[g.r.Intn(len(g.structs))]} {
		t := &aggType{kind: aggBox, name: g.q + "Box[" + e.name + "]", show: "Box", elem: e, rank: e.rank}
		t.fields = []aggField{{"n", g.intT}, {"v", e}, {"xs", g.listOf(e)}}
		for p := 0; p < g.boxPad; p++ {
			t.fields = append(t.fields, aggField{fmt.Sprintf("p%d", p), g.intT})
		}
		g.boxes = append(g.boxes, t)
	}
}

// ---------------------------------------------------------------------------
// Expressions

func aggLit(t *aggType, text string, v any) aggExpr {
	return aggExpr{text: text, t: t, ev: func(*aggFrame) any { return aggClone(v) }}
}

// place is a random path from a local to a type that ok accepts.
func (g *agg) place(mut bool, ok func(*aggType) bool) (aggPlace, bool) {
	for try := 0; try < 30; try++ {
		if len(g.locals) == 0 {
			break
		}
		l := g.locals[g.r.Intn(len(g.locals))]
		if mut && !l.mut {
			continue
		}
		p := aggPlace{root: l.name}
		p.text, p.t = l.name, l.t
		name := l.name
		p.ref = func(f *aggFrame) *any { return f.vars[name] }
		for {
			deeper := p.t.kind == aggStruct || p.t.kind == aggBox || p.t.kind == aggList || p.t.kind == aggTuple
			if ok(p.t) && (!deeper || g.one(2)) {
				ref := p.ref
				p.ev = func(f *aggFrame) any { return aggClone(*ref(f)) }
				return p, true
			}
			if !deeper {
				break
			}
			up := p.ref
			if p.t.kind == aggList {
				i := g.r.Intn(2)
				p.guard = append(p.guard[:len(p.guard):len(p.guard)], aggGuard{
					fmt.Sprintf("%s.len() > %d", p.text, i),
					func(f *aggFrame) bool { return len((*up(f)).([]any)) > i },
				})
				p.text = fmt.Sprintf("%s[%d]", p.text, i)
				p.ref = func(f *aggFrame) *any { return &(*up(f)).([]any)[i] }
				p.t = p.t.elem
				continue
			}
			i := g.r.Intn(len(p.t.fields))
			p.text += "." + p.t.fields[i].name
			p.ref = func(f *aggFrame) *any { return &(*up(f)).(*aggRec).f[i] }
			p.t = p.t.fields[i].t
		}
	}
	return aggPlace{}, false
}

func aggIs(t *aggType) func(*aggType) bool {
	return func(u *aggType) bool { return aggSame(t, u) }
}

func aggFold(h, v int64) int64 { return h*31 + v }

// measureText is an Int that depends on all of the value text of type t;
// aggMeasure is its value.
func (g *agg) measureText(t *aggType, text string) string {
	switch t.kind {
	case aggInt:
		return text
	case aggStr:
		return text + ".len()"
	case aggFloat:
		return "Int(" + text + ".trunc())"
	case aggOpt:
		return "(" + text + " ?? 7)"
	case aggEnum:
		return "weigh_" + strings.ToLower(t.name) + "(" + text + ")"
	case aggList:
		if t.elem.kind == aggInt {
			return "fold(" + text + ")"
		}
		if t.elem.kind == aggStr {
			return text + ".len()"
		}
		return "fold_" + strings.ToLower(t.elem.name) + "(" + text + ")"
	case aggMap:
		return text + ".len()"
	case aggTuple:
		return "(" + g.measureText(t.fields[0].t, text+".0") + ").wrapping_mul(31).wrapping_add(" +
			g.measureText(t.fields[1].t, text+".1") + ")"
	case aggBox:
		return g.measureText(g.intT, text+".n") + ".wrapping_mul(31).wrapping_add(" +
			g.measureText(t.elem, text+".v") + ").wrapping_mul(31).wrapping_add(" +
			g.measureText(t.fields[2].t, text+".xs") + ")"
	}
	return text + ".total()"
}

func aggMeasure(t *aggType, v any) int64 {
	switch t.kind {
	case aggInt:
		return v.(int64)
	case aggStr:
		return int64(len(v.(string)))
	case aggFloat:
		return int64(v.(float64))
	case aggOpt:
		if v == nil {
			return 7
		}
		return v.(*aggSome).v.(int64)
	case aggEnum:
		c := v.(*aggCase)
		h := int64(c.v)
		for i, f := range t.variants[c.v].fields {
			h = aggFold(h, aggMeasure(f.t, c.f[i]))
		}
		return h
	case aggList:
		if t.elem.kind == aggStr {
			return int64(len(v.([]any)))
		}
		h := int64(0)
		for _, x := range v.([]any) {
			h = aggFold(h, aggMeasure(t.elem, x))
		}
		return h
	case aggMap:
		return int64(len(v.(*aggDict).keys))
	case aggTuple:
		f := v.(*aggRec).f
		return aggFold(aggMeasure(t.fields[0].t, f[0]), aggMeasure(t.fields[1].t, f[1]))
	case aggBox:
		f := v.(*aggRec).f
		return aggFold(aggFold(f[0].(int64), aggMeasure(t.elem, f[1])), aggMeasure(t.fields[2].t, f[2]))
	}
	h := int64(0)
	for i, f := range t.fields {
		h = aggFold(h, aggMeasure(f.t, v.(*aggRec).f[i]))
	}
	return h
}

// measurable is whether t's measure may be called here (a struct's method
// calls only those of lower ranks).
func (g *agg) measurable(t *aggType) bool {
	switch t.kind {
	case aggStruct, aggBox:
		return t.rank < g.rank
	case aggList:
		return g.measurable(t.elem)
	case aggTuple:
		return g.measurable(t.fields[0].t) && g.measurable(t.fields[1].t)
	}
	return true
}

// expr is a value of type t; d bounds its depth.
func (g *agg) expr(t *aggType, d int) aggExpr {
	if g.r.Intn(3) > 0 || d <= 0 {
		if p, ok := g.place(false, aggIs(t)); ok {
			return p.aggExpr
		}
	}
	switch t.kind {
	case aggInt:
		return g.intExpr(d)
	case aggStr:
		if p, ok := g.place(false, aggIs(t)); ok && g.one(2) {
			ev := p.ev
			return aggExpr{p.text + ` + "x"`, t, p.guard, func(f *aggFrame) any { return ev(f).(string) + "x" }}
		}
		s := fmt.Sprintf("s%d", g.r.Intn(90))
		return aggLit(t, `"`+s+`"`, s)
	case aggFloat:
		n := g.r.Intn(40)
		return aggLit(t, fmt.Sprintf("%d.5", n), float64(n)+0.5)
	case aggOpt:
		if g.one(3) {
			return aggLit(t, "None", nil)
		}
		e := g.expr(t.elem, d-1)
		return aggExpr{"Some(" + e.text + ")", t, e.guard, func(f *aggFrame) any { return &aggSome{e.ev(f)} }}
	case aggList:
		n := g.r.Intn(3)
		if d <= 0 {
			n = 0
		}
		es := make([]aggExpr, n)
		for i := range es {
			es[i] = g.expr(t.elem, d-1)
		}
		text, guard, ev := aggJoin(es, nil)
		return aggExpr{"[" + text + "]", t, guard, func(f *aggFrame) any { return ev(f) }}
	case aggEnum:
		v := g.r.Intn(len(t.variants))
		vr := t.variants[v]
		if len(vr.fields) == 0 {
			return aggLit(t, t.name+"."+vr.name, &aggCase{v: v})
		}
		text, guard, ev := g.fieldExprs(vr.fields, d)
		return aggExpr{t.name + "." + vr.name + "(" + text + ")", t, guard,
			func(f *aggFrame) any { return &aggCase{v, ev(f)} }}
	}
	if t.kind == aggMap {
		return g.mapExpr(t, d)
	}
	if t.kind == aggTuple {
		a, b := g.expr(t.fields[0].t, d-1), g.expr(t.fields[1].t, d-1)
		text, guard, ev := aggJoin([]aggExpr{a, b}, nil)
		return aggExpr{"(" + text + ")", t, guard, func(f *aggFrame) any { return &aggRec{ev(f)} }}
	}
	// a struct: a literal, or another with a field changed
	if p, ok := g.place(false, aggIs(t)); ok && g.one(2) {
		i := g.r.Intn(len(t.fields))
		e := g.expr(t.fields[i].t, d-1)
		return aggExpr{fmt.Sprintf("%s with {%s: %s}", p.text, t.fields[i].name, e.text), t,
			append(p.guard[:len(p.guard):len(p.guard)], e.guard...),
			func(f *aggFrame) any {
				v := p.ev(f).(*aggRec)
				v.f[i] = e.ev(f)
				return v
			}}
	}
	text, guard, ev := g.fieldExprs(t.fields, d)
	name := t.name
	if t.kind == aggBox {
		name = g.q + "Box"
	}
	return aggExpr{name + "{" + text + "}", t, guard, func(f *aggFrame) any { return &aggRec{ev(f)} }}
}

func (g *agg) fieldExprs(fs []aggField, d int) (string, []aggGuard, func(*aggFrame) []any) {
	es := make([]aggExpr, len(fs))
	names := make([]string, len(fs))
	for i, f := range fs {
		es[i], names[i] = g.expr(f.t, d-1), f.name
	}
	return aggJoin(es, names)
}

func aggJoin(es []aggExpr, names []string) (string, []aggGuard, func(*aggFrame) []any) {
	var parts []string
	var guard []aggGuard
	for i, e := range es {
		if names != nil {
			parts = append(parts, names[i]+": "+e.text)
		} else {
			parts = append(parts, e.text)
		}
		guard = append(guard, e.guard...)
	}
	return strings.Join(parts, ", "), guard, func(f *aggFrame) []any {
		out := make([]any, len(es))
		for i, e := range es {
			out[i] = e.ev(f)
		}
		return out
	}
}

func (g *agg) intExpr(d int) aggExpr {
	if d > 0 && g.one(2) {
		if p, ok := g.place(false, g.measurable); ok {
			ev, t := p.ev, p.t
			return aggExpr{g.measureText(t, p.text), g.intT, p.guard, func(f *aggFrame) any { return aggMeasure(t, ev(f)) }}
		}
	}
	if d > 0 && g.one(2) {
		a, b := g.expr(g.intT, 0), g.expr(g.intT, 0)
		op := []string{"wrapping_add", "wrapping_mul", "wrapping_sub"}[g.r.Intn(3)]
		return aggExpr{"(" + a.text + ")." + op + "(" + b.text + ")", g.intT,
			append(a.guard[:len(a.guard):len(a.guard)], b.guard...),
			func(f *aggFrame) any {
				x, y := a.ev(f).(int64), b.ev(f).(int64)
				switch op {
				case "wrapping_add":
					return x + y
				case "wrapping_mul":
					return x * y
				}
				return x - y
			}}
	}
	n := int64(g.r.Intn(100))
	return aggLit(g.intT, strconv.FormatInt(n, 10), n)
}

// cond is a Bool: its text, guards and value.
func (g *agg) cond() (string, []aggGuard, func(*aggFrame) bool) {
	if g.one(4) {
		if a, ok := g.place(false, func(t *aggType) bool { return t.kind != aggInt && !aggHasMap(t) }); ok {
			if b, ok := g.place(false, aggIs(a.t)); ok && a.text != b.text {
				t := a.t
				return a.text + " == " + b.text, append(a.guard[:len(a.guard):len(a.guard)], b.guard...),
					func(f *aggFrame) bool { return aggDebug(t, a.ev(f)) == aggDebug(t, b.ev(f)) }
			}
		}
	}
	e := g.expr(g.intT, 1)
	k := int64(g.r.Intn(3))
	return fmt.Sprintf("((%s) & 3) > %d", e.text, k), e.guard, func(f *aggFrame) bool { return e.ev(f).(int64)&3 > k }
}

// ---------------------------------------------------------------------------
// Statements

func aggIndent(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = "  " + l
	}
	return out
}

func aggWrap(head string, body []string, tail string) []string {
	return append(append([]string{head}, aggIndent(body)...), tail)
}

// guarded runs s only when gs hold.
func aggGuarded(gs []aggGuard, s aggStmt) aggStmt {
	if len(gs) == 0 {
		return s
	}
	var parts []string
	seen := map[string]bool{}
	for _, x := range gs {
		if !seen[x.text] {
			seen[x.text] = true
			parts = append(parts, x.text)
		}
	}
	run := s.run
	return aggStmt{text: aggWrap("if "+strings.Join(parts, " && ")+" {", s.text, "}"), run: func(f *aggFrame) aggCtl {
		for _, x := range gs {
			if !x.ok(f) {
				return aggNext
			}
		}
		return run(f)
	}}
}

func aggDo(text string, gs []aggGuard, do func(*aggFrame)) aggStmt {
	return aggGuarded(gs, aggStmt{text: []string{text}, run: func(f *aggFrame) aggCtl { do(f); return aggNext }})
}

func aggGuards(gs ...[]aggGuard) []aggGuard {
	var out []aggGuard
	for _, x := range gs {
		out = append(out, x...)
	}
	return out
}

// accumulate folds the value of e into acc.
func (g *agg) accumulate(t *aggType, text string, gs []aggGuard, ev func(*aggFrame) any) aggStmt {
	return aggDo("acc = acc.wrapping_mul(31).wrapping_add("+g.measureText(t, text)+")", gs, func(f *aggFrame) {
		acc := f.vars["acc"]
		*acc = aggFold((*acc).(int64), aggMeasure(t, ev(f)))
	})
}

// block is n random statements in a scope of their own; each local it
// declares is folded into acc at its end (an unused one is XO0110). pre
// are statements before them; the caller has added their locals.
func (g *agg) block(n int, more ...aggStmt) aggBlock {
	mark := len(g.locals)
	var ss []aggStmt
	for i := 0; i < n && g.budget > 0; i++ {
		g.budget--
		ss = append(ss, g.stmt()...)
	}
	for _, l := range g.locals[mark:] {
		if g.measurable(l.t) {
			name := l.name
			if l.mut {
				ss = append(ss, aggKeep(name))
			}
			ss = append(ss, g.accumulate(l.t, name, nil, func(f *aggFrame) any { return *f.vars[name] }))
		}
	}
	ss = append(ss, more...)
	g.locals = g.locals[:mark]
	return aggSeq(ss)
}

// aggKeep passes the variable to a function that does nothing, which counts
// as storing it: a changed copy of a list's element, or a variable changed
// after it was stored in a list, is XO0520 otherwise.
func aggKeep(name string) aggStmt {
	return aggDo("keep("+name+")", nil, func(*aggFrame) {})
}

func aggSeq(ss []aggStmt) aggBlock {
	var text []string
	for _, s := range ss {
		text = append(text, s.text...)
	}
	return aggBlock{text, func(f *aggFrame) aggCtl {
		var defers []aggStmt
		ctl := aggNext
		for _, s := range ss {
			f.m.step()
			if s.deferred {
				defers = append(defers, s)
			} else if ctl = s.run(f); ctl != aggNext {
				break
			}
		}
		for i := len(defers) - 1; i >= 0; i-- {
			defers[i].run(f)
		}
		return ctl
	}}
}

// isVar is whether text is a whole local. One stored into a list as it is
// and changed later is XO0520, so those statements take another value.
func (g *agg) isVar(text string) bool {
	for _, l := range g.locals {
		if l.name == text {
			return true
		}
	}
	return false
}

func (g *agg) callable(t *aggType) bool { return t.kind == aggStruct && t.rank < g.rank }

// stmt is one random statement, or a few that belong together.
func (g *agg) stmt() []aggStmt {
	for {
		if g.wide && g.one(3) {
			if s, ok := g.wideStmt(g.r.Intn(16)); ok {
				return s
			}
			continue
		}
		if s, ok := g.tryStmt(g.r.Intn(28)); ok {
			return s
		}
	}
}

func (g *agg) tryStmt(k int) ([]aggStmt, bool) {
	some := func(s aggStmt) ([]aggStmt, bool) { return []aggStmt{s}, true }
	anyT := func(*aggType) bool { return true }
	nested := g.budget > 0
	switch {
	case k < 6: // assign to a place
		p, ok := g.place(true, anyT)
		if !ok {
			return nil, false
		}
		e := g.expr(p.t, 2)
		if strings.HasSuffix(p.text, "]") && g.isVar(e.text) {
			return nil, false
		}
		return some(aggDo(p.text+" = "+e.text, aggGuards(p.guard, e.guard), func(f *aggFrame) {
			v := e.ev(f)
			*p.ref(f) = v
		}))
	case k < 8: // push
		p, ok := g.place(true, func(t *aggType) bool { return t.kind == aggList })
		if !ok {
			return nil, false
		}
		e := g.expr(p.t.elem, 2)
		if g.isVar(e.text) {
			return nil, false
		}
		return some(aggDo(p.text+".push("+e.text+")", aggGuards(p.guard, e.guard), func(f *aggFrame) {
			v := e.ev(f)
			ref := p.ref(f)
			*ref = append((*ref).([]any), v)
		}))
	case k < 10: // a new variable, a copy of a struct mostly
		if g.inDef {
			return nil, false
		}
		p, ok := g.place(false, func(t *aggType) bool { return (t.kind == aggStruct || g.one(4)) && g.measurable(t) })
		if !ok {
			return nil, false
		}
		e := p.aggExpr
		if len(e.guard) > 0 {
			return nil, false
		}
		l := aggLocal{g.name("v"), p.t, g.r.Intn(3) > 0}
		kw := "let"
		if l.mut {
			kw = "var"
		}
		s := aggDo(kw+" "+l.name+" = "+e.text, nil, func(f *aggFrame) { f.set(l.name, e.ev(f)) })
		g.locals = append(g.locals, l)
		return some(s)
	case k < 13: // the var method, on the struct or through a generic function
		p, ok := g.place(true, g.callable)
		if !ok {
			return nil, false
		}
		e := g.expr(g.intT, 1)
		t := p.t
		if g.one(3) {
			def := g.deferIn[0]
			return some(aggDo(fmt.Sprintf("acc = acc.wrapping_mul(31).wrapping_add(%sdrive(%s, %s))", g.q, p.text, e.text),
				aggGuards(p.guard, e.guard), func(f *aggFrame) {
					n := e.ev(f).(int64)
					ref := p.ref(f)
					t.bump(f.m, ref, n)
					v := aggMeasure(t, *ref)
					if def {
						t.bump(f.m, ref, 5)
					}
					acc := f.vars["acc"]
					*acc = aggFold((*acc).(int64), v)
				}))
		}
		return some(aggDo(fmt.Sprintf("%s.bump(%s)", p.text, e.text), aggGuards(p.guard, e.guard), func(f *aggFrame) {
			n := e.ev(f).(int64)
			t.bump(f.m, p.ref(f), n)
		}))
	case k < 14: // through an interface value, a copy
		p, ok := g.place(false, g.callable)
		if !ok {
			return nil, false
		}
		n, t, iv := int64(g.r.Intn(50)), p.t, g.name("iv")
		return some(aggGuarded(p.guard, aggStmt{text: aggWrap("if true {", []string{
			"let " + iv + "c = " + p.text,
			"var " + iv + ": " + g.q + "Agg = " + iv + "c",
			fmt.Sprintf("%s.bump(%d)", iv, n),
			fmt.Sprintf("acc = acc.wrapping_mul(31).wrapping_add(%s.total())", iv),
		}, "}"), run: func(f *aggFrame) aggCtl {
			v := p.ev(f)
			t.bump(f.m, &v, n)
			acc := f.vars["acc"]
			*acc = aggFold((*acc).(int64), aggMeasure(t, v))
			return aggNext
		}}))
	case k < 16: // the generic struct's var method
		p, ok := g.place(true, func(t *aggType) bool { return t.kind == aggBox })
		if !ok {
			return nil, false
		}
		e := g.expr(p.t.elem, 2)
		return some(aggDo(p.text+".put("+e.text+")", aggGuards(p.guard, e.guard), func(f *aggFrame) {
			v := e.ev(f)
			b := (*p.ref(f)).(*aggRec)
			b.f[2] = append(b.f[2].([]any), aggClone(b.f[1]))
			b.f[1] = v
			b.f[0] = b.f[0].(int64) + 1
		}))
	case k < 17: // swap two places of different variables
		p, ok := g.place(true, func(t *aggType) bool { return t.kind != aggInt })
		if !ok {
			return nil, false
		}
		o, ok := g.place(true, aggIs(p.t))
		if !ok || o.root == p.root {
			return nil, false
		}
		return some(aggDo(fmt.Sprintf("%sswap(%s, %s)", g.q, p.text, o.text), aggGuards(p.guard, o.guard), func(f *aggFrame) {
			a, b := p.ref(f), o.ref(f)
			*a, *b = *b, *a
		}))
	case k < 20: // a call of an earlier function
		return g.call()
	case k < 22: // a loop
		if !nested || g.inDef || g.loops >= 2 {
			return nil, false
		}
		g.loops++
		defer func() { g.loops-- }()
		if g.one(3) {
			p, ok := g.place(false, func(t *aggType) bool { return t.kind == aggList && g.measurable(t.elem) })
			if !ok {
				return nil, false
			}
			x := g.name("x")
			mark := len(g.locals)
			g.locals = append(g.locals, aggLocal{x, p.t.elem, false})
			t := p.t.elem
			b := g.block(1+g.r.Intn(3), g.accumulate(t, x, nil, func(f *aggFrame) any { return *f.vars[x] }))
			g.locals = g.locals[:mark]
			return some(aggGuarded(p.guard, aggStmt{text: aggWrap("for "+x+" in "+p.text+" {", b.text, "}"), run: func(f *aggFrame) aggCtl {
				for _, v := range p.ev(f).([]any) {
					f.set(x, v)
					if c := b.run(f); c == aggBreak {
						break
					} else if c == aggReturn {
						return c
					}
				}
				return aggNext
			}}))
		}
		n := g.r.Intn(4)
		b := g.block(1 + g.r.Intn(3))
		if len(b.text) == 0 {
			return nil, false
		}
		return some(aggStmt{text: aggWrap(fmt.Sprintf("for _ in 0..%d {", n), b.text, "}"), run: func(f *aggFrame) aggCtl {
			for i := 0; i < n; i++ {
				if c := b.run(f); c == aggBreak {
					break
				} else if c == aggReturn {
					return c
				}
			}
			return aggNext
		}})
	case k < 24: // if
		if !nested {
			return nil, false
		}
		text, gs, ok := g.cond()
		a, b := g.block(1+g.r.Intn(2)), g.block(1+g.r.Intn(2))
		if len(a.text) == 0 || len(b.text) == 0 {
			return nil, false
		}
		lines := append(aggWrap("if "+text+" {", a.text, "} else {"), append(aggIndent(b.text), "}")...)
		return some(aggGuarded(gs, aggStmt{text: lines, run: func(f *aggFrame) aggCtl {
			if ok(f) {
				return a.run(f)
			}
			return b.run(f)
		}}))
	case k < 25: // match, whose arms may change the value matched
		p, ok := g.place(false, func(t *aggType) bool { return t.kind == aggEnum })
		if !ok || !nested {
			return nil, false
		}
		lines := []string{"match " + p.text + " {"}
		var arms []aggBlock
		var binds [][]string
		for _, vr := range p.t.variants {
			mark := len(g.locals)
			var names []string
			var uses []aggStmt
			for _, vf := range vr.fields {
				n := g.name("m")
				names = append(names, n)
				g.locals = append(g.locals, aggLocal{n, vf.t, false})
				uses = append(uses, g.accumulate(vf.t, n, nil, func(f *aggFrame) any { return *f.vars[n] }))
			}
			if len(uses) == 0 {
				uses = []aggStmt{aggDo("acc = acc.wrapping_add(1)", nil, func(f *aggFrame) {
					acc := f.vars["acc"]
					*acc = (*acc).(int64) + 1
				})}
			}
			b := g.block(1+g.r.Intn(2), uses...)
			g.locals = g.locals[:mark]
			head := vr.name
			if len(names) > 0 {
				head += "(" + strings.Join(names, ", ") + ")"
			}
			lines = append(lines, aggIndent(aggWrap(head+" => {", b.text, "}"))...)
			arms, binds = append(arms, b), append(binds, names)
		}
		lines = append(lines, "}")
		return some(aggGuarded(p.guard, aggStmt{text: lines, run: func(f *aggFrame) aggCtl {
			c := p.ev(f).(*aggCase)
			for i, n := range binds[c.v] {
				f.set(n, c.f[i])
			}
			return arms[c.v].run(f)
		}}))
	case k < 26: // defer
		if g.inDef || !nested {
			return nil, false
		}
		g.inDef = true
		loops := g.loops
		g.loops = 0
		b := g.block(1)
		g.inDef, g.loops = false, loops
		if len(b.text) == 0 {
			return nil, false
		}
		return some(aggStmt{text: aggWrap("defer {", b.text, "}"), run: b.run, deferred: true})
	case k < 27: // leave early
		if g.inDef || (g.loops == 0 && g.ret == nil) {
			return nil, false
		}
		text, gs, ok := g.cond()
		s := aggStmt{}
		switch {
		case g.ret != nil && (g.loops == 0 || g.one(2)):
			e := g.wrapOpt(g.result())
			gs = aggGuards(gs, e.guard)
			s = aggStmt{text: []string{"return " + e.text}, run: func(f *aggFrame) aggCtl {
				f.ret = e.ev(f)
				return aggReturn
			}}
		case g.one(2):
			s = aggStmt{text: []string{"break"}, run: func(*aggFrame) aggCtl { return aggBreak }}
		default:
			s = aggStmt{text: []string{"continue"}, run: func(*aggFrame) aggCtl { return aggContinue }}
		}
		return some(aggGuarded(gs, aggStmt{text: aggWrap("if "+text+" {", s.text, "}"), run: func(f *aggFrame) aggCtl {
			if ok(f) {
				return s.run(f)
			}
			return aggNext
		}}))
	default: // print
		if !g.entry {
			return nil, false
		}
		p, ok := g.place(false, anyT)
		if !ok {
			return nil, false
		}
		return some(g.print(p))
	}
}

func (g *agg) print(p aggPlace) aggStmt {
	tag := g.name("p")
	return aggDo(fmt.Sprintf("os.stdio.println(\"%s ${%s:?}\")", tag, p.text), p.guard, func(f *aggFrame) {
		fmt.Fprintf(&f.m.out, "%s %s\n", tag, aggDebug(p.t, p.ev(f)))
	})
}

// call calls an earlier function: var parameters take places of different
// variables, a value parameter any value, a part of a var one included.
func (g *agg) call() ([]aggStmt, bool) {
	if g.nfn == 0 {
		return nil, false
	}
	fn := g.fns[g.r.Intn(g.nfn)]
	var texts []string
	var gs []aggGuard
	args := make([]func(*aggFrame) *any, len(fn.params))
	roots := map[string]bool{}
	for i, p := range fn.params {
		if p.mut {
			a, ok := g.place(true, aggIs(p.t))
			if !ok || roots[a.root] {
				return nil, false
			}
			roots[a.root] = true
			texts, gs, args[i] = append(texts, a.text), append(gs, a.guard...), a.ref
			continue
		}
		e := g.expr(p.t, 2)
		texts, gs = append(texts, e.text), append(gs, e.guard...)
		args[i] = func(f *aggFrame) *any { v := e.ev(f); return &v }
	}
	run := func(f *aggFrame) any {
		in := &aggFrame{m: f.m, vars: map[string]*any{}}
		// the values first: a var argument is a reference
		for i, p := range fn.params {
			in.vars[p.name] = args[i](f)
		}
		in.set("acc", int64(0))
		fn.body.run(in)
		return in.ret
	}
	text := fn.name + "(" + strings.Join(texts, ", ") + ")"
	if fn.fail {
		return g.failCall(fn, text, gs, roots, run)
	}
	if fn.opt {
		return g.optCall(fn, text, gs, roots, run)
	}
	if fn.ret.kind == aggInt {
		return []aggStmt{aggDo("acc = acc.wrapping_mul(31).wrapping_add("+text+")", gs, func(f *aggFrame) {
			v := run(f).(int64)
			acc := f.vars["acc"]
			*acc = aggFold((*acc).(int64), v)
		})}, true
	}
	p, ok := g.place(true, aggIs(fn.ret))
	if !ok || roots[p.root] {
		return nil, false
	}
	return []aggStmt{aggDo(p.text+" = "+text, aggGuards(gs, p.guard), func(f *aggFrame) {
		v := run(f)
		*p.ref(f) = v
	})}, true
}

// result is the value a function returns: acc, or a struct that holds it.
func (g *agg) result() aggExpr {
	acc := aggExpr{text: "acc", t: g.intT, ev: func(f *aggFrame) any { return *f.vars["acc"] }}
	if g.ret.kind == aggInt {
		return acc
	}
	p, ok := g.place(false, aggIs(g.ret))
	if !ok {
		// the first parameter has the result's type
		p.text = "q0"
		p.ev = func(f *aggFrame) any { return aggClone(*f.vars["q0"]) }
	}
	at := 0
	for i, f := range g.ret.fields {
		if f.name == "a" {
			at = i
		}
	}
	return aggExpr{p.text + " with {a: acc}", g.ret, p.guard, func(f *aggFrame) any {
		v := p.ev(f).(*aggRec)
		v.f[at] = *f.vars["acc"]
		return v
	}}
}

// ---------------------------------------------------------------------------
// Declarations

// body starts a function whose parameters are ps.
func (g *agg) body(ps []aggLocal, ret *aggType, rank, nfn, n int, last ...aggStmt) aggBlock {
	g.locals = append([]aggLocal(nil), ps...)
	g.ret, g.rank, g.nfn, g.loops, g.inDef, g.budget = ret, rank, nfn, 0, false, 3*n
	if ret != nil {
		var e aggExpr
		for e = g.result(); len(e.guard) > 0; {
			e = g.result()
		}
		e = g.wrapOpt(e)
		last = []aggStmt{{text: []string{e.text}, run: func(f *aggFrame) aggCtl {
			f.ret = e.ev(f)
			return aggReturn
		}}}
	}
	return g.block(n, last...)
}

func (g *agg) decl(b *strings.Builder, head string, body []string) {
	b.WriteString(strings.Join(aggWrap(head+" {", body, "}"), "\n") + "\n\n")
}

func (g *agg) program() (files map[string]string, want string, ok bool) {
	defer func() {
		if x := recover(); x != nil {
			if _, long := x.(aggTooLong); !long {
				panic(x)
			}
			files, want, ok = nil, "", false
		}
	}()
	if g.lib = g.one(2); g.lib {
		g.q = "lib."
	}
	for i := range g.deferIn {
		g.deferIn[i] = g.one(2)
	}
	g.types()
	var b strings.Builder
	fields := func(fs []aggField) string {
		var parts []string
		for _, f := range fs {
			parts = append(parts, f.name+": "+f.t.name)
		}
		return strings.Join(parts, ", ")
	}
	b.WriteString("fn fold(xs: List[Int]) -> Int {\n  var h = 0\n  for x in xs {\n    h = h.wrapping_mul(31).wrapping_add(x)\n  }\n  h\n}\n\n")
	b.WriteString("fn keep[T](_: T) {}\n\n")
	for _, t := range g.enums {
		b.WriteString("enum " + t.name + " {\n")
		weigh := []string{"match e {"}
		for i, vr := range t.variants {
			sum, names := strconv.Itoa(i), []string{}
			for _, f := range vr.fields {
				names = append(names, f.name)
				sum = "(" + sum + ").wrapping_mul(31).wrapping_add(" + g.measureText(f.t, f.name) + ")"
			}
			if len(names) == 0 {
				b.WriteString("  " + vr.name + "\n")
				weigh = append(weigh, "  "+vr.name+" => "+sum)
				continue
			}
			b.WriteString("  " + vr.name + "(" + fields(vr.fields) + ")\n")
			weigh = append(weigh, "  "+vr.name+"("+strings.Join(names, ", ")+") => "+sum)
		}
		b.WriteString("}\n\n")
		g.decl(&b, "fn weigh_"+strings.ToLower(t.name)+"(e: "+t.name+") -> Int", append(weigh, "}"))
	}
	for i, t := range g.structs {
		var lines []string
		sum := "0"
		for _, f := range t.fields {
			lines = append(lines, "pub "+f.name+": "+f.t.name)
			sum = "(" + sum + ").wrapping_mul(31).wrapping_add(" + g.measureText(f.t, "s."+f.name) + ")"
		}
		g.decl(&b, "pub struct "+t.name, lines)
		g.decl(&b, "pub fn (s: "+t.name+") total() -> Int", []string{sum})
		g.decl(&b, "fn fold_"+strings.ToLower(t.name)+"(xs: List["+t.name+"]) -> Int", []string{
			"var h = 0", "for x in xs {", "  h = h.wrapping_mul(31).wrapping_add(x.total())", "}", "h"})
		// acc ends in a field, or it would be unused
		self := []aggLocal{{"s", t, true}, {"n", g.intT, false}}
		at := 0
		for j, f := range t.fields {
			if f.name == "a" {
				at = j
			}
		}
		g.entry = false
		body := g.body(self, nil, i, 0, 1+g.r.Intn(4), aggDo("s.a = s.a.wrapping_add(acc)", nil, func(f *aggFrame) {
			a := &(*f.vars["s"]).(*aggRec).f[at]
			*a = (*a).(int64) + (*f.vars["acc"]).(int64)
		}))
		g.decl(&b, "pub fn (var s: "+t.name+") bump(n: Int)", append([]string{"var acc = n"}, body.text...))
		t.bump = func(m *aggRun, ref *any, n int64) {
			f := &aggFrame{m: m, vars: map[string]*any{"s": ref}}
			f.set("n", n)
			f.set("acc", n)
			body.run(f)
		}
	}
	for i := 0; i < 2+g.r.Intn(4); i++ {
		focus := g.structs[g.r.Intn(len(g.structs))]
		fn := &aggFn{name: fmt.Sprintf("u%d", i), ret: g.intT}
		fn.params = []aggLocal{{"q0", focus, true}}
		for p := 1; p < 1+g.r.Intn(4); p++ {
			t := focus
			if g.one(2) {
				t = []*aggType{g.intT, g.listOf(g.intT), g.structs[g.r.Intn(len(g.structs))]}[g.r.Intn(3)]
			}
			fn.params = append(fn.params, aggLocal{fmt.Sprintf("q%d", p), t, g.one(2)})
		}
		if g.one(3) {
			fn.ret = focus
		}
		g.entry = false
		g.opt = g.wide && g.one(2)
		g.fail = g.wide && !g.opt && g.one(2)
		fn.opt, fn.fail = g.opt, g.fail
		fn.body = g.body(fn.params, fn.ret, len(g.structs), i, 2+g.r.Intn(6))
		var ps []string
		for _, p := range fn.params {
			v := ""
			if p.mut {
				v = "var "
			}
			ps = append(ps, v+p.name+": "+p.t.name)
		}
		ret := fn.ret.name
		if fn.opt {
			ret += "?"
		}
		if fn.fail {
			ret += " ! Str"
		}
		g.opt, g.fail = false, false
		g.decl(&b, "fn "+fn.name+"("+strings.Join(ps, ", ")+") -> "+ret, append([]string{"var acc = 0"}, fn.body.text...))
		g.fns = append(g.fns, fn)
	}
	m := &aggRun{}
	var calls []string
	for i := 0; i < 2+g.r.Intn(3); i++ {
		// two or three variables of one type, so that they meet
		focus := g.structs[g.r.Intn(len(g.structs))]
		var ls []aggLocal
		lines := []string{"var acc = 0"}
		f := &aggFrame{m: m, vars: map[string]*any{}}
		f.set("acc", int64(0))
		g.entry = true
		g.rank = len(g.structs)
		for v := 0; v < 3+g.r.Intn(3); v++ {
			t := focus
			if v >= 2 && g.one(2) {
				t = append(append([]*aggType(nil), g.structs...), g.boxes...)[g.r.Intn(len(g.structs)+len(g.boxes))]
			}
			g.locals = nil
			e := g.expr(t, 4)
			name := fmt.Sprintf("w%d", v)
			lines = append(lines, "var "+name+" = "+e.text)
			if t.kind == aggBox {
				lines[len(lines)-1] = "var " + name + ": " + t.name + " = " + e.text
			}
			f.set(name, e.ev(f))
			ls = append(ls, aggLocal{name, t, true})
		}
		body := g.body(ls, nil, len(g.structs), len(g.fns), 6+g.r.Intn(12))
		// the values after the body's deferred blocks
		lines = append(append(append(lines, "if true {"), aggIndent(body.text)...), "}")
		body.run(f)
		for _, l := range append(ls, aggLocal{"acc", g.intT, true}) {
			lines = append(lines, fmt.Sprintf("os.stdio.println(\"e%d.%s ${%s:?}\")", i, l.name, l.name), "keep("+l.name+")")
			fmt.Fprintf(&m.out, "e%d.%s %s\n", i, l.name, aggDebug(l.t, *f.vars[l.name]))
		}
		m.step()
		g.decl(&b, fmt.Sprintf("fn e%d(os: Os)", i), lines)
		calls = append(calls, fmt.Sprintf("e%d(os)", i))
	}
	g.decl(&b, "fn main(os: Os)", calls)

	mod := fmt.Sprintf("example.com/agg%d", g.seed)
	head := fmt.Sprintf("// generated by progen.Aggregate, seed %d\n\n", g.seed)
	files = map[string]string{"xo.mod": "module " + mod + "\n"}
	if g.lib {
		files["lib/lib.xo"] = head + g.generic("pub ")
		use := "use " + mod + "/lib\n\n"
		if !strings.Contains(b.String(), g.q) {
			use = "" // an unused import is XO0110
		}
		files["main.xo"] = head + use + b.String()
	} else {
		files["main.xo"] = head + g.generic("") + b.String()
	}
	return files, m.out.String(), true
}

// generic is the generic code: the struct Box, the interface Agg that
// every struct satisfies, and functions over them.
func (g *agg) generic(pub string) string {
	var b strings.Builder
	b.WriteString(pub + "struct Box[T] {\n  pub n: Int\n  pub v: T\n  pub xs: List[T]\n")
	for p := 0; p < g.boxPad; p++ {
		fmt.Fprintf(&b, "  pub p%d: Int\n", p)
	}
	b.WriteString("}\n\n")
	b.WriteString(pub + "interface Agg {\n  fn bump(var self, n: Int)\n  fn total(self) -> Int\n}\n\n")
	put := []string{"b.xs.push(b.v)", "b.v = v", "b.n = b.n + 1"}
	if g.deferIn[1] {
		put = []string{"defer { b.n = b.n + 1 }", "b.xs.push(b.v)", "b.v = v"}
	}
	g.decl(&b, "pub fn (var b: Box[T]) put(v: T)", put)
	drive := []string{"t.bump(n)", "t.total()"}
	if g.deferIn[0] {
		drive = append([]string{"defer { t.bump(5) }"}, drive...)
	}
	g.decl(&b, pub+"fn drive[T: Agg](var t: T, n: Int) -> Int", drive)
	swap := []string{"let t = a", "a = b", "b = t"}
	if g.deferIn[2] {
		swap = []string{"let t = a", "defer { b = t }", "a = b"}
	}
	g.decl(&b, pub+"fn swap[T](var a: T, var b: T)", swap)
	return b.String()
}
