package progen

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

// FloatZeros is the first seed of Float's programs that favor zeros.
const FloatZeros = 1_000_000

// Float returns a program over Float and Float32 and what it must print:
// expressions, branches on comparisons and loops over lists of up to 70
// elements, with infinities, NaN, negative zero and subnormal values among
// them. Xo's floating point is strict (decision 0287), so Go's float64 is
// the model, every operation rounded by itself. The order of `<` and of
// min and max is Ord's total one: NaN is above +Inf and equal to itself.
//
// Seeds from FloatZeros take most values from the zeros and the ones, where
// a wrong sign of zero shows.
func Float(seed int64) (files map[string]string, want string) {
	g := &flt{r: rand.New(rand.NewSource(seed * 5003)), zeros: seed >= FloatZeros}
	src, out := g.program(seed)
	return map[string]string{"xo.mod": "module example.com/float\n", "main.xo": src}, out
}

type fltFrame struct {
	v map[string]float64
	n map[string]int64
	l map[string][]float64
}

type (
	// fltE is an expression; single means Float32, whose values the model
	// keeps in a float64 (rounding a sum, difference, product, quotient or
	// square root of two Float32 twice gives the same as rounding it once).
	fltE struct {
		text   string
		single bool
		ev     func(*fltFrame) float64
	}
	fltB struct {
		text string
		ev   func(*fltFrame) bool
	}
	fltStmt struct {
		text func() []string
		do   func(*fltFrame)
	}
	fltVar struct {
		name    string
		single  bool
		changed *bool
	}
)

type flt struct {
	r     *rand.Rand
	n     int
	vars  []fltVar
	lists []fltVar
	elems []fltE // readable elements of the loop being made
	depth int
	zeros bool
}

func (g *flt) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *flt) one(n int) bool       { return g.r.Intn(n) == 0 }

func fltRound(single bool, x float64) float64 {
	if single {
		return float64(float32(x))
	}
	return x
}

// fltLess is Ord's order of floats.
func fltLess(a, b float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return !math.IsNaN(a)
	}
	return a < b
}

var fltSpecial = []float64{math.Inf(1), math.Inf(-1), math.NaN(), math.Copysign(0, -1), 0, 5e-324, math.MaxFloat64, 2.2250738585072014e-308, 1e-45, 3.4028234663852886e+38}

func (g *flt) value(calm bool) float64 {
	if g.zeros && !g.one(4) {
		return []float64{0, math.Copysign(0, -1), 1, -1, 0, math.Copysign(0, -1), 5e-324, math.NaN()}[g.r.Intn(8)]
	}
	switch k := g.r.Intn(12); {
	case k == 0 && !calm:
		return fltSpecial[g.r.Intn(len(fltSpecial))]
	case k == 1 && !calm:
		return math.Ldexp(g.r.Float64()-0.5, g.r.Intn(300)-150)
	case k < 5:
		return float64(g.r.Intn(41) - 20)
	case k < 8:
		return float64(g.r.Intn(81)-40) / 8
	}
	return (g.r.Float64() - 0.5) * 100
}

func fltText(x float64) string {
	if math.IsNaN(x) || math.IsInf(x, 0) || x == 0 && math.Signbit(x) {
		b := int64(math.Float64bits(x))
		if math.IsNaN(x) {
			b = 0x7ff8000000000000
		}
		if b == math.MinInt64 {
			return "(-0.0)"
		}
		return fmt.Sprintf("Float.from_bits(%d)", b)
	}
	s := strconv.FormatFloat(x, 'g', -1, 64)
	s = strings.Replace(s, "e+", "e", 1)
	if !strings.ContainsAny(s, ".e") {
		s += ".0"
	}
	return "(" + s + ")"
}

func (g *flt) lit(single bool) fltE {
	x := fltRound(single, g.value(!g.one(5)))
	s := fltText(x)
	if single {
		s = "Float32(" + s + ")"
	}
	return fltE{s, single, func(*fltFrame) float64 { return x }}
}

func (g *flt) atom(single bool) fltE {
	if len(g.elems) > 0 && !g.one(3) {
		if e := g.elems[g.r.Intn(len(g.elems))]; e.single == single {
			return e
		}
	}
	if !g.one(4) {
		if v := g.vars[g.r.Intn(len(g.vars))]; v.single == single {
			return fltE{v.name, single, func(f *fltFrame) float64 { return f.v[v.name] }}
		}
	}
	return g.lit(single)
}

func (g *flt) expr(single bool, d int) fltE {
	if d <= 0 || g.one(7) {
		return g.atom(single)
	}
	if g.one(8) {
		e := g.expr(!single, d-1)
		t := "Float"
		if single {
			t = "Float32"
		}
		return fltE{t + "(" + e.text + ")", single, func(f *fltFrame) float64 { return fltRound(single, e.ev(f)) }}
	}
	a := g.expr(single, d-1)
	un := func(pre, post string, op func(float64) float64) fltE {
		return fltE{pre + a.text + post, single, func(f *fltFrame) float64 { return fltRound(single, op(a.ev(f))) }}
	}
	switch g.r.Intn(16) {
	case 0:
		return un("(-", ")", func(x float64) float64 { return -x })
	case 1:
		if !single {
			return un("(", ").abs()", math.Abs)
		}
	case 2:
		if !single {
			return un("(", ").sqrt()", math.Sqrt)
		}
	case 3:
		if !single {
			k := g.r.Intn(5)
			return un("(", ")."+[]string{"floor", "ceil", "trunc", "round", "round_to_even"}[k]+"()",
				[]func(float64) float64{math.Floor, math.Ceil, math.Trunc, math.Round, math.RoundToEven}[k])
		}
	case 4:
		c, b := g.cond(d-1), g.expr(single, d-1)
		return fltE{"(if " + c.text + " { " + a.text + " } else { " + b.text + " })", single, func(f *fltFrame) float64 {
			if c.ev(f) {
				return a.ev(f)
			}
			return b.ev(f)
		}}
	case 5, 6:
		b, less := g.expr(single, d-1), g.one(2)
		m := map[bool]string{true: "min", false: "max"}[less]
		return fltE{"(" + a.text + ")." + m + "(" + b.text + ")", single, func(f *fltFrame) float64 {
			x, y := a.ev(f), b.ev(f)
			if less && fltLess(y, x) || !less && fltLess(x, y) {
				return y
			}
			return x
		}}
	case 7:
		if !single {
			b, c := g.expr(single, d-1), g.atom(single)
			return fltE{"(" + a.text + ").fma(" + b.text + ", " + c.text + ")", single, func(f *fltFrame) float64 { return math.FMA(a.ev(f), b.ev(f), c.ev(f)) }}
		}
	}
	b := g.expr(single, g.r.Intn(d))
	if g.one(4) {
		b = a // x - x, x / x, x + x
	}
	op := "++--***/"[g.r.Intn(8)]
	return fltE{"(" + a.text + " " + string(op) + " " + b.text + ")", single, func(f *fltFrame) float64 {
		x, y := a.ev(f), b.ev(f)
		var r float64
		switch op {
		case '+':
			r = float64(x + y)
		case '-':
			r = float64(x - y)
		case '*':
			r = float64(x * y)
		default:
			r = float64(x / y)
		}
		return fltRound(single, r)
	}}
}

func (g *flt) cond(d int) fltB {
	single := g.one(3)
	a, b := g.expr(single, d), g.expr(single, d)
	k := g.r.Intn(10)
	if k >= 8 {
		c := g.cond(0)
		and := k == 8
		op := map[bool]string{true: "&&", false: "||"}[and]
		return fltB{"((" + a.text + " < " + b.text + ") " + op + " " + c.text + ")", func(f *fltFrame) bool {
			x, y := fltLess(a.ev(f), b.ev(f)), c.ev(f)
			return and && x && y || !and && (x || y)
		}}
	}
	if k == 7 {
		return fltB{"!(" + a.text + " < " + b.text + ")", func(f *fltFrame) bool { return !fltLess(a.ev(f), b.ev(f)) }}
	}
	if k == 6 && !single {
		return fltB{"(" + a.text + ").is_nan()", func(f *fltFrame) bool { return math.IsNaN(a.ev(f)) }}
	}
	k %= 6
	return fltB{"(" + a.text + " " + []string{"<", "<=", ">", ">=", "==", "!="}[k] + " " + b.text + ")", func(f *fltFrame) bool {
		x, y := a.ev(f), b.ev(f)
		switch k {
		case 0:
			return fltLess(x, y)
		case 1:
			return !fltLess(y, x)
		case 2:
			return fltLess(y, x)
		case 3:
			return !fltLess(x, y)
		case 4:
			return x == y
		}
		return x != y
	}}
}

func fltLine(s string, do func(*fltFrame)) fltStmt {
	return fltStmt{func() []string { return []string{s} }, do}
}

func fltIndent(ss []fltStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text() {
			out = append(out, "  "+l)
		}
	}
	return out
}

func fltRun(ss []fltStmt, f *fltFrame) {
	for _, s := range ss {
		s.do(f)
	}
}

// fltBits are a value's bits, 7 for every NaN (whose bits are the CPU's).
func fltBits(x float64) int64 {
	if math.IsNaN(x) {
		return 7
	}
	return int64(math.Float64bits(x))
}

func (g *flt) mix(e fltE) fltStmt {
	if e.single {
		e.text = "Float(" + e.text + ")"
	}
	return fltLine("h = h.wrapping_mul(31).wrapping_add(bits("+e.text+"))", func(f *fltFrame) { f.n["h"] = f.n["h"]*31 + fltBits(e.ev(f)) })
}

func fltType(single bool) string {
	if single {
		return "Float32"
	}
	return "Float"
}

func (g *flt) declare(e fltE) (fltVar, fltStmt) {
	v := fltVar{g.name("v"), e.single, new(bool)}
	return v, fltStmt{func() []string {
		k := "let"
		if *v.changed {
			k = "var"
		}
		return []string{k + " " + v.name + ": " + fltType(v.single) + " = " + e.text}
	}, func(f *fltFrame) { f.v[v.name] = e.ev(f) }}
}

func (g *flt) block(n int) []fltStmt {
	nv, nl := len(g.vars), len(g.lists)
	var ss []fltStmt
	for ; n > 0; n-- {
		ss = append(ss, g.stmt()...)
	}
	for _, v := range g.vars[nv:] {
		ss = append(ss, g.mix(fltE{v.name, v.single, func(f *fltFrame) float64 { return f.v[v.name] }}))
	}
	g.vars, g.lists = g.vars[:nv], g.lists[:nl]
	return ss
}

func (g *flt) assign() fltStmt {
	v := g.vars[g.r.Intn(len(g.vars))]
	*v.changed = true
	e := g.expr(v.single, 2)
	return fltLine(v.name+" = "+e.text, func(f *fltFrame) { f.v[v.name] = e.ev(f) })
}

func (g *flt) stmt() []fltStmt {
	switch k := g.r.Intn(12); {
	case k < 4:
		v, s := g.declare(g.expr(g.one(3), 3))
		g.vars = append(g.vars, v)
		return []fltStmt{s}
	case k < 6:
		return []fltStmt{g.assign()}
	case k < 8 && g.depth < 2:
		g.depth++
		defer func() { g.depth-- }()
		c := g.cond(1)
		a, b := g.block(1+g.r.Intn(2)), g.block(1)
		return []fltStmt{{func() []string {
			o := append([]string{"if " + c.text + " {"}, fltIndent(a)...)
			return append(append(append(o, "} else {"), fltIndent(b)...), "}")
		}, func(f *fltFrame) {
			if c.ev(f) {
				fltRun(a, f)
			} else {
				fltRun(b, f)
			}
		}}}
	case k == 8:
		// an integer conversion, in range by its guard (false for NaN)
		e := g.expr(false, 2)
		return []fltStmt{fltLine("h = h.wrapping_add(if ("+e.text+").abs() < 9e15 { Int("+e.text+") } else { 3 })", func(f *fltFrame) {
			if x := e.ev(f); fltLess(math.Abs(x), 9e15) {
				f.n["h"] += int64(x)
			} else {
				f.n["h"] += 3
			}
		})}
	case k < 11 && g.depth < 2:
		return g.kernel()
	}
	return []fltStmt{g.mix(g.expr(g.one(3), 2))}
}

// kernel is a loop over one or two lists: a reduction, a store, or both.
func (g *flt) kernel() []fltStmt {
	src := g.lists[g.r.Intn(len(g.lists))]
	single := src.single
	i := g.name("i")
	at := func(l fltVar) fltE {
		return fltE{l.name + "[" + i + "]", l.single, func(f *fltFrame) float64 { return f.l[l.name][f.n[i]] }}
	}
	var pre, body, post []fltStmt
	saved := g.elems
	elems := []fltE{at(src), at(src)}
	dst := fltVar{g.name("d"), single, nil}
	store := g.one(2)
	if store {
		pre = append(pre, fltLine("var "+dst.name+" = "+src.name, func(f *fltFrame) { f.l[dst.name] = append([]float64(nil), f.l[src.name]...) }))
		if g.one(2) {
			elems = append(elems, at(dst))
		}
	}
	if g.one(2) {
		elems = append(elems, fltE{fltType(single) + "(" + i + ")", single, func(f *fltFrame) float64 { return float64(f.n[i]) }})
	}
	if !store || g.one(2) {
		acc, s := g.declare(g.lit(single))
		*acc.changed = true
		pre = append(pre, s)
		me := fltE{acc.name, single, func(f *fltFrame) float64 { return f.v[acc.name] }}
		g.elems = elems
		e := g.expr(single, 1+g.r.Intn(2))
		set := func(text string, op func(x, y float64) float64) fltStmt {
			return fltLine(acc.name+" = "+text, func(f *fltFrame) { f.v[acc.name] = fltRound(single, op(f.v[acc.name], e.ev(f))) })
		}
		switch g.r.Intn(6) {
		case 0:
			body = append(body, set(acc.name+".min("+e.text+")", func(x, y float64) float64 {
				if fltLess(y, x) {
					return y
				}
				return x
			}))
		case 1:
			body = append(body, set(acc.name+".max("+e.text+")", func(x, y float64) float64 {
				if fltLess(x, y) {
					return y
				}
				return x
			}))
		case 2:
			body = append(body, fltStmt{func() []string {
				return []string{"if " + e.text + " > " + acc.name + " {", "  " + acc.name + " = " + e.text, "}"}
			}, func(f *fltFrame) {
				if y := e.ev(f); fltLess(f.v[acc.name], y) {
					f.v[acc.name] = y
				}
			}})
		case 3:
			body = append(body, set(acc.name+" - "+e.text, func(x, y float64) float64 { return x - y }))
		default:
			body = append(body, set(acc.name+" + "+e.text, func(x, y float64) float64 { return x + y }))
		}
		post = append(post, g.mix(me))
	}
	if store {
		g.elems = elems
		e := g.expr(single, 1+g.r.Intn(3))
		body = append(body, fltLine(dst.name+"["+i+"] = "+e.text, func(f *fltFrame) { f.l[dst.name][f.n[i]] = e.ev(f) }))
		x := g.name("x")
		m := g.mix(fltE{x, single, func(f *fltFrame) float64 { return f.v[x] }})
		post = append(post, fltStmt{func() []string {
			return []string{"for " + x + " in " + dst.name + " {", "  " + m.text()[0], "}"}
		}, func(f *fltFrame) {
			for _, y := range f.l[dst.name] {
				f.v[x] = y
				m.do(f)
			}
		}})
	}
	g.elems = saved
	loop := fltStmt{func() []string {
		b := fltIndent(body)
		if !strings.Contains(strings.Join(b, "\n"), i) {
			b = append(b, "  h = h ^ "+i)
		}
		return append(append([]string{"for " + i + " in 0.." + src.name + ".len() {"}, b...), "}")
	}, nil}
	unread := !strings.Contains(strings.Join(fltIndent(body), "\n"), i)
	loop.do = func(f *fltFrame) {
		for k := range f.l[src.name] {
			f.n[i] = int64(k)
			fltRun(body, f)
			if unread {
				f.n["h"] ^= int64(k)
			}
		}
	}
	return append(append(pre, loop), post...)
}

func (g *flt) program(seed int64) (src, want string) {
	var b, main, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Float, seed %d\n\n", seed)
	b.WriteString("fn bits(x: Float) -> Int {\n  if x.is_nan() { 7 } else { x.to_bits() }\n}\n\n")
	b.WriteString("// a value the compiler cannot know\nfn arg(s: Str) -> Float {\n  Float.parse(s) ?? 99.5\n}\n\n")
	main.WriteString("fn main(os: Os) {\n")
	list := map[string][]float64{}
	for li, n := range []int{0, 1 + g.r.Intn(9), 16 + g.r.Intn(20), 32 + g.r.Intn(39)} {
		for _, single := range []bool{false, true} {
			name := fmt.Sprintf("%s%d", map[bool]string{false: "xs", true: "ys"}[single], li)
			calm := g.one(2)
			xs, ts := []float64{}, []string{}
			for k := 0; k < n; k++ {
				x := fltRound(single, g.value(calm))
				xs = append(xs, x)
				t := fltText(x)
				if single {
					t = "Float32(" + t + ")"
				}
				ts = append(ts, t)
			}
			list[name] = xs
			fmt.Fprintf(&main, "  let %s: List[%s] = [%s]\n", name, fltType(single), strings.Join(ts, ", "))
		}
	}
	call := 0
	for n := 3 + g.r.Intn(3); n > 0; n-- {
		fn := g.name("f")
		g.vars = []fltVar{{"a", false, nil}, {"b", false, nil}, {"c", true, nil}}
		g.lists = []fltVar{{"xs", false, nil}, {"ys", true, nil}}
		var body []fltStmt
		for k := range g.vars { // copies, as parameters do not change
			p := g.vars[k]
			v, s := g.declare(fltE{p.name, p.single, func(f *fltFrame) float64 { return f.v[p.name] }})
			body, g.vars[k] = append(body, s), v
		}
		body = append(body, g.kernel()...)
		body = append(body, g.block(3+g.r.Intn(4))...)
		for _, v := range g.vars {
			body = append(body, g.mix(fltE{v.name, v.single, func(f *fltFrame) float64 { return f.v[v.name] }}))
		}
		last := g.expr(false, 1)
		fmt.Fprintf(&b, "fn %s(a: Float, b: Float, c: Float32, xs: List[Float], ys: List[Float32]) -> (Int, Float) {\n  var h = xs.len() + ys.len()\n%s\n  (h, %s)\n}\n\n", fn, strings.Join(fltIndent(body), "\n"), last.text)
		for k := 0; k < 4; k++ {
			x, y, z := g.value(k == 0), g.value(k == 0), fltRound(true, g.value(k == 0))
			xn, yn := fmt.Sprintf("xs%d", (call+call/4)%4), fmt.Sprintf("ys%d", call%4)
			call++ // every list is used by the first calls
			pass := func(x float64) string {
				if g.one(2) {
					return fltText(x)
				}
				return "arg(\"" + strconv.FormatFloat(x, 'g', -1, 64) + "\")"
			}
			r := g.name("r")
			fmt.Fprintf(&main, "  let %s = %s(%s, %s, Float32(%s), %s, %s)\n  os.stdio.println(\"${%s.0} ${%s.1}\")\n", r, fn, pass(x), pass(y), pass(z), xn, yn, r, r)
			f := &fltFrame{map[string]float64{"a": x, "b": y, "c": z}, map[string]int64{}, map[string][]float64{"xs": list[xn], "ys": list[yn]}}
			f.n["h"] = int64(len(list[xn]) + len(list[yn]))
			fltRun(body, f)
			fmt.Fprintf(&out, "%d %s\n", f.n["h"], fltShow(last.ev(f)))
		}
	}
	return b.String() + main.String() + "}\n", out.String()
}

// fltShow is Xo's text of a Float: Go's 'g' with ".0" on whole numbers.
func fltShow(x float64) string {
	s := strconv.FormatFloat(x, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eNI") {
		s += ".0"
	}
	return s
}
