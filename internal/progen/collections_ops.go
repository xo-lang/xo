package progen

import (
	"fmt"
	"slices"
	"strings"
)

// expr is a random call on v that leaves it as it is; o is another value
// of the same type.
func (g *colg) expr(v, o colVar) colE {
	x, y, t := v.name, o.name, v.t
	at := func(f *colFrame) *colV { return f.v[x] }
	c := int64(g.r.Intn(9))
	es, ev := g.elem(t.a)
	k := g.id(t.a)
	b := func(text string, val func(f *colFrame) bool) colE {
		return colE{text, nil, func(f *colFrame) *colV { return colB(val(f)) }}
	}
	num := func(text string, val func(f *colFrame) int64) colE {
		return colE{text, nil, func(f *colFrame) *colV { return colI(val(f)) }}
	}
	of := func(text string, u *colT, val func(f *colFrame) *colV) colE { return colE{text, u, val} }
	list := func(a *colT) *colT { return &colT{k: colList, a: a} }
	word := &colT{k: colInt}
	odd := func(e *colV) bool { return colK(e)&3 != c&3 }
	oddS := fmt.Sprintf("fn(e) { k%d(e) & 3 != %d }", k, c&3)
	switch g.r.Intn(8) { // what every one of the three has
	case 0:
		return num(x+".len()", func(f *colFrame) int64 { return int64(len(at(f).sub)) })
	case 1:
		return b(x+" == "+y, func(f *colFrame) bool { return at(f).eq(f.v[y]) })
	case 2:
		if t.k != colList || g.r.Intn(2) == 0 {
			return b(x+".contains("+es+")", func(f *colFrame) bool { return at(f).find(ev(f)) >= 0 })
		}
	}
	u := g.typ(1)
	if t.k == colSet || !t.a.ord() {
		u = g.key(1)
	}
	mu := g.id(u)
	switch t.k {
	case colSet:
		switch g.r.Intn(11) {
		case 0:
			return of(x+".union("+y+")", t, func(f *colFrame) *colV { return colMk(colSet, slices.Concat(at(f).sub, f.v[y].sub)) })
		case 1:
			return of(x+".intersect("+y+")", t, func(f *colFrame) *colV {
				s := at(f)
				return s.keep(func(i int) bool { return f.v[y].find(s.sub[i]) >= 0 })
			})
		case 2:
			return of(x+".difference("+y+")", t, func(f *colFrame) *colV {
				s := at(f)
				return s.keep(func(i int) bool { return f.v[y].find(s.sub[i]) < 0 })
			})
		case 3:
			return b(x+".is_subset("+y+")", func(f *colFrame) bool {
				return !slices.ContainsFunc(at(f).sub, func(e *colV) bool { return f.v[y].find(e) < 0 })
			})
		case 4:
			return b(x+".intersects("+y+")", func(f *colFrame) bool {
				return slices.ContainsFunc(at(f).sub, func(e *colV) bool { return f.v[y].find(e) >= 0 })
			})
		case 5, 6:
			return of(x+".to_list()", list(t.a), func(f *colFrame) *colV { return colL(at(f).sub...) })
		case 7:
			return b(x+".any("+oddS+")", func(f *colFrame) bool { return slices.ContainsFunc(at(f).sub, odd) })
		case 8:
			return b(x+".all("+oddS+")", func(f *colFrame) bool {
				return !slices.ContainsFunc(at(f).sub, func(e *colV) bool { return !odd(e) })
			})
		case 9:
			return of(x+".filter("+oddS+")", t, func(f *colFrame) *colV {
				s := at(f)
				return s.keep(func(i int) bool { return odd(s.sub[i]) })
			})
		}
		return of(fmt.Sprintf("%s.map(fn(e) { mk%d(k%d(e) + %d) })", x, mu, k, c), &colT{k: colSet, a: u}, func(f *colFrame) *colV {
			var vs []*colV
			for _, e := range at(f).sub {
				vs = append(vs, colOf(u, colK(e)+c))
			}
			return colMk(colSet, vs)
		})
	case colMap:
		kb := g.id(t.b)
		two := fmt.Sprintf("fn(q, e) { (k%d(q) ^ k%d(e)) & 3 != %d }", k, kb, c&3)
		okAt := func(m *colV, i int) bool { return (colK(m.sub[i])^colK(m.val[i]))&3 != c&3 }
		vs, vv := g.elem(t.b)
		get := func(f *colFrame) *colV {
			m := at(f)
			i := m.find(ev(f))
			return colAt(i >= 0, func() *colV { return m.val[i] })
		}
		switch g.r.Intn(11) {
		case 0, 1:
			return of(x+".get("+es+")", nil, get)
		case 2:
			return of(x+".get("+es+") ?? "+vs, nil, func(f *colFrame) *colV {
				if o := get(f); len(o.sub) == 1 {
					return o.sub[0]
				}
				return vv(f)
			})
		case 3:
			return of(x+".keys()", list(t.a), func(f *colFrame) *colV { return colL(at(f).sub...) })
		case 4:
			return of(x+".values()", list(t.b), func(f *colFrame) *colV { return colL(at(f).val...) })
		case 5:
			return of(x+".entries()", list(&colT{k: colTup, a: t.a, b: t.b}), func(f *colFrame) *colV {
				o := colL()
				for i, e := range at(f).sub {
					o.sub = append(o.sub, colTu(e, at(f).val[i]))
				}
				return o
			})
		case 6:
			return of(x+".filter("+two+")", t, func(f *colFrame) *colV {
				m := at(f)
				return m.keep(func(i int) bool { return okAt(m, i) })
			})
		case 7, 8:
			return of(fmt.Sprintf("%s.map(fn(q, e) { mk%d(k%d(q) ^ k%d(e)) })", x, mu, k, kb), &colT{k: colMap, a: t.a, b: u}, func(f *colFrame) *colV {
				o := &colV{k: colMap, sub: at(f).sub}
				for i, e := range at(f).sub {
					o.val = append(o.val, colOf(u, colK(e)^colK(at(f).val[i])))
				}
				return o
			})
		case 9:
			all := g.r.Intn(2) == 0
			name := map[bool]string{true: "all", false: "any"}[all]
			return b(x+"."+name+"("+two+")", func(f *colFrame) bool {
				for i := range at(f).sub {
					if okAt(at(f), i) != all {
						return !all
					}
				}
				return all
			})
		}
		return of(x+".clone()", t, at)
	}
	// a List: a and z are bounds inside it
	ord := t.a.ord()
	n := g.r.Intn(35)
	for !ord && (n < 9 || n == 26) { // no order, and no hash on the native backends yet
		n = g.r.Intn(35)
	}
	lo := func(f *colFrame) int { return len(at(f).sub) / 3 }
	hi := func(f *colFrame) int { return (len(at(f).sub) + 1) / 2 }
	loS, hiS := x+".len() / 3", "("+x+".len() + 1) / 2"
	byK := func(p, q *colV) int { return cmpInt(colK(p), colK(q)) }
	sorted := func(f *colFrame, cmp func(p, q *colV) int) *colV {
		s := slices.Clone(at(f).sub)
		slices.SortStableFunc(s, cmp)
		return colL(s...)
	}
	best := func(f *colFrame, cmp func(p, q *colV) int, sign int) *colV {
		var o *colV
		for _, e := range at(f).sub {
			if o == nil || cmp(e, o)*sign > 0 {
				o = e
			}
		}
		return colAt(o != nil, func() *colV { return o })
	}
	idx := func(i int) *colV { return colAt(i >= 0, func() *colV { return colI(int64(i)) }) }
	kf := fmt.Sprintf("fn(e) { k%d(e) }", k)
	kc := fmt.Sprintf("fn(p, q) { k%d(p).cmp(k%d(q)) }", k, k)
	mod := func(e *colV) int64 { return colK(e) & 3 }
	switch n {
	case 0, 1:
		return of(x+".sort()", t, func(f *colFrame) *colV { return sorted(f, (*colV).cmp) })
	case 2:
		return of(fmt.Sprintf("%s.sort_with(fn(p, q) { k%d(q).cmp(k%d(p)).then(p.cmp(q)) })", x, k, k), t, func(f *colFrame) *colV {
			return sorted(f, func(p, q *colV) int {
				if c := byK(q, p); c != 0 {
					return c
				}
				return p.cmp(q)
			})
		})
	case 3:
		return of(x+".sort().binary_search("+es+")", nil, func(f *colFrame) *colV {
			i, ok := slices.BinarySearchFunc(sorted(f, (*colV).cmp).sub, ev(f), (*colV).cmp)
			return colTu(colI(int64(i)), colB(ok))
		})
	case 4:
		return of(x+".max()", nil, func(f *colFrame) *colV { return best(f, (*colV).cmp, 1) })
	case 5:
		return of(x+".min()", nil, func(f *colFrame) *colV { return best(f, (*colV).cmp, -1) })
	case 6:
		return b(x+".is_sorted()", func(f *colFrame) bool { return slices.IsSortedFunc(at(f).sub, (*colV).cmp) })
	case 7:
		return b(x+" < "+y, func(f *colFrame) bool { return at(f).cmp(f.v[y]) < 0 })
	case 8:
		return of(x+".sort().dedup()", t, func(f *colFrame) *colV { return colL(slices.CompactFunc(sorted(f, (*colV).cmp).sub, (*colV).eq)...) })
	case 9:
		return of(x+".sort_by("+kf+")", t, func(f *colFrame) *colV { return sorted(f, byK) })
	case 10:
		return of(x+".sort_by_desc("+kf+")", t, func(f *colFrame) *colV { return sorted(f, func(p, q *colV) int { return byK(q, p) }) })
	case 11:
		return of(x+".filter("+oddS+")", t, func(f *colFrame) *colV { return at(f).keep(func(i int) bool { return odd(at(f).sub[i]) }) })
	case 12, 13:
		return of(fmt.Sprintf("%s.map(fn(e) { mk%d(k%d(e) + %d) })", x, mu, k, c), list(u), func(f *colFrame) *colV {
			o := colL()
			for _, e := range at(f).sub {
				o.sub = append(o.sub, colOf(u, colK(e)+c))
			}
			return o
		})
	case 14:
		return of(fmt.Sprintf("%s.filter_map(fn(e) { if k%d(e) & 1 == %d { None } else { Some((e, mk%d(k%d(e)))) } })", x, k, c&1, mu, k),
			list(&colT{k: colTup, a: t.a, b: u}), func(f *colFrame) *colV {
				o := colL()
				for _, e := range at(f).sub {
					if colK(e)&1 != c&1 {
						o.sub = append(o.sub, colTu(e, colOf(u, colK(e))))
					}
				}
				return o
			})
	case 15:
		return of(x+".indexed()", list(&colT{k: colTup, a: word, b: t.a}), func(f *colFrame) *colV {
			o := colL()
			for i, e := range at(f).sub {
				o.sub = append(o.sub, colTu(colI(int64(i)), e))
			}
			return o
		})
	case 16, 17: // by a word, or by a whole value made of it
		key, kt, kv := fmt.Sprintf("k%d(e) & 3", k), word, func(e *colV) *colV { return colI(mod(e)) }
		if n == 17 && u.ord() {
			key, kt, kv = fmt.Sprintf("mk%d(k%d(e) & 3)", mu, k), u, func(e *colV) *colV { return colOf(u, mod(e)) }
		}
		return of(x+".group_by(fn(e) { "+key+" })", list(&colT{k: colTup, a: kt, b: t}), func(f *colFrame) *colV {
			m := &colV{k: colMap}
			for _, e := range at(f).sub {
				q := kv(e)
				if i := m.find(q); i >= 0 {
					m.val[i] = colL(append(slices.Clone(m.val[i].sub), e)...)
				} else {
					m.sub, m.val = append(m.sub, q), append(m.val, colL(e))
				}
			}
			o := colL()
			for i, q := range m.sub {
				o.sub = append(o.sub, colTu(q, m.val[i]))
			}
			return o
		})
	case 18:
		return of(x+".reverse()", t, func(f *colFrame) *colV {
			s := slices.Clone(at(f).sub)
			slices.Reverse(s)
			return colL(s...)
		})
	case 19:
		return of(x+" + "+y, t, func(f *colFrame) *colV { return colL(slices.Concat(at(f).sub, f.v[y].sub)...) })
	case 20:
		return of(fmt.Sprintf("%s[%s..%s]", x, loS, hiS), t, func(f *colFrame) *colV { return colL(at(f).sub[lo(f):hi(f)]...) })
	case 21:
		return of(fmt.Sprintf("%s.splice(%s, %s, %s)", x, loS, hiS, y), t, func(f *colFrame) *colV {
			s := at(f).sub
			return colL(slices.Concat(s[:lo(f)], f.v[y].sub, s[hi(f):])...)
		})
	case 22:
		w := int(c)%4 + 1
		return of(fmt.Sprintf("%s.chunks(%d)", x, w), list(t), func(f *colFrame) *colV {
			o := colL()
			for p := range slices.Chunk(at(f).sub, w) {
				o.sub = append(o.sub, colL(p...))
			}
			return o
		})
	case 23:
		return of(fmt.Sprintf("List.concat([%s, %s, %s])", x, y, x), t, func(f *colFrame) *colV {
			return colL(slices.Concat(at(f).sub, f.v[y].sub, at(f).sub)...)
		})
	case 24:
		return of(x+".dedup()", t, func(f *colFrame) *colV { return colL(slices.CompactFunc(slices.Clone(at(f).sub), (*colV).eq)...) })
	case 25:
		return of(fmt.Sprintf("%s.dedup_by(fn(p, q) { k%d(p) & 3 == k%d(q) & 3 })", x, k, k), t, func(f *colFrame) *colV {
			o := colL()
			for i, e := range at(f).sub {
				if i == 0 || mod(e) != mod(at(f).sub[i-1]) {
					o.sub = append(o.sub, e)
				}
			}
			return o
		})
	case 26:
		return of(x+".to_set()", &colT{k: colSet, a: t.a}, func(f *colFrame) *colV { return colMk(colSet, at(f).sub) })
	case 27:
		return of(x+".index_of("+es+")", nil, func(f *colFrame) *colV { return idx(at(f).find(ev(f))) })
	case 28:
		return of(x+".position("+oddS+")", nil, func(f *colFrame) *colV { return idx(slices.IndexFunc(at(f).sub, odd)) })
	case 29:
		return of(x+".find("+oddS+")", nil, func(f *colFrame) *colV {
			i := slices.IndexFunc(at(f).sub, odd)
			return colAt(i >= 0, func() *colV { return at(f).sub[i] })
		})
	case 30:
		return of(x+".max_by("+kc+")", nil, func(f *colFrame) *colV { return best(f, byK, 1) })
	case 31:
		return of(x+".min_by("+kc+")", nil, func(f *colFrame) *colV { return best(f, byK, -1) })
	case 32:
		return num(fmt.Sprintf("%s.fold(%d, fn(h, e) { h.wrapping_mul(31).wrapping_add(k%d(e)) })", x, c, k), func(f *colFrame) int64 {
			h := c
			for _, e := range at(f).sub {
				h = h*31 + colK(e)
			}
			return h
		})
	case 33:
		return of(fmt.Sprintf("(%s.first(), %s.last(), %s.get(%d))", x, x, x, c), nil, func(f *colFrame) *colV {
			s := at(f).sub
			get := func(i int) *colV { return colAt(i >= 0 && i < len(s), func() *colV { return s[i] }) }
			return colL3(get(0), get(len(s)-1), get(int(c)))
		})
	}
	return b(x+".all("+oddS+")", func(f *colFrame) bool {
		return !slices.ContainsFunc(at(f).sub, func(e *colV) bool { return !odd(e) })
	})
}

func colL3(a, b, c *colV) *colV { return &colV{k: colTup, sub: []*colV{a, b, c}} }

func cmpInt(a, b int64) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}

// change is a random statement that changes v in place.
func (g *colg) change(v, o colVar) colStmt {
	x, t := v.name, v.t
	at := func(f *colFrame) *colV { return f.v[x] }
	es, ev := g.elem(t.a)
	k := g.id(t.a)
	do := func(run func(f *colFrame), text ...string) colStmt { return colStmt{text, run} }
	// what a call returns is printed
	r := g.name("r")
	ret := func(call string, run func(f *colFrame) *colV) colStmt {
		return do(func(f *colFrame) { f.print(run(f)) }, "let "+r+" = "+call, colPrint(r))
	}
	take := func(f *colFrame, i int) *colV {
		return colAt(i >= 0 && i < len(at(f).sub), func() *colV {
			s := at(f)
			f.set(x, s.del(i))
			if s.k == colMap {
				return s.val[i]
			}
			return s.sub[i]
		})
	}
	if t.k == colSet {
		if g.r.Intn(2) == 0 {
			return do(func(f *colFrame) { f.set(x, colMk(colSet, append(slices.Clone(at(f).sub), ev(f)))) }, x+".add("+es+")")
		}
		return ret(x+".remove("+es+")", func(f *colFrame) *colV { return colB(len(take(f, at(f).find(ev(f))).sub) == 1) })
	}
	if t.k == colMap {
		vs, vv := g.elem(t.b)
		switch g.r.Intn(6) {
		case 0:
			return do(func(f *colFrame) { f.set(x, at(f).put(ev(f), vv(f))) }, x+".put("+es+", "+vs+")")
		case 1:
			return do(func(f *colFrame) { f.set(x, at(f).put(ev(f), vv(f))) }, x+"["+es+"] = "+vs)
		case 2:
			return ret(x+".remove("+es+")", func(f *colFrame) *colV { return take(f, at(f).find(ev(f))) })
		case 3:
			return do(func(f *colFrame) {
				m := at(f)
				for i, e := range f.v[o.name].sub {
					m = m.put(e, f.v[o.name].val[i])
				}
				f.set(x, m)
			}, x+".extend("+o.name+")")
		}
		kb := g.id(t.b)
		return ret(fmt.Sprintf("%s.update(%s, %s, fn(var e) {\n    let was = e\n    e = mk%d(k%d(e) + 5)\n    was\n  })", x, es, vs, kb, kb), func(f *colFrame) *colV {
			was := vv(f)
			q := ev(f)
			if i := at(f).find(q); i >= 0 {
				was = at(f).val[i]
			}
			f.set(x, at(f).put(q, colOf(t.b, colK(was)+5)))
			return was
		})
	}
	sorted := func(cmp func(p, q *colV) int) func(*colFrame) {
		return func(f *colFrame) {
			s := slices.Clone(at(f).sub)
			slices.SortStableFunc(s, cmp)
			f.set(x, colL(s...))
		}
	}
	byK := func(p, q *colV) int { return cmpInt(colK(p), colK(q)) }
	c := g.r.Intn(6)
	n := g.r.Intn(16)
	for !t.a.ord() && n < 3 {
		n = g.r.Intn(16)
	}
	switch n {
	case 0:
		return do(sorted((*colV).cmp), x+".sort_in_place()")
	case 1, 2: // a heap: only the order it drains in is specified
		h, e := g.name("h"), g.name("e")
		return do(func(f *colFrame) {
			s := append(slices.Clone(at(f).sub), ev(f))
			slices.SortStableFunc(s, (*colV).cmp)
			f.set(x, colL(s...))
		}, "var "+h+" = "+x, h+".heapify()", h+".heap_push("+es+")", x+".clear()",
			"while let Some("+e+") = "+h+".heap_pop() {", "  "+x+".push("+e+")", "}")
	case 3, 4, 5:
		return do(func(f *colFrame) { f.set(x, colL(append(slices.Clone(at(f).sub), ev(f))...)) }, x+".push("+es+")")
	case 6:
		return ret(x+".pop()", func(f *colFrame) *colV { return take(f, len(at(f).sub)-1) })
	case 7:
		return do(func(f *colFrame) { f.set(x, colL(at(f).sub[:min(c, len(at(f).sub))]...)) }, fmt.Sprintf("%s.truncate(%d)", x, c))
	case 8, 9:
		return do(func(f *colFrame) {
			s := at(f).sub
			f.set(x, colL(slices.Insert(slices.Clone(s), len(s)/2, ev(f))...))
		}, x+".insert("+x+".len() / 2, "+es+")")
	case 10, 11:
		i, a := g.name("i"), g.name("a")
		return do(func(f *colFrame) {
			if n := len(at(f).sub); n > 0 {
				f.print(take(f, c%n).sub[0])
			}
		}, "if !"+x+".is_empty() {", fmt.Sprintf("  let %s = %d %% %s.len()", i, c, x), "  let "+a+" = "+x+".remove_at("+i+")", "  "+colPrint(a), "}")
	case 12, 13: // one element replaced by a value made of it
		i := g.name("i")
		return do(func(f *colFrame) {
			if n := len(at(f).sub); n > 0 {
				s := slices.Clone(at(f).sub)
				s[c%n] = colOf(t.a, colK(s[c%n])+int64(c))
				f.set(x, colL(s...))
			}
		}, "if !"+x+".is_empty() {", fmt.Sprintf("  let %s = %d %% %s.len()", i, c, x), fmt.Sprintf("  %s[%s] = mk%d(k%d(%s[%s]) + %d)", x, i, k, k, x, i, c), "}")
	case 14:
		return do(sorted(byK), fmt.Sprintf("%s.sort_in_place_by(fn(e) { k%d(e) })", x, k))
	}
	return do(sorted(func(p, q *colV) int { return byK(q, p) }), fmt.Sprintf("%s.sort_in_place_with(fn(p, q) { k%d(q).cmp(k%d(p)) })", x, k, k))
}

func colPrint(x string) string { return "out.push(show(\"${" + x + ":?}\"))" }

func colRun(ss []colStmt, f *colFrame) {
	for _, s := range ss {
		*f.steps++
		s.run(f)
	}
}

func colLines(ss []colStmt) []string {
	var out []string
	for _, s := range ss {
		for _, l := range s.text {
			for _, l := range strings.Split(l, "\n") {
				out = append(out, "  "+l)
			}
		}
	}
	return out
}

// block is n random statements over vs and the values they make.
func (g *colg) block(vs []colVar, n, d, fn int) []colStmt {
	vs = append([]colVar(nil), vs...)
	outer := len(vs)
	var out []colStmt
	add := func(run func(*colFrame), text ...string) { out = append(out, colStmt{text, run}) }
	show := func(x string) { add(func(f *colFrame) { f.print(f.v[x]) }, colPrint(x)) }
	for ; n > 0; n-- {
		v := vs[g.r.Intn(len(vs))]
		o, x := v, v.name // another value of v's type, or v itself
		for _, w := range vs {
			if w.name != x && w.t.String() == v.t.String() && g.r.Intn(3) > 0 {
				o = w
			}
		}
		switch g.r.Intn(12) {
		case 0, 1, 2, 3:
			e := g.expr(v, o)
			w := colVar{g.name("v"), e.t}
			set := func(f *colFrame) { f.set(w.name, e.val(f)) }
			if e.t != nil && g.r.Intn(3) > 0 {
				typ := ""
				if g.r.Intn(2) == 0 {
					typ = ": " + e.t.String()
				}
				add(set, "var "+w.name+typ+" = "+e.text)
				vs = append(vs, w)
				out = append(out, g.change(w, w))
			} else {
				add(set, "let "+w.name+" = "+e.text)
			}
			show(w.name)
		case 4, 5, 6:
			out = append(out, g.change(v, o))
		case 7: // a copy, then both change
			w := colVar{g.name("c"), v.t}
			add(func(f *colFrame) { f.set(w.name, f.v[x]) }, "var "+w.name+" = "+x)
			vs = append(vs, w)
			out = append(out, g.change(v, w), g.change(w, v))
			show(x)
		case 8: // a loop reads v as it was while its body changes it
			if d == 0 {
				n++
				continue
			}
			e, w := g.name("e"), g.name("w")
			was := len(g.words)
			g.words = append(g.words, w)
			in := append([]colStmt{g.change(v, o)}, g.block(vs, g.r.Intn(2), d-1, fn)...)
			g.words = g.words[:was]
			head, word := "for "+e+" in "+x+" {", fmt.Sprintf("k%d(%s)", g.id(v.t.a), e)
			if v.t.k == colMap {
				head, word = "for ("+e+", "+e+"v) in "+x+" {", word+fmt.Sprintf(" ^ k%d(%sv)", g.id(v.t.b), e)
			}
			add(func(f *colFrame) {
				s := f.v[x]
				for i, y := range s.sub {
					f.n[w] = colK(y)
					if s.k == colMap {
						f.n[w] ^= colK(s.val[i])
					}
					f.n[w] &= 63
					f.print(colI(f.n[w]))
					colRun(in, f)
				}
			}, append(append([]string{head, "  let " + w + " = (" + word + ") & 63", "  " + colPrint(w)}, colLines(in)...), "}")...)
		case 9:
			if d == 0 {
				n++
				continue
			}
			p, q := g.block(vs, g.r.Intn(2)+1, d-1, fn), g.block(vs, g.r.Intn(2)+1, d-1, fn)
			text := append([]string{"if " + x + ".len() & 1 == 0 {"}, colLines(p)...)
			text = append(append(text, "} else {"), colLines(q)...)
			add(func(f *colFrame) {
				if len(f.v[x].sub)&1 == 0 {
					colRun(p, f)
				} else {
					colRun(q, f)
				}
			}, append(text, "}")...)
		case 10: // two copies in a map, one changed there (passing x to update
			// would be a store, after which XO0520 forbids x's own changes)
			m, i := g.name("m"), g.name("i")
			ch := g.change(colVar{i, v.t}, colVar{i, v.t})
			for strings.Contains(strings.Join(ch.text, " "), "out.push") { // a closure captures out by value
				ch = g.change(colVar{i, v.t}, colVar{i, v.t})
			}
			text := append([]string{"var " + m + " = {1: " + x + ", 2: " + x + "}", m + fmt.Sprintf(".update(1, mk%d(1), fn(var %s) {", g.id(v.t), i)}, colLines([]colStmt{ch})...)
			add(func(f *colFrame) {
				f.set(i, f.v[x])
				ch.run(f)
				f.set(m, &colV{k: colMap, sub: []*colV{colI(1), colI(2)}, val: []*colV{f.v[i], f.v[x]}})
				f.print(f.v[m])
			}, append(text, "})", colPrint(m))...)
		default:
			ks := []int{}
			for i, c := range g.fns[:fn] {
				if c.t.String() == v.t.String() {
					ks = append(ks, i)
				}
			}
			if len(ks) == 0 || g.calls == 0 {
				if g.r.Intn(4) > 0 {
					n++
				}
				continue
			}
			g.calls--
			k := ks[g.r.Intn(len(ks))]
			c := g.fns[k]
			us, uv := g.elem(c.u)
			word, wv := g.word()
			w := colVar{g.name("u"), c.u}
			add(func(f *colFrame) {
				in := &colFrame{v: map[string]*colV{"t": f.v[x], "u": uv(f)}, n: map[string]int64{"k": wv(f)}, out: f.out, steps: f.steps}
				colRun(c.body, in)
				f.set(x, in.v["t"])
				f.set(w.name, in.v["u"])
			}, fmt.Sprintf("var %s = f%d(%s, %s, %s, out)", w.name, k, x, us, word))
			vs = append(vs, w)
		}
	}
	for _, v := range vs[outer:] {
		show(v.name)
	}
	return out
}

func (g *colg) program(seed int64) (src, want string, ok bool) {
	defer func() {
		if e := recover(); e != nil {
			if _, long := e.(genLong); !long {
				panic(e)
			}
			ok = false
		}
	}()
	var b, main strings.Builder
	var out []string
	steps := 0
	main.WriteString("fn main(os: Os) {\n  var out: List[Str] = []\n")
	n := 2 + g.r.Intn(4)
	shared := g.coll()
	for i := range n {
		fn := &colFn{t: g.coll(), u: g.coll()}
		if g.r.Intn(2) == 0 {
			fn.t = shared
		}
		g.calls, g.words = 2, []string{"k"}
		fn.body = g.block([]colVar{{"t", fn.t}, {"u", fn.u}}, 5+g.r.Intn(7), 2, i)
		g.fns = append(g.fns, fn)
		fmt.Fprintf(&b, "fn f%d(var t: %s, u0: %s, k: Int, var out: List[Str]) -> %s {\n  var u = u0\n%s\n  u\n}\n\n",
			i, fn.t, fn.u, fn.u, strings.Join(colLines(fn.body), "\n"))
	}
	for i, fn := range g.fns {
		for range 2 {
			p, q, k := int64(g.r.Intn(64)), int64(g.r.Intn(64)), int64(g.r.Intn(64))
			x, y := g.name("a"), g.name("b")
			f := &colFrame{v: map[string]*colV{"t": colOf(fn.t, p), "u": colOf(fn.u, q)}, n: map[string]int64{"k": k}, out: &out, steps: &steps}
			colRun(fn.body, f)
			f.print(f.v["t"])
			f.print(f.v["u"])
			fmt.Fprintf(&main, "  var %s = mk%d(%d)\n  let %s = f%d(%s, mk%d(%d), %d, out)\n  %s\n  %s\n",
				x, g.id(fn.t), p, y, i, x, g.id(fn.u), q, k, colPrint(x), colPrint(y))
		}
	}
	main.WriteString("  for l in out {\n    os.stdio.println(l)\n  }\n}\n")
	head := fmt.Sprintf("// generated by progen.Collections, seed %d\n\n", seed)
	return head + colTypes + g.helpers.String() + b.String() + main.String(), strings.Join(out, "\n") + "\n", true
}
