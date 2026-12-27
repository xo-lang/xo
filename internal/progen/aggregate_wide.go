package progen

import (
	"fmt"
	"strconv"
	"strings"
)

// AggregateWide is the first seed whose programs also use maps, closures,
// tuples, if expressions and functions that return options through `?`.
// The seeds below it keep the programs they had when they found their bugs.
const AggregateWide = 1_000_000

// aggDict is a map's value: its entries in the order they were added.
type aggDict struct {
	keys []int64
	vals []any
}

func (d *aggDict) at(k int64) int {
	for i, x := range d.keys {
		if x == k {
			return i
		}
	}
	return -1
}

func (d *aggDict) set(k int64, v any) {
	if i := d.at(k); i >= 0 {
		d.vals[i] = v
		return
	}
	d.keys, d.vals = append(d.keys, k), append(d.vals, v)
}

func aggDebugWide(t *aggType, v any) string {
	var parts []string
	if t.kind == aggTuple {
		for i, f := range t.fields {
			parts = append(parts, aggDebug(f.t, v.(*aggRec).f[i]))
		}
		return "(" + strings.Join(parts, ", ") + ")"
	}
	d := v.(*aggDict)
	for i, k := range d.keys {
		parts = append(parts, strconv.FormatInt(k, 10)+": "+aggDebug(t.elem, d.vals[i]))
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// aggHasMap is whether a value of type t holds a map, whose equality does
// not depend on the order of its entries, as the model's does.
func aggHasMap(t *aggType) bool {
	if t.kind == aggMap || t.elem != nil && aggHasMap(t.elem) {
		return true
	}
	for _, f := range t.fields {
		if aggHasMap(f.t) {
			return true
		}
	}
	for _, v := range t.variants {
		for _, f := range v.fields {
			if aggHasMap(f.t) {
				return true
			}
		}
	}
	return false
}

func aggIsMap(t *aggType) bool { return t.kind == aggMap }

// mapType is a map for a field of the struct of rank n.
func (g *agg) mapType(n int) *aggType {
	e := []*aggType{g.intT, g.strT, g.listOf(g.intT)}[g.r.Intn(3)]
	if n > 0 && g.one(2) {
		e = g.structs[g.r.Intn(n)]
	}
	return &aggType{kind: aggMap, name: "Map[Int, " + e.name + "]", elem: e}
}

func (g *agg) mapExpr(t *aggType, d int) aggExpr {
	n := g.r.Intn(3)
	if d <= 0 {
		n = 0
	}
	var es []aggExpr
	var parts []string
	var guard []aggGuard
	first := g.r.Intn(4)
	for i := 0; i < n; i++ {
		e := g.expr(t.elem, d-1)
		es, guard = append(es, e), append(guard, e.guard...)
		parts = append(parts, fmt.Sprintf("%d: %s", first+i, e.text))
	}
	return aggExpr{"{" + strings.Join(parts, ", ") + "}", t, guard, func(f *aggFrame) any {
		m := &aggDict{}
		for i, e := range es {
			m.set(int64(first+i), e.ev(f))
		}
		return m
	}}
}

// key is a map key, small so that keys meet.
func (g *agg) key() aggExpr {
	if g.one(3) {
		e := g.expr(g.intT, 0)
		return aggExpr{"(" + e.text + ") & 3", g.intT, e.guard, func(f *aggFrame) any { return e.ev(f).(int64) & 3 }}
	}
	n := int64(g.r.Intn(5))
	return aggLit(g.intT, strconv.FormatInt(n, 10), n)
}

func (f *aggFrame) snapshot() *aggFrame {
	c := &aggFrame{m: f.m, vars: map[string]*any{}}
	for n, v := range f.vars {
		c.set(n, aggClone(*v))
	}
	return c
}

func (g *agg) wideStmt(k int) ([]aggStmt, bool) {
	if g.one(3) {
		return g.listStmt(g.r.Intn(7))
	}
	some := func(s aggStmt) ([]aggStmt, bool) { return []aggStmt{s}, true }
	switch {
	case k < 3: // m[k] = v
		p, ok := g.place(true, aggIsMap)
		if !ok {
			return nil, false
		}
		key, e := g.key(), g.expr(p.t.elem, 2)
		if g.isVar(e.text) {
			return nil, false
		}
		return some(aggDo(p.text+"["+key.text+"] = "+e.text, aggGuards(p.guard, key.guard, e.guard), func(f *aggFrame) {
			n, v := key.ev(f).(int64), e.ev(f)
			(*p.ref(f)).(*aggDict).set(n, v)
		}))
	case k < 4: // remove
		p, ok := g.place(true, aggIsMap)
		if !ok {
			return nil, false
		}
		key := g.key()
		return some(aggDo(p.text+".remove("+key.text+")", aggGuards(p.guard, key.guard), func(f *aggFrame) {
			n := key.ev(f).(int64)
			d := (*p.ref(f)).(*aggDict)
			if i := d.at(n); i >= 0 {
				d.keys = append(d.keys[:i:i], d.keys[i+1:]...)
				d.vals = append(d.vals[:i:i], d.vals[i+1:]...)
			}
		}))
	case k < 6: // update in place, through a closure's var parameter
		p, ok := g.place(true, func(t *aggType) bool {
			return aggIsMap(t) && (t.elem.kind == aggList || g.callable(t.elem))
		})
		if !ok {
			return nil, false
		}
		key, def, l := g.key(), g.expr(p.t.elem, 1), g.name("l")
		n := g.expr(g.intT, 1)
		if g.isVar(def.text) || p.t.elem.kind == aggList && g.isVar(n.text) {
			return nil, false
		}
		op, t := ".push(", p.t.elem
		if t.kind == aggStruct {
			op = ".bump("
		}
		return some(aggDo(fmt.Sprintf("%s.update(%s, %s, fn(var %s) { %s%s%s) })", p.text, key.text, def.text, l, l, op, n.text),
			aggGuards(p.guard, key.guard, def.guard, n.guard), func(f *aggFrame) {
				i, v, x := key.ev(f).(int64), def.ev(f), n.ev(f).(int64)
				d := (*p.ref(f)).(*aggDict)
				if d.at(i) < 0 {
					d.set(i, v)
				}
				ref := &d.vals[d.at(i)]
				if t.kind == aggStruct {
					t.bump(f.m, ref, x)
				} else {
					*ref = append((*ref).([]any), x)
				}
			}))
	case k < 8: // if let Some(x) = m.get(k), or an option
		p, ok := g.place(false, func(t *aggType) bool { return aggIsMap(t) || t.kind == aggOpt })
		if !ok || g.budget <= 0 || !g.measurable(p.t.elem) {
			return nil, false
		}
		get, x, t := g.optional(p), g.name("z"), p.t.elem
		mark := len(g.locals)
		g.locals = append(g.locals, aggLocal{x, t, false})
		b := g.block(1+g.r.Intn(2), g.accumulate(t, x, nil, func(f *aggFrame) any { return *f.vars[x] }))
		g.locals = g.locals[:mark]
		return some(aggGuarded(get.guard, aggStmt{text: aggWrap("if let Some("+x+") = "+get.text+" {", b.text, "}"), run: func(f *aggFrame) aggCtl {
			v := get.ev(f)
			if v == nil {
				return aggNext
			}
			f.set(x, v.(*aggSome).v)
			return b.run(f)
		}}))
	case k < 9: // for (k, x) in m
		p, ok := g.place(false, func(t *aggType) bool { return aggIsMap(t) && g.measurable(t.elem) })
		if !ok || g.budget <= 0 || g.inDef || g.loops >= 2 {
			return nil, false
		}
		g.loops++
		defer func() { g.loops-- }()
		i, x, t := g.name("k"), g.name("x"), p.t.elem
		mark := len(g.locals)
		g.locals = append(g.locals, aggLocal{i, g.intT, false}, aggLocal{x, t, false})
		b := g.block(1+g.r.Intn(2), g.accumulate(g.intT, i, nil, func(f *aggFrame) any { return *f.vars[i] }),
			g.accumulate(t, x, nil, func(f *aggFrame) any { return *f.vars[x] }))
		g.locals = g.locals[:mark]
		return some(aggGuarded(p.guard, aggStmt{text: aggWrap("for ("+i+", "+x+") in "+p.text+" {", b.text, "}"), run: func(f *aggFrame) aggCtl {
			d := p.ev(f).(*aggDict)
			for j, v := range d.vals {
				f.set(i, d.keys[j])
				f.set(x, v)
				if c := b.run(f); c == aggBreak {
					break
				} else if c == aggReturn {
					return c
				}
			}
			return aggNext
		}}))
	case k < 11: // a closure made before a statement and called after it
		if g.inDef {
			return nil, false
		}
		e := g.expr(g.intT, 2)
		if len(e.guard) > 0 {
			return nil, false
		}
		fn, n, arg := g.name("c"), g.name("n"), int64(g.r.Intn(50))
		var in *aggFrame
		key := "$" + fn
		out := []aggStmt{aggDo(fmt.Sprintf("let %s = fn(%s: Int) -> Int { (%s).wrapping_add(%s) }", fn, n, e.text, n), nil, func(f *aggFrame) {
			in = f.snapshot()
			f.set(key, e.ev(in))
		})}
		if g.budget > 0 {
			g.budget--
			out = append(out, g.stmt()...)
		}
		return append(out, aggDo(fmt.Sprintf("acc = acc.wrapping_mul(31).wrapping_add(%s(%d))", fn, arg), nil, func(f *aggFrame) {
			acc := f.vars["acc"]
			*acc = aggFold((*acc).(int64), (*f.vars[key]).(int64)+arg)
		})), true
	case k < 13: // a tuple, whose parts are changed
		if g.inDef {
			return nil, false
		}
		ok1 := func(t *aggType) bool { return g.measurable(t) && t.kind != aggTuple && aggWords(t) <= 14 }
		a, ok := g.place(false, ok1)
		b, okb := g.place(false, ok1)
		if !ok || !okb || len(a.guard)+len(b.guard) > 0 {
			return nil, false
		}
		t := &aggType{kind: aggTuple, name: "(" + a.t.name + ", " + b.t.name + ")", fields: []aggField{{"0", a.t}, {"1", b.t}}}
		l := aggLocal{g.name("t"), t, g.r.Intn(3) > 0}
		kw := "let"
		if l.mut {
			kw = "var"
		}
		g.locals = append(g.locals, l)
		return some(aggDo(fmt.Sprintf("%s %s = (%s, %s)", kw, l.name, a.text, b.text), nil, func(f *aggFrame) {
			f.set(l.name, &aggRec{[]any{a.ev(f), b.ev(f)}})
		}))
	case k < 15: // an if expression
		p, ok := g.place(true, func(t *aggType) bool { return t.kind != aggInt })
		if !ok {
			return nil, false
		}
		text, gs, cond := g.cond()
		a, b := g.expr(p.t, 1), g.expr(p.t, 1)
		if strings.HasSuffix(p.text, "]") && (g.isVar(a.text) || g.isVar(b.text)) {
			return nil, false
		}
		return some(aggDo(p.text+" = if "+text+" { "+a.text+" } else { "+b.text+" }", aggGuards(p.guard, gs, a.guard, b.guard), func(f *aggFrame) {
			e := b
			if cond(f) {
				e = a
			}
			v := e.ev(f)
			*p.ref(f) = v
		}))
	}
	if g.fail && !g.inDef { // fail
		text, gs, cond := g.cond()
		s := fmt.Sprintf("err%d", g.r.Intn(90))
		return some(aggGuarded(gs, aggStmt{text: aggWrap("if "+text+" {", []string{"return Err(\"" + s + "\")"}, "}"), run: func(f *aggFrame) aggCtl {
			if cond(f) {
				f.ret = aggErr(s)
				return aggReturn
			}
			return aggNext
		}}))
	}
	// let v = m.get(k)?
	if !g.opt || g.inDef {
		return nil, false
	}
	p, ok := g.place(false, func(t *aggType) bool {
		return (aggIsMap(t) || t.kind == aggOpt) && g.measurable(t.elem)
	})
	if !ok {
		return nil, false
	}
	get := g.optional(p)
	if len(get.guard) > 0 {
		return nil, false
	}
	l := aggLocal{g.name("v"), p.t.elem, false}
	g.locals = append(g.locals, l)
	return some(aggStmt{text: []string{"let " + l.name + " = " + get.text + "?"}, run: func(f *aggFrame) aggCtl {
		v := get.ev(f)
		if v == nil {
			f.ret = nil
			return aggReturn
		}
		f.set(l.name, v.(*aggSome).v)
		return aggNext
	}})
}

// optional is p, an option, or a lookup in p, a map.
func (g *agg) optional(p aggPlace) aggExpr {
	if p.t.kind == aggOpt {
		return p.aggExpr
	}
	key := g.key()
	return aggExpr{p.text + ".get(" + key.text + ")", nil, aggGuards(p.guard, key.guard), func(f *aggFrame) any {
		d := p.ev(f).(*aggDict)
		if i := d.at(key.ev(f).(int64)); i >= 0 {
			return &aggSome{d.vals[i]}
		}
		return nil
	}}
}

func (g *agg) wrapOpt(e aggExpr) aggExpr {
	if !g.opt {
		return e
	}
	ev := e.ev
	e.text, e.ev = "Some("+e.text+")", func(f *aggFrame) any { return &aggSome{ev(f)} }
	return e
}

// optCall uses the result of a function that returns an option.
func (g *agg) optCall(fn *aggFn, text string, gs []aggGuard, roots map[string]bool, run func(*aggFrame) any) ([]aggStmt, bool) {
	if fn.ret.kind == aggInt {
		return []aggStmt{aggDo("acc = acc.wrapping_mul(31).wrapping_add("+text+" ?? 9)", gs, func(f *aggFrame) {
			n := int64(9)
			if v := run(f); v != nil {
				n = v.(*aggSome).v.(int64)
			}
			acc := f.vars["acc"]
			*acc = aggFold((*acc).(int64), n)
		})}, true
	}
	p, ok := g.place(true, aggIs(fn.ret))
	if !ok || roots[p.root] || strings.HasSuffix(p.text, "]") {
		return nil, false
	}
	z := g.name("z")
	return []aggStmt{aggGuarded(aggGuards(gs, p.guard), aggStmt{
		text: aggWrap("if let Some("+z+") = "+text+" {", []string{p.text + " = " + z}, "}"),
		run: func(f *aggFrame) aggCtl {
			if v := run(f); v != nil {
				*p.ref(f) = v.(*aggSome).v
			}
			return aggNext
		}})}, true
}

// aggErr is the value of a function that failed.
type aggErr string

// failCall uses the result of a function that can fail: passed on with
// `?`, given another value, or matched.
func (g *agg) failCall(fn *aggFn, text string, gs []aggGuard, roots map[string]bool, run func(*aggFrame) any) ([]aggStmt, bool) {
	fold := func(f *aggFrame, v int64) {
		acc := f.vars["acc"]
		*acc = aggFold((*acc).(int64), v)
	}
	if g.fail && !g.inDef && len(gs) == 0 && g.measurable(fn.ret) && g.one(2) {
		l := aggLocal{g.name("v"), fn.ret, false}
		g.locals = append(g.locals, l)
		return []aggStmt{{text: []string{"let " + l.name + " = " + text + "?"}, run: func(f *aggFrame) aggCtl {
			v := run(f)
			if e, bad := v.(aggErr); bad {
				f.ret = e
				return aggReturn
			}
			f.set(l.name, v)
			return aggNext
		}}}, true
	}
	if fn.ret.kind == aggInt {
		return []aggStmt{aggDo("acc = acc.wrapping_mul(31).wrapping_add("+text+" ?? e => e.len())", gs, func(f *aggFrame) {
			v := run(f)
			if e, bad := v.(aggErr); bad {
				v = int64(len(e))
			}
			fold(f, v.(int64))
		})}, true
	}
	p, ok := g.place(true, aggIs(fn.ret))
	if !ok || roots[p.root] || strings.HasSuffix(p.text, "]") {
		return nil, false
	}
	z := g.name("z")
	return []aggStmt{aggGuarded(aggGuards(gs, p.guard), aggStmt{
		text: aggWrap("match "+text+" {", []string{
			"Ok(" + z + ") => " + p.text + " = " + z,
			"Err(e) => acc = acc.wrapping_mul(31).wrapping_add(e.len())"}, "}"),
		run: func(f *aggFrame) aggCtl {
			v := run(f)
			if e, bad := v.(aggErr); bad {
				fold(f, int64(len(e)))
			} else {
				*p.ref(f) = v
			}
			return aggNext
		}})}, true
}

// listStmt changes a list as a whole.
func (g *agg) listStmt(k int) ([]aggStmt, bool) {
	p, ok := g.place(true, func(t *aggType) bool { return t.kind == aggList })
	if !ok {
		return nil, false
	}
	t := p.t.elem
	put := func(text string, gs []aggGuard, do func(*aggFrame, []any) []any) ([]aggStmt, bool) {
		return []aggStmt{aggDo(text, aggGuards(p.guard, gs), func(f *aggFrame) {
			ref := p.ref(f)
			*ref = do(f, (*ref).([]any))
		})}, true
	}
	switch k {
	case 0: // pop
		if g.budget <= 0 || !g.measurable(t) {
			return nil, false
		}
		x := g.name("z")
		mark := len(g.locals)
		g.locals = append(g.locals, aggLocal{x, t, false})
		b := g.block(1+g.r.Intn(2), g.accumulate(t, x, nil, func(f *aggFrame) any { return *f.vars[x] }))
		g.locals = g.locals[:mark]
		return []aggStmt{aggGuarded(p.guard, aggStmt{text: aggWrap("if let Some("+x+") = "+p.text+".pop() {", b.text, "}"), run: func(f *aggFrame) aggCtl {
			ref := p.ref(f)
			xs := (*ref).([]any)
			if len(xs) == 0 {
				return aggNext
			}
			*ref = xs[: len(xs)-1 : len(xs)-1]
			f.set(x, xs[len(xs)-1])
			return b.run(f)
		}})}, true
	case 1: // insert
		e, i := g.expr(t, 2), g.r.Intn(2)
		if g.isVar(e.text) {
			return nil, false
		}
		long := aggGuard{fmt.Sprintf("%s.len() > %d", p.text, i), func(f *aggFrame) bool { return len((*p.ref(f)).([]any)) > i }}
		return put(fmt.Sprintf("%s.insert(%d, %s)", p.text, i, e.text), aggGuards([]aggGuard{long}, e.guard), func(f *aggFrame, xs []any) []any {
			v := e.ev(f)
			xs = (*p.ref(f)).([]any)
			return append(append(append([]any(nil), xs[:i]...), v), xs[i:]...)
		})
	case 2: // a slice, of this list or another
		o, ok := g.place(false, aggIs(p.t))
		if !ok {
			return nil, false
		}
		i := g.r.Intn(2)
		long := aggGuard{fmt.Sprintf("%s.len() > %d", o.text, i), func(f *aggFrame) bool { return len(o.ev(f).([]any)) > i }}
		return put(fmt.Sprintf("%s = %s[%d..%s.len()]", p.text, o.text, i, o.text), append(aggGuards(o.guard), long), func(f *aggFrame, _ []any) []any {
			return o.ev(f).([]any)[i:]
		})
	case 3: // joined, bounded so that lists do not double for ever
		o, ok := g.place(false, aggIs(p.t))
		if !ok {
			return nil, false
		}
		few := aggGuard{p.text + ".len() < 12", func(f *aggFrame) bool { return len((*p.ref(f)).([]any)) < 12 }}
		few2 := aggGuard{o.text + ".len() < 12", func(f *aggFrame) bool { return len(o.ev(f).([]any)) < 12 }}
		return put(p.text+" = "+p.text+" + "+o.text, append(aggGuards(o.guard), few, few2), func(f *aggFrame, xs []any) []any {
			return append(aggClone(xs).([]any), o.ev(f).([]any)...)
		})
	case 4: // filter
		if !g.measurable(t) {
			return nil, false
		}
		x, n := g.name("x"), int64(g.r.Intn(3))
		return put(fmt.Sprintf("%s = %s.filter(fn(%s) { ((%s) & 3) > %d })", p.text, p.text, x, g.measureText(t, x), n), nil, func(_ *aggFrame, xs []any) []any {
			out := []any{}
			for _, v := range xs {
				if aggMeasure(t, v)&3 > n {
					out = append(out, v)
				}
			}
			return out
		})
	case 5: // map: a field of each struct changed
		if t.kind != aggStruct {
			return nil, false
		}
		x, i := g.name("x"), g.r.Intn(len(t.fields))
		e := g.expr(t.fields[i].t, 1)
		if len(e.guard) > 0 {
			return nil, false
		}
		return put(fmt.Sprintf("%s = %s.map(fn(%s) { %s with {%s: %s} })", p.text, p.text, x, x, t.fields[i].name, e.text), nil, func(f *aggFrame, xs []any) []any {
			out := aggClone(xs).([]any)
			for _, v := range out {
				v.(*aggRec).f[i] = e.ev(f)
			}
			return out
		})
	}
	// each element changed in place
	if t.kind != aggStruct || !g.callable(t) || g.inDef || g.loops >= 2 {
		return nil, false
	}
	i, n := g.name("i"), int64(g.r.Intn(20))
	return []aggStmt{aggGuarded(p.guard, aggStmt{text: aggWrap("for "+i+" in 0.."+p.text+".len() {", []string{
		fmt.Sprintf("%s[%s].bump(%d)", p.text, i, n)}, "}"), run: func(f *aggFrame) aggCtl {
		xs := (*p.ref(f)).([]any)
		for j := range xs {
			t.bump(f.m, &xs[j], n)
		}
		return aggNext
	}})}, true
}
