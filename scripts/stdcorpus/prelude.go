package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"iter"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// The API this corpus covers: the prelude methods no other corpus reaches.
// Float.is_inf (Go's math.IsInf), Str.unquote (Go's strconv.Unquote, with
// decision 0287's None when the result is not UTF-8), Option.or_err and
// Option.and_then (the rules std.md 2.5 states), and Duration.ceil_seconds
// (the whole seconds, one more when a positive remainder is left).
// Cmd.inherit is the one left out: it hands the child the program's own
// standard streams, which a corpus cannot observe without a terminal.
// BigInt.cmp_abs lives in the big corpus, next to cmp.
//
// The inputs are Go's: quote_test.go's unquotetests and misquoted, plus
// seeded texts, Float bit patterns and nanosecond counts. The expectations
// are Go's for is_inf and unquote; the Option and Duration rows carry the
// rule they follow in a label, since Go has no twin of either. Go's strconv
// tests are Copyright 2009 The Go Authors, BSD-style license.

// strconvQuoteTable returns the rows of a table in Go's strconv/quote_test.go:
// each row is the strings its composite literal holds, or the one string of
// a plain element.
func strconvQuoteTable(name string) [][]string {
	path := filepath.Join(runtime.GOROOT(), "src", "strconv", "quote_test.go")
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "stdcorpus: reading Go's strconv quote tests:", err)
		os.Exit(1)
	}
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.VAR {
			continue
		}
		for _, s := range g.Specs {
			vs, ok := s.(*ast.ValueSpec)
			if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				continue
			}
			var out [][]string
			for _, e := range lit.Elts {
				if c, ok := e.(*ast.CompositeLit); ok {
					var row []string
					for _, cell := range c.Elts {
						if v, ok := strconvString(cell); ok {
							row = append(row, v)
						}
					}
					out = append(out, row)
					continue
				}
				if v, ok := strconvString(e); ok {
					out = append(out, []string{v})
				}
			}
			return out
		}
	}
	fmt.Fprintf(os.Stderr, "stdcorpus: Go's quote_test.go has no table %s\n", name)
	os.Exit(1)
	return nil
}

// sortShape names a List.sort row: its length, and whether it is all one
// key, in nondecreasing order, or in decreasing order.
func sortShape(keys []string) string {
	if len(keys) == 0 {
		return "no keys"
	}
	same, up, down := true, true, true
	for i := 1; i < len(keys); i++ {
		if keys[i] != keys[0] {
			same = false
		}
		if keys[i] < keys[i-1] {
			up = false
		}
		if keys[i] > keys[i-1] {
			down = false
		}
	}
	switch {
	case same && len(keys) > 1:
		return fmt.Sprintf("%d equal keys", len(keys))
	case up:
		return fmt.Sprintf("%d keys in order", len(keys))
	case down:
		return fmt.Sprintf("%d keys reversed", len(keys))
	}
	return fmt.Sprintf("%d keys", len(keys))
}

func preludeCorpus() string {
	var o strings.Builder
	o.WriteString(header("Go's math.IsInf and strconv.Unquote (quote_test.go's unquotetests and misquoted), std.md 2.5's Option.or_err and Option.and_then, std.md 2.6's Duration.ceil_seconds, slices.Collect over ranges for Range.to_list, sort.Stable for List.sort_by's stability, and List.sort of Strs (Go's sort.Strings order, a seven byte prefix table included) on Go's tables and seeded texts, Float bit patterns, nanosecond counts, key shapes and range bounds: the prelude methods no other corpus reaches (Go's strconv tests are Copyright 2009 The Go Authors, BSD-style license)"))

	// Float.is_inf: Go's math.IsInf(f, 0). Both infinities are true, a NaN is
	// not, and no finite Float is, the largest and the subnormals included.
	bits := []uint64{
		0x7FF0000000000000, 0xFFF0000000000000, // +Inf, -Inf
		0x7FF8000000000000, 0xFFF8000000000000, // quiet NaNs
		0x7FF0000000000001, 0xFFF0000000000001, // the smallest NaN payloads
		0x7FEFFFFFFFFFFFFF, 0xFFEFFFFFFFFFFFFF, // +-MaxFloat64
		0x0000000000000001, 0x8000000000000001, // the smallest +-subnormals
		0x0000000000000000, 0x8000000000000000, // +-0
		0x3FF0000000000000, 0xBFF0000000000000, // +-1
		0x7FE0000000000000, // 1e308
	}
	rf := rand.New(rand.NewSource(97))
	for i := 0; i < 60; i++ {
		bits = append(bits, rf.Uint64())
	}
	const infLab = "std.md 2.1 Float.is_inf (Go's math.IsInf(f, 0))"
	o.WriteString("\n/// (bits, Go's math.IsInf of that Float, the rule)\nconst IS_INF_CASES: List[(Int, Bool, Str)] = [\n")
	for _, b := range bits {
		f := math.Float64frombits(b)
		fmt.Fprintf(&o, "  (%d, %v, %q),\n", int64(b), math.IsInf(f, 0), infLab)
	}
	o.WriteString("]\n")

	// Str.unquote: Go's Unquote, then None when the result is not UTF-8
	// (decision 0287). Go's own tables give the accepted and the refused
	// texts; seeded texts mix escapes, quotes and stray characters.
	type uc struct {
		text, want, label string
		ok                bool
	}
	var ucs []uc
	for _, row := range strconvQuoteTable("unquotetests") {
		if len(row) != 2 {
			fmt.Fprintf(os.Stderr, "stdcorpus: an unquotetests row is not a pair: %q\n", row)
			os.Exit(1)
		}
		v, err := strconv.Unquote(row[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "stdcorpus: Go refuses its own unquotetests row %q\n", row[0])
			os.Exit(1)
		}
		lab := "std.md 2.1 Str.unquote (Go's strconv.Unquote)"
		if !utf8.ValidString(v) {
			lab = "decision 0287: None when the result is not UTF-8; Go's Unquote returns the bytes"
			ucs = append(ucs, uc{row[0], "", lab, false})
			continue
		}
		ucs = append(ucs, uc{row[0], v, lab, true})
	}
	for _, row := range strconvQuoteTable("misquoted") {
		if len(row) != 1 {
			continue
		}
		ucs = append(ucs, uc{row[0], "", "Go's quote_test.go misquoted list: Go refuses it, and so does Str.unquote", false})
	}
	ru := rand.New(rand.NewSource(101))
	alpha := []string{`"`, `'`, "`", `\`, "a", "0", "9", "x", "u", "n", "\n", " ", "\t", "☺", "\xff"}
	for i := 0; i < 60; i++ {
		var b strings.Builder
		for j := 0; j < ru.Intn(8); j++ {
			b.WriteString(alpha[ru.Intn(len(alpha))])
		}
		in := b.String()
		v, err := strconv.Unquote(in)
		if err != nil || !utf8.ValidString(v) {
			ucs = append(ucs, uc{in, "", "a seeded text: None, as Go's Unquote refuses it or its result is not UTF-8 (decision 0287)", false})
			continue
		}
		ucs = append(ucs, uc{in, v, "a seeded text: Go's strconv.Unquote", true})
	}
	o.WriteString("\n/// (text, whether Str.unquote answers a Str, the Str, the rule)\nconst UNQUOTE_CASES: List[(Str, Bool, Str, Str)] = [\n")
	for _, u := range ucs {
		fmt.Fprintf(&o, "  (%s, %v, %s, %q),\n", xq(u.text), u.ok, xq(u.want), u.label)
	}
	o.WriteString("]\n")

	// Duration.ceil_seconds: the whole seconds, and one more when the
	// remainder is positive; a negative remainder is left as it is (the
	// rule of std/native/prelude.xo duration_ceil_seconds, which truncates
	// toward zero and rounds up only for a positive remainder).
	nanos := []int64{0, 1, -1, 999999999, -999999999, 1000000000, -1000000000,
		1000000001, -1000000001, 1500000000, -1500000000, 1999999999, -1999999999,
		2000000000, -2000000000, 3600000000000, -3600000000000,
		math.MaxInt64, math.MinInt64}
	rn := rand.New(rand.NewSource(103))
	for i := 0; i < 120; i++ {
		nanos = append(nanos, rn.Int63()-rn.Int63())
	}
	const ceilLab = "std.md 2.6 Duration.ceil_seconds: the whole seconds, one more only when the remainder is positive"
	o.WriteString("\n/// (nanoseconds, the seconds rounded the way Duration.ceil_seconds rounds, the rule)\nconst CEIL_CASES: List[(Int, Int, Str)] = [\n")
	for _, n := range nanos {
		q := n / 1000000000
		if n%1000000000 > 0 {
			q++
		}
		fmt.Fprintf(&o, "  (%d, %d, %q),\n", n, q, ceilLab)
	}
	o.WriteString("]\n")

	// List.sort of Strs: the shapes a merge based sort has to get right,
	// the lengths around a half list (0, 1, 2, 12, 13 and 50), all equal,
	// already sorted and reversed, keys that share a prefix (a sort may
	// compare a seven byte prefix first and must still order the whole
	// string), and keys where one is a prefix of another. Go's sort.Strings
	// gives the order; it sorts unstably, which for equal strings is the
	// same output, so the row is an exact oracle, and the stability the spec
	// promises is not observable on Strs (two equal Strs are one text).
	rs := rand.New(rand.NewSource(107))
	var sortRows [][]string
	sortRows = append(sortRows, nil)
	sortRows = append(sortRows, []string{"b"})
	sortRows = append(sortRows, []string{"b", "a"})
	sortRows = append(sortRows, []string{"a", "b"})
	sortRows = append(sortRows, []string{"", "a", "ab", "b", "aa"})
	sortRows = append(sortRows, []string{"abcdefgh2", "abcdefgh1", "abcdefgh10", "abcdefgh0", "abcdefghi", "abcdefg"})
	for _, n := range []int{12, 13, 50} {
		var ks []string
		for i := 0; i < n; i++ {
			ks = append(ks, fmt.Sprintf("k%02d", rs.Intn(60)))
		}
		sortRows = append(sortRows, ks)
		srt := append([]string(nil), ks...)
		sort.Strings(srt)
		sortRows = append(sortRows, srt)
		var rev []string
		for i := len(srt) - 1; i >= 0; i-- {
			rev = append(rev, srt[i])
		}
		sortRows = append(sortRows, rev)
	}
	eq := make([]string, 13)
	for i := range eq {
		eq[i] = "same"
	}
	sortRows = append(sortRows, eq)
	o.WriteString("\n/// (the keys joined by a unit separator, the keys in Go's sort.Strings order, the shape)\nconst SORT_STR_CASES: List[(Str, Str, Str)] = [\n")
	for _, keys := range sortRows {
		want := append([]string(nil), keys...)
		sort.Strings(want)
		fmt.Fprintf(&o, "  (%q, %q, %q),\n", strings.Join(keys, "\x1f"), strings.Join(want, "\x1f"), sortShape(keys))
	}
	o.WriteString("]\n")

	// The seven byte prefix path: rows where every key shares its first
	// seven bytes and differs after them, keys shorter than seven bytes
	// (their prefix is the whole key), and keys where one is the prefix of
	// another across the seven byte edge ("abcdefg" and "abcdefgh"). A sort
	// that orders by the prefix alone passes the shared prefix rows only by
	// accident, so the rows make the second comparison load bearing.
	var p7 [][]string
	rp7 := rand.New(rand.NewSource(113))
	var shared []string
	for i := 0; i < 40; i++ {
		shared = append(shared, fmt.Sprintf("abcdefg%03d", rp7.Intn(1000)))
	}
	p7 = append(p7, shared)
	p7 = append(p7, []string{"abcdefg", "abcdefgh", "abcdefghi", "abcdef", "abcde"})
	p7 = append(p7, []string{"abcdefg2", "abcdefg10", "abcdefg1", "abcdefg02", "abcdefg"})
	p7 = append(p7, []string{"", "a", "ab", "abc", "abcd", "abcde", "abcdef", "abcdefg"})
	p7 = append(p7, []string{"abcdefh", "abcdefg", "abcdef", "abcdefga", "abcdefg\u007f"})
	o.WriteString("\n/// (the keys joined by a unit separator, Go's sort.Strings order, the shape)\nconst SORT_PREFIX7_CASES: List[(Str, Str, Str)] = [\n")
	for _, keys := range p7 {
		want := append([]string(nil), keys...)
		sort.Strings(want)
		fmt.Fprintf(&o, "  (%q, %q, %q),\n", strings.Join(keys, "\x1f"), strings.Join(want, "\x1f"), sortShape(keys))
	}
	o.WriteString("]\n")

	// List.sort_by's stability against Go's sort.Stable: rows of keys with
	// duplicates, where the order of equal keys is what a stable sort
	// promises and an unstable one may change. The oracle is Go's
	// sort.SliceStable over the row's indices, so the expected text is the
	// tags in the order a stable sort leaves them.
	type stableRow struct{ keys, want, shape string }
	var stableRows []stableRow
	stableSeeds := [][]string{
		{"b", "a", "b", "a", "b"},
		{"k", "k", "k"},
		{"z", "a", "z", "b", "a", "z"},
		{"same", "same", "diff", "same", "diff"},
	}
	for _, keys := range stableSeeds {
		order := make([]int, len(keys))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(i, j int) bool { return keys[order[i]] < keys[order[j]] })
		var tags []string
		for _, oi := range order {
			tags = append(tags, fmt.Sprint(oi))
		}
		stableRows = append(stableRows, stableRow{strings.Join(keys, "\x1f"), strings.Join(tags, ","), sortShape(keys)})
	}
	rs2 := rand.New(rand.NewSource(109))
	for k := 0; k < 6; k++ {
		n := 20 + rs2.Intn(40)
		var keys []string
		for i := 0; i < n; i++ {
			keys = append(keys, fmt.Sprintf("k%d", rs2.Intn(5)))
		}
		order := make([]int, len(keys))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(i, j int) bool { return keys[order[i]] < keys[order[j]] })
		var tags []string
		for _, oi := range order {
			tags = append(tags, fmt.Sprint(oi))
		}
		stableRows = append(stableRows, stableRow{strings.Join(keys, "\x1f"), strings.Join(tags, ","), sortShape(keys)})
	}
	o.WriteString("\n/// (the keys joined by a unit separator, the tags in the order Go's sort.SliceStable leaves them, the shape)\nconst SORT_STABLE_CASES: List[(Str, Str, Str)] = [\n")
	for _, r := range stableRows {
		fmt.Fprintf(&o, "  (%q, %q, %q),\n", r.keys, r.want, r.shape)
	}
	o.WriteString("]\n")

	// Range.to_list: Go's slices.Collect over the same range. An exclusive
	// range stops before the upper bound, an inclusive one includes it, an
	// upper bound at or below the lower one is empty, and the bounds may be
	// negative or far apart.
	type rangeRow struct {
		lo, hi    int64
		inclusive bool
		want      string
		shape     string
	}
	var rangeRows []rangeRow
	addRange := func(lo, hi int64, inclusive bool, shape string) {
		var seq iter.Seq[int64]
		if inclusive {
			seq = func(yield func(int64) bool) {
				for i := lo; i <= hi; i++ {
					if !yield(i) {
						return
					}
					if i == math.MaxInt64 {
						break
					}
				}
			}
		} else {
			seq = func(yield func(int64) bool) {
				for i := lo; i < hi; i++ {
					if !yield(i) {
						return
					}
				}
			}
		}
		var got []string
		for _, v := range slices.Collect(seq) {
			got = append(got, fmt.Sprint(v))
		}
		rangeRows = append(rangeRows, rangeRow{lo, hi, inclusive, strings.Join(got, "\x1f"), shape})
	}
	addRange(5, 5, false, "an empty exclusive range")
	addRange(7, 3, false, "lo above hi, empty")
	addRange(2, 3, false, "one element")
	addRange(0, 5, false, "five elements from zero")
	addRange(-3, 2, false, "crossing zero")
	addRange(-4, -1, false, "negative bounds")
	addRange(0, 3, true, "an inclusive range")
	addRange(5, 5, true, "an inclusive range of one")
	addRange(-2, -2, true, "an inclusive negative range of one")
	addRange(-500, 500, false, "a thousand elements")
	addRange(1000000, 1000100, false, "a large start")
	addRange(math.MaxInt64-3, math.MaxInt64, false, "the top of Int")
	o.WriteString("\n/// (lo, hi, inclusive, the elements joined by a unit separator as Go's slices.Collect gives them, the shape)\nconst RANGE_CASES: List[(Int, Int, Bool, Str, Str)] = [\n")
	for _, r := range rangeRows {
		fmt.Fprintf(&o, "  (%d, %d, %v, %q, %q),\n", r.lo, r.hi, r.inclusive, r.want, r.shape)
	}
	o.WriteString("]\n")

	// Int64.try and UInt32.try: Some inside the target type's range, None
	// outside (std.md 2.2, "same for every sized type"). Int64 has Int's
	// range, so its probe is the identity at the edges too; UInt32 is 0 to
	// 4294967295. Go's constants are the oracle: every row's want is computed
	// from the bounds, not written by hand.
	const (
		u32Max = int64(4294967295)
		iMax   = int64(9223372036854775807)
		iMin   = int64(-9223372036854775808)
	)
	probe := []int64{
		0, 1, -1,
		u32Max, u32Max + 1, -u32Max, -u32Max - 1,
		2147483647, 2147483648,
		iMax, -iMax, iMin,
	}
	rt := rand.New(rand.NewSource(99))
	for i := 0; i < 12; i++ {
		probe = append(probe, rt.Int63())
		if i%3 == 0 {
			probe = append(probe, -rt.Int63())
		}
	}
	inRange := func(x, lo, hi int64) bool { return x >= lo && x <= hi }
	o.WriteString("\n/// (the Int, UInt32.try of it as Go's bounds give it, the rule)\nconst TRY_U32_CASES: List[(Int, Str, Str)] = [\n")
	for _, x := range probe {
		want := "none"
		if inRange(x, 0, u32Max) {
			want = fmt.Sprintf("some %d", x)
		}
		fmt.Fprintf(&o, "  (%d, %q, %q),\n", x, want, "std.md 2.2 UInt32.try: Some inside 0 to 4294967295")
	}
	o.WriteString("]\n")
	o.WriteString("\n/// (the Int, Int64.try of it as Go's bounds give it, the rule)\nconst TRY_I64_CASES: List[(Int, Str, Str)] = [\n")
	for _, x := range probe {
		want := "none"
		if inRange(x, iMin, iMax) {
			want = fmt.Sprintf("some %d", x)
		}
		fmt.Fprintf(&o, "  (%d, %q, %q),\n", x, want, "std.md 2.2 Int64.try: Int64 has Int's range")
	}
	o.WriteString("]\n")

	o.WriteString(`
fn show3(bad: List[(Str, Str, Str)]) -> List[(Str, Str, Str)] {
  bad[0..(if bad.len() < 20 { bad.len() } else { 20 })]
}

fn opt_text(o: Int?) -> Str {
  match o {
    Some(n) => "some ${n}"
    None => "none"
  }
}

fn res_text(r: Result[Int, Str]) -> Str {
  match r {
    Ok(n) => "ok ${n}"
    Err(e) => "err ${e}"
  }
}

fn inc(n: Int) -> Int? { n.checked_add(1) }
fn nothing(_n: Int) -> Int? { None }

/// The unit separated keys of a SORT_STR_CASES row.
fn split_keys(s: Str) -> List[Str] {
  if s == "" {
    []
  } else {
    s.split("\u{1f}")
  }
}

test "Float.is_inf is Go's math.IsInf" {
  var bad: List[(Str, Str, Str)] = []
  for (bits, want, _) in IS_INF_CASES {
    let got = "${Float.from_bits(bits).is_inf()}"
    if got != "${want}" {
      bad.push(("bits ${bits}", got, "${want}"))
    }
  }
  expect(show3(bad)) == []
}

test "Str.unquote is Go's Unquote, and None when the result is not UTF-8" {
  var bad: List[(Str, Str, Str)] = []
  for (text, ok, want, _) in UNQUOTE_CASES {
    let got = match text.unquote() {
      Some(s) => "some ${s}"
      None => "none"
    }
    let want_text = if ok { "some ${want}" } else { "none" }
    if got != want_text {
      bad.push((text, got, want_text))
    }
  }
  expect(show3(bad)) == []
}

test "Option.or_err is Ok for Some and the error for None" {
  let some: Int? = Some(3)
  let none: Int? = None
  expect(res_text(some.or_err("e"))) == "ok 3"
  expect(res_text(none.or_err("e"))) == "err e"
  expect(res_text(Some(-7).or_err("e"))) == "ok -7"
}

test "Option.and_then runs its function on Some only" {
  let some: Int? = Some(3)
  let none: Int? = None
  expect(opt_text(some.and_then(inc))) == "some 4"
  expect(opt_text(none.and_then(inc))) == "none"
  expect(opt_text(some.and_then(nothing))) == "none"
  expect(opt_text(Some(9223372036854775807).and_then(inc))) == "none"
}

test "Duration.ceil_seconds rounds up only a positive remainder" {
  var bad: List[(Str, Str, Str)] = []
  for (nanos, want, _) in CEIL_CASES {
    let got = "${Duration.from_nanos(nanos).ceil_seconds()}"
    if got != "${want}" {
      bad.push(("nanos ${nanos}", got, "${want}"))
    }
  }
  expect(show3(bad)) == []
}

test "List.sort of Strs orders every shape Go's sort.Strings orders" {
  var bad: List[(Str, Str, Str)] = []
  for (keys, want, shape) in SORT_STR_CASES {
    let got = split_keys(keys).sort().join("\u{1f}")
    if got != want {
      bad.push((shape, got, want))
    }
  }
  expect(show3(bad)) == []
}

test "List.sort leaves the receiver in its order and returns a new list" {
  let xs = ["b", "a", "c"]
  let s = xs.sort()
  expect(xs.join(",")) == "b,a,c"
  expect(s.join(",")) == "a,b,c"
  let one = ["a", "a", "b", "a"]
  let one_s = one.sort()
  expect(one.join(",")) == "a,a,b,a"
  expect(one_s.join(",")) == "a,a,a,b"
}

test "List.sort_by keeps equal keys in input order" {
  let xs = [("b", 1), ("a", 2), ("b", 3), ("a", 4), ("b", 5)]
  let got = xs.sort_by(fn(p) { p.0 })
  expect(got.map(fn(p) { "${p.0}${p.1}" }).join(",")) == "a2,a4,b1,b3,b5"
  let same = [("k", 3), ("k", 1), ("k", 2)]
  expect(same.sort_by(fn(p) { p.0 }).map(fn(p) { "${p.1}" }).join(",")) == "3,1,2"
}

test "List.sort_in_place orders every shape Go's sort.Strings orders" {
  var bad: List[(Str, Str, Str)] = []
  for (keys, want, shape) in SORT_STR_CASES {
    var xs = split_keys(keys)
    xs.sort_in_place()
    let got = xs.join("\u{1f}")
    if got != want {
      bad.push((shape, got, want))
    }
  }
  expect(show3(bad)) == []
}

test "List.sort_in_place leaves a shared list alone and sorts its own binding" {
  var a = ["b", "c", "a"]
  let b = a
  a.sort_in_place()
  expect(a.join(",")) == "a,b,c"
  expect(b.join(",")) == "b,c,a"
  var unique = ["d", "b"]
  unique.sort_in_place()
  expect(unique.join(",")) == "b,d"
}

test "List.sort_in_place_by keeps equal keys in input order" {
  var xs = [("b", 1), ("a", 2), ("b", 3), ("a", 4), ("b", 5)]
  xs.sort_in_place_by(fn(p) { p.0 })
  expect(xs.map(fn(p) { "${p.0}${p.1}" }).join(",")) == "a2,a4,b1,b3,b5"
  var same = [("k", 3), ("k", 1), ("k", 2)]
  same.sort_in_place_by(fn(p) { p.0 })
  expect(same.map(fn(p) { "${p.1}" }).join(",")) == "3,1,2"
}

test "List.sort_in_place_by orders every shape Go's sort.Strings orders" {
  var bad: List[(Str, Str, Str)] = []
  for (keys, want, shape) in SORT_STR_CASES {
    var xs = split_keys(keys)
    xs.sort_in_place_by(fn(k) { k })
    let got = xs.join("\u{1f}")
    if got != want {
      bad.push((shape, got, want))
    }
  }
  expect(show3(bad)) == []
}

test "List.sort orders keys that share a seven byte prefix" {
  var bad: List[(Str, Str, Str)] = []
  for (keys, want, shape) in SORT_PREFIX7_CASES {
    let got = split_keys(keys).sort().join("\u{1f}")
    if got != want {
      bad.push((shape, got, want))
    }
  }
  expect(show3(bad)) == []
}

test "List.sort_by keeps equal keys in Go's sort.Stable order" {
  var bad: List[(Str, Str, Str)] = []
  for (keys, want, shape) in SORT_STABLE_CASES {
    let ks = split_keys(keys)
    var pairs: List[(Str, Int)] = []
    for i in 0..ks.len() {
      pairs.push((ks[i], i))
    }
    let got = pairs.sort_by(fn(p) { p.0 }).map(fn(p) { "${p.1}" }).join(",")
    if got != want {
      bad.push((shape, got, want))
    }
  }
  expect(show3(bad)) == []
}

/// The first 80 bytes of a range's text, since a thousand elements are not
/// a readable failure.
fn head80(s: Str) -> Str {
  s[0..(if s.len() < 80 { s.len() } else { 80 })]
}

test "Range.to_list is Go's slices.Collect over the range" {
  var bad: List[(Str, Str, Str)] = []
  for (lo, hi, inclusive, want, shape) in RANGE_CASES {
    let got = if inclusive { (lo..=hi).to_list() } else { (lo..hi).to_list() }
    let text = got.map(fn(n) { "${n}" }).join("\u{1f}")
    if text != want {
      bad.push((shape, head80(text), head80(want)))
    }
  }
  expect(show3(bad)) == []
}

test "Int64.try and UInt32.try are Go's range checks for the sized types" {
  var bad: List[(Str, Str, Str)] = []
  for (x, want, why) in TRY_I64_CASES {
    let got = match Int64.try(x) {
      Some(n) => "some ${n}"
      None => "none"
    }
    if got != want {
      bad.push((why, got, want))
    }
  }
  for (x, want, why) in TRY_U32_CASES {
    let got = match UInt32.try(x) {
      Some(n) => "some ${n}"
      None => "none"
    }
    if got != want {
      bad.push((why, got, want))
    }
  }
  expect(show3(bad)) == []
}

test "Set.is_empty is false with elements, and true when there are none" {
  let some = ["a", "b", "a"].to_set()
  expect(some.len()) == 2
  expect(some.is_empty()) == false
  var s = ["a", "b"].to_set()
  expect(s.remove("a")) == true
  expect(s.is_empty()) == false
  expect(s.remove("b")) == true
  expect(s.is_empty()) == true
  expect(s.remove("b")) == false
  let none = ["x"].to_set().filter(fn(x) { false })
  expect(none.len()) == 0
  expect(none.is_empty()) == true
  var grown = none
  grown.add("y")
  expect(grown.is_empty()) == false
  expect(none.is_empty()) == true
}
`)
	// std.md 3.2 and decision 0280: Stream is the interface over both
	// kinds of connection, a Conn from dial and a ServerConn from accept.
	// Reading, writing and closing through it is how a server's connection
	// code is written, and no corpus reached the interface (the 2026-10-26
	// resolved audit), because every test used the concrete types.
	o.WriteString(`
fn stream_echo(s: Stream) -> () ! NetErr uses net {
  let got = s.read(64)?
  s.write(got ?? b"")?
  s.close()
}

fn stream_serve(l: Listener) -> () ! NetErr uses net {
  stream_echo(l.accept()?)
}

test "a dialed Conn and an accepted ServerConn read, write and close through Stream" {
  let l = os.net.listen("127.0.0.1:0")?
  let server = os.tasks.spawn(fn() ! NetErr { stream_serve(l) })
  let s: Stream = os.net.dial(l.addr())?
  s.write(b"hello stream")?
  expect(s.read(64)?) == Some(b"hello stream")
  s.close()
  let _ = server.await.ignore_err("the server ends when the connection closes")
  l.close()
}
`)
	// std.md 3.1: create_dir_all_mode gives the directories it makes the
	// mode, deepest first, and leaves directories already there alone.
	o.WriteString(`
test "create_dir_all_mode gives only the directories it makes the mode" {
  os.fs.create_dir_all("keep")?
  os.fs.set_mode("keep", 0o755)?
  create_dir_all_mode(os.fs, "keep/a/b", 0o700)?
  expect(os.fs.mode("keep")?) == 0o755
  expect(os.fs.mode("keep/a")?) == 0o700
  expect(os.fs.mode("keep/a/b")?) == 0o700
  create_dir_all_mode(os.fs, "keep/a", 0o750)?
  expect(os.fs.mode("keep/a")?) == 0o700
  create_dir_all_mode(os.fs, "top", 0o711)?
  expect(os.fs.mode("top")?) == 0o711
  os.fs.write("f.txt", b"x")?
  expect(create_dir_all_mode(os.fs, "f.txt/sub", 0o700).is_err()) == true
}
`)
	// std.md 3.1: read_text_or and read_or are the file, or the default
	// when it is not there; the default is not a stand in for an empty
	// file, and an empty default is a value like any other.
	o.WriteString(`
test "walk_dir visits as Go's WalkDir: name order, SkipDir on a directory and on a file, Stop" {
  for d in ["a/b", "a/c", "a/e"] {
    os.fs.create_dir_all(d)?
  }
  for p in ["a/x.txt", "a/b/y.txt", "a/b/z.txt", "a/c/w.txt", "a/d.txt", "a/e/v.txt", "a/f.txt"] {
    os.fs.write(p, b"")?
  }
  let all = walk_dir(os.fs, "a", fn(fi) { WalkStep.Continue })?
  expect(all.map(fn(fi) { fi.path })) == ["a/b", "a/b/y.txt", "a/b/z.txt", "a/c", "a/c/w.txt", "a/d.txt", "a/e", "a/e/v.txt", "a/f.txt", "a/x.txt"]
  expect(all.map(fn(fi) { fi.path })) == os.fs.walk("a")?.map(fn(fi) { fi.path })
  // SkipDir on a directory skips its contents
  let skip = walk_dir(os.fs, "a", fn(fi) { if fi.name == "b" { WalkStep.SkipDir } else { WalkStep.Continue } })?
  expect(skip.map(fn(fi) { fi.path })) == ["a/b", "a/c", "a/c/w.txt", "a/d.txt", "a/e", "a/e/v.txt", "a/f.txt", "a/x.txt"]
  // SkipDir on a file skips the rest of its directory
  let rest = walk_dir(os.fs, "a", fn(fi) { if fi.name == "y.txt" || fi.name == "d.txt" { WalkStep.SkipDir } else { WalkStep.Continue } })?
  expect(rest.map(fn(fi) { fi.path })) == ["a/b", "a/b/y.txt", "a/c", "a/c/w.txt", "a/d.txt"]
  // Stop ends the walk at once
  let stop = walk_dir(os.fs, "a", fn(fi) { if fi.name == "w.txt" { WalkStep.Stop } else { WalkStep.Continue } })?
  expect(stop.map(fn(fi) { fi.path })) == ["a/b", "a/b/y.txt", "a/b/z.txt", "a/c", "a/c/w.txt"]
  expect(walk_dir(os.fs, "a/b/y.txt", fn(fi) { WalkStep.Continue }).is_err()) == true
  match walk_dir(os.fs, "missing", fn(fi) { WalkStep.Continue }) {
    Ok(_) => fault("a missing directory walked")
    Err(e) => expect("${e}".ends_with("no such file or directory")) == true
  }
}

test "File.read_at reads at an offset without moving the position, as Go's ReadAt" {
  os.fs.write("ra.txt", b"0123456789abcdef")?
  let f = os.fs.open("ra.txt")?
  expect(f.read_at(10, 4)?) == Some(b"abcd")
  expect(f.read_at(14, 10)?) == Some(b"ef")
  expect(f.read_at(16, 4)?) == None
  expect(f.read_at(99, 4)?) == None
  expect(f.read_at(3, 0)?) == Some(b"")
  expect(f.read(3)?) == Some(b"012")
  expect(f.read_at(0, 2)?) == Some(b"01")
  expect(f.read(3)?) == Some(b"345")
  expect(f.read_at(-1, 2).is_err()) == true
  f.close()?
  expect(f.read_at(0, 1).is_err()) == true
  let w = os.fs.create("raw.txt")?
  expect(w.read_at(0, 1).is_err()) == true
  w.close()?
}

test "File.read_at fills max past 1 MiB, as Go's ReadAt fills its buffer" {
  var b = BytesBuilder.new()
  for i in 0..3 * 1048576 + 5 {
    b.write_byte(UInt8(i % 251))
  }
  let data = b.freeze()
  os.fs.write("ra_big.bin", data)?
  let f = os.fs.open("ra_big.bin")?
  expect((f.read_at(0, 4 * 1048576)? ?? b"") == data) == true
  expect((f.read_at(9, 2 * 1048576)? ?? b"").len()) == 2 * 1048576
  expect((f.read_at(data.len() - 3, 1048576 + 1)? ?? b"").len()) == 3
  f.close()?
}

test "File.write_at, truncate and stat work at offsets without moving the position, as Go's WriteAt, Truncate and Stat" {
  let w = os.fs.create("wa.bin")?
  w.write(b"0123456789")?
  w.write_at(2, b"AB")?
  w.write(b"xy")?
  w.write_at(14, b"Z")?
  w.write_at(0, b"")?
  expect(w.stat()?.size) == 15
  w.truncate(12)?
  expect(w.stat()?.size) == 12
  w.write(b"!")?
  expect(w.stat()?.name) == "wa.bin"
  expect(w.stat()?.is_dir) == false
  w.close()?
  // write added "xy" at the position (10), the later write "!" after the cut at 12
  expect(os.fs.read("wa.bin")?) == b"01AB456789xy!"
  expect(w.write_at(0, b"q").is_err()) == true
  expect(w.truncate(0).is_err()) == true
  expect(w.stat().is_err()) == true
  let g = os.fs.create("wg.bin")?
  g.write_at(3, b"abc")?
  g.truncate(8)?
  g.close()?
  expect(os.fs.read("wg.bin")?) == b"\0\0\0abc\0\0"
  let g2 = os.fs.create("wg.bin")?
  expect(g2.write_at(-1, b"x").is_err()) == true
  expect(g2.truncate(-1).is_err()) == true
  g2.close()?
  let r = os.fs.open("wa.bin")?
  expect(r.write_at(0, b"x").is_err()) == true
  expect(r.truncate(0).is_err()) == true
  expect(r.stat()?.size) == 13
  r.close()?
  let ap = os.fs.open_append("wa.bin")?
  expect(ap.write_at(0, b"x").is_err()) == true
  ap.close()?
}

test "Fs.open_rw reads and writes one handle without truncating, as Go's OpenFile with O_RDWR|O_CREATE" {
  os.fs.write("rw.txt", b"hello\nworld\nrest")?
  let f = os.fs.open_rw("rw.txt")?
  expect(f.stat()?.size) == 16
  expect(f.read_line()?) == Some("hello")
  expect(f.read(3)?) == Some(b"wor")
  f.write(b"LD")?
  expect(f.read_line()?) == Some("")
  expect(f.read_at(0, 5)?) == Some(b"hello")
  f.write_at(0, b"J")?
  expect(f.read_at(0, 5)?) == Some(b"Jello")
  f.truncate(12)?
  expect(f.stat()?.size) == 12
  f.close()?
  expect(os.fs.read("rw.txt")?) == b"Jello\nworLD\n"
  // open_rw did not truncate, and created a missing file
  let g = os.fs.open_rw("rw2.txt")?
  expect(g.read(4)?) == None
  g.write(b"abc")?
  g.close()?
  let g2 = os.fs.open_rw("rw2.txt")?
  expect(g2.read(10)?) == Some(b"abc")
  g2.close()?
  expect(g2.read(1).is_err()) == true
  expect(g2.write(b"x").is_err()) == true
}

test "File.seek moves the position as Go's os.File.Seek (decision 0600)" {
  os.fs.write("s.txt", b"0123456789")?
  let r = os.fs.open("s.txt")?
  expect(r.read(3)?) == Some(b"012")
  expect(r.seek(0, Whence.Current)?) == 3
  expect(r.read(2)?) == Some(b"34")
  expect(r.seek(-2, Whence.End)?) == 8
  expect(r.read(5)?) == Some(b"89")
  expect(r.seek(0)?) == 0
  expect(r.read_line()?) == Some("0123456789")
  expect(r.seek(4)?) == 4
  expect(r.seek(-1, Whence.Current)?) == 3
  expect(r.read(1)?) == Some(b"3")
  match r.seek(-1) {
    Err(FsErr.Io(msg: m, ..)) => expect(m) == "invalid argument"
    other => fault("seek(-1): ${other.is_ok()}")
  }
  expect(r.seek(20)?) == 20
  expect(r.read(1)?) == None
  expect(r.seek(0, Whence.End)?) == 10
  r.close()?
  expect(r.seek(0).is_err()) == true
  let w = os.fs.create("w.txt")?
  w.write(b"hello world")?
  expect(w.seek(0, Whence.Current)?) == 11
  expect(w.seek(6)?) == 6
  w.write(b"WORLD")?
  expect(w.seek(0, Whence.End)?) == 11
  expect(w.seek(13)?) == 13
  w.write(b"!")?
  w.close()?
  expect(os.fs.read("w.txt")?) == b"hello WORLD\x00\x00!"
  let a = os.fs.open_append("w.txt")?
  expect(a.seek(0)?) == 0
  a.write(b"X")?
  expect(a.seek(0, Whence.Current)?) == 15
  a.close()?
  expect(os.fs.read("w.txt")?) == b"hello WORLD\x00\x00!X"
  let rw = os.fs.open_rw("w.txt")?
  expect(rw.seek(6)?) == 6
  rw.write(b"w")?
  expect(rw.seek(0)?) == 0
  expect(rw.read(7)?) == Some(b"hello w")
  rw.close()?
}

test "read_dir_entries, walk_entries and walk_dir_entries answer as Go's os.ReadDir and WalkDir with the type and no stat" {
  for d in ["a/b", "a/c"] {
    os.fs.create_dir_all(d)?
  }
  for p in ["a/x.txt", "a/b/y.txt", "a/c/w.txt", "a/d.txt"] {
    os.fs.write(p, b"")?
  }
  let top = read_dir_entries(os.fs, "a")?
  expect(top.map(fn(e) { e.name })) == ["b", "c", "d.txt", "x.txt"]
  expect(top.map(fn(e) { e.is_dir })) == [true, true, false, false]
  expect(top.map(fn(e) { e.path })) == os.fs.read_dir("a")?.map(fn(fi) { fi.path })
  let all = walk_entries(os.fs, "a")?
  expect(all.map(fn(e) { e.path })) == os.fs.walk("a")?.map(fn(fi) { fi.path })
  let skip = walk_dir_entries(os.fs, "a", fn(e) { if e.name == "b" { WalkStep.SkipDir } else { WalkStep.Continue } })?
  expect(skip.map(fn(e) { e.path })) == ["a/b", "a/c", "a/c/w.txt", "a/d.txt", "a/x.txt"]
  let stop = walk_dir_entries(os.fs, "a", fn(e) { if e.name == "w.txt" { WalkStep.Stop } else { WalkStep.Continue } })?
  expect(stop.map(fn(e) { e.path })) == ["a/b", "a/b/y.txt", "a/c", "a/c/w.txt"]
  // info is the stat on demand: the size now, NotFound after a removal
  os.fs.write("a/x.txt", b"hello")?
  let x = top[3]
  expect(x.info(os.fs)?.size) == 5
  os.fs.remove("a/x.txt")?
  expect(x.info(os.fs).is_err()) == true
  expect(read_dir_entries(os.fs, "missing").is_err()) == true
  expect(read_dir_entries(os.fs, "a/d.txt").is_err()) == true
}

test "read_text_or and read_or answer the default only when the file is missing" {
  os.fs.write("present.txt", b"hello")?
  expect(read_text_or(os.fs, "present.txt", "none")?) == "hello"
  expect(read_or(os.fs, "present.txt", b"none")?) == b"hello"
  expect(read_text_or(os.fs, "missing.txt", "none")?) == "none"
  expect(read_or(os.fs, "missing.txt", b"none")?) == b"none"
  // an empty file is empty, not the default
  os.fs.write("empty.txt", b"")?
  expect(read_text_or(os.fs, "empty.txt", "none")?) == ""
  expect(read_or(os.fs, "empty.txt", b"none")?) == b""
  // an empty default is still a default
  expect(read_text_or(os.fs, "gone.txt", "")?) == ""
  expect(read_or(os.fs, "gone.txt", b"")?) == b""
}

test "write_atomic replaces a file whole, keeps its mode, and leaves no temporary file" {
  os.fs.create_dir_all("cfg")?
  write_atomic(os.fs, "cfg/app.toml", b"one")?
  expect(os.fs.read("cfg/app.toml")?) == b"one"
  expect(os.fs.mode("cfg/app.toml")?) == 0o644
  os.fs.set_mode("cfg/app.toml", 0o600)?
  write_atomic(os.fs, "cfg/app.toml", b"two")?
  expect(os.fs.read("cfg/app.toml")?) == b"two"
  expect(os.fs.mode("cfg/app.toml")?) == 0o600
  expect(os.fs.read_dir("cfg")?.map(fn(i) { i.name })) == ["app.toml"]
  match write_atomic(os.fs, "nowhere/x.txt", b"x") {
    Ok(_) => fault("a missing directory was written")
    Err(e) => expect("${e}".ends_with("no such file or directory")) == true
  }
  let f = os.fs.create("synced.txt")?
  f.write(b"data")?
  f.sync()?
  f.close()?
  expect(f.sync().is_err()) == true
}
`)
	// std.md 3.1: FileInfo.is_symlink is a link itself, as Go's
	// os.Lstat: read_dir and walk report it, stat follows the link.
	o.WriteString(`
test "is_symlink: read_dir and walk report a link, stat follows it" {
  os.fs.create_dir_all("sl/d")?
  os.fs.write("sl/f.txt", b"hello")?
  os.fs.symlink("f.txt", "sl/lf")?
  os.fs.symlink("d", "sl/ld")?
  expect(os.fs.read_dir("sl")?.map(fn(fi) { "${fi.name}:${fi.is_dir}:${fi.is_symlink}" })) == ["d:true:false", "f.txt:false:false", "ld:false:true", "lf:false:true"]
  expect(os.fs.walk("sl")?.filter(fn(fi) { fi.is_symlink }).map(fn(fi) { fi.name })) == ["ld", "lf"]
  let s = os.fs.stat("sl/lf")? ?? FileInfo{name: "", path: "", is_dir: false, size: -1, modified: Time.UNIX_EPOCH}
  expect((s.name, s.size, s.is_symlink)) == ("lf", 5, false)
  let d = os.fs.stat("sl/ld")? ?? FileInfo{name: "", path: "", is_dir: false, size: -1, modified: Time.UNIX_EPOCH}
  expect((d.is_dir, d.is_symlink)) == (true, false)
}

test "CErr and Handle prelude types (decision 0840)" {
  let e = CErr{code: 78, message: "unavailable"}
  expect(e.display()) == "unavailable"
  expect("${e}") == "unavailable"
  let h = Handle.from_raw(42)
  expect(h.raw) == 42
  expect(h.is_invalid()) == false
  expect(Handle.invalid().is_invalid()) == true
  expect(Handle.from_raw(0).is_invalid()) == true
}
`)
	return o.String()
}
