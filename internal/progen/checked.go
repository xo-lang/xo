package progen

import (
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

// Checked returns a program over checked integers and what it must print.
// Each function mixes arithmetic, conversions, list reads and slices with
// the branches and loops that let a compiler prove a check unneeded, and
// main calls it, under task.isolate, with values at the ends of the
// types. As Aggregate does, every construct carries a Go closure that
// computes it, so the wanted output, fault messages and their operands
// included, comes from this model and not from another Xo build.
func Checked(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &chk{r: rand.New(rand.NewSource(seed*7919 + try)), loopy: seed >= CheckedLoops}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/checked\n", "main.xo": src}, out
		}
	}
}

type chkType struct {
	name   string
	lo, hi *big.Int
}

func chkInt(name string, bits uint, signed bool) *chkType {
	one := big.NewInt(1)
	t := &chkType{name: name, lo: new(big.Int)}
	if signed {
		t.hi = new(big.Int).Sub(new(big.Int).Lsh(one, bits-1), one)
		t.lo = new(big.Int).Neg(new(big.Int).Lsh(one, bits-1))
	} else {
		t.hi = new(big.Int).Sub(new(big.Int).Lsh(one, bits), one)
	}
	return t
}

var (
	chkI64   = chkInt("Int", 64, true)
	chkSizes = []*chkType{
		chkInt("Int8", 8, true), chkInt("Int16", 16, true), chkInt("Int32", 32, true),
		chkInt("UInt8", 8, false), chkInt("UInt16", 16, false), chkInt("UInt32", 32, false),
		chkInt("UInt64", 64, false),
	}
)

func (t *chkType) has(v *big.Int) bool { return v.Cmp(t.lo) >= 0 && v.Cmp(t.hi) <= 0 }

// wrap is v modulo the type's width.
func (t *chkType) wrap(v *big.Int) *big.Int {
	m := new(big.Int).Add(new(big.Int).Sub(t.hi, t.lo), big.NewInt(1))
	r := new(big.Int).Mod(new(big.Int).Sub(v, t.lo), m)
	return r.Add(r, t.lo)
}

type (
	chkFault string   // a fault's message
	chkSlow  struct{} // more steps than a test should take
)

func chkFail(format string, args ...any) { panic(chkFault(fmt.Sprintf(format, args...))) }

// chkFrame is one call's variables.
type chkFrame struct {
	v     map[string]*big.Int
	l     map[string][]*big.Int
	ret   *big.Int
	steps *int
}

func (f *chkFrame) step() {
	if *f.steps++; *f.steps > 20000 {
		panic(chkSlow{})
	}
}

type chkExpr struct {
	text string
	lit  bool // a literal: usable bare only beside an operand of its type
	ev   func(*chkFrame) *big.Int
}

type chkCond struct {
	text string
	ev   func(*chkFrame) bool
}

type chkCtl int

const (
	chkNext chkCtl = iota
	chkBreak
	chkContinue
	chkReturn
)

type chkStmt struct {
	text func() []string
	do   func(*chkFrame) chkCtl
}

type chkVar struct {
	name    string
	t       *chkType
	mutable bool
	changed *bool
}

type chkFn struct {
	name string
	t    *chkType
	body func(*chkFrame)
}

type chk struct {
	r     *rand.Rand
	n     int
	vars  []chkVar
	lists []string
	local string // the list the function may write, "" for none
	fns   []*chkFn
	loops int
	loopy bool // with the kernels of checked_loops.go
	calm  bool // small values, so that most calls end without a fault
}

func (g *chk) name(p string) string { g.n++; return fmt.Sprintf("%s%d", p, g.n) }
func (g *chk) one(n int) bool       { return g.r.Intn(n) == 0 }

// near is a value where a check is likely to matter.
func (g *chk) near(t *chkType) *big.Int {
	d := big.NewInt(int64(g.r.Intn(4)))
	k := g.r.Intn(9)
	if g.calm && !g.one(12) {
		k = 8
	}
	switch k {
	case 0, 1:
		return new(big.Int).Add(t.lo, d)
	case 2, 3:
		return new(big.Int).Sub(t.hi, d)
	case 4:
		v := new(big.Int).Lsh(big.NewInt(1), uint(g.r.Intn(64)))
		if g.one(2) {
			v.Neg(v)
		}
		return t.wrap(v.Add(v, big.NewInt(int64(g.r.Intn(3)-1))))
	case 5:
		return t.wrap(big.NewInt(g.r.Int63() - g.r.Int63()))
	default:
		v := big.NewInt(int64(g.r.Intn(14) - 4))
		if !t.has(v) {
			v.Neg(v)
		}
		return v
	}
}

func (g *chk) literal(t *chkType) chkExpr {
	v := big.NewInt(int64(g.r.Intn(9)))
	if g.one(4) {
		v = g.near(t)
	}
	if v.Cmp(chkI64.lo) == 0 || v.Cmp(chkI64.hi) > 0 {
		v = big.NewInt(3)
	}
	s := v.String()
	if v.Sign() < 0 {
		s = "(" + s + ")"
	}
	return chkExpr{s, true, func(*chkFrame) *big.Int { return v }}
}

// typed is a literal that needs no operand beside it to have type t.
func chkTyped(t *chkType, e chkExpr) chkExpr {
	if e.lit && t != chkI64 {
		return chkExpr{t.name + "(" + e.text + ")", false, e.ev}
	}
	return e
}

func (g *chk) variable(t *chkType) (chkExpr, bool) {
	var c []chkVar
	for _, v := range g.vars {
		if v.t == t {
			c = append(c, v)
		}
	}
	if len(c) == 0 {
		return chkExpr{}, false
	}
	v := c[g.r.Intn(len(c))]
	return chkExpr{v.name, false, func(f *chkFrame) *big.Int { return f.v[v.name] }}, true
}

func (g *chk) atom(t *chkType) chkExpr {
	if e, ok := g.variable(t); ok && !g.one(8) {
		return e
	}
	if t != chkI64 {
		if e, ok := g.variable(chkI64); ok && g.one(2) {
			return chkConvert(t, e)
		}
	}
	return chkTyped(t, g.literal(t))
}

func chkConvert(t *chkType, e chkExpr) chkExpr {
	return chkExpr{t.name + "(" + e.text + ")", false, func(f *chkFrame) *big.Int {
		v := e.ev(f)
		if !t.has(v) {
			chkFail("%s is out of range for %s", v, t.name)
		}
		return v
	}}
}

// chkApply is a op b in type t, or its fault.
func chkApply(t *chkType, op string, a, b *big.Int) *big.Int {
	r := new(big.Int)
	switch op {
	case "+":
		r.Add(a, b)
	case "-":
		r.Sub(a, b)
	case "*":
		r.Mul(a, b)
	case "/", "%":
		if b.Sign() == 0 {
			chkFail("division by zero: %s %s 0", a, op)
		}
		if op == "%" {
			return r.Rem(a, b)
		}
		r.Quo(a, b)
	case "&":
		return r.And(a, b)
	case "|":
		return r.Or(a, b)
	case "^":
		return r.Xor(a, b)
	case "<<", ">>":
		bits := new(big.Int).Sub(t.hi, t.lo).BitLen()
		if b.Sign() < 0 || b.Cmp(big.NewInt(int64(bits))) >= 0 {
			chkFail("shift amount %s out of range for %s", b, t.name)
		}
		if op == ">>" {
			return r.Rsh(a, uint(b.Int64()))
		}
		r.Lsh(a, uint(b.Int64()))
		if t != chkI64 {
			return t.wrap(r)
		}
	}
	if !t.has(r) {
		chkFail("integer overflow: %s %s %s does not fit %s", a, op, b, t.name)
	}
	return r
}

func chkBinary(t *chkType, a chkExpr, op string, b chkExpr) chkExpr {
	return chkExpr{"(" + a.text + " " + op + " " + b.text + ")", false, func(f *chkFrame) *big.Int {
		x := a.ev(f)
		return chkApply(t, op, x, b.ev(f))
	}}
}

// chkAt is l[i] as a fault or an index.
func chkAt(l []*big.Int, i *big.Int) int {
	if i.Sign() < 0 || i.Cmp(big.NewInt(int64(len(l)))) >= 0 {
		chkFail("index %s out of range for List of length %d", i, len(l))
	}
	return int(i.Int64())
}

func (g *chk) length() chkExpr {
	l := g.lists[g.r.Intn(len(g.lists))]
	return chkExpr{l + ".len()", false, func(f *chkFrame) *big.Int { return big.NewInt(int64(len(f.l[l]))) }}
}

func (g *chk) expr(t *chkType, d int) chkExpr {
	if d <= 0 {
		return g.atom(t)
	}
	if t == chkI64 && g.one(3) {
		return g.intOnly(d)
	}
	switch k := g.r.Intn(16); {
	case k < 5: // the shape a range pass reasons about
		return chkBinary(t, g.atom(t), []string{"+", "-"}[g.r.Intn(2)], g.literal(t))
	case k < 9:
		op := []string{"+", "-", "+", "-", "*"}[g.r.Intn(5)]
		return chkBinary(t, g.expr(t, d-1), op, chkTyped(t, g.expr(t, d-1)))
	case k == 9:
		op := []string{"/", "%"}[g.r.Intn(2)]
		b := g.literal(t)
		if g.one(2) || b.ev(nil).Sign() == 0 {
			b = g.atom(t)
			if b.text == "0" || strings.HasSuffix(b.text, "(0)") {
				return b
			}
		}
		return chkBinary(t, g.expr(t, d-1), op, b)
	case k == 10:
		return chkBinary(t, g.expr(t, d-1), []string{"&", "|", "^"}[g.r.Intn(3)], g.literal(t))
	case k == 11:
		n := big.NewInt(int64(g.r.Intn(9)))
		b := chkExpr{n.String(), true, func(*chkFrame) *big.Int { return n }}
		if t == chkI64 && n.Sign() == 0 {
			return g.atom(t)
		}
		if v, ok := g.variable(chkI64); ok && g.one(2) {
			b = v
		}
		return chkBinary(t, g.expr(t, d-1), []string{"<<", ">>"}[g.r.Intn(2)], b)
	case k == 12 && t.lo.Sign() < 0:
		a := g.expr(t, d-1)
		if a.lit {
			return a
		}
		return chkExpr{"(-" + a.text + ")", false, func(f *chkFrame) *big.Int {
			v := a.ev(f)
			r := new(big.Int).Neg(v)
			if !t.has(r) {
				chkFail("integer overflow: -(%s) does not fit %s", v, t.name)
			}
			return r
		}}
	case k == 13:
		from := chkI64
		if t == chkI64 || g.one(2) {
			from = chkSizes[g.r.Intn(len(chkSizes))]
		}
		if from != t {
			return chkConvert(t, chkTyped(from, g.expr(from, d-1)))
		}
	}
	c, a, b := g.cond(d-1), chkTyped(t, g.expr(t, d-1)), chkTyped(t, g.expr(t, d-1))
	return chkExpr{"(if " + c.text + " { " + a.text + " } else { " + b.text + " })", false, func(f *chkFrame) *big.Int {
		if c.ev(f) {
			return a.ev(f)
		}
		return b.ev(f)
	}}
}

// intOnly is an Int expression the sized types have no form of.
func (g *chk) intOnly(d int) chkExpr {
	switch k := g.r.Intn(9); {
	case k < 3:
		l, i := g.lists[g.r.Intn(len(g.lists))], g.expr(chkI64, g.r.Intn(d+1))
		return chkExpr{l + "[" + i.text + "]", false, func(f *chkFrame) *big.Int {
			n := i.ev(f)
			return f.l[l][chkAt(f.l[l], n)]
		}}
	case k == 3:
		return g.length()
	case k == 4:
		l, a, b := g.lists[g.r.Intn(len(g.lists))], g.expr(chkI64, g.r.Intn(2)), g.expr(chkI64, g.r.Intn(2))
		return chkExpr{l + "[" + a.text + ".." + b.text + "].len()", false, func(f *chkFrame) *big.Int {
			lo, hi := a.ev(f), b.ev(f)
			n := big.NewInt(int64(len(f.l[l])))
			if lo.Sign() < 0 || lo.Cmp(hi) > 0 || hi.Cmp(n) > 0 {
				chkFail("slice %s..%s out of range for List of length %s", lo, hi, n)
			}
			return new(big.Int).Sub(hi, lo)
		}}
	case k == 5 && len(g.fns) > 0:
		fn := g.fns[g.r.Intn(len(g.fns))]
		a, b, c := g.expr(chkI64, d-1), g.expr(chkI64, d-1), chkTyped(fn.t, g.expr(fn.t, d-1))
		l := g.lists[g.r.Intn(len(g.lists))]
		return chkExpr{fmt.Sprintf("%s(%s, %s, %s, %s)", fn.name, a.text, b.text, c.text, l), false, func(f *chkFrame) *big.Int {
			x, y, z := a.ev(f), b.ev(f), c.ev(f)
			return chkCall(fn, x, y, z, f.l[l], f.steps)
		}}
	case k == 6:
		m, a, b := []string{"min", "max"}[g.r.Intn(2)], g.atom(chkI64), g.expr(chkI64, d-1)
		return chkExpr{"(" + a.text + ")." + m + "(" + b.text + ")", false, func(f *chkFrame) *big.Int {
			x, y := a.ev(f), b.ev(f)
			if (x.Cmp(y) < 0) == (m == "min") {
				return x
			}
			return y
		}}
	case k == 7:
		op := g.r.Intn(3)
		m := []string{"wrapping_add", "wrapping_sub", "wrapping_mul"}[op]
		a, b := g.atom(chkI64), g.expr(chkI64, d-1)
		return chkExpr{"(" + a.text + ")." + m + "(" + b.text + ")", false, func(f *chkFrame) *big.Int {
			x, y := a.ev(f), b.ev(f)
			r := new(big.Int)
			switch op {
			case 0:
				r.Add(x, y)
			case 1:
				r.Sub(x, y)
			default:
				r.Mul(x, y)
			}
			return chkI64.wrap(r)
		}}
	}
	a := g.expr(chkI64, d-1)
	return chkExpr{"(" + a.text + ").abs()", false, func(f *chkFrame) *big.Int {
		v := a.ev(f)
		r := new(big.Int).Abs(v)
		if !chkI64.has(r) {
			chkFail("integer overflow: abs(%s) does not fit Int", v)
		}
		return r
	}}
}

func (g *chk) cond(d int) chkCond {
	if d > 0 && g.one(3) {
		a, b := g.cond(d-1), g.cond(d-1)
		if g.one(4) {
			return chkCond{"!(" + a.text + ")", func(f *chkFrame) bool { return !a.ev(f) }}
		}
		if g.one(2) {
			return chkCond{"(" + a.text + " && " + b.text + ")", func(f *chkFrame) bool { return a.ev(f) && b.ev(f) }}
		}
		return chkCond{"(" + a.text + " || " + b.text + ")", func(f *chkFrame) bool { return a.ev(f) || b.ev(f) }}
	}
	t := chkI64
	if g.one(3) && len(g.vars) > 0 {
		t = g.vars[g.r.Intn(len(g.vars))].t
	}
	a, b := g.atom(t), g.literal(t)
	if v, ok := g.variable(t); ok {
		a = v
	}
	switch g.r.Intn(5) {
	case 0:
		b = g.expr(t, 1)
	case 1:
		b = g.atom(t)
	case 2:
		if t == chkI64 {
			b = g.length()
		}
	}
	op := []string{"<", "<=", ">", ">=", "==", "!=", "<", ">="}[g.r.Intn(8)]
	return chkCond{"(" + a.text + " " + op + " " + b.text + ")", func(f *chkFrame) bool {
		x := a.ev(f)
		c := x.Cmp(b.ev(f))
		switch op {
		case "<":
			return c < 0
		case "<=":
			return c <= 0
		case ">":
			return c > 0
		case ">=":
			return c >= 0
		case "==":
			return c == 0
		}
		return c != 0
	}}
}

func chkLine(s string, do func(*chkFrame)) chkStmt {
	return chkStmt{func() []string { return []string{s} }, func(f *chkFrame) chkCtl { f.step(); do(f); return chkNext }}
}

func chkIndent(ss []chkStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text() {
			out = append(out, "  "+l)
		}
	}
	return out
}

func chkRun(ss []chkStmt, f *chkFrame) chkCtl {
	for _, s := range ss {
		if c := s.do(f); c != chkNext {
			return c
		}
	}
	return chkNext
}

func chkMix(h, v *big.Int) *big.Int {
	return chkI64.wrap(new(big.Int).Add(new(big.Int).Mul(h, big.NewInt(31)), v))
}

func (g *chk) mix(e chkExpr) chkStmt {
	return chkLine("h = h.wrapping_mul(31).wrapping_add("+e.text+")", func(f *chkFrame) { f.v["h"] = chkMix(f.v["h"], e.ev(f)) })
}

// asInt is e as an Int, through a conversion if it has another type.
func chkAsInt(t *chkType, e chkExpr) chkExpr {
	if t == chkI64 {
		return e
	}
	return chkConvert(chkI64, e)
}

// block is n statements in a scope of their own; every variable declared
// in it is read at its end.
func (g *chk) block(n, d int) []chkStmt {
	nv := len(g.vars)
	var ss []chkStmt
	for i := 0; i < n; i++ {
		ss = append(ss, g.stmt(d)...)
	}
	for _, v := range g.vars[nv:] {
		v := v
		ss = append(ss, g.mix(chkAsInt(v.t, chkExpr{v.name, false, func(f *chkFrame) *big.Int { return f.v[v.name] }})))
	}
	g.vars = g.vars[:nv]
	return ss
}

func (g *chk) declare(t *chkType, e chkExpr) chkStmt {
	v := chkVar{g.name("v"), t, true, new(bool)}
	g.vars = append(g.vars, v)
	return chkStmt{func() []string {
		k := "let"
		if *v.changed {
			k = "var"
		}
		return []string{k + " " + v.name + ": " + t.name + " = " + e.text}
	}, func(f *chkFrame) chkCtl { f.step(); f.v[v.name] = e.ev(f); return chkNext }}
}

func (g *chk) someType() *chkType {
	if g.one(3) {
		return chkSizes[g.r.Intn(len(chkSizes))]
	}
	return chkI64
}

func (g *chk) mutable() (chkVar, bool) {
	var c []chkVar
	for _, v := range g.vars {
		if v.mutable {
			c = append(c, v)
		}
	}
	if len(c) == 0 {
		return chkVar{}, false
	}
	return c[g.r.Intn(len(c))], true
}

func chkIf(c chkCond, a, b []chkStmt) chkStmt {
	return chkStmt{func() []string {
		out := append([]string{"if " + c.text + " {"}, chkIndent(a)...)
		if b != nil {
			out = append(append(out, "} else {"), chkIndent(b)...)
		}
		return append(out, "}")
	}, func(f *chkFrame) chkCtl {
		f.step()
		if c.ev(f) {
			return chkRun(a, f)
		}
		return chkRun(b, f)
	}}
}

func (g *chk) leave() chkStmt {
	if g.loops > 0 && g.one(2) {
		k := g.r.Intn(2)
		return chkStmt{func() []string { return []string{[]string{"break", "continue"}[k]} },
			func(*chkFrame) chkCtl { return []chkCtl{chkBreak, chkContinue}[k] }}
	}
	e := g.expr(chkI64, 1)
	return chkStmt{func() []string { return []string{"return " + e.text} },
		func(f *chkFrame) chkCtl { f.ret = e.ev(f); return chkReturn }}
}

func (g *chk) stmt(d int) []chkStmt {
	switch k := g.r.Intn(20); {
	case k < 4:
		t := g.someType()
		return []chkStmt{g.declare(t, chkTyped(t, g.expr(t, 2)))}
	case k < 6:
		if v, ok := g.mutable(); ok {
			*v.changed = true
			if g.one(2) {
				e := chkTyped(v.t, g.expr(v.t, 2))
				return []chkStmt{chkLine(v.name+" = "+e.text, func(f *chkFrame) { f.v[v.name] = e.ev(f) })}
			}
			op, e := []string{"+", "-", "*"}[g.r.Intn(3)], g.expr(v.t, g.r.Intn(2))
			return []chkStmt{chkLine(v.name+" "+op+"= "+e.text, func(f *chkFrame) {
				x := f.v[v.name]
				f.v[v.name] = chkApply(v.t, op, x, e.ev(f))
			})}
		}
	case k == 6: // a result nothing reads still faults
		t := g.someType()
		e := chkTyped(t, g.expr(t, 2))
		return []chkStmt{chkLine("let _ = "+e.text, func(f *chkFrame) { e.ev(f) })}
	case k == 7 && g.local != "":
		i, a := g.expr(chkI64, 1), g.atom(chkI64)
		// not a variable alone: a change of it after the store is an error
		// (XO0520)
		b := chkExpr{"(" + a.text + ").wrapping_add(0)", false, a.ev}
		l := g.local
		if g.one(2) {
			return []chkStmt{chkLine(l+"["+i.text+"] = "+b.text, func(f *chkFrame) {
				n := i.ev(f)
				f.l[l][chkAt(f.l[l], n)] = b.ev(f)
			})}
		}
		return []chkStmt{chkLine(l+".push("+b.text+")", func(f *chkFrame) { f.l[l] = append(f.l[l], b.ev(f)) })}
	case k < 11 && d > 0:
		a := g.block(1+g.r.Intn(2), d-1)
		c := g.cond(1)
		if g.one(3) {
			return []chkStmt{chkIf(c, append(a, g.leave()), nil)}
		}
		if g.one(2) {
			return []chkStmt{chkIf(c, a, nil)}
		}
		return []chkStmt{chkIf(c, a, g.block(1+g.r.Intn(2), d-1))}
	case k < 13 && d > 0:
		return g.guarded(d)
	case k < 16 && d > 0 && g.loops < 2:
		return g.forRange(d)
	case k == 16 && d > 0 && g.loops < 2:
		return g.while(d)
	}
	return []chkStmt{g.mix(g.expr(chkI64, 2))}
}

// guarded reads a list beside an index a condition has checked.
func (g *chk) guarded(d int) []chkStmt {
	i, ok := g.variable(chkI64)
	if !ok {
		return nil
	}
	l := g.lists[g.r.Intn(len(g.lists))]
	lo, up := int64(g.r.Intn(3)), int64(g.r.Intn(3))
	c := chkCond{fmt.Sprintf("%s >= %d && %s < %s.len() - %d", i.text, lo, i.text, l, up), func(f *chkFrame) bool {
		return i.ev(f).Cmp(big.NewInt(lo)) >= 0 && i.ev(f).Cmp(big.NewInt(int64(len(f.l[l]))-up)) < 0
	}}
	at := func(k int64) chkExpr {
		op := "+"
		if k < 0 {
			op = "-"
		}
		ix := i.text
		if k != 0 {
			ix = fmt.Sprintf("%s %s %d", i.text, op, max(k, -k))
		}
		return chkExpr{l + "[" + ix + "]", false, func(f *chkFrame) *big.Int {
			n := chkApply(chkI64, op, i.ev(f), big.NewInt(max(k, -k)))
			return f.l[l][chkAt(f.l[l], n)]
		}}
	}
	a := []chkStmt{g.mix(at(int64(g.r.Intn(6)) - 2)), g.mix(at(int64(g.r.Intn(6)) - 2))}
	return []chkStmt{chkIf(c, append(a, g.block(1, d-1)...), nil)}
}

func (g *chk) forRange(d int) []chkStmt {
	a := g.atom(chkI64)
	var b chkExpr
	switch g.r.Intn(4) {
	case 0:
		a, b = g.literal(chkI64), g.length()
	case 1:
		b = chkBinary(chkI64, g.length(), "-", g.literal(chkI64))
		a = g.literal(chkI64)
	default:
		n := big.NewInt(int64(1 + g.r.Intn(12)))
		if a.lit {
			b = chkExpr{n.String(), true, func(*chkFrame) *big.Int { return n }}
		} else {
			b = chkBinary(chkI64, a, "+", chkExpr{n.String(), true, func(*chkFrame) *big.Int { return n }})
		}
	}
	dots, incl := "..", g.one(3)
	if incl {
		dots = "..="
	}
	i := g.name("i")
	g.vars = append(g.vars, chkVar{i, chkI64, false, nil})
	g.loops++
	body := g.block(1+g.r.Intn(3), d-1)
	g.loops--
	g.vars = g.vars[:len(g.vars)-1]
	use := g.mix(chkExpr{i, false, func(f *chkFrame) *big.Int { return f.v[i] }})
	body = append([]chkStmt{use}, body...)
	return []chkStmt{{func() []string {
		return append(append([]string{"for " + i + " in " + a.text + dots + b.text + " {"}, chkIndent(body)...), "}")
	}, func(f *chkFrame) chkCtl {
		x := new(big.Int).Set(a.ev(f))
		hi := b.ev(f)
		for ; x.Cmp(hi) < 0 || incl && x.Cmp(hi) == 0; x = new(big.Int).Add(x, big.NewInt(1)) {
			f.step()
			f.v[i] = x
			if c := chkRun(body, f); c == chkBreak {
				break
			} else if c == chkReturn {
				return c
			}
		}
		return chkNext
	}}}
}

// while counts a variable of its own up or down by a constant, so its
// step can pass the end of the type.
func (g *chk) while(d int) []chkStmt {
	t := g.someType()
	decl := g.declare(t, chkTyped(t, g.atom(t)))
	v := g.vars[len(g.vars)-1]
	*v.changed = true
	g.vars[len(g.vars)-1].mutable = false
	by, up := big.NewInt(int64(1+g.r.Intn(9))), g.one(2)
	lim := g.literal(t)
	if g.one(3) {
		lim = g.atom(t)
	}
	op, cmp := "-", ">"
	if up {
		op, cmp = "+", "<"
	}
	left := g.name("n")
	g.loops++
	body := g.block(1+g.r.Intn(2), d-1)
	g.loops--
	return []chkStmt{decl, {func() []string {
		out := []string{"var " + left + " = " + "0", "while " + v.name + " " + cmp + " " + lim.text + " && " + left + " < 40 {",
			"  " + left + " += 1", "  " + v.name + " " + op + "= " + by.String()}
		return append(append(out, chkIndent(body)...), "}")
	}, func(f *chkFrame) chkCtl {
		for n := 0; ; n++ {
			c := f.v[v.name].Cmp(lim.ev(f))
			if up && c >= 0 || !up && c <= 0 || n >= 40 {
				return chkNext
			}
			f.step()
			f.v[v.name] = chkApply(t, op, f.v[v.name], by)
			if c := chkRun(body, f); c == chkBreak {
				return chkNext
			} else if c == chkReturn {
				return c
			}
		}
	}}}
}

func chkCall(fn *chkFn, a, b, c *big.Int, xs []*big.Int, steps *int) *big.Int {
	f := &chkFrame{v: map[string]*big.Int{"a": a, "b": b, "c": c, "h": new(big.Int)}, l: map[string][]*big.Int{"xs": xs}, steps: steps}
	f.step()
	fn.body(f)
	return f.ret
}

func (g *chk) function(b *strings.Builder) {
	fn := &chkFn{name: g.name("f"), t: g.someType()}
	g.vars = []chkVar{{"a", chkI64, false, nil}, {"b", chkI64, false, nil}, {"c", fn.t, false, nil}}
	g.lists, g.local, g.loops = []string{"xs"}, "", 0
	var pre []chkStmt
	if g.one(3) {
		g.lists, g.local = append(g.lists, "ys"), "ys"
		pre = append(pre, chkLine("var ys = xs", func(f *chkFrame) { f.l["ys"] = append([]*big.Int(nil), f.l["xs"]...) }))
	}
	body := pre
	if g.loopy {
		for n := 1 + g.r.Intn(3); n > 0; n-- {
			body = append(body, g.kernel()...)
		}
		// a fault here would hide what the kernels computed
		if g.one(3) {
			body = append(body, g.block(1+g.r.Intn(2), 2)...)
		}
	} else {
		body = append(body, g.block(3+g.r.Intn(4), 3)...)
	}
	if g.local != "" {
		body = append(body, chkLine("ys.push(h)", func(f *chkFrame) { f.l["ys"] = append(f.l["ys"], f.v["h"]) }),
			g.mix(chkExpr{"ys.len()", false, func(f *chkFrame) *big.Int { return big.NewInt(int64(len(f.l["ys"]))) }}))
	}
	last := g.expr(chkI64, 1)
	if g.loopy && !g.one(4) {
		last = g.length()
	}
	fn.body = func(f *chkFrame) {
		if chkRun(body, f) != chkReturn {
			f.ret = chkMix(f.v["h"], last.ev(f))
		}
	}
	fmt.Fprintf(b, "fn %s(a: Int, b: Int, c: %s, xs: List[Int]) -> Int {\n  var h = 0\n  h = h.wrapping_add(a ^ b ^ Int(c & 1)).wrapping_add(xs.len())\n  h = 0\n", fn.name, fn.t.name)
	b.WriteString(strings.Join(chkIndent(body), "\n") + "\n  h.wrapping_mul(31).wrapping_add(" + last.text + ")\n}\n\n")
	g.fns = append(g.fns, fn)
}

func (g *chk) program(seed int64) (src, want string, ok bool) {
	var b, out strings.Builder
	fmt.Fprintf(&b, "// generated by progen.Checked, seed %d\n\nuse std/task\n\n", seed)
	b.WriteString(`fn arg(s: Str) -> Int {
  Int.parse(s) ?? 0
}

fn show(os: Os, name: Str, f: fn() -> Int) {
  match task.isolate(f) {
    Ok(v) => os.stdio.println("${name} ${v}")
    Err(Faulted(i)) => os.stdio.println("${name} fault ${i.msg}")
    Err(e) => os.stdio.println("${name} other ${e}")
  }
}

`)
	g.calm = g.one(2) || g.loopy && g.one(2)
	nf := 2 + g.r.Intn(3)
	for i := 0; i < nf; i++ {
		g.function(&b)
	}
	b.WriteString("fn main(os: Os) {\n")
	shown := 0
	lens := []int{0, 3, 1 + g.r.Intn(9), 8 + g.r.Intn(12)}
	if g.loopy {
		lens = append(lens, 16+g.r.Intn(20), 32+g.r.Intn(39))
	}
	for li := range lens {
		xs := []*big.Int{}
		var ts []string
		for n := lens[li]; n > 0; n-- {
			v := g.near(chkI64)
			xs, ts = append(xs, v), append(ts, `arg("`+v.String()+`")`)
		}
		// declared before its first call: a list whose every call is slow
		// would be an unused binding (XO0110, seed 320745)
		decl := fmt.Sprintf("  let xs%d: List[Int] = [%s]\n", li, strings.Join(ts, ", "))
		for _, fn := range g.fns {
			for k := 0; k < 4; k++ {
				p := []*big.Int{g.near(chkI64), g.near(chkI64), g.near(fn.t)}
				if g.one(2) {
					p[0] = big.NewInt(int64(g.r.Intn(len(xs) + 2)))
				}
				res, slow := chkResult(fn, p, xs)
				if slow {
					continue
				}
				var as []string
				for i, v := range p {
					s := `arg("` + v.String() + `")`
					if fold := g.one(4); fold && v.CmpAbs(chkI64.hi) <= 0 {
						s = "(" + v.String() + ")"
					}
					if i == 2 && fn.t != chkI64 {
						s = fn.t.name + "(" + s + ")"
						if v.Cmp(chkI64.hi) > 0 {
							s = "(UInt64(arg(\"" + chkI64.hi.String() + "\")) + UInt64(arg(\"" + new(big.Int).Sub(v, chkI64.hi).String() + "\")))"
							if new(big.Int).Sub(v, chkI64.hi).Cmp(chkI64.hi) > 0 {
								s = "UInt64(1) + UInt64(arg(\"" + chkI64.hi.String() + "\")) + UInt64(arg(\"" + chkI64.hi.String() + "\"))"
							}
						}
					}
					as = append(as, s)
				}
				b.WriteString(decl)
				decl = ""
				shown++
				name := fmt.Sprintf("%s.%d", fn.name, shown)
				fmt.Fprintf(&b, "  show(os, \"%s\", fn() { %s(%s, xs%d) })\n", name, fn.name, strings.Join(as, ", "), li)
				fmt.Fprintf(&out, "%s %s\n", name, res)
			}
		}
	}
	b.WriteString("}\n")
	return b.String(), out.String(), shown >= 8
}

// chkResult is what show prints for one call, or slow.
func chkResult(fn *chkFn, p, xs []*big.Int) (res string, slow bool) {
	defer func() {
		switch e := recover().(type) {
		case nil:
		case chkFault:
			res = "fault " + string(e)
		case chkSlow:
			slow = true
		default:
			panic(e)
		}
	}()
	steps := 0
	return chkCall(fn, p[0], p[1], p[2], xs, &steps).String(), false
}
