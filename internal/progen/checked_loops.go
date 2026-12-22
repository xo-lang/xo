package progen

import (
	"fmt"
	"math/big"
	"strings"
)

// CheckedLoops is the first seed whose programs also have loop kernels:
// reductions and element stores over lists of Int and UInt8, the loops a
// compiler unrolls and vectorizes, over lists of up to 70 elements.
const CheckedLoops = 1_000_000

// kernel is a loop over the function's lists, with its result mixed in.
func (g *chk) kernel() []chkStmt {
	var out []chkStmt
	bytes := g.one(3)
	src, t := g.lists[g.r.Intn(len(g.lists))], chkI64
	if bytes {
		t = chkSizes[3]
		z, from := g.name("z"), src
		out = append(out, chkStmt{func() []string {
			return []string{"var " + z + ": List[UInt8] = []", "for x in " + from + " {", "  " + z + ".push(UInt8(x & 255))", "}"}
		}, func(f *chkFrame) chkCtl {
			l := []*big.Int{}
			for _, x := range f.l[from] {
				f.step()
				l = append(l, new(big.Int).And(x, big.NewInt(255)))
			}
			f.l[z] = l
			return chkNext
		}})
		src = z
	}
	dst := g.name("d")
	store := bytes || g.one(2)
	if store {
		from := src
		out = append(out, chkLine("var "+dst+" = "+from, func(f *chkFrame) { f.l[dst] = append([]*big.Int(nil), f.l[from]...) }))
	}
	i := g.name("i")
	iv := chkExpr{i, false, func(f *chkFrame) *big.Int { return f.v[i] }}
	// the loop's bounds: mostly inside the list, sometimes past its end
	lo, up := int64(g.r.Intn(3)), int64(0)
	if lo == 2 {
		lo = int64(g.r.Intn(9))
	}
	if g.one(3) {
		up = int64(g.r.Intn(4))
	}
	hiText, hi := src+".len()", func(f *chkFrame) int64 { return int64(len(f.l[src])) - up }
	if up > 0 {
		hiText = fmt.Sprintf("%s.len() - %d", src, up)
	}
	if g.one(6) {
		n := int64(g.r.Intn(24))
		hiText, hi = fmt.Sprint(n), func(*chkFrame) int64 { return n }
	}
	at := func(l string) chkExpr {
		k := int64(0)
		if g.one(3) {
			k = int64(g.r.Intn(int(up)+1)) - int64(g.r.Intn(int(lo)+1))
		}
		if g.one(20) {
			k++
		}
		ix := i
		if k > 0 {
			ix = fmt.Sprintf("%s + %d", i, k)
		} else if k < 0 {
			ix = fmt.Sprintf("%s - %d", i, -k)
		}
		return chkExpr{l + "[" + ix + "]", false, func(f *chkFrame) *big.Int {
			return f.l[l][chkAt(f.l[l], new(big.Int).Add(f.v[i], big.NewInt(k)))]
		}}
	}
	inv := g.atom(t) // the same in every trip
	if t != chkI64 {
		inv = chkTyped(t, g.literal(t))
	}
	var elem func(d int) chkExpr
	elem = func(d int) chkExpr {
		if d <= 0 {
			switch k := g.r.Intn(7); {
			case k == 0 && !bytes:
				return iv
			case k == 1:
				return inv
			case k == 2 && store:
				return at(dst)
			}
			return at(src)
		}
		a, b := elem(d-1), elem(g.r.Intn(d))
		if g.one(2) {
			b = chkTyped(t, g.literal(t))
		}
		if !bytes && g.one(3) {
			m := g.r.Intn(3)
			return chkExpr{"(" + a.text + ")." + []string{"wrapping_add", "wrapping_mul", "min"}[m] + "(" + b.text + ")", false, func(f *chkFrame) *big.Int {
				x, y := a.ev(f), b.ev(f)
				switch m {
				case 0:
					return chkI64.wrap(new(big.Int).Add(x, y))
				case 1:
					return chkI64.wrap(new(big.Int).Mul(x, y))
				}
				if x.Cmp(y) < 0 {
					return x
				}
				return y
			}}
		}
		op := []string{"^", "&", "|", "^", "&", "|", "+", "-"}[g.r.Intn(8)]
		return chkBinary(t, a, op, b)
	}
	var body []chkStmt
	acc := g.name("s")
	at0 := big.NewInt(int64(g.r.Intn(3)))
	reduce := !store || g.one(2)
	if reduce {
		out = append(out, chkLine("var "+acc+" = "+at0.String(), func(f *chkFrame) { f.v[acc] = at0 }))
		el := elem(g.r.Intn(3))
		for !store && !strings.Contains(el.text, i) {
			el = elem(g.r.Intn(3)) // a loop that never reads its counter is an error (XO0110)
		}
		e := chkAsInt(t, el)
		var s chkStmt
		switch k := g.r.Intn(6); k {
		case 0, 1:
			op := []string{"+", "-"}[k]
			s = chkLine(acc+" "+op+"= "+e.text, func(f *chkFrame) { x := f.v[acc]; f.v[acc] = chkApply(chkI64, op, x, e.ev(f)) })
		case 2:
			s = chkLine(acc+" = "+acc+".wrapping_add("+e.text+")", func(f *chkFrame) {
				f.v[acc] = chkI64.wrap(new(big.Int).Add(f.v[acc], e.ev(f)))
			})
		case 3:
			s = chkLine(acc+" = "+acc+" ^ "+e.text, func(f *chkFrame) { f.v[acc] = new(big.Int).Xor(f.v[acc], e.ev(f)) })
		case 4:
			big2 := g.one(2)
			m := map[bool]string{true: "max", false: "min"}[big2]
			s = chkLine(acc+" = "+acc+"."+m+"("+e.text+")", func(f *chkFrame) {
				if y := e.ev(f); (y.Cmp(f.v[acc]) > 0) == big2 {
					f.v[acc] = y
				}
			})
		default:
			lim := g.literal(chkI64)
			c := chkCond{e.text + " > " + lim.text, func(f *chkFrame) bool { return e.ev(f).Cmp(lim.ev(f)) > 0 }}
			s = chkIf(c, []chkStmt{chkLine(acc+" += 1", func(f *chkFrame) { f.v[acc] = new(big.Int).Add(f.v[acc], big.NewInt(1)) })}, nil)
		}
		body = append(body, s)
	}
	if store {
		k := int64(0)
		if g.one(4) {
			k = -int64(g.r.Intn(int(lo) + 1))
		}
		e, ix := elem(1+g.r.Intn(2)), i
		if k < 0 {
			ix = fmt.Sprintf("%s - %d", i, -k)
		}
		body = append(body, chkLine(dst+"["+ix+"] = "+e.text, func(f *chkFrame) {
			v := e.ev(f)
			f.l[dst][chkAt(f.l[dst], new(big.Int).Add(f.v[i], big.NewInt(k)))] = v
		}))
	}
	out = append(out, chkStmt{func() []string {
		return append(append([]string{fmt.Sprintf("for %s in %d..%s {", i, lo, hiText)}, chkIndent(body)...), "}")
	}, func(f *chkFrame) chkCtl {
		for n, end := lo, hi(f); n < end; n++ {
			f.step()
			f.v[i] = big.NewInt(n)
			chkRun(body, f)
		}
		return chkNext
	}})
	if reduce {
		out = append(out, g.mix(chkExpr{acc, false, func(f *chkFrame) *big.Int { return f.v[acc] }}))
	}
	if store {
		text := "x"
		if bytes {
			text = "Int(x)"
		}
		out = append(out, chkStmt{func() []string {
			return []string{"for x in " + dst + " {", "  h = h.wrapping_mul(31).wrapping_add(" + text + ")", "}"}
		}, func(f *chkFrame) chkCtl {
			for _, x := range f.l[dst] {
				f.step()
				f.v["h"] = chkMix(f.v["h"], x)
			}
			return chkNext
		}})
	}
	return out
}
