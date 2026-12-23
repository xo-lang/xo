package progen

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/rand"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Bytes returns a program over Str, Bytes and Rune (std 2.2) and what it
// must print. Most values are empty, one byte or a few runes long, of any
// width and case, and a Bytes may hold invalid UTF-8; results become new
// receivers and arguments, so views of views meet appends and in place
// writes. Go's strings, bytes, unicode, utf8 and strconv packages, which
// std follows, are the model. Text covers views in lists, fields and `var`
// parameters; this covers the methods.
func Bytes(seed int64) (files map[string]string, want string) {
	for try := int64(0); ; try++ {
		g := &bytg{r: rand.New(rand.NewSource(seed*6211 + try))}
		if src, out, ok := g.program(seed); ok {
			return map[string]string{"xo.mod": "module example.com/bytes\n", "main.xo": src}, out
		}
	}
}

const bytHead = `fn q(s: Str) -> Str { s.quote() }

fn qb(b: Bytes) -> Str { b.quote() }

fn ql(xs: List[Str]) -> Str { "[" + xs.map(fn(x) { x.quote() }).join(" ") + "]" }

fn qlb(xs: List[Bytes]) -> Str { "[" + xs.map(fn(x) { x.quote() }).join(" ") + "]" }

fn qo(x: Str?) -> Str {
  match x {
    Some(s) => "some " + s.quote()
    None => "none"
  }
}

fn qob(x: Bytes?) -> Str {
  match x {
    Some(s) => "some " + s.quote()
    None => "none"
  }
}

fn qi(x: Int?) -> Str { "${x ?? -1}" }

fn q2(x: (Str, Str)?) -> Str {
  match x {
    Some(p) => p.0.quote() + "|" + p.1.quote()
    None => "none"
  }
}

fn q2b(x: (Bytes, Bytes)?) -> Str {
  match x {
    Some(p) => p.0.quote() + "|" + p.1.quote()
    None => "none"
  }
}

fn at(s: Str, n: Int) -> Int {
  var i = n % (s.len() + 1)
  while i < s.len() && Int(s.bytes()[i]) & 192 == 128 {
    i += 1
  }
  i
}

fn kind(r: Rune) -> Int {
  var k = 0
  for b in [r.is_digit(), r.is_letter(), r.is_space(), r.is_upper(), r.is_lower(), r.is_title(), r.is_punct(), r.is_control(), r.is_graphic(), r.is_mark(), r.is_symbol(), r.is_number(), r.is_print()] {
    k = k * 2 + (if b { 1 } else { 0 })
  }
  k
}

fn runes(xs: List[Rune]) -> Str {
  xs.map(fn(r) { "${kind(r)}:${r.utf8_len()}:${r.quote()}${r.to_lower()}${r.to_upper()}${r.to_title()}" }).join(" ").quote()
}

`

func bytKind(r rune) (k int) {
	for _, f := range []func(rune) bool{unicode.IsDigit, unicode.IsLetter, unicode.IsSpace, unicode.IsUpper, unicode.IsLower, unicode.IsTitle,
		unicode.IsPunct, unicode.IsControl, unicode.IsGraphic, unicode.IsMark, unicode.IsSymbol, unicode.IsNumber, unicode.IsPrint} {
		k *= 2
		if f(r) {
			k++
		}
	}
	return k
}

func bytRunes(rs []rune) string {
	var out []string
	for _, r := range rs {
		out = append(out, fmt.Sprintf("%d:%d:%s%c%c%c", bytKind(r), utf8.RuneLen(r), strconv.QuoteRune(r), unicode.ToLower(r), unicode.ToUpper(r), unicode.ToTitle(r)))
	}
	return strconv.Quote(strings.Join(out, " "))
}

func bytAt(s string, n int) int {
	i := n % (len(s) + 1)
	for i < len(s) && s[i]&192 == 128 {
		i++
	}
	return i
}

func bytList(xs []string) string {
	var q []string
	for _, x := range xs {
		q = append(q, strconv.Quote(x))
	}
	return "[" + strings.Join(q, " ") + "]"
}

func bytLines(s string) []string {
	if s == "" {
		return nil
	}
	xs := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	for i := range xs {
		xs[i] = strings.TrimSuffix(xs[i], "\r")
	}
	return xs
}

// bytPreds are predicates on a Rune, in Xo and in Go.
var bytPreds = []struct {
	text string
	f    func(rune) bool
}{
	{"fn(r) { r.is_space() }", unicode.IsSpace},
	{"fn(r) { r.is_letter() }", unicode.IsLetter},
	{"fn(r) { r.is_upper() }", unicode.IsUpper},
	{"fn(r) { !r.is_digit() }", func(r rune) bool { return !unicode.IsDigit(r) }},
	{"fn(r) { r.utf8_len() > 1 }", func(r rune) bool { return utf8.RuneLen(r) > 1 }},
	{"fn(_) { true }", func(rune) bool { return true }},
	{"fn(_) { false }", func(rune) bool { return false }},
}

var bytAtoms = []string{"", "a", "b", "A", " ", "\n", "\r\n", ",", "0", "é", "É", "ß", "ſ", "K", "k", "ǆ", "İ", "ı", "世", "😀", "\u0301", "\u2028", "\u00a0", "\ufffd",
	"\"", "\\", "\x00", "\x7f", "ab", "aa", "aaa", "abab", "Σσς", "a,b,,c", " x  y ", "0123456789abcdef", "ends in é", "the quick brown fox jumps"}

// bytV is a variable: a Str or a Bytes.
type bytV struct {
	name  string
	bytes bool
}

type bytFrame struct {
	v   map[string]string
	out *[]string
}

func bytFit(s string) string {
	if len(s) > 400 {
		panic(genLong{})
	}
	return s
}

type bytStmt struct {
	text string
	run  func(f *bytFrame)
}

type bytg struct {
	r  *rand.Rand
	n  int
	vs []bytV
}

// atom is a short random text, as a Go string and as an Xo literal.
func (g *bytg) atom() (string, string) {
	s := bytAtoms[g.r.Intn(len(bytAtoms))]
	for g.r.Intn(3) == 0 {
		s += bytAtoms[g.r.Intn(len(bytAtoms))]
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			fmt.Fprintf(&b, "\\%c", r)
		case r == '\n':
			b.WriteString("\\n")
		case r == '\r':
			b.WriteString("\\r")
		case unicode.IsPrint(r) && !unicode.IsMark(r):
			b.WriteRune(r)
		default:
			fmt.Fprintf(&b, "\\u{%x}", r)
		}
	}
	return s, `"` + b.String() + `"`
}

type bytE func(*bytFrame) string

// arg is a Str or Bytes expression: a literal, a variable or a slice.
func (g *bytg) arg(bytes bool) (string, bytE) {
	if g.r.Intn(2) == 0 {
		for range 4 {
			if v := g.vs[g.r.Intn(len(g.vs))]; v.bytes == bytes {
				return v.name, func(f *bytFrame) string { return f.v[v.name] }
			}
		}
	}
	s, lit := g.atom()
	if bytes {
		if g.r.Intn(3) == 0 { // the last sequence cut, or a byte that starts none
			if g.r.Intn(2) == 0 && s != "" {
				return fmt.Sprintf("%s.bytes()[..%d]", lit, len(s)-1), func(*bytFrame) string { return s[:len(s)-1] }
			}
			return lit + ".bytes() + Bytes.from_list([200, 128, 255])", func(*bytFrame) string { return s + "\xc8\x80\xff" }
		}
		lit += ".bytes()"
	}
	return lit, func(*bytFrame) string { return s }
}

func (g *bytg) stmt() []bytStmt {
	r := g.vs[g.r.Intn(len(g.vs))]
	x, by := r.name, r.bytes
	at := func(f *bytFrame) string { return f.v[x] }
	a, av := g.arg(by)
	b, bv := g.arg(by)
	c, cv := g.arg(false) // a set of runes
	n := g.r.Intn(5) - 1
	p := bytPreds[g.r.Intn(len(bytPreds))]
	quote, list, pair, opt := "q", "ql", "q2", "qo"
	if by {
		quote, list, pair, opt = "qb", "qlb", "q2b", "qob"
	}
	show := func(e string, val func(f *bytFrame) string) []bytStmt {
		return []bytStmt{{"out.push(" + e + ")", func(f *bytFrame) { *f.out = append(*f.out, val(f)) }}}
	}
	word := func(e string, val func(f *bytFrame) any) []bytStmt {
		return show("\"${"+x+"."+e+"}\"", func(f *bytFrame) string { return fmt.Sprint(val(f)) })
	}
	idx := func(e string, val func(f *bytFrame) int) []bytStmt {
		return show("qi("+x+"."+e+")", func(f *bytFrame) string { return fmt.Sprint(val(f)) })
	}
	// a new variable, printed, sometimes from a list's piece
	fresh := func(e string, bytes bool, val bytE) []bytStmt {
		g.n++
		v := bytV{fmt.Sprintf("v%d", g.n), bytes}
		g.vs = append(g.vs, v)
		qf := "q"
		if bytes {
			qf = "qb"
		}
		return []bytStmt{
			{"var " + v.name + " = " + e, func(f *bytFrame) { f.v[v.name] = bytFit(val(f)) }},
			{"out.push(" + qf + "(" + v.name + "))", func(f *bytFrame) { *f.out = append(*f.out, strconv.Quote(f.v[v.name])) }},
		}
	}
	str := func(e string, val bytE) []bytStmt { return fresh(x+"."+e, by, val) }
	zero := "\"-\""
	if by {
		zero += ".bytes()"
	}
	many := func(e string, val func(f *bytFrame) []string) []bytStmt {
		o := show(list+"("+x+"."+e+")", func(f *bytFrame) string { return bytList(val(f)) })
		if g.r.Intn(2) == 0 {
			o = append(o, fresh(x+"."+e+".last() ?? "+zero, by, func(f *bytFrame) string {
				if xs := val(f); len(xs) > 0 {
					return xs[len(xs)-1]
				}
				return "-"
			})...)
		}
		return o
	}
	cut := func(e string, val func(f *bytFrame) (string, bool)) []bytStmt {
		return show(opt+"("+x+"."+e+")", func(f *bytFrame) string {
			if s, ok := val(f); ok {
				return "some " + strconv.Quote(s)
			}
			return "none"
		})
	}
	utf := func(s string) string { return string([]rune(s)) }
	switch k := g.r.Intn(62); k {
	case 0:
		return word("len()", func(f *bytFrame) any { return len(at(f)) })
	case 1:
		return word("rune_count()", func(f *bytFrame) any { return utf8.RuneCountInString(at(f)) })
	case 2:
		return word("contains("+a+")", func(f *bytFrame) any { return strings.Contains(at(f), av(f)) })
	case 3:
		return word("starts_with("+a+")", func(f *bytFrame) any { return strings.HasPrefix(at(f), av(f)) })
	case 4:
		return word("ends_with("+a+")", func(f *bytFrame) any { return strings.HasSuffix(at(f), av(f)) })
	case 5, 6:
		return word("equal_fold("+a+")", func(f *bytFrame) any { return strings.EqualFold(at(f), av(f)) })
	case 7:
		return idx("find("+a+")", func(f *bytFrame) int { return strings.Index(at(f), av(f)) })
	case 8:
		return idx("rfind("+a+")", func(f *bytFrame) int { return strings.LastIndex(at(f), av(f)) })
	case 9:
		return word("count("+a+")", func(f *bytFrame) any { return strings.Count(at(f), av(f)) })
	case 10:
		return idx("find_any("+c+")", func(f *bytFrame) int { return strings.IndexAny(at(f), cv(f)) })
	case 11:
		return idx("rfind_any("+c+")", func(f *bytFrame) int { return strings.LastIndexAny(at(f), cv(f)) })
	case 12:
		return word("contains_any("+c+")", func(f *bytFrame) any { return strings.ContainsAny(at(f), cv(f)) })
	case 13:
		return idx("find_where("+p.text+")", func(f *bytFrame) int { return strings.IndexFunc(at(f), p.f) })
	case 14:
		return idx("rfind_where("+p.text+")", func(f *bytFrame) int { return strings.LastIndexFunc(at(f), p.f) })
	case 15, 16:
		return show(pair+"("+x+".cut("+a+"))", func(f *bytFrame) string {
			if u, w, ok := strings.Cut(at(f), av(f)); ok {
				return strconv.Quote(u) + "|" + strconv.Quote(w)
			}
			return "none"
		})
	case 17:
		return cut("cut_prefix("+a+")", func(f *bytFrame) (string, bool) { return strings.CutPrefix(at(f), av(f)) })
	case 18:
		return cut("cut_suffix("+a+")", func(f *bytFrame) (string, bool) { return strings.CutSuffix(at(f), av(f)) })
	case 19, 20:
		return many("split("+a+")", func(f *bytFrame) []string { return strings.Split(at(f), av(f)) })
	case 21:
		return many(fmt.Sprintf("split_n(%s, %d)", a, n), func(f *bytFrame) []string { return strings.SplitN(at(f), av(f), n) })
	case 22:
		return many("split_after("+a+")", func(f *bytFrame) []string { return strings.SplitAfter(at(f), av(f)) })
	case 23:
		return many(fmt.Sprintf("split_after_n(%s, %d)", a, n), func(f *bytFrame) []string { return strings.SplitAfterN(at(f), av(f), n) })
	case 24:
		return many("fields()", func(f *bytFrame) []string { return strings.Fields(at(f)) })
	case 25:
		return many("split_where("+p.text+")", func(f *bytFrame) []string { return strings.FieldsFunc(at(f), p.f) })
	case 26:
		return many("lines()", func(f *bytFrame) []string { return bytLines(at(f)) })
	case 27:
		return str("trim()", func(f *bytFrame) string { return strings.TrimSpace(at(f)) })
	case 28:
		return str("trim_prefix("+a+")", func(f *bytFrame) string { return strings.TrimPrefix(at(f), av(f)) })
	case 29:
		return str("trim_suffix("+a+")", func(f *bytFrame) string { return strings.TrimSuffix(at(f), av(f)) })
	case 30:
		return str("trim_start_chars("+c+")", func(f *bytFrame) string { return strings.TrimLeft(at(f), cv(f)) })
	case 31:
		return str("trim_end_chars("+c+")", func(f *bytFrame) string { return strings.TrimRight(at(f), cv(f)) })
	case 32:
		return str("trim_where("+p.text+")", func(f *bytFrame) string { return strings.TrimFunc(at(f), p.f) })
	case 33:
		return str("trim_start_where("+p.text+")", func(f *bytFrame) string { return strings.TrimLeftFunc(at(f), p.f) })
	case 34:
		return str("trim_end_where("+p.text+")", func(f *bytFrame) string { return strings.TrimRightFunc(at(f), p.f) })
	case 35:
		return str("to_lower()", func(f *bytFrame) string { return strings.ToLower(at(f)) })
	case 36:
		return str("to_upper()", func(f *bytFrame) string { return strings.ToUpper(at(f)) })
	case 37:
		return str("to_title()", func(f *bytFrame) string { return strings.ToTitle(at(f)) })
	case 38:
		return str("map_runes(fn(r) { if r.is_space() { None } else { Some(r.to_upper()) } })", func(f *bytFrame) string {
			return strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) {
					return -1
				}
				return unicode.ToUpper(r)
			}, at(f))
		})
	case 39, 40:
		return str("replace("+a+", "+b+")", func(f *bytFrame) string {
			if len(at(f))*len(bv(f)) > 4000 {
				panic(genLong{})
			}
			return strings.ReplaceAll(at(f), av(f), bv(f))
		})
	case 41:
		return str(fmt.Sprintf("replace_n(%s, %s, %d)", a, b, n), func(f *bytFrame) string { return strings.Replace(at(f), av(f), bv(f), n) })
	case 42:
		return str(fmt.Sprintf("repeat(%d)", n+1), func(f *bytFrame) string { return strings.Repeat(at(f), n+1) })
	case 43:
		return show("runes("+x+".runes())", func(f *bytFrame) string { return bytRunes([]rune(at(f))) })
	case 44, 45, 46:
		return fresh(x+" + "+a, by, func(f *bytFrame) string { return at(f) + av(f) })
	case 47, 48: // the variable itself grows
		return []bytStmt{{x + " = " + x + " + " + a, func(f *bytFrame) { f.v[x] = bytFit(at(f) + av(f)) }},
			{"out.push(" + quote + "(" + x + "))", func(f *bytFrame) { *f.out = append(*f.out, strconv.Quote(at(f))) }}}
	case 49, 50, 51: // a view
		m := g.r.Intn(40)
		switch ends := g.r.Intn(2); {
		case by && ends == 0:
			return fresh(fmt.Sprintf("%s[%d %% (%s.len() + 1)..]", x, m, x), by, func(f *bytFrame) string { return at(f)[m%(len(at(f))+1):] })
		case by:
			return fresh(fmt.Sprintf("%s[..%d %% (%s.len() + 1)]", x, m, x), by, func(f *bytFrame) string { return at(f)[:m%(len(at(f))+1)] })
		case ends == 0:
			return fresh(fmt.Sprintf("%s[at(%s, %d)..]", x, x, m), by, func(f *bytFrame) string { return at(f)[bytAt(at(f), m):] })
		}
		return fresh(fmt.Sprintf("%s[..at(%s, %d)]", x, x, m), by, func(f *bytFrame) string { return at(f)[:bytAt(at(f), m)] })
	case 52:
		op := []string{"<", "==", "<="}[g.r.Intn(3)]
		if by {
			op = "=="
		}
		return show("\"${"+x+" "+op+" "+a+"}\"", func(f *bytFrame) string {
			c := strings.Compare(at(f), av(f))
			return fmt.Sprint(op == "<" && c < 0 || op == "==" && c == 0 || op == "<=" && c <= 0)
		})
	}
	if !by {
		w := g.r.Intn(12)
		fill := []string{"*", "é", "世"}[g.r.Intn(3)]
		switch g.r.Intn(6) {
		case 0:
			return fresh(x+".bytes()", true, at)
		case 1:
			return fresh(fmt.Sprintf("%s.pad_left(%d, %q)", x, w, fill), false, func(f *bytFrame) string {
				return strings.Repeat(fill, max(0, w-utf8.RuneCountInString(at(f)))) + at(f)
			})
		case 2:
			return fresh(fmt.Sprintf("%s.pad_right(%d, %q)", x, w, fill), false, func(f *bytFrame) string {
				return at(f) + strings.Repeat(fill, max(0, w-utf8.RuneCountInString(at(f))))
			})
		case 3:
			return str("trim_chars("+c+")", func(f *bytFrame) string { return strings.Trim(at(f), cv(f)) })
		case 4: // a quoted text read back, and most texts, which are no literal
			e, val := x+".unquote()", at
			if g.r.Intn(2) == 0 {
				e, val = x+".quote().unquote()", func(f *bytFrame) string { return strconv.Quote(at(f)) }
			}
			return show("qo("+e+")", func(f *bytFrame) string {
				if s, err := strconv.Unquote(val(f)); err == nil && utf8.ValidString(s) {
					return "some " + strconv.Quote(s)
				}
				return "none"
			})
		}
		return fresh(x+".clone()", false, at)
	}
	m := g.r.Intn(40)
	switch g.r.Intn(13) {
	case 0:
		return show("qo("+x+".to_str())", func(f *bytFrame) string {
			if utf8.ValidString(at(f)) {
				return "some " + strconv.Quote(at(f))
			}
			return "none"
		})
	case 1:
		return fresh(x+".to_str_lossy()", false, func(f *bytFrame) string { return utf(at(f)) })
	case 2:
		return fresh(x+".to_valid_utf8("+c+")", false, func(f *bytFrame) string { return strings.ToValidUTF8(at(f), cv(f)) })
	case 3:
		return fresh(x+".to_hex()", false, func(f *bytFrame) string { return hex.EncodeToString([]byte(at(f))) })
	case 4:
		return fresh(x+".to_base64()", false, func(f *bytFrame) string { return base64.StdEncoding.EncodeToString([]byte(at(f))) })
	case 5:
		return show("qob(Bytes.from_hex("+x+".to_hex())) + qob(Bytes.from_base64("+x+".to_base64()))", func(f *bytFrame) string {
			return "some " + strconv.Quote(at(f)) + "some " + strconv.Quote(at(f))
		})
	case 6:
		g.n++
		d := fmt.Sprintf("d%d", g.n)
		return []bytStmt{{fmt.Sprintf("let %s = %s.decode_rune(%d %% (%s.len() + 1))", d, x, m, x), func(*bytFrame) {}},
			{fmt.Sprintf("out.push(\"${%s.0.quote()} ${%s.1}\")", d, d), func(f *bytFrame) {
				r, n := utf8.DecodeRuneInString(at(f)[m%(len(at(f))+1):])
				*f.out = append(*f.out, fmt.Sprintf("%s %d", strconv.QuoteRune(r), n))
			}}}
	case 7, 8, 9: // written in place: every other holder keeps its bytes
		w := []int{1, 2, 4, 8}[g.r.Intn(4)]
		val := g.r.Int63() - g.r.Int63()
		name := []string{"put_le", "put_be"}[g.r.Intn(2)]
		return []bytStmt{
			{fmt.Sprintf("if %s.len() >= %d {\n    %s.%s(%d %% (%s.len() - %d), %d, %d)\n  }", x, w, x, name, m, x, w-1, val, w), func(f *bytFrame) {
				s := []byte(at(f))
				if len(s) < w {
					return
				}
				p := s[m%(len(s)-w+1):][:w]
				for i := range w {
					p[i] = byte(val >> (8 * i))
				}
				if name == "put_be" {
					slices.Reverse(p)
				}
				f.v[x] = string(s)
			}},
			{"out.push(qb(" + x + "))", func(f *bytFrame) { *f.out = append(*f.out, strconv.Quote(at(f))) }}}
	case 10:
		return show("\"${"+x+".indexed().fold(0, fn(h, e) { h.wrapping_mul(31).wrapping_add(e.0 ^ Int(e.1)) })}\"", func(f *bytFrame) string {
			h := int64(0)
			for i, c := range []byte(at(f)) {
				h = h*31 + (int64(i) ^ int64(c))
			}
			return fmt.Sprint(h)
		})
	case 11:
		return fresh("Bytes.join(["+x+", "+a+", "+x+"], "+b+")", true, func(f *bytFrame) string { return strings.Join([]string{at(f), av(f), at(f)}, bv(f)) })
	}
	return show(x+".hex_dump().quote()", func(f *bytFrame) string { return strconv.Quote(hex.Dump([]byte(at(f)))) })
}

func (g *bytg) program(seed int64) (src, want string, ok bool) {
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
	fmt.Fprintf(&b, "// generated by progen.Bytes, seed %d\n\n%s", seed, bytHead)
	main.WriteString("fn main(os: Os) {\n  var out: List[Str] = []\n")
	for i := range 3 {
		g.vs = []bytV{{"s", false}, {"b", true}}
		var body []bytStmt
		for range 12 + g.r.Intn(12) {
			body = append(body, g.stmt()...)
		}
		for _, v := range g.vs { // every source, after its views changed
			f := "q"
			if v.bytes {
				f = "qb"
			}
			body = append(body, bytStmt{"out.push(" + f + "(" + v.name + "))", func(f *bytFrame) { *f.out = append(*f.out, strconv.Quote(f.v[v.name])) }})
		}
		fmt.Fprintf(&b, "fn f%d(s0: Str, b0: Bytes, var out: List[Str]) {\n  var s = s0\n  var b = b0\n", i)
		for _, s := range body {
			b.WriteString("  " + s.text + "\n")
		}
		b.WriteString("}\n\n")
		for range 3 {
			s, lit := g.atom()
			g.vs = []bytV{{"-", false}} // literals only
			be, bv := g.arg(true)
			f := &bytFrame{v: map[string]string{"s": s}, out: &out}
			f.v["b"] = bv(f)
			fmt.Fprintf(&main, "  f%d(%s, %s, out)\n", i, lit, be)
			for _, s := range body {
				s.run(f)
			}
		}
	}
	main.WriteString("  for l in out {\n    os.stdio.println(l)\n  }\n}\n")
	return b.String() + main.String(), strings.Join(out, "\n") + "\n", true
}
