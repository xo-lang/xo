//go:debug randseednop=0

// The Go side of tests/34-net-parse: generates the cases, answers them
// with Go's packages, and checks Xo's answers.
//
//	compare gen DIR N      write DIR/cases.txt (KIND id args...) and
//	                       DIR/expect.txt (id fields...); N scales the count
//	compare check DIR      compare DIR/xo.txt with expect.txt (crashes and
//	                       hangs in DIR/bad); exit 1 on a difference
//	compare time NAME      one large operation, printing a digest
//
// Every argument and field is hex ("-" for empty). An expected field "*"
// is not compared: a difference the spec documents (spec.txt names each,
// with the section).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func h(s string) string {
	if s == "" {
		return "-"
	}
	return hex.EncodeToString([]byte(s))
}

func unh(s string) string {
	if s == "-" {
		return ""
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(s)
	}
	return string(b)
}

func b2s(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func itoa(i int64) string { return strconv.FormatInt(i, 10) }

// SKIP is an expected field that is not compared.
const SKIP = "*"

type gen struct {
	r      *rand.Rand
	cases  *bufio.Writer
	expect *bufio.Writer
	spec   *bufio.Writer
	alts   *bufio.Writer
	n      int
}

// alt records another answer for the last case: what Go gives with a
// filed bug's behavior, which known() accepts as that bug.
func (g *gen) alt(fields []string) {
	fmt.Fprintf(g.alts, "%d", g.n)
	for _, f := range fields {
		fmt.Fprintf(g.alts, " %s", h(f))
	}
	fmt.Fprintln(g.alts)
}

// add writes one case: its kind, args, and Go's fields.
func (g *gen) add(kind string, args []string, fields []string) {
	g.n++
	fmt.Fprintf(g.cases, "%s %d", kind, g.n)
	for _, a := range args {
		fmt.Fprintf(g.cases, " %s", h(a))
	}
	fmt.Fprintln(g.cases)
	fmt.Fprintf(g.expect, "%d", g.n)
	for _, f := range fields {
		if f == SKIP {
			fmt.Fprint(g.expect, " *")
		} else {
			fmt.Fprintf(g.expect, " %s", h(f))
		}
	}
	fmt.Fprintln(g.expect)
}

// note records why a case has fields left out.
func (g *gen) note(reason string) { fmt.Fprintf(g.spec, "%d %s\n", g.n, reason) }

func (g *gen) pick(xs []string) string { return xs[g.r.IntN(len(xs))] }

// valid makes s UTF-8 (Xo's Str is), each invalid byte as '?'.
func valid(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "?")
}

// mutate changes s by a few edits from alphabet.
func (g *gen) mutate(s string, alphabet []string) string {
	k := 1 + g.r.IntN(3)
	for i := 0; i < k; i++ {
		b := []byte(s)
		p := 0
		if len(b) > 0 {
			p = g.r.IntN(len(b) + 1)
		}
		switch g.r.IntN(4) {
		case 0: // insert
			s = string(b[:p]) + g.pick(alphabet) + string(b[p:])
		case 1: // delete
			if p < len(b) {
				s = string(b[:p]) + string(b[p+1:])
			}
		case 2: // replace
			if p < len(b) {
				s = string(b[:p]) + g.pick(alphabet) + string(b[p+1:])
			}
		case 3: // duplicate a piece
			if p < len(b) {
				q := p + g.r.IntN(len(b)-p) + 1
				s = string(b[:q]) + string(b[p:q]) + string(b[q:])
			}
		}
	}
	return valid(s)
}

func main() {
	switch os.Args[1] {
	case "gen":
		dir := os.Args[2]
		n, _ := strconv.Atoi(os.Args[3])
		open := func(name string) (*os.File, *bufio.Writer) {
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				panic(err)
			}
			return f, bufio.NewWriter(f)
		}
		cf, cw := open("cases.txt")
		ef, ew := open("expect.txt")
		sf, sw := open("spec.txt")
		af, aw := open("alt.txt")
		g := &gen{r: rand.New(rand.NewPCG(34, uint64(n))), cases: cw, expect: ew, spec: sw, alts: aw}
		genURL(g, n)
		genNetip(g, n)
		genUUID(g, n)
		genPSL(g, n)
		genProxy(g, n)
		genJar(g, n)
		genCron(g, n)
		genRate(g, n)
		genBackoff(g, n)
		for _, w := range []*bufio.Writer{cw, ew, sw, aw} {
			w.Flush()
		}
		af.Close()
		cf.Close()
		ef.Close()
		sf.Close()
	case "check":
		os.Exit(check(os.Args[2]))
	case "time":
		timed(os.Args[2])
	default:
		fmt.Fprintln(os.Stderr, "usage: compare gen DIR N | check DIR | time NAME")
		os.Exit(2)
	}
}

type tcase struct {
	kind string
	args []string
}

func readLines(path string) []string {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	s := strings.TrimRight(string(b), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// check compares xo.txt with expect.txt and prints a FAIL line per area
// with differences no known() pattern explains.
func check(dir string) int {
	cases := map[string]tcase{}
	order := []string{}
	for _, l := range readLines(filepath.Join(dir, "cases.txt")) {
		f := strings.Fields(l)
		args := make([]string, len(f)-2)
		for i, a := range f[2:] {
			args[i] = unh(a)
		}
		cases[f[1]] = tcase{f[0], args}
		order = append(order, f[1])
	}
	parse := func(name string) map[string][]string {
		m := map[string][]string{}
		for _, l := range readLines(filepath.Join(dir, name)) {
			f := strings.Fields(l)
			if len(f) == 0 {
				continue
			}
			m[f[0]] = f[1:]
		}
		return m
	}
	want := parse("expect.txt")
	alt := parse("alt.txt")
	got := parse("xo.txt")
	bad := map[string]string{}
	for _, l := range readLines(filepath.Join(dir, "bad")) {
		f := strings.SplitN(l, " ", 2)
		bad[f[0]] = f[1]
	}
	spec := map[string]bool{}
	for _, l := range readLines(filepath.Join(dir, "spec.txt")) {
		spec[strings.SplitN(l, " ", 2)[0]] = true
	}
	type area struct {
		n, specN, diff, crash int
		known                 map[string]int
		ex                    []string
	}
	areas := map[string]*area{}
	names := []string{}
	fails := 0
	for _, id := range order {
		c := cases[id]
		a := areas[c.kind]
		if a == nil {
			a = &area{known: map[string]int{}}
			areas[c.kind] = a
			names = append(names, c.kind)
		}
		a.n++
		if spec[id] {
			a.specN++
		}
		show := func(what string) string {
			args := make([]string, len(c.args))
			for i, x := range c.args {
				if len(x) > 160 {
					x = x[:160] + "..."
				}
				args[i] = strconv.Quote(x)
			}
			return fmt.Sprintf("[%s %s %s: %s]", c.kind, id, strings.Join(args, " "), what)
		}
		if b, ok := bad[id]; ok {
			if k := knownCrash(c, b); k != "" {
				a.known[k]++
				continue
			}
			a.crash++
			if len(a.ex) < 4 {
				a.ex = append(a.ex, show(b))
			}
			continue
		}
		w := want[id]
		x, ok := got[id]
		if ok && len(x) > 0 && x[0] == "FAULT" {
			msg := "FAULT"
			if len(x) > 1 {
				msg = "CRASH (isolated fault) " + unh(x[1])
			}
			if k := knownCrash(c, msg); k != "" {
				a.known[k]++
				continue
			}
			a.crash++
			if len(a.ex) < 4 {
				a.ex = append(a.ex, show(msg))
			}
			continue
		}
		if !ok {
			a.diff++
			if len(a.ex) < 4 {
				a.ex = append(a.ex, show("no answer"))
			}
			continue
		}
		var gf, xf []string
		same := len(w) == len(x)
		for i := range w {
			gv := "*"
			if w[i] != "*" {
				gv = unh(w[i])
			}
			xv := "<missing>"
			if i < len(x) {
				xv = unh(x[i])
			}
			gf = append(gf, gv)
			xf = append(xf, xv)
			if gv != "*" && gv != xv {
				same = false
			}
		}
		if same {
			continue
		}
		for i := len(w); i < len(x); i++ {
			xf = append(xf, unh(x[i]))
		}
		var af []string
		for _, v := range alt[id] {
			af = append(af, unh(v))
		}
		if k := known(c, gf, xf, af); k != "" {
			a.known[k]++
			continue
		}
		a.diff++
		if len(a.ex) < 4 {
			var d []string
			for i := 0; i < len(gf) || i < len(xf); i++ {
				var gv, xv string
				if i < len(gf) {
					gv = gf[i]
				}
				if i < len(xf) {
					xv = xf[i]
				}
				if gv != "*" && gv != xv {
					d = append(d, fmt.Sprintf("field %d go=%q xo=%q", i, trunc(gv), trunc(xv)))
				}
			}
			a.ex = append(a.ex, show(strings.Join(d, "; ")))
		}
	}
	sort.Strings(names)
	for _, k := range names {
		a := areas[k]
		var kn []string
		for p, c := range a.known {
			kn = append(kn, fmt.Sprintf("%s=%d", p, c))
		}
		sort.Strings(kn)
		kns := ""
		if len(kn) > 0 {
			kns = ", known " + strings.Join(kn, " ")
		}
		if a.crash > 0 {
			fails++
			fmt.Printf("FAIL  %s: %d crashed or hung of %d: %s\n", k, a.crash, a.n, strings.Join(exOf(a.ex, "CRASH", "HANG"), " "))
		}
		if a.diff > 0 {
			fails++
			fmt.Printf("FAIL  %s: %d of %d differ from Go%s: %s\n", k, a.diff, a.n, kns, strings.Join(exOf(a.ex, ""), " "))
		} else if a.crash == 0 {
			fmt.Printf("PASS  %s: %d cases same as Go (%d with fields the spec documents as different)%s\n", k, a.n, a.specN, kns)
		}
	}
	return fails
}

func exOf(ex []string, words ...string) []string {
	var out []string
	for _, e := range ex {
		isCrash := strings.Contains(e, ": CRASH") || strings.Contains(e, ": HANG")
		if (words[0] != "") == isCrash {
			out = append(out, e)
		}
	}
	return out
}

func trunc(s string) string {
	if len(s) > 200 {
		return s[:200] + "..."
	}
	return s
}
