package progen

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// Text returns a program over Str and List[Str] and what it must print.
// Slices, split pieces and trimmed text share their source's buffer, so
// the programs keep such views in variables, lists, struct fields and
// `var` parameters while the source changes. Go's strings package, which
// Str's methods follow, is the model.
func Text(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &txt{r: rand.New(rand.NewSource(seed*6007 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/text\n", "main.xo": src}, out
		}
	}
}

type txtRec struct {
	name  string
	parts []string
	n     int64
}

type txtFrame struct {
	v     map[string]any // string, []string, int64, txtRec
	ret   string
	steps *int
}

type txtLong struct{} // too long a text or run for a test

func (f *txtFrame) step() {
	if *f.steps++; *f.steps > 6000 {
		panic(txtLong{})
	}
}

func txtFit(s string) string {
	if len(s) > 3000 {
		panic(txtLong{})
	}
	return s
}

func txtList(xs []string) []string {
	if len(xs) > 300 {
		panic(txtLong{})
	}
	return append([]string{}, xs...)
}

type (
	txtS struct {
		text string
		ev   func(*txtFrame) string
	}
	txtL struct {
		text string
		ev   func(*txtFrame) []string
	}
	txtI struct {
		text string
		ev   func(*txtFrame) int64
	}
	txtB struct {
		text string
		ev   func(*txtFrame) bool
	}
	// txtPlace is a variable or a field that can be read and changed.
	txtPlace struct {
		text    string
		changed *bool
		get     func(*txtFrame) any
		set     func(*txtFrame, any)
	}
	txtStmt struct {
		text func() []string
		do   func(*txtFrame) bool // whether it returned
	}
	txtFn struct {
		name string
		run  func(*txtFrame)
	}
)

type txt struct {
	r          *rand.Rand
	n          int
	strs, lsts []txtPlace
	ints       []txtI
	fns        []*txtFn
	loops      int
}

func (g *txt) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *txt) one(n int) bool       { return g.r.Intn(n) == 0 }

func (g *txt) word() string {
	const abc = "aab,b c-,d "
	var b strings.Builder
	n := g.r.Intn(7)
	if g.one(6) {
		n = 12 + g.r.Intn(30)
	}
	for ; n > 0; n-- {
		b.WriteByte(abc[g.r.Intn(len(abc))])
	}
	return b.String()
}

func (g *txt) lit(s string) txtS {
	return txtS{strconv.Quote(s), func(*txtFrame) string { return s }}
}

// sep is a short text to look for, never empty.
func (g *txt) sep() txtS {
	return g.lit([]string{",", " ", "a", "b", "aa", ", ", "-", "ab"}[g.r.Intn(8)])
}

func (g *txt) str(d int) txtS {
	if d <= 0 || g.one(6) {
		if len(g.strs) > 0 && !g.one(4) {
			p := g.strs[g.r.Intn(len(g.strs))]
			return txtS{p.text, func(f *txtFrame) string { return p.get(f).(string) }}
		}
		return g.lit(g.word())
	}
	a := g.str(d - 1)
	call := func(m string, args string, f func(string) string) txtS {
		return txtS{"(" + a.text + ")." + m + "(" + args + ")", func(fr *txtFrame) string { return txtFit(f(a.ev(fr))) }}
	}
	switch g.r.Intn(18) {
	case 0, 1:
		b := g.str(d - 1)
		return txtS{"(" + a.text + " + " + b.text + ")", func(f *txtFrame) string { x := a.ev(f); return txtFit(x + b.ev(f)) }}
	case 2:
		b, i := g.str(d-1), g.num()
		return txtS{"\"<${" + strings.ReplaceAll(a.text, "\"", "\"") + "}|${" + i.text + "}${" + b.text + "}>\"", func(f *txtFrame) string {
			x := a.ev(f)
			n := i.ev(f)
			return txtFit(fmt.Sprintf("<%s|%d%s>", x, n, b.ev(f)))
		}}
	case 3:
		return call("trim", "", strings.TrimSpace)
	case 4:
		c := g.sep()
		return call("trim_prefix", c.text, func(s string) string { return strings.TrimPrefix(s, c.ev(nil)) })
	case 5:
		c := g.sep()
		return call("trim_suffix", c.text, func(s string) string { return strings.TrimSuffix(s, c.ev(nil)) })
	case 6:
		c, e := g.sep(), g.lit(g.word())
		return call("replace", c.text+", "+e.text, func(s string) string { return strings.ReplaceAll(s, c.ev(nil), e.ev(nil)) })
	case 7:
		return call("to_upper", "", strings.ToUpper)
	case 8:
		n := g.r.Intn(4)
		return call("repeat", fmt.Sprint(n), func(s string) string { return strings.Repeat(txtFit(s), n) })
	case 9:
		c := g.sep()
		return call("trim_chars", c.text, func(s string) string { return strings.Trim(s, c.ev(nil)) })
	case 10:
		return call("clone", "", func(s string) string { return s })
	case 11:
		if l, ok := g.list(d - 1); ok {
			c := g.sep()
			return txtS{"(" + l.text + ").join(" + c.text + ")", func(f *txtFrame) string { return txtFit(strings.Join(l.ev(f), c.ev(f))) }}
		}
	case 12:
		if l, ok := g.list(0); ok {
			i, e := g.r.Intn(4), g.str(0)
			return txtS{fmt.Sprintf("(%s.get(%d) ?? %s)", l.text, i, e.text), func(f *txtFrame) string {
				if x := l.ev(f); i < len(x) {
					return x[i]
				}
				return e.ev(f)
			}}
		}
	case 13:
		c, b, e := g.cond(), g.str(d-1), g.str(d-1)
		return txtS{"(if " + c.text + " { " + b.text + " } else { " + e.text + " })", func(f *txtFrame) string {
			if c.ev(f) {
				return b.ev(f)
			}
			return e.ev(f)
		}}
	}
	// a view by position, in range by construction
	if len(g.strs) > 0 {
		p := g.strs[g.r.Intn(len(g.strs))]
		i, k := int64(g.r.Intn(9)), g.r.Intn(3)
		at := fmt.Sprintf("(%d).min(%s.len())", i, p.text)
		text := []string{"[" + at + "..]", "[.." + at + "]", "[" + at + "..(" + fmt.Sprint(i+3) + ").min(" + p.text + ".len())]"}[k]
		return txtS{p.text + text, func(f *txtFrame) string {
			s := p.get(f).(string)
			n := int64(len(s))
			switch k {
			case 0:
				return s[min(i, n):]
			case 1:
				return s[:min(i, n)]
			}
			return s[min(i, n):min(i+3, n)]
		}}
	}
	return a
}

func (g *txt) num() txtI {
	if len(g.ints) > 0 && g.one(3) {
		return g.ints[g.r.Intn(len(g.ints))]
	}
	if len(g.lsts) > 0 && g.one(3) {
		p := g.lsts[g.r.Intn(len(g.lsts))]
		return txtI{p.text + ".len()", func(f *txtFrame) int64 { return int64(len(p.get(f).([]string))) }}
	}
	a := g.str(0)
	c := g.sep()
	switch g.r.Intn(4) {
	case 0:
		return txtI{"(" + a.text + ").count(" + c.text + ")", func(f *txtFrame) int64 { return int64(strings.Count(a.ev(f), c.ev(f))) }}
	case 1:
		return txtI{"((" + a.text + ").find(" + c.text + ") ?? 77)", func(f *txtFrame) int64 {
			if i := strings.Index(a.ev(f), c.ev(f)); i >= 0 {
				return int64(i)
			}
			return 77
		}}
	case 2:
		return txtI{"((" + a.text + ").rfind(" + c.text + ") ?? 88)", func(f *txtFrame) int64 {
			if i := strings.LastIndex(a.ev(f), c.ev(f)); i >= 0 {
				return int64(i)
			}
			return 88
		}}
	}
	return txtI{"(" + a.text + ").len()", func(f *txtFrame) int64 { return int64(len(a.ev(f))) }}
}

func (g *txt) cond() txtB {
	a, b, c := g.str(0), g.str(0), g.sep()
	switch g.r.Intn(6) {
	case 0:
		return txtB{"(" + a.text + ").starts_with(" + c.text + ")", func(f *txtFrame) bool { return strings.HasPrefix(a.ev(f), c.ev(f)) }}
	case 1:
		return txtB{"(" + a.text + ").contains(" + c.text + ")", func(f *txtFrame) bool { return strings.Contains(a.ev(f), c.ev(f)) }}
	case 2:
		return txtB{"(" + a.text + " < " + b.text + ")", func(f *txtFrame) bool { return a.ev(f) < b.ev(f) }}
	case 3:
		return txtB{"(" + a.text + " != " + b.text + ")", func(f *txtFrame) bool { return a.ev(f) != b.ev(f) }}
	}
	i, k := g.num(), int64(g.r.Intn(12))
	return txtB{fmt.Sprintf("(%s > %d)", i.text, k), func(f *txtFrame) bool { return i.ev(f) > k }}
}

func (g *txt) list(d int) (txtL, bool) {
	if d > 0 && g.one(2) {
		a, c := g.str(d-1), g.sep()
		switch g.r.Intn(4) {
		case 0:
			return txtL{"(" + a.text + ").fields()", func(f *txtFrame) []string { return strings.Fields(a.ev(f)) }}, true
		case 1:
			n := 1 + g.r.Intn(3)
			return txtL{fmt.Sprintf("(%s).split_n(%s, %d)", a.text, c.text, n), func(f *txtFrame) []string { return strings.SplitN(a.ev(f), c.ev(f), n) }}, true
		}
		return txtL{"(" + a.text + ").split(" + c.text + ")", func(f *txtFrame) []string { return txtList(strings.Split(a.ev(f), c.ev(f))) }}, true
	}
	if len(g.lsts) == 0 {
		return txtL{}, false
	}
	p := g.lsts[g.r.Intn(len(g.lsts))]
	return txtL{p.text, func(f *txtFrame) []string { return p.get(f).([]string) }}, true
}

func txtLine(s string, do func(*txtFrame)) txtStmt {
	return txtStmt{func() []string { return []string{s} }, func(f *txtFrame) bool { f.step(); do(f); return false }}
}

func txtIndent(ss []txtStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text() {
			out = append(out, "  "+l)
		}
	}
	return out
}

func txtRun(ss []txtStmt, f *txtFrame) bool {
	for _, s := range ss {
		if s.do(f) {
			return true
		}
	}
	return false
}

func txtVar(name string) txtPlace {
	return txtPlace{name, new(bool), func(f *txtFrame) any { return f.v[name] }, func(f *txtFrame, x any) { f.v[name] = x }}
}

// declare makes a variable; it is a `var` when something changes it.
func (g *txt) declare(prefix, typ, text string, ev func(*txtFrame) any) (txtPlace, txtStmt) {
	p := txtVar(g.name(prefix))
	return p, txtStmt{func() []string {
		k := "let"
		if *p.changed {
			k = "var"
		}
		return []string{k + " " + p.text + ": " + typ + " = " + text}
	}, func(f *txtFrame) bool { f.step(); p.set(f, ev(f)); return false }}
}

// out appends a text to the function's log.
func (g *txt) out(s txtS) txtStmt {
	return txtLine("log += "+s.text+" + \"/\"", func(f *txtFrame) { x := s.ev(f); f.v["log"] = txtFit(f.v["log"].(string) + x + "/") })
}

func txtJoined(p txtPlace) txtS {
	return txtS{p.text + ".join(\"_\")", func(f *txtFrame) string { return strings.Join(p.get(f).([]string), "_") }}
}

func (g *txt) block(n, d int) []txtStmt {
	ns, nl, ni := len(g.strs), len(g.lsts), len(g.ints)
	var ss []txtStmt
	for i := 0; i < n; i++ {
		ss = append(ss, g.stmt(d)...)
	}
	for _, p := range g.strs[ns:] {
		p := p
		ss = append(ss, g.out(txtS{p.text, func(f *txtFrame) string { return p.get(f).(string) }}))
	}
	for _, p := range g.lsts[nl:] {
		ss = append(ss, g.out(txtJoined(p)))
	}
	g.strs, g.lsts, g.ints = g.strs[:ns], g.lsts[:nl], g.ints[:ni]
	return ss
}

func (g *txt) record() []txtStmt {
	a, l := g.str(1), g.str(1)
	c := g.sep()
	r, s := g.declare("r", "Rec", "Rec{name: "+a.text+", parts: ("+l.text+").split("+c.text+"), n: 1}", func(f *txtFrame) any {
		x := a.ev(f)
		return txtRec{x, txtList(strings.Split(l.ev(f), c.ev(f))), 1}
	})
	field := func(name string, get func(txtRec) any, set func(*txtRec, any)) txtPlace {
		return txtPlace{r.text + "." + name, r.changed, func(f *txtFrame) any { return get(r.get(f).(txtRec)) }, func(f *txtFrame, x any) {
			v := r.get(f).(txtRec)
			set(&v, x)
			r.set(f, v)
		}}
	}
	g.strs = append(g.strs, field("name", func(v txtRec) any { return v.name }, func(v *txtRec, x any) { v.name = x.(string) }))
	g.lsts = append(g.lsts, field("parts", func(v txtRec) any { return v.parts }, func(v *txtRec, x any) { v.parts = x.([]string) }))
	return []txtStmt{s, g.out(txtS{"\"${" + r.text + ".n}\"", func(f *txtFrame) string { return fmt.Sprint(r.get(f).(txtRec).n) }})}
}

func (g *txt) stmt(d int) []txtStmt {
	switch k := g.r.Intn(22); {
	case k < 3:
		e := g.str(2)
		if strings.Contains(e.text, ".get(") {
			// still a view of the element, but no longer a copy of it to
			// the checker, which rejects changes to such a copy (XO0520)
			e.text = "(" + e.text + ").trim_suffix(\"\")"
		}
		p, s := g.declare("s", "Str", e.text, func(f *txtFrame) any { return e.ev(f) })
		g.strs = append(g.strs, p)
		return []txtStmt{s}
	case k == 3:
		if l, ok := g.list(2); ok {
			p, s := g.declare("l", "List[Str]", l.text, func(f *txtFrame) any { return txtList(l.ev(f)) })
			g.lsts = append(g.lsts, p)
			return []txtStmt{s}
		}
	case k == 4 && d > 1:
		return g.record()
	case k < 8:
		p, e := g.strs[g.r.Intn(len(g.strs))], g.str(2)
		*p.changed = true
		if g.one(2) {
			return []txtStmt{txtLine(p.text+" += "+e.text, func(f *txtFrame) { x := e.ev(f); p.set(f, txtFit(p.get(f).(string)+x)) })}
		}
		return []txtStmt{txtLine(p.text+" = "+e.text, func(f *txtFrame) { p.set(f, e.ev(f)) })}
	case k < 12 && len(g.lsts) > 0:
		return g.change(g.lsts[g.r.Intn(len(g.lsts))])
	case k == 12:
		a, c := g.str(1), g.sep()
		l, r := g.name("x"), g.name("y")
		pl, pr := txtVar(l), txtVar(r)
		g.strs = append(g.strs, pl, pr)
		// parts of a pattern do not change
		g.strs = g.strs[:len(g.strs)-2]
		use := g.str(1)
		body := []txtStmt{g.out(txtS{l + " + \"~\" + " + r, func(f *txtFrame) string { return f.v[l].(string) + "~" + f.v[r].(string) }})}
		if p := g.strs[g.r.Intn(len(g.strs))]; g.one(2) {
			*p.changed = true
			body = append([]txtStmt{txtLine(p.text+" = "+use.text+" + "+r, func(f *txtFrame) { x := use.ev(f); p.set(f, txtFit(x+f.v[r].(string))) })}, body...)
		}
		return []txtStmt{{func() []string {
			return append(append([]string{"if let Some((" + l + ", " + r + ")) = (" + a.text + ").cut(" + c.text + ") {"}, txtIndent(body)...), "}")
		}, func(f *txtFrame) bool {
			f.step()
			if x, y, ok := strings.Cut(a.ev(f), c.ev(f)); ok {
				f.v[l], f.v[r] = x, y
				return txtRun(body, f)
			}
			return false
		}}}
	case k < 15 && d > 0:
		c := g.cond()
		a := g.block(1+g.r.Intn(2), d-1)
		var b []txtStmt
		if g.one(3) {
			e := g.str(1)
			a = append(a, txtStmt{func() []string { return []string{"return " + e.text + " + log"} }, func(f *txtFrame) bool {
				x := e.ev(f)
				f.ret = x + f.v["log"].(string)
				return true
			}})
		} else if g.one(2) {
			b = g.block(1+g.r.Intn(2), d-1)
		}
		return []txtStmt{{func() []string {
			o := append([]string{"if " + c.text + " {"}, txtIndent(a)...)
			if b != nil {
				o = append(append(o, "} else {"), txtIndent(b)...)
			}
			return append(o, "}")
		}, func(f *txtFrame) bool {
			f.step()
			if c.ev(f) {
				return txtRun(a, f)
			}
			return txtRun(b, f)
		}}}
	case k < 18 && d > 0 && g.loops < 2:
		return g.loop(d)
	case k < 20 && len(g.fns) > 0:
		return g.call()
	}
	return []txtStmt{g.out(g.str(2))}
}

// change is one change of a list.
func (g *txt) change(p txtPlace) []txtStmt {
	*p.changed = true
	v, i := g.str(1), g.r.Intn(3)
	// not a variable or a field alone: a change of it after the store is
	// an error (XO0520)
	e := txtS{"(" + v.text + " + \"\")", v.ev}
	val := func(f *txtFrame) []string { return append([]string{}, p.get(f).([]string)...) }
	switch g.r.Intn(6) {
	case 0, 1:
		return []txtStmt{txtLine(p.text+".push("+e.text+")", func(f *txtFrame) { x := e.ev(f); p.set(f, txtList(append(val(f), x))) })}
	case 2:
		return []txtStmt{g.out(txtS{"(" + p.text + ".pop() ?? \"none\")", func(f *txtFrame) string {
			l := val(f)
			if len(l) == 0 {
				return "none"
			}
			p.set(f, l[:len(l)-1])
			return l[len(l)-1]
		}})}
	case 3:
		return []txtStmt{txtLine(p.text+".insert(0, "+e.text+")", func(f *txtFrame) { x := e.ev(f); p.set(f, txtList(append([]string{x}, val(f)...))) })}
	case 4:
		if l, ok := g.list(1); ok {
			return []txtStmt{txtLine(p.text+" = "+l.text, func(f *txtFrame) { p.set(f, txtList(l.ev(f))) })}
		}
	}
	op := "="
	if g.one(2) {
		op = "+="
	}
	return []txtStmt{{func() []string {
		return []string{fmt.Sprintf("if %s.len() > %d {", p.text, i), fmt.Sprintf("  %s[%d] %s %s", p.text, i, op, e.text), "}"}
	}, func(f *txtFrame) bool {
		f.step()
		if l := val(f); i < len(l) {
			x := e.ev(f)
			if op == "+=" {
				x = txtFit(l[i] + x)
			}
			l[i] = x
			p.set(f, l)
		}
		return false
	}}}
}

func (g *txt) loop(d int) []txtStmt {
	g.loops++
	defer func() { g.loops-- }()
	if l, ok := g.list(1); ok && g.one(2) {
		x := g.name("w")
		px := txtVar(x)
		body := append([]txtStmt{g.out(txtS{x, func(f *txtFrame) string { return px.get(f).(string) }})}, g.block(1+g.r.Intn(2), d-1)...)
		if p := g.strs[g.r.Intn(len(g.strs))]; g.one(2) {
			*p.changed = true
			body = append(body, txtLine(p.text+" += "+x, func(f *txtFrame) { p.set(f, txtFit(p.get(f).(string)+f.v[x].(string))) }))
		}
		return []txtStmt{{func() []string {
			return append(append([]string{"for " + x + " in " + l.text + " {"}, txtIndent(body)...), "}")
		}, func(f *txtFrame) bool {
			for _, s := range txtList(l.ev(f)) {
				f.step()
				f.v[x] = s
				if txtRun(body, f) {
					return true
				}
			}
			return false
		}}}
	}
	i, n := g.name("i"), int64(1+g.r.Intn(5))
	ni := len(g.ints)
	ix := txtI{i, func(f *txtFrame) int64 { return f.v[i].(int64) }}
	g.ints = append(g.ints, ix)
	body := append([]txtStmt{g.out(txtS{"\"${" + i + "}\"", func(f *txtFrame) string { return fmt.Sprint(ix.ev(f)) }})}, g.block(1+g.r.Intn(3), d-1)...)
	g.ints = g.ints[:ni]
	return []txtStmt{{func() []string {
		return append(append([]string{fmt.Sprintf("for %s in 0..%d {", i, n)}, txtIndent(body)...), "}")
	}, func(f *txtFrame) bool {
		for k := int64(0); k < n; k++ {
			f.step()
			f.v[i] = k
			if txtRun(body, f) {
				return true
			}
		}
		return false
	}}}
}

// call passes a text and a list as `var` arguments: two places of
// different types never overlap unless they are fields of one record,
// which the checker accepts as they are distinct fields.
func (g *txt) call() []txtStmt {
	if len(g.lsts) == 0 {
		return nil
	}
	fn := g.fns[g.r.Intn(len(g.fns))]
	s, l, e := g.strs[g.r.Intn(len(g.strs))], g.lsts[g.r.Intn(len(g.lsts))], g.str(1)
	*s.changed, *l.changed = true, true
	r := g.name("c")
	return []txtStmt{txtLine(fmt.Sprintf("let %s = %s(%s, %s, %s)", r, fn.name, s.text, l.text, e.text), func(f *txtFrame) {
		x := e.ev(f)
		in := &txtFrame{v: map[string]any{"a": s.get(f), "xs": l.get(f), "b": x, "log": ""}, steps: f.steps}
		fn.run(in)
		s.set(f, in.v["a"])
		l.set(f, in.v["xs"])
		f.v[r] = in.ret
	}), g.out(txtS{r, func(f *txtFrame) string { return f.v[r].(string) }})}
}

func (g *txt) function(b *strings.Builder) {
	fn := &txtFn{name: g.name("f")}
	a, xs, c := txtVar("a"), txtVar("xs"), txtVar("b")
	g.strs, g.lsts, g.ints = []txtPlace{a, a, c}, []txtPlace{xs}, nil
	// b is a plain parameter: a copy of it can change
	bv, bs := g.declare("s", "Str", "b", func(f *txtFrame) any { return c.get(f) })
	g.strs[2] = bv
	body := append([]txtStmt{bs}, g.block(3+g.r.Intn(4), 3)...)
	body = append(body, g.out(txtS{bv.text, func(f *txtFrame) string { return bv.get(f).(string) }}))
	*a.changed, *xs.changed = true, true
	last := g.str(1)
	fn.run = func(f *txtFrame) {
		if !txtRun(body, f) {
			f.ret = last.ev(f) + f.v["log"].(string)
		}
	}
	fmt.Fprintf(b, "fn %s(var a: Str, var xs: List[Str], b: Str) -> Str {\n  var log = \"\"\n  a += \"\"\n  xs.push(\"z\")\n", fn.name)
	b.WriteString(strings.Join(txtIndent(body), "\n") + "\n  " + last.text + " + log\n}\n\n")
	run := fn.run
	fn.run = func(f *txtFrame) {
		f.step()
		f.v["xs"] = txtList(append(append([]string{}, f.v["xs"].([]string)...), "z"))
		run(f)
	}
	g.fns = append(g.fns, fn)
}

func (g *txt) program(seed int64) (src, want string, ok bool) {
	var b, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Text, seed %d\n\n", seed)
	b.WriteString("struct Rec {\n  name: Str\n  parts: List[Str]\n  n: Int\n}\n\n")
	b.WriteString("// a text made at run time\nfn made(s: Str, n: Int) -> Str {\n  s.repeat(n)\n}\n\n")
	for n := 2 + g.r.Intn(3); n > 0; n-- {
		g.function(&b)
	}
	b.WriteString("fn main(os: Os) {\n")
	shown := 0
	for _, fn := range g.fns {
		for k := 0; k < 3; k++ {
			a, x, y := g.word(), g.word(), g.word()
			res, as, xs, long := txtResult(fn, a, []string{x, "", y}, y)
			if long {
				continue
			}
			shown++
			fmt.Fprintf(&b, "  var a%d = made(%q, 1)\n  let k%d = a%d\n  var x%d = [made(%q, 1), \"\", %q]\n  let r%d = %s(a%d, x%d, made(%q, 1))\n", shown, a, shown, shown, shown, x, y, shown, fn.name, shown, shown, y)
			fmt.Fprintf(&b, "  os.stdio.println(\"${r%d:?} ${a%d:?} ${x%d.join(\"_\"):?} ${k%d:?}\")\n", shown, shown, shown, shown)
			fmt.Fprintf(&out, "%q %q %q %q\n", res, as, strings.Join(xs, "_"), a)
		}
	}
	b.WriteString("}\n")
	return b.String(), out.String(), shown >= 4
}

func txtResult(fn *txtFn, a string, xs []string, b string) (res, as string, ls []string, long bool) {
	defer func() {
		switch e := recover().(type) {
		case nil:
		case txtLong:
			long = true
		default:
			panic(e)
		}
	}()
	steps := 0
	f := &txtFrame{v: map[string]any{"a": a, "xs": xs, "b": b, "log": ""}, steps: &steps}
	fn.run(f)
	return f.ret, f.v["a"].(string), f.v["xs"].([]string), false
}
