// Reference for tests/30-regexp: Go's regexp (which std/regexp ports,
// spec/std.md 17).
//
//	compare gen DIR N SEED   write DIR/cases.txt (`id pattern subject repl`,
//	                         each hex, "-" for empty) and DIR/expect.txt
//	                         (`id.fn answer`, what main.xo prints)
//	compare time NAME        one timed operation, printing its digest
//
// Encodings (a subject over 1000 bytes has every answer but c and cd hashed): a Str is hex ("-" empty), an absent value "~", a list
// "[a,b]", a span "a:b". Functions (Xo name = Go):
//
//	c    compile = Compile: "OK" or
//	     "E msg" (msg hex: Go's Error() less "error parsing regexp: ",
//	     which is RegexErr.msg, spec 17)
//	cd   "${e}" of a RegexErr: `invalid regexp "PAT": msg` (spec 17);
//	     Go has no such text, built here with strconv.Quote
//	pat  pattern = String
//	im   is_match = MatchString
//	f    find = FindString (None when FindStringIndex is nil)
//	fi   find_index = FindStringIndex
//	fa   find_all = FindAllString(s, -1)
//	fai  find_all_index = FindAllStringIndex(s, -1)
//	cap  captures = FindStringSubmatch (None for a group whose index is -1)
//	capi captures_index = FindStringSubmatchIndex
//	capa captures_all = FindAllStringSubmatch(s, -1)
//	capai captures_all_index = FindAllStringSubmatchIndex(s, -1)
//	nm   named: SubexpNames of the leftmost match that took part, sorted;
//	     a repeated name keeps the last group that took part (std/regexp.xo's
//	     loop; Go has no such function)
//	ra   replace_all = ReplaceAllString
//	rl   replace_all_literal = ReplaceAllLiteralString
//	rw   replace_all_with(f) = ReplaceAllStringFunc, f(m) = "<" + m + ">"
//	sp   split = Split(s, -1)
//	q    quote(subject) = QuoteMeta, then that pattern's FindStringIndex
//	     of the subject (must be 0:len)
//
// Not in std/regexp (so not compared): the Bytes and Reader forms, a
// find_all limit n, Longest, LiteralPrefix, NumSubexp/SubexpNames/
// SubexpIndex, Expand, Match/MatchString (package level), MarshalText.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

func h(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

func list(xs []string) string { return "[" + strings.Join(xs, ",") + "]" }

func span(a, b int) string { return fmt.Sprintf("%d:%d", a, b) }

func spans(m []int) string {
	if m == nil {
		return "~"
	}
	var xs []string
	for i := 0; i+1 < len(m); i += 2 {
		if m[i] < 0 {
			xs = append(xs, "~")
		} else {
			xs = append(xs, span(m[i], m[i+1]))
		}
	}
	return list(xs)
}

func groups(s string, m []int) string {
	if m == nil {
		return "~"
	}
	var xs []string
	for i := 0; i+1 < len(m); i += 2 {
		if m[i] < 0 {
			xs = append(xs, "~")
		} else {
			xs = append(xs, h(s[m[i]:m[i+1]]))
		}
	}
	return list(xs)
}

// answers for one case, as main.xo prints them
func answers(id int, pat, subj, repl string, w *strings.Builder) {
	p := func(fn, ans string) {
		// a long subject's answers are hashed (sha: its first 16 hex digits)
		if len(subj) > 1000 && fn != "c" && fn != "cd" {
			ans = sha(ans)
		}
		fmt.Fprintf(w, "%d.%s %s\n", id, fn, ans)
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		msg := strings.TrimPrefix(err.Error(), "error parsing regexp: ")
		p("c", "E "+h(msg))
		p("cd", h("invalid regexp "+strconv.Quote(pat)+": "+msg))
		return
	}
	p("c", "OK")
	p("pat", h(re.String()))
	p("im", map[bool]string{true: "1", false: "0"}[re.MatchString(subj)])
	fi := re.FindStringIndex(subj)
	if fi == nil {
		p("f", "~")
		p("fi", "~")
	} else {
		p("f", h(re.FindString(subj)))
		p("fi", span(fi[0], fi[1]))
	}
	var xs []string
	for _, m := range re.FindAllString(subj, -1) {
		xs = append(xs, h(m))
	}
	p("fa", list(xs))
	xs = nil
	for _, m := range re.FindAllStringIndex(subj, -1) {
		xs = append(xs, span(m[0], m[1]))
	}
	p("fai", list(xs))
	sm := re.FindStringSubmatchIndex(subj)
	p("cap", groups(subj, sm))
	p("capi", spans(sm))
	xs = nil
	var ys []string
	for _, m := range re.FindAllStringSubmatchIndex(subj, -1) {
		xs = append(xs, groups(subj, m))
		ys = append(ys, spans(m))
	}
	p("capa", list(xs))
	p("capai", list(ys))
	if sm == nil {
		p("nm", "~")
	} else {
		named := map[string]string{}
		for i, n := range re.SubexpNames() {
			if n != "" && sm[2*i] >= 0 {
				named[n] = subj[sm[2*i]:sm[2*i+1]]
			}
		}
		var ks []string
		for k := range named {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		xs = nil
		for _, k := range ks {
			xs = append(xs, h(k)+"="+h(named[k]))
		}
		p("nm", list(xs))
	}
	p("ra", h(re.ReplaceAllString(subj, repl)))
	p("rl", h(re.ReplaceAllLiteralString(subj, repl)))
	p("rw", h(re.ReplaceAllStringFunc(subj, func(m string) string { return "<" + m + ">" })))
	xs = nil
	for _, x := range re.Split(subj, -1) {
		xs = append(xs, h(x))
	}
	p("sp", list(xs))
	q := regexp.QuoteMeta(subj)
	qr := regexp.MustCompile(q)
	qi := qr.FindStringIndex(subj)
	p("q", h(q)+" "+spans(qi))
}

// ---------------------------------------------------------------------------
// the generator

type gen struct {
	r     *rand.Rand
	names []string
	ncap  int
}

var lits = []string{"a", "a", "a", "b", "b", "c", "x", "A", "B", "0", "1", " ", "-", "_",
	"é", "É", "ж", "Ж", "σ", "Σ", "ς", "k", "K", "K", "s", "S", "ſ", "日", "😀", "ǅ", "ǆ", "Ǆ",
	"İ", "ı", "i", " ", "\t", "ß", "ẞ", "Ω", "ω", "Ω", "µ", "μ", "̀"}

var metas = []string{`\.`, `\*`, `\+`, `\?`, `\(`, `\)`, `\[`, `\]`, `\{`, `\}`, `\^`, `\$`, `\|`, `\\`, `\-`, `\/`, `\ `, `\#`, `\&`, `\~`, `\@`}

var escs = []string{`\d`, `\D`, `\w`, `\W`, `\s`, `\S`, `\n`, `\t`, `\r`, `\f`, `\v`, `\a`, `\x41`, `\x61`, `\x{3c3}`, `\x{1F600}`, `\x{212A}`,
	`\x{D800}`, `\x{10FFFF}`, `\101`, `\0`, `\07`, `\141`, `\x{0}`, `\x{000000041}`, `\z`}

// escapes Go refuses
var badEscs = []string{`\x7`, `\x{}`, `\x{110000}`, `\x{ 41}`, `\xZZ`, `\8`, `\1`, `\e`, `\cA`, `\Z`, `\G`, `\C`, `\X`, `\R`, `\K`, `\x{FFFFFFFFF}`}

var uclasses = []string{`\pL`, `\PL`, `\pN`, `\p{Greek}`, `\P{Greek}`, `\p{^Greek}`, `\P{^Greek}`, `\p{Lu}`, `\p{Ll}`, `\p{Lt}`, `\p{Han}`,
	`\p{Cyrillic}`, `\p{Latin}`, `\p{Mn}`, `\p{Zs}`, `\p{Any}`, `\p{Letter}`, `\p{Uppercase_Letter}`, `\p{Common}`, `\p{Inherited}`, `\p{Cs}`,
	`\p{Co}`, `\p{Cn}`, `\p{Assigned}`, `\p{Nd}`, `\p{So}`, `\p{Emoji}`, `\pX`, `\p{greek}`, `\p{Foo}`, `\p{L&}`, `\p`, `\p{`, `\pZ`, `\pP`, `\pC`, `\pM`, `\pS`, `\p{Cased_Letter}`, `\p{LC}`, `\p{punct}`, `\p{Punctuation}`}

var posix = []string{"alpha", "digit", "alnum", "space", "upper", "lower", "punct", "word", "xdigit", "ascii", "blank", "cntrl", "graph", "print", "foo"}

var flagSets = []string{"i", "m", "s", "U", "im", "is", "-i", "i-s", "ms", "imsU", "-m", "s-i", "i", "s", "U", "m", "-s", "iU", "x", "", "-", "i-", "--i", "ii", "P", "-U", "U-U"}

var names = []string{"n", "x", "foo", "a1", "_", "1", "N2", "foo", "n", "x", "n", "foo", "a1", "x", "n", "Ü", "a-b", ""}

func (g *gen) pick(xs []string) string { return xs[g.r.IntN(len(xs))] }

func (g *gen) chance(p float64) bool { return g.r.Float64() < p }

func (g *gen) lit() string {
	if g.chance(0.15) {
		return g.pick(metas)
	}
	return g.pick(lits)
}

func (g *gen) class() string {
	var b strings.Builder
	b.WriteString("[")
	if g.chance(0.3) {
		b.WriteString("^")
	}
	if g.chance(0.05) {
		b.WriteString("]")
	}
	n := 1 + g.r.IntN(4)
	for i := 0; i < n; i++ {
		switch g.r.IntN(9) {
		case 0, 1:
			b.WriteString(g.classLit())
		case 2, 3:
			lo, hi := g.classLit(), g.classLit()
			if lo > hi && g.chance(0.9) {
				lo, hi = hi, lo
			}
			if g.chance(0.5) {
				pairs := [][2]string{{"a", "c"}, {"a", "z"}, {"A", "Z"}, {"0", "9"}, {"α", "ω"}, {"Α", "Ω"}, {"а", "я"}, {"k", "s"}, {"\x00", "\U0010FFFF"}, {"a", "a"}, {"!", "/"}, {"é", "ê"}, {"J", "L"}}
				pp := pairs[g.r.IntN(len(pairs))]
				lo, hi = pp[0], pp[1]
			}
			b.WriteString(lo + "-" + hi)
		case 4:
			b.WriteString("[:" + g.pick(posix) + ":]")
		case 5:
			b.WriteString("[:^" + g.pick(posix) + ":]")
		case 6:
			b.WriteString(g.pick([]string{`\d`, `\D`, `\w`, `\W`, `\s`, `\S`, `\n`, `\x{3c3}`, `\-`, `\]`, `\[`, `\^`, `\b`, `\B`, `\.`, `\Q`}))
		case 7:
			b.WriteString(g.pick(uclasses))
		case 8:
			b.WriteString(g.pick([]string{"-", "^", "[", "$", ".", "*", "|", "(", "\\", "[:alpha:", "&&"}))
		}
	}
	if !g.chance(0.03) {
		b.WriteString("]")
	}
	return b.String()
}

func (g *gen) classLit() string {
	c := g.pick(lits)
	if c == "]" || c == "\\" || c == "-" || c == "^" || c == "[" {
		return `\` + c
	}
	return c
}

func (g *gen) count() string {
	ns := []int{0, 1, 2, 3, 5}
	if g.chance(0.04) {
		ns = []int{999, 1000, 1001, 100, 65536, 2147483648}
	}
	n := ns[g.r.IntN(len(ns))]
	switch g.r.IntN(5) {
	case 0:
		return fmt.Sprintf("{%d}", n)
	case 1:
		return fmt.Sprintf("{%d,}", n)
	case 2:
		m := n + g.r.IntN(3)
		if g.chance(0.1) {
			m = n - 1
		}
		return fmt.Sprintf("{%d,%d}", n, m)
	case 3:
		return g.pick([]string{"{", "{,3}", "{1", "{1,", "{a}", "{ 1}", "{1,2,3}", "{01}", "{-1}"})
	default:
		return fmt.Sprintf("{,%d}", n)
	}
}

func (g *gen) quant() string {
	switch g.r.IntN(14) {
	case 0, 1:
		return "*"
	case 2, 3:
		return "+"
	case 4, 5:
		return "?"
	case 6:
		return g.pick([]string{"*?", "+?", "??"})
	case 7, 8:
		q := g.count()
		if g.chance(0.25) {
			q += "?"
		}
		return q
	case 9:
		if g.chance(0.3) {
			return g.pick([]string{"**", "++", "*+", "?*", "{2}*", "*{2}", "+?+", "??*"})
		}
	}
	return ""
}

func (g *gen) group(depth int) string {
	inner := g.re(depth - 1)
	switch g.r.IntN(10) {
	case 0, 1, 2:
		g.ncap++
		return "(" + inner + ")"
	case 3, 4:
		return "(?:" + inner + ")"
	case 5:
		g.ncap++
		n := g.pick(names)
		g.names = append(g.names, n)
		return "(?P<" + n + ">" + inner + ")"
	case 6:
		g.ncap++
		n := g.pick(names)
		g.names = append(g.names, n)
		return "(?<" + n + ">" + inner + ")"
	case 7:
		return "(?" + g.pick(flagSets) + ":" + inner + ")"
	case 8:
		return "(?" + g.pick(flagSets) + ")(?:" + inner + ")"
	default:
		if g.chance(0.5) {
			return "()"
		}
		return g.pick([]string{"(", ")", "(?", "(?P", "(?P<n", "(?P=n)", "(?#c)", "(?=a)", "(?!a)", "(?<=a)", "(?P>n)", "(?'n'a)", "(?|a)", "(*", "(?i"}) + inner
	}
}

func (g *gen) atom(depth int) string {
	k := g.r.IntN(20)
	if depth > 0 && k < 5 {
		return g.group(depth)
	}
	switch {
	case k < 10:
		return g.lit()
	case k < 11:
		return "."
	case k < 13:
		if g.chance(0.12) {
			return g.pick(badEscs)
		}
		return g.pick(escs)
	case k < 14:
		return g.pick([]string{"^", "$", `\A`, `\z`, `\b`, `\B`})
	case k < 16:
		return g.class()
	case k < 17:
		return g.pick(uclasses)
	case k < 18:
		return `\Q` + g.lit() + g.lit() + g.pick([]string{`\E`, "", `\E`, `\\E`})
	default:
		return g.lit() + g.lit()
	}
}

func (g *gen) concat(depth int) string {
	var b strings.Builder
	n := g.r.IntN(5)
	if n == 0 && g.chance(0.5) {
		n = 1
	}
	for i := 0; i < n; i++ {
		b.WriteString(g.atom(depth))
		b.WriteString(g.quant())
	}
	return b.String()
}

func (g *gen) re(depth int) string {
	s := g.concat(depth)
	for g.chance(0.25) {
		s += "|" + g.concat(depth)
	}
	return s
}

func (g *gen) pattern() string {
	g.names = nil
	g.ncap = 0
	s := g.re(1 + g.r.IntN(3))
	if g.chance(0.15) {
		s = "(?" + g.pick(flagSets[:12]) + ")" + s
	}
	return s
}

// subject: runes from the pattern's own text and the literal set
func (g *gen) subject(pat string) string {
	if g.chance(0.08) {
		return ""
	}
	pr := []rune(pat)
	var b strings.Builder
	n := g.r.IntN(25)
	for i := 0; i < n; i++ {
		switch g.r.IntN(10) {
		case 0, 1, 2, 3:
			if len(pr) > 0 {
				b.WriteRune(pr[g.r.IntN(len(pr))])
				continue
			}
			fallthrough
		case 4, 5, 6, 7:
			b.WriteString(g.pick(lits))
		case 8:
			b.WriteString(g.pick([]string{"\n", "\r", "\r\n", " ", "�", "\x00", "\x7f", "\u0085", "Ⅻ", "٣", "ǈ", "🇫🇷", "\ufeff"}))
		default:
			b.WriteString(g.pick([]string{"aaa", "ab", "abc", "foo", "bar", "Foo", "ΣΑΣ", "σας", "日本", "  ", "a\nb", "xx", "KK", "kk"}))
		}
	}
	return b.String()
}

func (g *gen) repl() string {
	var b strings.Builder
	n := g.r.IntN(4)
	for i := 0; i < n; i++ {
		ns := append([]string{"1", "0", "2", "10", "1x", "n", "foo", "_", "a1", "x", "N2", "99", "é"}, g.names...)
		nm := ns[g.r.IntN(len(ns))]
		switch g.r.IntN(9) {
		case 0, 1:
			b.WriteString("$" + nm)
		case 2, 3:
			b.WriteString("${" + nm + "}")
		case 4:
			b.WriteString("$$")
		case 5:
			b.WriteString(g.pick([]string{"$", "${", "${}", "${1", "$}", "$ ", "${-}", "$\n", "$1$2", "${1}${2}"}))
		default:
			b.WriteString(g.pick([]string{"x", "-", "é", "<", ">", "\\1", "\\", " "}))
		}
	}
	return b.String()
}

// patterns at the limits, compile only (subject "-")
func limits() []string {
	var ps []string
	nest := func(open, close string, n int) string {
		return strings.Repeat(open, n) + "a" + strings.Repeat(close, n)
	}
	for _, n := range []int{998, 999, 1000, 1001, 2000} {
		ps = append(ps, nest("(", ")", n), nest("(?:", ")", n), nest("(?:", ")*", n), nest("(?i:", ")", n))
	}
	ps = append(ps, strings.Repeat("a*", 1000), "a"+strings.Repeat("|a", 1001), strings.Repeat("(a)", 1001), strings.Repeat("[a]", 2000),
		strings.Repeat("a?", 1000), "(a|b)"+strings.Repeat("{1,2}", 1), strings.Repeat("(?:a{2}){2}", 20))
	for _, q := range []string{"{1000}", "{1001}", "{0,1000}", "{1000,}", "{1000,1000}", "{999,1001}", "{1001,}", "{0,1001}", "{2147483647}", "{2147483648}", "{99999999999999999999}"} {
		ps = append(ps, "a"+q, "(ab)"+q, `\pL`+q)
	}
	ps = append(ps,
		"(a{1000}){1000}", "((a{1000}){1000}){1000}", "(((a{100}){100}){100}){100}", "((a{100}){100}){100}",
		"(?:(?:a{2}){1000}){1000}", "(?:a{1000}){3}", "((((((((((a{2}){2}){2}){2}){2}){2}){2}){2}){2}){2}){2}",
		"(?:(?:(?:(?:a{10}){10}){10}){10}){10}", "(?:(?:(?:(?:(?:(?:a{10}){10}){10}){10}){10}){10}){10}",
		"(?:"+strings.Repeat(`\pL`, 100)+"){1000}", "(?:"+strings.Repeat(`[\pL\pN]`, 50)+"){1000}",
		"(?i)"+strings.Repeat(`\pL`, 2000), strings.Repeat(`\pL`, 26000), strings.Repeat(`[\p{Any}]`, 3000),
		"(?:a{1000}){3355}", "(?:a{1000}){3356}", "(?:(?:a{1000}){1000}){4}")
	return ps
}

func cmdGen(dir string, n int, seed uint64) {
	g := &gen{r: rand.New(rand.NewPCG(seed, 0x5eed))}
	var cases, expect strings.Builder
	id := 0
	add := func(pat, subj, repl string) {
		id++
		fmt.Fprintf(&cases, "%d %s %s %s\n", id, h(pat), h(subj), h(repl))
		answers(id, pat, subj, repl, &expect)
	}
	for _, p := range limits() {
		add(p, "aaa", "$1")
	}
	// fixed: leftmost-first versus longest, empty matches, (?U)
	for _, c := range [][3]string{
		{"a|ab", "ab", "<$0>"}, {"ab|a", "ab", "<$0>"}, {"(a|ab)(c|bcd)", "abcd", "$1-$2"}, {"(a+)(a*)", "aaaa", "$2$1"},
		{"(?U)(a+)(a*)", "aaaa", "$2$1"}, {"(?U)a+?", "aaa", "x"}, {"a*", "baaac", "-"}, {"a*?", "baaac", "-"}, {"", "日本語", "|"},
		{"x*", "日本語", "|"}, {`\b`, "ab cd", "|"}, {`\B`, "ab cd", "|"}, {"(?m)^", "a\nb\n", ">"}, {"(?m)$", "a\nb\n", "<"},
		{"$", "a\nb\n", "<"}, {`(?s).`, "a\nb", "."}, {"(?i)k", "kKK", "x"}, {"(?i)σ", "σΣς", "x"}, {"(?i)ß", "ßẞss", "x"},
		{"(a)|(b)", "b", "[$1|$2]"}, {"(?P<y>a)|(?P<y>b)", "b", "[${y}]"}, {"(?P<y>a)?(?P<y>b)", "ab", "[${y}]"},
		{"(a)(b)?", "a", "$1$2$3"}, {"(a){0}", "a", "$1"}, {"(?:(a)|b)+", "ab", "$1"}, {"(a*)+", "b", "$1"}, {"(a*)*", "b", "$1"},
		{"(a|b)*", "abab", "$1"}, {",", "a,b,,c,", ""}, {"", "abc", ""}, {"x*", "axbxxc", ""}, {"a", "", ""}, {"", "", "x"},
		{"(?i)ǅ", "ǄǅǆDž", "_"}, {`[[:^alpha:]\d]`, "a1 b", "_"}, {`\pN+`, "Ⅻ٣12", "_"}, {`\p{Greek}+`, "αβγ abc ΑΒΓ", "_"},
	} {
		add(c[0], c[1], c[2])
	}
	for i := 0; i < n; i++ {
		p := g.pattern()
		subj := g.subject(p)
		if g.chance(0.04) {
			// long: past the bit-state backtracker's limit (256K bits of
			// instructions times input bytes), so the Pike VM runs
			var b strings.Builder
			for b.Len() < 3000+g.r.IntN(12000) {
				b.WriteString(g.subject(p))
			}
			subj = b.String()
		}
		add(p, subj, g.repl())
	}
	must(os.WriteFile(filepath.Join(dir, "cases.txt"), []byte(cases.String()), 0o644))
	must(os.WriteFile(filepath.Join(dir, "expect.txt"), []byte(expect.String()), 0o644))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// ---------------------------------------------------------------------------
// timing: the same inputs as main.xo's `time NAME`

// lcg: the bytes main.xo's lcg makes
func lcg(n int) []byte {
	b := make([]byte, n)
	x := uint64(25)
	for i := range b {
		x = x*6364136223846793005 + 1442695040888963407
		b[i] = byte(x >> 56)
	}
	return b
}

// text over an alphabet, from lcg
func text(n int, alpha []string) string {
	var b strings.Builder
	for _, c := range lcg(n) {
		b.WriteString(alpha[int(c)%len(alpha)])
	}
	return b.String()
}

func sha(s string) string {
	x := sha256.Sum256([]byte(s))
	return hex.EncodeToString(x[:])[:16]
}

func words(n int) []string {
	var ws []string
	for i := 0; i < n; i++ {
		ws = append(ws, fmt.Sprintf("w%dq%d", i*7919%100003, i))
	}
	return ws
}

func timed(name string) string {
	base, size := name, 0
	if i := strings.LastIndexAny(name, "_"); i >= 0 {
		base = name[:i]
		fmt.Sscanf(name[i+1:], "%d", &size)
	}
	idx := func(re *regexp.Regexp, s string) string {
		m := re.FindAllStringIndex(s, -1)
		last := "~"
		if len(m) > 0 {
			last = span(m[len(m)-1][0], m[len(m)-1][1])
		}
		return fmt.Sprintf("%d %s", len(m), last)
	}
	switch base {
	case "nested": // (a*)*b on a^n: no match
		re := regexp.MustCompile(`(a*)*b`)
		s := strings.Repeat("a", size)
		return fmt.Sprintf("%v %s", re.MatchString(s), spans(re.FindStringSubmatchIndex(s)))
	case "altrep": // (a|aa)*c on a^n
		re := regexp.MustCompile(`(a|aa)*c`)
		return fmt.Sprintf("%v", re.MatchString(strings.Repeat("a", size)))
	case "xplus": // (x+x+)+y on x^n
		re := regexp.MustCompile(`(x+x+)+y`)
		return idx(re, strings.Repeat("x", size))
	case "caps": // groups on a long input (past the backtracker's limit)
		re := regexp.MustCompile(`(a+)(b+)?(c*)`)
		s := text(size, []string{"a", "b", "c", "d"})
		return sha(fmt.Sprint(re.FindAllStringSubmatchIndex(s, -1)))
	case "rep1000": // a{1000} over a long input
		re := regexp.MustCompile(`a{1000}`)
		return idx(re, strings.Repeat("a", size)+"b")
	case "bigalt": // 2000 words alternated over text of words
		re := regexp.MustCompile(`\b(?:` + strings.Join(words(2000), "|") + `)\b`)
		ws := words(4000)
		var b strings.Builder
		for _, c := range lcg(size / 8) {
			b.WriteString(ws[int(c)*16%len(ws)])
			b.WriteString(" ")
		}
		return idx(re, b.String())
	case "unicode":
		re := regexp.MustCompile(`\p{Greek}+\pL*`)
		return idx(re, text(size, []string{"α", "b", "日", " ", "Ж", "Ω", "😀", "1"}))
	case "fold":
		re := regexp.MustCompile(`(?i)σ+k`)
		return idx(re, text(size, []string{"σ", "Σ", "ς", "k", "K", "K", "x"}))
	case "empty": // a*? : an empty match at every position
		re := regexp.MustCompile(`a*?`)
		s := text(size, []string{"a", "b", "é"})
		return idx(re, s) + " " + sha(strings.Join(re.Split(s, -1), "|"))
	case "replace":
		re := regexp.MustCompile(`(\w+)@(\w+)`)
		s := text(size, []string{"a", "b", "@", " ", "1"})
		return sha(re.ReplaceAllString(s, "${2}:$1"))
	case "prefix": // a literal prefix: the prefix scan runs once per match
		re := regexp.MustCompile(`a`)
		return idx(re, strings.Repeat("ab", size/2))
	case "dotstar": // .*.*=.* style, no match, on a long line
		re := regexp.MustCompile(`.*.*=.*;`)
		return fmt.Sprintf("%v", re.MatchString(strings.Repeat("x=", size/2)))
	case "compile1m": // (?:a{1000}){1000}: a million instructions
		re, err := regexp.Compile(strings.Repeat(`(?:[a-c]{1000})`, 300))
		if err != nil {
			return "E"
		}
		return fmt.Sprintf("%v", re.MatchString("ab"))
	case "toolarge":
		_, err := regexp.Compile(`((a{1000}){1000}){1000}`)
		return fmt.Sprint(err != nil)
	case "deep":
		_, err := regexp.Compile(strings.Repeat("(", 1000) + "a" + strings.Repeat(")", 1000))
		return fmt.Sprint(err == nil)
	case "runes":
		_, err := regexp.Compile(strings.Repeat(`\pL`, 26000))
		return fmt.Sprint(err != nil)
	case "longpat": // a 100k-byte literal alternation compiled and used once
		re := regexp.MustCompile(strings.Join(words(size), "|"))
		return idx(re, strings.Join(words(size), " "))
	}
	return "unknown " + name
}

// ---------------------------------------------------------------------------
// ucd: Unicode classes and case folding, every name Go knows

// subjects: "all" every code point but the surrogates; "bnd" every
// boundary of Go's tables (lo-1, lo, hi, hi+1) and every 61st code point;
// "c:LO" the case-folding candidates (runes SimpleFold moves) and then the
// 256 code points from LO
var subjects = map[string]string{}

func ucdSubject(kind string, cand string) string {
	if s, ok := subjects[kind]; ok {
		return s
	}
	s := ucdSubject1(kind, cand)
	if kind == "all" || kind == "bnd" || kind == "c:0" {
		subjects[kind] = s
	}
	return s
}

func ucdSubject1(kind string, cand string) string {
	var b strings.Builder
	add := func(r rune) {
		if r >= 0 && r <= unicode.MaxRune && (r < 0xd800 || r > 0xdfff) {
			b.WriteRune(r)
		}
	}
	switch {
	case kind == "all":
		for r := rune(0); r <= unicode.MaxRune; r++ {
			add(r)
		}
	case kind == "bnd":
		set := map[rune]bool{}
		mark := func(t *unicode.RangeTable) {
			for _, x := range t.R16 {
				for _, r := range []rune{rune(x.Lo) - 1, rune(x.Lo), rune(x.Hi), rune(x.Hi) + 1} {
					set[r] = true
				}
			}
			for _, x := range t.R32 {
				for _, r := range []rune{rune(x.Lo) - 1, rune(x.Lo), rune(x.Hi), rune(x.Hi) + 1} {
					set[r] = true
				}
			}
		}
		for _, t := range unicode.Categories {
			mark(t)
		}
		for _, t := range unicode.Scripts {
			mark(t)
		}
		for r := rune(0); r <= unicode.MaxRune; r += 61 {
			set[r] = true
		}
		var rs []rune
		for r := range set {
			rs = append(rs, r)
		}
		sort.Slice(rs, func(i, j int) bool { return rs[i] < rs[j] })
		for _, r := range rs {
			add(r)
		}
	case strings.HasPrefix(kind, "c:"):
		lo, _ := strconv.Atoi(kind[2:])
		b.WriteString(cand)
		for r := rune(lo); r < rune(lo)+256; r++ {
			add(r)
		}
	}
	return b.String()
}

// canonical: regexp/syntax's canonicalName (Go 1.25): case and _ - space
// ignored
func canonical(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c == '_' || c == '-' || c == ' ' {
			continue
		}
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

// ranges: a class body of t's code points
func ranges(t *unicode.RangeTable) string {
	var b strings.Builder
	put := func(lo, hi, st uint32) {
		if st == 1 {
			fmt.Fprintf(&b, `\x{%x}-\x{%x}`, lo, hi)
			return
		}
		for r := lo; r <= hi; r += st {
			fmt.Fprintf(&b, `\x{%x}`, r)
		}
	}
	for _, x := range t.R16 {
		put(uint32(x.Lo), uint32(x.Hi), uint32(x.Stride))
	}
	for _, x := range t.R32 {
		put(x.Lo, x.Hi, x.Stride)
	}
	return b.String()
}

func ucdAnswer(re *regexp.Regexp, s string) string {
	m := re.FindAllStringIndex(s, -1)
	var xs []string
	for _, x := range m {
		xs = append(xs, span(x[0], x[1]))
	}
	return fmt.Sprintf("%d %s", len(m), sha(strings.Join(xs, ",")))
}

func cmdUcd(dir string) {
	var cb strings.Builder
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.SimpleFold(r) != r {
			cb.WriteRune(r)
		}
	}
	cand := cb.String()
	var names []string
	for n := range unicode.Categories {
		names = append(names, n)
	}
	for n := range unicode.Scripts {
		names = append(names, n)
	}
	for n := range unicode.CategoryAliases {
		names = append(names, n)
	}
	names = append(names, "Any", "Assigned", "ASCII", "LC", "L&", "Greek_", "greek", "GREEK", "Old Italic", "old-italic", "oLD_iTALIC",
		"Uppercase Letter", "uppercaseletter", "Lu", "lu", "LU", "Unknown", "Zzzz", "Grek", "Cased-Letter", "_Lu", "L u", "Nonexistent", "")
	sort.Strings(names)
	var cases, expect, later strings.Builder
	id := 0
	add := func(pat, kind string) {
		id++
		fmt.Fprintf(&cases, "%d %s %s\n", id, h(pat), kind)
		re, err := regexp.Compile(pat)
		if err != nil && strings.Contains(pat, `\p{`) || err != nil && strings.Contains(pat, `\P{`) {
			// Go 1.25 and 1.26 refuse a script whose name has an
			// underscore (\p{Old_Italic}): canonicalName drops it and only
			// the categories had a canonical alias map. Go 1.27 adds one for
			// the scripts; the answer it gives is listed in later.txt.
			i := strings.Index(pat, "{")
			name := pat[i+1 : len(pat)-1]
			for sn, t := range unicode.Scripts {
				if canonical(sn) == canonical(name) {
					cls := "[" + ranges(t) + "]"
					if strings.Contains(pat, `\P{`) {
						cls = "[^" + ranges(t) + "]"
					}
					re2 := regexp.MustCompile(pat[:strings.Index(pat, `\`)] + cls)
					fmt.Fprintf(&later, "%d %s\n", id, ucdAnswer(re2, ucdSubject(kind, cand)))
				}
			}
		}
		if err != nil {
			fmt.Fprintf(&expect, "%d E %s\n", id, h(strings.TrimPrefix(err.Error(), "error parsing regexp: ")))
			return
		}
		fmt.Fprintf(&expect, "%d %s\n", id, ucdAnswer(re, ucdSubject(kind, cand)))
	}
	for _, n := range names {
		add(`\p{`+n+`}`, "bnd")
		add(`\P{`+n+`}`, "bnd")
		add(`(?i)\p{`+n+`}`, "bnd")
	}
	for _, n := range []string{"L", "Lu", "Ll", "Lt", "Lm", "Lo", "M", "N", "Nd", "P", "S", "Z", "C", "Cn", "Co", "Cf", "Greek", "Han", "Latin", "Common", "Inherited", "Any", "Assigned", "ASCII"} {
		add(`\p{`+n+`}+`, "all")
		add(`(?i)[^\p{`+n+`}]+`, "all")
	}
	for _, c := range []string{"alpha", "digit", "alnum", "space", "upper", "lower", "punct", "word", "xdigit", "ascii", "blank", "cntrl", "graph", "print"} {
		add(`[[:`+c+`:]]`, "c:0")
		add(`(?i)[[:`+c+`:]]`, "c:0")
		add(`[[:^`+c+`:]]`, "c:0")
	}
	for _, c := range []string{`\d`, `\w`, `\s`, `\D`, `\W`, `\S`, `.`, `(?s).`, `(?i)\w`, `(?i)\W`, `\b`, `\B`, `(?i)[^k]`} {
		add(c, "c:0")
	}
	// (?i) of every candidate as a literal and of every block as a range
	for _, r := range cand {
		add("(?i)"+regexp.QuoteMeta(string(r)), "c:0")
	}
	for lo := 0; lo <= unicode.MaxRune; lo += 256 {
		if lo >= 0xd800 && lo < 0xe000 {
			continue
		}
		add(fmt.Sprintf(`(?i)[\x{%x}-\x{%x}]`, lo, lo+255), fmt.Sprintf("c:%d", lo))
	}
	must(os.WriteFile(filepath.Join(dir, "ucd.txt"), []byte(cases.String()), 0o644))
	must(os.WriteFile(filepath.Join(dir, "later.txt"), []byte(later.String()), 0o644))
	must(os.WriteFile(filepath.Join(dir, "ucd-cand.txt"), []byte(cand), 0o644))
	must(os.WriteFile(filepath.Join(dir, "ucd-bnd.txt"), []byte(ucdSubject("bnd", cand)), 0o644))
	must(os.WriteFile(filepath.Join(dir, "ucd-expect.txt"), []byte(expect.String()), 0o644))
}

func main() {
	switch {
	case len(os.Args) == 5 && os.Args[1] == "gen":
		n, _ := strconv.Atoi(os.Args[3])
		seed, _ := strconv.ParseUint(os.Args[4], 10, 64)
		cmdGen(os.Args[2], n, seed)
	case len(os.Args) == 3 && os.Args[1] == "ucd":
		cmdUcd(os.Args[2])
	case len(os.Args) == 3 && os.Args[1] == "time":
		fmt.Println(timed(os.Args[2]))
	default:
		fmt.Fprintln(os.Stderr, "usage: compare gen DIR N SEED | compare time NAME")
		os.Exit(2)
	}
}
