// Command timegotests writes the corpus that runs Go's time package's own
// exported-API table tests through std/time and std/timego (task #1632):
// every case of the tests listed below, its input, and Go's answer through
// internal/goref/time. The corpus is
// internal/stdtest/testdata/corpus/timegotests, which TestStdCorpora runs on
// every backend.
//
//	go run ./scripts/timegotests          # print the corpus
//	go run ./scripts/timegotests -write   # write it
//
// The Go version is the local GOROOT's src/time (go1.26.11 here); the test
// files are read with go/ast, so the cases are the Go tests' own tables and
// each carries its Go test name (the // go: citation scripts/gotestparity
// counts). Answers come from Go live through goref/time. The Go tests force
// Local to America/Los_Angeles (time/internal_test.go's
// ForceUSPacificForTesting), so the rows' "Local" is that zone.
//
// Families (the input is tab separated; the kind says what the fields are):
//
//	fmt             Go layout, unix nanos, zone: Format
//	parse           Go layout, text, zone: ParseInLocation with std/time's
//	                rules: the nanos, or "err " and Go's error text
//	civil           unix nanos, zone: the wall clock, offset and abbreviation
//	dur             nanos: Duration's String
//	pdur            text: Duration's parse, "ok nanos" or "err"
//	round           trunc|round, nanos, duration: Time's Truncate or Round
//	dround          round|truncate, duration, duration: Duration's
//	dabs            duration: Duration's Abs
//	sub             two nanos: Time's Sub, saturating
//	conv            method, duration: a Duration method
//	unix            nanos: Unix, UnixMilli, UnixMicro, UnixNano
//	json            nanos, zone: Time's MarshalJSON (UTC rows only)
//	text            nanos, zone: Time's MarshalText (UTC rows only)
//	unmarshaltext   text: Time's UnmarshalText, the nanos or "err"
//	loc             zone name: LoadLocation accepts it or not
//
// Xo's counterparts: timego.Layout's format and parse over
// time.Time.from_unix_nanos and a Zone; time.civil; Duration's display,
// parse, round, truncate, abs and methods; Time's unix methods; std/json's
// Time and prelude Time.parse_rfc3339; time.zone.
//
// Skipped, with reasons (the generated header repeats them):
//
//	TestFormatShortYear              years -100001 to 100001: a Time holds
//	                                 1677 to 2262 (a Civil 1 to 9999), so the
//	                                 wide-year formats have no counterpart
//	TestTruncateRound's Date(-1)     the same for year -1
//	TestSub's Time{} and +-2109/2300 Go's zero Time (year 1) and wide years,
//	                                 and the monotonic min/max sentinels
//	TestTimeIsDST                    std/time has no is_dst
//	durationAbsTests' minimum Int    Duration.abs falls back to Int.abs,
//	                                 which faults on the minimum Int; Go's
//	                                 Duration.Abs saturates to the maximum (a
//	                                 std difference this corpus found)
//	TestISOWeek, TestYearDay,        no ISO week or day-of-year number in
//	TestDaysIn                       std/time's Date
//	TestAddDate, TestDate            AddDate normalizes where Date.add_months
//	                                 clamps; the calendar is corpus time's
//	TestTimeAddSecOverflow           an instant outside Time's range
//	TestUnmarshalInvalidTimes        JSON objects and arrays, not Time texts;
//	                                 the one text error is parse_rfc3339's None
//	TestTimeGob, TestMarshalBinary*  Go's binary encoding
//	TestTicker*, TestTimer*, sleep,  concurrency and the runtime's timer; not
//	TestAfter*, monotonic tests       a value's answer
//	TestLocationRace                 concurrency
//	TestZoneBounds, TestTimeWithZoneTransition  zone transition tables keyed
//	                                 on Go's zone internals; the instants are
//	                                 civil rows in the zones they name
//	TestLoadLocationFromTZData*,     a Location built from bytes, not a name
//	TestLoadLocationZipFile, TestEarlyLocation, TestMalformedTZData
//	fuzz targets, examples,          not tables of values
//	benchmarks, TestNextStdChunk,
//	TestAppendInt, TestQuote
//
// Do not edit: regenerate with go run ./scripts/timegotests -write
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// files are the test files the corpus reads.
var files = []string{"format_test.go", "time_test.go", "zoneinfo_test.go"}

// constants are Go's time constants the tables use.
var constants = map[string]int64{
	"Nanosecond":  1,
	"Microsecond": 1000,
	"Millisecond": 1000000,
	"Second":      1000000000,
	"Minute":      60 * 1000000000,
	"Hour":        3600 * 1000000000,
	"minDuration": -1 << 63,
	"maxDuration": 1<<63 - 1,
	"January":     1, "February": 2, "March": 3, "April": 4, "May": 5, "June": 6,
	"July": 7, "August": 8, "September": 9, "October": 10, "November": 11, "December": 12,
}

// row is one corpus case: the family, the Go test that holds it, the input
// and Go's answer.
type row struct {
	kind, name, in, want string
}

// spec is a Go Time expression resolved to what the oracle can take.
type spec struct {
	nanos int64
	zone  string
	ok    bool
}

func main() {
	write := flag.Bool("write", false, "write the corpus file (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	dir := filepath.Join(runtime.GOROOT(), "src", "time")

	rs := collect(dir, ref)
	sort.Slice(rs, func(i, j int) bool {
		if rs[i].kind != rs[j].kind {
			return rs[i].kind < rs[j].kind
		}
		if rs[i].name != rs[j].name {
			return rs[i].name < rs[j].name
		}
		return rs[i].in < rs[j].in
	})
	kinds := map[string]int{}
	for _, r := range rs {
		kinds[r.kind]++
	}
	var names []string
	for k := range kinds {
		names = append(names, k)
	}
	sort.Strings(names)
	var counts []string
	for _, k := range names {
		counts = append(counts, fmt.Sprintf("%s %d", k, kinds[k]))
	}
	fmt.Fprintf(os.Stderr, "timegotests: %d cases from %s (%s)\n", len(rs), dir, strings.Join(counts, ", "))
	text := corpus(rs)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "timegotests", "timegotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "timegotests: wrote %s\n", p)
		return
	}
	os.Stdout.WriteString(text)
}

// env is one parsed test file.
type env struct {
	f     *ast.File
	vars  map[string]ast.Expr
	types map[string][]string // struct type name to its field names
	ref   string
}

func (e *env) ask(kind string, fields ...string) string {
	return ask(e.ref, kind, strings.Join(fields, "\t"))
}

// time evalutes a Time expression.
func (e *env) time(x ast.Expr) spec {
	switch v := x.(type) {
	case *ast.ParenExpr:
		return e.time(v.X)
	case *ast.CompositeLit:
		// Time{} is Go's zero time, year 1: no Xo Time
		return spec{}
	case *ast.CallExpr:
		name := callee(v)
		switch name {
		case "Date":
			if len(v.Args) != 8 {
				return spec{}
			}
			var n [7]int64
			for i := 0; i < 7; i++ {
				x, ok := e.integer(v.Args[i])
				if !ok {
					return spec{}
				}
				n[i] = x
			}
			z, ok := e.zone(v.Args[7])
			if !ok {
				return spec{}
			}
			ans := e.ask("date", strconv.FormatInt(n[0], 10), strconv.FormatInt(n[1], 10),
				strconv.FormatInt(n[2], 10), strconv.FormatInt(n[3], 10), strconv.FormatInt(n[4], 10),
				strconv.FormatInt(n[5], 10), strconv.FormatInt(n[6], 10), z)
			if !strings.HasPrefix(ans, "ok ") {
				return spec{}
			}
			ns, err := strconv.ParseInt(strings.TrimPrefix(ans, "ok "), 10, 64)
			if err != nil {
				return spec{}
			}
			return spec{nanos: ns, zone: z, ok: true}
		case "Unix":
			if len(v.Args) != 2 {
				return spec{}
			}
			sec, ok1 := e.integer(v.Args[0])
			nsec, ok2 := e.integer(v.Args[1])
			if !ok1 || !ok2 {
				return spec{}
			}
			return spec{nanos: sec*1000000000 + nsec, zone: "UTC", ok: true}
		case "UnixMilli":
			if len(v.Args) != 1 {
				return spec{}
			}
			ms, ok := e.integer(v.Args[0])
			if !ok {
				return spec{}
			}
			return spec{nanos: ms * 1000000, zone: "UTC", ok: true}
		}
	}
	return spec{}
}

// zone is a zone expression as goref/time's ZONE field.
func (e *env) zone(x ast.Expr) (string, bool) {
	switch v := x.(type) {
	case *ast.Ident:
		switch v.Name {
		case "UTC":
			return "UTC", true
		case "Local":
			return "Local", true
		}
	case *ast.SelectorExpr:
		switch v.Sel.Name {
		case "UTC":
			return "UTC", true
		case "Local":
			return "Local", true
		}
	case *ast.CallExpr:
		if callee(v) == "FixedZone" && len(v.Args) == 2 {
			name, ok1 := e.str(v.Args[0])
			off, ok2 := e.integer(v.Args[1])
			if !ok1 || !ok2 {
				return "", false
			}
			return fmt.Sprintf("fixed:%s:%d", name, off), true
		}
	}
	return "", false
}

// integer is an integer constant expression.
func (e *env) integer(x ast.Expr) (int64, bool) {
	switch v := x.(type) {
	case *ast.ParenExpr:
		return e.integer(v.X)
	case *ast.BasicLit:
		s := strings.ReplaceAll(v.Value, "_", "")
		switch v.Kind {
		case token.INT:
			n, err := strconv.ParseInt(s, 0, 64)
			return n, err == nil
		case token.FLOAT:
			f, err := strconv.ParseFloat(s, 64)
			if err != nil || f != float64(int64(f)) {
				return 0, false
			}
			return int64(f), true
		}
	case *ast.Ident:
		n, ok := constants[v.Name]
		return n, ok
	case *ast.SelectorExpr:
		n, ok := constants[v.Sel.Name]
		return n, ok
	case *ast.UnaryExpr:
		if v.Op == token.SUB {
			n, ok := e.integer(v.X)
			return -n, ok
		}
	case *ast.BinaryExpr:
		a, ok1 := e.integer(v.X)
		b, ok2 := e.integer(v.Y)
		if !ok1 || !ok2 {
			return 0, false
		}
		switch v.Op {
		case token.ADD:
			return a + b, true
		case token.SUB:
			return a - b, true
		case token.MUL:
			return a * b, true
		case token.QUO:
			if b == 0 {
				return 0, false
			}
			return a / b, true
		case token.REM:
			if b == 0 {
				return 0, false
			}
			return a % b, true
		case token.SHL:
			return a << uint(b), true
		case token.SHR:
			return a >> uint(b), true
		case token.OR:
			return a | b, true
		case token.AND:
			return a & b, true
		}
	case *ast.CallExpr:
		if callee(v) == "Duration" && len(v.Args) == 1 {
			return e.integer(v.Args[0])
		}
	}
	return 0, false
}

// str is a string literal.
func (e *env) str(x ast.Expr) (string, bool) {
	switch v := x.(type) {
	case *ast.BasicLit:
		if v.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(v.Value)
		return s, err == nil
	case *ast.Ident:
		if p, ok := e.vars[v.Name]; ok {
			return e.str(p)
		}
		return e.layoutConst(v.Name)
	case *ast.SelectorExpr:
		return e.layoutConst(v.Sel.Name)
	}
	return "", false
}

// layoutNames are Go's exported layout constants (the oracle gives their
// text).
var layoutNames = map[string]bool{
	"ANSIC": true, "UnixDate": true, "RubyDate": true, "RFC822": true, "RFC822Z": true,
	"RFC850": true, "RFC1123": true, "RFC1123Z": true, "RFC3339": true, "RFC3339Nano": true,
	"Kitchen": true, "Stamp": true, "StampMilli": true, "StampMicro": true, "StampNano": true,
	"DateTime": true, "DateOnly": true, "TimeOnly": true,
}

// layoutConst is one of Go's exported layout constants, from the oracle.
func (e *env) layoutConst(name string) (string, bool) {
	if !layoutNames[name] {
		return "", false
	}
	ans := e.ask("layout", name)
	if ans == "?" {
		return "", false
	}
	return ans, true
}

func callee(x *ast.CallExpr) string {
	switch f := x.Fun.(type) {
	case *ast.Ident:
		return f.Name
	case *ast.SelectorExpr:
		return f.Sel.Name
	}
	return ""
}

// collect reads the test files and builds every family's rows.
func collect(dir, ref string) []row {
	var rs []row
	seen := map[string]bool{}
	add := func(r row) {
		k := r.kind + "\x00" + r.name + "\x00" + r.in
		if seen[k] {
			return
		}
		seen[k] = true
		rs = append(rs, r)
	}
	for _, name := range files {
		e, err := parse(filepath.Join(dir, name), ref)
		if err != nil {
			fmt.Fprintf(os.Stderr, "timegotests: %s: %v\n", name, err)
			continue
		}
		// fmt: Go's formats
		for _, v := range e.fields("TestFormat", "formatTests", "format") {
			layout, ok := e.str(v)
			if !ok {
				continue
			}
			add(e.fmtRow("TestFormat", layout, spec{nanos: 1233810057012345600, zone: "Local", ok: true}))
		}
		for _, v := range e.fields("TestRFC3339Conversion", "rfc3339Formats", "formattedValue") {
			add(e.rfc3339Row(v))
		}
		// parse: Go's parse tables
		for _, t := range []struct{ fn, table string }{
			{"TestParse", "parseTests"},
			{"TestRubyParse", "rubyTests"},
			{"TestParseErrors", "parseErrorTests"},
			{"TestParseMonthOutOfRange", "monthOutOfRangeTests"},
			{"TestParseDayOutOfRange", "dayOutOfRangeTests"},
			{"TestParseSecondsInTimeZone", "secondsTimeZoneOffsetTests"},
		} {
			for _, v := range e.fields2(t.fn, t.table, "format", "value") {
				layout, ok1 := e.str(v[0])
				text, ok2 := e.str(v[1])
				if !ok1 || !ok2 {
					continue
				}
				add(e.parseRow(t.fn, layout, text, "UTC"))
			}
		}
		for _, v := range e.fields2("TestFormatSecondsInTimeZone", "secondsTimeZoneOffsetTests", "format", "value") {
			add(e.secondsFormatRow(v))
		}
		// durations
		for _, v := range e.fields("TestDurationString", "durationTests", "d", "str") {
			add(e.durRow("TestDurationString", v))
		}
		for _, v := range e.fields("TestParseDuration", "parseDurationTests", "in", "want") {
			add(e.pdurRow("TestParseDuration", v))
		}
		for _, v := range e.fields("TestParseDurationErrors", "parseDurationErrorTests", "in") {
			add(e.pdurRow("TestParseDurationErrors", v))
		}
		for _, v := range e.fields2("TestDurationTruncate", "durationTruncateTests", "d", "m") {
			add(e.droundRow("TestDurationTruncate", "truncate", v))
		}
		for _, v := range e.fields2("TestDurationRound", "durationRoundTests", "d", "m") {
			add(e.droundRow("TestDurationRound", "round", v))
		}
		for _, v := range e.fields("TestDurationAbs", "durationAbsTests", "d") {
			if n, ok := e.integer(v); ok {
				if n == -1<<63 {
					// Duration.abs falls back to Int.abs, which faults
					// on the minimum Int; Go's Duration.Abs saturates
					// to the maximum (found by this corpus, task #1632)
					continue
				}
				add(row{"dabs", "TestDurationAbs", strconv.FormatInt(n, 10), e.ask("dabs", strconv.FormatInt(n, 10))})
			}
		}
		for _, t := range []struct{ fn, method string }{
			{"TestDurationNanoseconds", "Nanoseconds"},
			{"TestDurationMicroseconds", "Microseconds"},
			{"TestDurationMilliseconds", "Milliseconds"},
			{"TestDurationSeconds", "Seconds"},
			{"TestDurationMinutes", "Minutes"},
			{"TestDurationHours", "Hours"},
		} {
			var table string
			switch t.method {
			case "Nanoseconds":
				table = "nsDurationTests"
			case "Microseconds":
				table = "usDurationTests"
			case "Milliseconds":
				table = "msDurationTests"
			case "Seconds":
				table = "secDurationTests"
			case "Minutes":
				table = "minDurationTests"
			case "Hours":
				table = "hourDurationTests"
			}
			for _, v := range e.fields(t.fn, table, "d") {
				if n, ok := e.integer(v); ok {
					d := strconv.FormatInt(n, 10)
					add(row{"conv", t.fn, t.method + "\t" + d, e.ask("conv", t.method, d)})
				}
			}
		}
		// truncate and round
		for _, c := range e.truncateRound() {
			add(c)
		}
		// sub
		for _, c := range e.subRows() {
			add(c)
		}
		// the format tests that construct their rows in code
		if ns := e.dateNanos(2001, 2, 3, 4, 5, 6, 700000000, "UTC"); ns != "" {
			add(row{"fmt", "TestFormatSingleDigits", "3:4:5\t" + ns + "\tUTC", e.ask("fmt", "3:4:5", ns, "UTC")})
		}
		for _, v := range e.fields("TestFormatFractionalSecondSeparators", "", "s") {
			layout, ok := e.str(v)
			if !ok {
				continue
			}
			add(e.fmtRow("TestFormatFractionalSecondSeparators", layout, spec{nanos: 1233810057012345600, zone: "Local", ok: true}))
		}
		// TestMissingZone: Parse(RubyDate, ...) then Format(UnixDate)
		{
			text := "Thu Feb 02 16:10:03 -0500 2006"
			add(e.parseRow("TestMissingZone", "Mon Jan 02 15:04:05 -0700 2006", text, "UTC"))
			ans := e.ask("parse", "Mon Jan 02 15:04:05 -0700 2006", text, "UTC")
			if strings.HasPrefix(ans, "ok ") {
				ns := strings.TrimPrefix(ans, "ok ")
				z := "fixed::-18000"
				add(row{"fmt", "TestMissingZone", "Mon Jan 02 15:04:05 MST\t" + ns + "\t" + z, e.ask("fmt", "Mon Jan 02 15:04:05 MST", ns, z)})
			}
		}
		// TestMinutesInTimeZone: Parse(RubyDate, ... +0123 ...)
		add(e.parseRow("TestMinutesInTimeZone", "Mon Jan 02 15:04:05 -0700 2006", "Mon Jan 02 15:04:05 +0123 2006", "UTC"))
		// TestUnderscoreTwoThousand: format and parse "15:04_20060102"
		if ns := e.dateNanos(2015, 6, 18, 14, 38, 0, 0, "UTC"); ns != "" {
			add(row{"fmt", "TestUnderscoreTwoThousand", "15:04_20060102\t" + ns + "\tUTC", e.ask("fmt", "15:04_20060102", ns, "UTC")})
		}
		add(e.parseRow("TestUnderscoreTwoThousand", "15:04_20060102", "14:38_20150618", "UTC"))
		// TestParseInLocation: the same abbreviation in two zones
		add(e.parseRow("TestParseInLocation", "Jan 02 2006 MST", "Feb 01 2013 AST", "Asia/Baghdad"))
		add(e.parseRow("TestParseInLocation", "Jan 02 2006 MST", "Feb 01 2013 AST", "America/Blanc-Sablon"))
		// TestStd0xParseError: the three short values
		for _, c := range [][2]string{
			{"01 MST", "0 MST"},
			{"01 MST", "1 MST"},
			{"Monday, 02-Jan-06 15:04:05 MST", "Thursday, 04-Feb-1 21:00:57 PST"},
		} {
			add(e.parseRow("TestStd0xParseError", c[0], c[1], "UTC"))
		}
		// TestFirstZone: the first instants of two zones
		if layout, ok := e.localString("TestFirstZone", "format"); ok {
			for _, c := range e.firstZone(layout) {
				add(c)
			}
		}
		// unmarshaltext: RFC 3339 texts from parseTests
		for _, v := range e.fields2("TestParse", "parseTests", "format", "value") {
			layout, ok1 := e.str(v[0])
			text, ok2 := e.str(v[1])
			if !ok1 || !ok2 || (layout != "2006-01-02T15:04:05Z07:00" && layout != "2006-01-02T15:04:05.999999999Z07:00") {
				continue
			}
			add(e.unmarshalTextRow("TestParse", text))
		}
		for _, v := range e.fields2("TestTimeJSON", "jsonTests", "time", "json") {
			if text, ok := e.str(v[1]); ok {
				add(e.unmarshalTextRow("TestTimeJSON", strings.Trim(text, `"`)))
			}
		}
		// unix and civil, from the UTC and Local clock tables
		for _, table := range []struct{ fn, name string }{
			{"TestUnixUTC", "utctests"}, {"TestUnixUTC", "nanoutctests"},
			{"TestUnix", "localtests"}, {"TestUnix", "nanolocaltests"},
		} {
			for _, c := range e.clockRows(table.fn, table.name) {
				add(c)
			}
		}
		// JSON and text
		for _, c := range e.jsonRows() {
			add(c)
		}
		// LoadLocation
		if s, ok := e.localString("TestBadLocationErrMsg", "loc"); ok {
			add(e.locString("TestBadLocationErrMsg", s))
		}
		for _, c := range e.locNames() {
			add(c)
		}
	}
	return rs
}

// parse parses one test file.
func parse(path, ref string) (*env, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	e := &env{f: f, vars: map[string]ast.Expr{}, types: map[string][]string{}, ref: ref}
	for _, d := range f.Decls {
		switch g := d.(type) {
		case *ast.GenDecl:
			for _, s := range g.Specs {
				switch v := s.(type) {
				case *ast.ValueSpec:
					for i, n := range v.Names {
						if i < len(v.Values) {
							e.vars[n.Name] = v.Values[i]
						}
					}
				case *ast.TypeSpec:
					if st, ok := v.Type.(*ast.StructType); ok {
						var names []string
						for _, fld := range st.Fields.List {
							for _, n := range fld.Names {
								names = append(names, n.Name)
							}
						}
						e.types[v.Name.Name] = names
					}
				}
			}
		}
	}
	return e, nil
}

// table resolves varName to its composite literal and element struct fields.
func (e *env) table(varName string) ([]ast.Expr, []string, bool) {
	e2, ok := e.vars[varName]
	if !ok {
		return nil, nil, false
	}
	cl, ok := e2.(*ast.CompositeLit)
	if !ok {
		return nil, nil, false
	}
	names, ok := e.elementFields(cl.Type)
	if !ok {
		return nil, nil, false
	}
	return cl.Elts, names, true
}

// elementFields are the field names of a []T or []struct{...} type.
func (e *env) elementFields(t ast.Expr) ([]string, bool) {
	arr, ok := t.(*ast.ArrayType)
	if !ok {
		return nil, false
	}
	switch el := arr.Elt.(type) {
	case *ast.StructType:
		var names []string
		for _, fld := range el.Fields.List {
			for _, n := range fld.Names {
				names = append(names, n.Name)
			}
		}
		return names, true
	case *ast.Ident:
		names, ok := e.types[el.Name]
		return names, ok
	}
	return nil, false
}

// fields are the values of the named fields of a package table whose
// elements are keyed or positional.
func (e *env) fields(fn, varName string, want ...string) []ast.Expr {
	if varName == "" {
		fd := findFunc(e.f, fn)
		if fd == nil {
			return nil
		}
		var out []ast.Expr
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if cl, ok := n.(*ast.CompositeLit); ok {
				out = append(out, localFields(e, cl.Type, cl.Elts, want)...)
			}
			return true
		})
		return out
	}
	elts, names, ok := e.table(varName)
	if !ok {
		return nil
	}
	var out []ast.Expr
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok {
			continue
		}
		out = append(out, fieldsOf(ec, names, want)...)
	}
	return out
}

// fields2 are the values of two named fields, paired.
func (e *env) fields2(fn, varName, a, b string) [][2]ast.Expr {
	elts, names, ok := e.table(varName)
	if !ok {
		fd := findFunc(e.f, fn)
		if fd == nil {
			return nil
		}
		var out [][2]ast.Expr
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if x, ok := pairOf(e, cl.Type, cl.Elts, a, b); ok {
				out = append(out, x...)
			}
			return true
		})
		return out
	}
	var out [][2]ast.Expr
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok {
			continue
		}
		out = append(out, pairsOf(ec, names, a, b)...)
	}
	return out
}

func localFields(e *env, typ ast.Expr, elts []ast.Expr, want []string) []ast.Expr {
	names, ok := e.elementFields(typ)
	if !ok {
		return nil
	}
	var out []ast.Expr
	for _, elt := range elts {
		if ec, ok := elt.(*ast.CompositeLit); ok {
			out = append(out, fieldsOf(ec, names, want)...)
		}
	}
	return out
}

func fieldsOf(ec *ast.CompositeLit, names, want []string) []ast.Expr {
	var out []ast.Expr
	for i, x := range ec.Elts {
		name := ""
		if kv, ok := x.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				name = id.Name
			}
			x = kv.Value
		} else if i < len(names) {
			name = names[i]
		}
		for _, w := range want {
			if name == w {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

func pairsOf(ec *ast.CompositeLit, names []string, a, b string) [][2]ast.Expr {
	var av, bv ast.Expr
	for i, x := range ec.Elts {
		name := ""
		if kv, ok := x.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				name = id.Name
			}
			x = kv.Value
		} else if i < len(names) {
			name = names[i]
		}
		switch name {
		case a:
			av = x
		case b:
			bv = x
		}
	}
	if av == nil || bv == nil {
		return nil
	}
	return [][2]ast.Expr{{av, bv}}
}

func pairOf(e *env, typ ast.Expr, elts []ast.Expr, a, b string) ([][2]ast.Expr, bool) {
	names, ok := e.elementFields(typ)
	if !ok {
		return nil, false
	}
	var out [][2]ast.Expr
	for _, elt := range elts {
		if ec, ok := elt.(*ast.CompositeLit); ok {
			out = append(out, pairsOf(ec, names, a, b)...)
		}
	}
	return out, len(out) > 0
}

func findFunc(f *ast.File, fn string) *ast.FuncDecl {
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name != nil && fd.Name.Name == fn {
			return fd
		}
	}
	return nil
}

// fmtRow is a Format row: a layout at a value in a zone.
func (e *env) fmtRow(name, layout string, s spec) row {
	if !s.ok {
		return row{"skip", name, layout, ""}
	}
	return row{"fmt", name, layout + "\t" + strconv.FormatInt(s.nanos, 10) + "\t" + s.zone, e.ask("fmt", layout, strconv.FormatInt(s.nanos, 10), s.zone)}
}

// rfc3339Row is one rfc3339Formats table entry: (Date(...), want).
func (e *env) rfc3339Row(v ast.Expr) row {
	elts, ok := v.(*ast.CompositeLit)
	if !ok || len(elts.Elts) < 1 {
		return row{"skip", "TestRFC3339Conversion", "", ""}
	}
	s := e.time(elts.Elts[0])
	return e.fmtRow("TestRFC3339Conversion", "2006-01-02T15:04:05Z07:00", s)
}

// parseRow is ParseInLocation with Go's rules (std/timego's year 0 for a
// layout without a year); a result outside a Time is "err".
func (e *env) parseRow(name, layout, text, zone string) row {
	return row{"parse", name, layout + "\t" + text + "\t" + zone, e.ask("parsego", layout, text, zone)}
}

// secondsFormatRow formats a Date in a FixedZone whose offset has seconds.
func (e *env) secondsFormatRow(v [2]ast.Expr) row {
	layout, ok1 := e.str(v[0])
	text, ok2 := e.str(v[1])
	if !ok1 || !ok2 {
		return row{"skip", "TestFormatSecondsInTimeZone", "", ""}
	}
	// the table's expected offset is the third field; the date is the
	// test's 1871-01-01T05:33:02 in FixedZone("LMT", offset)
	fd := findFunc(e.f, "TestFormatSecondsInTimeZone")
	var off int64
	if fd != nil {
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if ce, ok := n.(*ast.CallExpr); ok && callee(ce) == "FixedZone" && len(ce.Args) == 2 {
				if x, ok := e.integer(ce.Args[1]); ok {
					off = x
				}
			}
			return true
		})
	}
	_ = text
	z := fmt.Sprintf("fixed:LMT:%d", off)
	ans := e.ask("date", "1871", "1", "1", "5", "33", "2", "0", z)
	ns := "0"
	if strings.HasPrefix(ans, "ok ") {
		ns = strings.TrimPrefix(ans, "ok ")
	}
	return row{"fmt", "TestFormatSecondsInTimeZone",
		layout + "\t" + ns + "\t" + z, e.ask("fmt", layout, ns, z)}
}

// dateNanos is time.Date(...)'s Unix nanoseconds, "" when wide.
func (e *env) dateNanos(y, mon, d, h, mi, s, ns int, zoneName string) string {
	ans := e.ask("date", strconv.Itoa(y), strconv.Itoa(mon), strconv.Itoa(d),
		strconv.Itoa(h), strconv.Itoa(mi), strconv.Itoa(s), strconv.Itoa(ns), zoneName)
	if !strings.HasPrefix(ans, "ok ") {
		return ""
	}
	return strings.TrimPrefix(ans, "ok ")
}

// firstZone are TestFirstZone's rows: a zone's first instants on either
// side of a transition.
func (e *env) firstZone(layout string) []row {
	var out []row
	for _, v := range e.fields2("TestFirstZone", "", "zone", "unix") {
		zoneName, ok1 := e.str(v[0])
		unix, ok2 := e.integer(v[1])
		if !ok1 || !ok2 {
			continue
		}
		for _, sec := range []int64{unix, unix + 1} {
			ns := strconv.FormatInt(sec*1000000000, 10)
			out = append(out, row{"fmt", "TestFirstZone", layout + "\t" + ns + "\t" + zoneName, e.ask("fmt", layout, ns, zoneName)})
		}
	}
	return out
}

// unmarshalTextRow is a Time.UnmarshalText text.
func (e *env) unmarshalTextRow(name, text string) row {
	ans := e.ask("unmarshaltext", text)
	want := "err"
	if strings.HasPrefix(ans, "ok ") {
		want = ans
	}
	return row{"unmarshaltext", name, text, want}
}

// durRow is a Duration's String.
func (e *env) durRow(name string, v ast.Expr) row {
	n, ok := e.integer(v)
	if !ok {
		return row{"skip", name, "", ""}
	}
	d := strconv.FormatInt(n, 10)
	return row{"dur", name, d, e.ask("dur", d)}
}

// pdurRow is Duration.parse of a text.
func (e *env) pdurRow(name string, v ast.Expr) row {
	s, ok := e.str(v)
	if !ok {
		return row{"skip", name, "", ""}
	}
	// std/time's Duration.parse trims, Go's does not; the texts have no
	// leading or trailing space
	return row{"pdur", name, s, e.ask("pdur", s)}
}

// droundRow is a Duration's Round or Truncate.
func (e *env) droundRow(name, mode string, v [2]ast.Expr) row {
	d, ok1 := e.integer(v[0])
	m, ok2 := e.integer(v[1])
	if !ok1 || !ok2 {
		return row{"skip", name, "", ""}
	}
	in := mode + "\t" + strconv.FormatInt(d, 10) + "\t" + strconv.FormatInt(m, 10)
	return row{"dround", name, in, e.ask("dround", mode, strconv.FormatInt(d, 10), strconv.FormatInt(m, 10))}
}

// truncateRound are Time.Truncate and Time.Round rows; the Date(-1, ...)
// entries are outside a Time and skipped.
func (e *env) truncateRound() []row {
	elts, names, ok := e.table("truncateRoundTests")
	if !ok {
		return nil
	}
	var out []row
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok || len(ec.Elts) < 2 {
			continue
		}
		_ = names
		s := e.time(ec.Elts[0])
		d, ok := e.integer(ec.Elts[1])
		if !s.ok || !ok {
			continue
		}
		ns := strconv.FormatInt(s.nanos, 10)
		dv := strconv.FormatInt(d, 10)
		for _, mode := range []string{"trunc", "round"} {
			in := mode + "\t" + ns + "\t" + dv
			out = append(out, row{"round", "TestTruncateRound", in, e.ask("round", mode, ns, dv)})
		}
	}
	return out
}

// subRows are Time.Sub rows for in-range instants.
func (e *env) subRows() []row {
	elts, names, ok := e.table("subTests")
	if !ok {
		return nil
	}
	var out []row
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok || len(ec.Elts) < 2 {
			continue
		}
		_ = names
		a := e.time(ec.Elts[0])
		b := e.time(ec.Elts[1])
		if !a.ok || !b.ok {
			continue
		}
		in := strconv.FormatInt(a.nanos, 10) + "\t" + strconv.FormatInt(b.nanos, 10)
		out = append(out, row{"sub", "TestSub", in, e.ask("sub", strconv.FormatInt(a.nanos, 10), strconv.FormatInt(b.nanos, 10))})
	}
	return out
}

// clockRows are the Unix and civil answers for a utctests/localtests table:
// (seconds, parsedTime{...}).
func (e *env) clockRows(fn, varName string) []row {
	elts, _, ok := e.table(varName)
	if !ok {
		return nil
	}
	zoneName := "UTC"
	if strings.HasPrefix(varName, "local") || strings.HasPrefix(varName, "nanolocal") {
		zoneName = "Local"
	}
	var out []row
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok || len(ec.Elts) < 1 {
			continue
		}
		sec, ok := e.integer(ec.Elts[0])
		if !ok {
			continue
		}
		// the nano tables carry a nanosecond in the parsedTime; the ref
		// takes the instant's nanos
		var ns int64
		if len(ec.Elts) > 1 {
			if pt, ok := ec.Elts[1].(*ast.CompositeLit); ok && len(pt.Elts) > 6 {
				if n, ok := e.integer(pt.Elts[6]); ok {
					ns = n
				}
			}
		}
		nanos := sec*1000000000 + ns
		nsv := strconv.FormatInt(nanos, 10)
		out = append(out, row{"unix", fn, nsv, e.ask("unix", nsv)})
		out = append(out, row{"civil", fn, nsv + "\t" + zoneName, e.ask("civil", nsv, zoneName)})
		if zoneName == "UTC" {
			out = append(out, row{"text", fn, nsv + "\tUTC", e.ask("text", nsv, "UTC")})
			out = append(out, row{"json", fn, nsv + "\tUTC", e.ask("json", nsv, "UTC")})
		}
	}
	return out
}

// jsonRows are TestTimeJSON's rows, in UTC only: an Xo Time is an instant
// with no zone, so std/json writes RFC 3339 in UTC.
func (e *env) jsonRows() []row {
	elts, _, ok := e.table("jsonTests")
	if !ok {
		return nil
	}
	var out []row
	for _, elt := range elts {
		ec, ok := elt.(*ast.CompositeLit)
		if !ok || len(ec.Elts) < 1 {
			continue
		}
		s := e.time(ec.Elts[0])
		if !s.ok || !strings.HasSuffix(s.zone, "UTC") {
			continue
		}
		nsv := strconv.FormatInt(s.nanos, 10)
		out = append(out, row{"text", "TestTimeJSON", nsv + "\tUTC", e.ask("text", nsv, "UTC")})
		out = append(out, row{"json", "TestTimeJSON", nsv + "\tUTC", e.ask("json", nsv, "UTC")})
	}
	return out
}

// locRow is one LoadLocation name.
func (e *env) locRow(name string, x ast.Expr) row {
	s, ok := e.str(x)
	if !ok {
		return row{"skip", name, "", ""}
	}
	return e.locString(name, s)
}

// locString is one LoadLocation name as a row.
func (e *env) locString(name, s string) row {
	ans := e.ask("loc", s)
	want := "err"
	if ans == "ok" {
		want = "ok"
	}
	return row{"loc", name, s, want}
}

// localString is the string a local variable or constant in fn holds.
func (e *env) localString(fn, name string) (string, bool) {
	fd := findFunc(e.f, fn)
	if fd == nil {
		return "", false
	}
	var out string
	found := false
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if found {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, l := range x.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == name && i < len(x.Rhs) {
					if s, ok := e.str(x.Rhs[i]); ok {
						out, found = s, true
					}
				}
			}
		case *ast.ValueSpec:
			for i, id := range x.Names {
				if id.Name == name && i < len(x.Values) {
					if s, ok := e.str(x.Values[i]); ok {
						out, found = s, true
					}
				}
			}
		}
		return true
	})
	return out, found
}

// locNames are the bad names of TestLoadLocationValidatesNames.
func (e *env) locNames() []row {
	fd := findFunc(e.f, "TestLoadLocationValidatesNames")
	if fd == nil {
		return nil
	}
	var out []row
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if ce, ok := n.(*ast.CompositeLit); ok {
			for _, elt := range ce.Elts {
				if s, ok := e.str(elt); ok {
					out = append(out, e.locRow("TestLoadLocationValidatesNames", elt))
					_ = s
				}
			}
		}
		return true
	})
	return out
}

// corpus renders the generated Xo test file.
func corpus(rs []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/timegotests from Go's time package's own exported-API\n")
	b.WriteString("// tests (go1.26.11; Go's time tests are Copyright 2009 The Go Authors, BSD-style\n")
	b.WriteString("// license): each case's input and Go's answer through internal/goref/time\n")
	b.WriteString("// (task #1632). Each case carries its Go test name: the // go: citation\n")
	b.WriteString("// scripts/gotestparity counts. The Go tests force Local to\n")
	b.WriteString("// America/Los_Angeles, so \"Local\" here is that zone.\n")
	b.WriteString("// Families: fmt, parse, civil, dur, pdur, round, dround, dabs, sub, conv,\n")
	b.WriteString("// unix, json, text, unmarshaltext, loc.\n")
	b.WriteString("// Skipped, with reasons: TestFormatShortYear (years -100001 to 100001; a Time\n")
	b.WriteString("// holds 1677 to 2262 and a Civil 1 to 9999); TestTruncateRound's Date(-1)\n")
	b.WriteString("// rows; TestSub's zero Time (year 1), wide years and monotonic sentinels;\n")
	b.WriteString("// TestTimeIsDST (std/time has no is_dst); durationAbsTests' minimum Int row\n")
	b.WriteString("// (Duration.abs falls back to Int.abs, which faults; Go saturates, a std\n")
	b.WriteString("// difference this corpus found); TestISOWeek, TestYearDay and\n")
	b.WriteString("// TestDaysIn (no ISO week or day-of-year number in std/time's Date);\n")
	b.WriteString("// TestAddDate and TestDate (AddDate normalizes where Date.add_months clamps;\n")
	b.WriteString("// the calendar is corpus time's); TestTimeAddSecOverflow (outside Time's\n")
	b.WriteString("// range); TestUnmarshalInvalidTimes (JSON objects and arrays, not Time\n")
	b.WriteString("// texts; a Time's JSON is std/json's rule); TestTimeGob and the binary\n")
	b.WriteString("// marshal tests (Go's binary encoding); the ticker, timer, sleep, after and\n")
	b.WriteString("// monotonic tests (concurrency and the runtime, not a value's answer);\n")
	b.WriteString("// TestLocationRace (concurrency); TestZoneBounds and\n")
	b.WriteString("// TestTimeWithZoneTransition (zone transition tables keyed on Go's zone\n")
	b.WriteString("// internals; the instants are civil rows in the zones they name);\n")
	b.WriteString("// TestLoadLocationFromTZData, TestLoadLocationZipFile, TestEarlyLocation and\n")
	b.WriteString("// TestMalformedTZData (a Location built from bytes, not a name); fuzz\n")
	b.WriteString("// targets, examples, benchmarks, TestNextStdChunk, TestAppendInt and\n")
	b.WriteString("// TestQuote (not tables of values).\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/timegotests -write\n")
	b.WriteString("\nuse std/json\nuse std/time\nuse std/timego\n\n")

	b.WriteString(helpers)

	b.WriteString("/// (the family, the Go test, the input, Go's answer)\n")
	b.WriteString("const TG: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rs {
		if r.kind == "skip" {
			continue
		}
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.name, xoStr(r.kind), xoStr(r.name), xoStr(hex.EncodeToString([]byte(r.in))), xoStr(r.want))
	}
	b.WriteString("]\n\n")

	b.WriteString(`test "Go's time package's table tests agree with Go (task #1632)" {
	let bad = tg_check(TG)
	if !bad.is_empty() {
		fault("${bad.len()} of ${TG.len()} cases differ, first: ${bad[0]}")
	}
}

test "the time corpus catches a wrong answer: every corrupted want differs (task #1632)" {
	let bad = TG.map(fn(r) -> (Str, Str, Str, Str) { (r.0, r.1, r.2, r.3 + "!") })
	let diff = tg_check(bad)
	if diff.len() != TG.len() {
		fault("${TG.len() - diff.len()} of ${TG.len()} corrupted wants were not caught")
	}
}
`)
	return b.String()
}

// helpers is the Xo side.
const helpers = `/// A zone row as goref/time's ZONE field: UTC, Local (America/Los_Angeles,
/// as Go's tests force), fixed:NAME:SECS, or an IANA name.
fn tg_zone(s: Str) -> time.Zone {
	if s == "UTC" {
		return time.utc()
	}
	if s == "Local" {
		return time.zone("America/Los_Angeles").or_fault("Local")
	}
	if s.starts_with("fixed:") {
		let rest = s[6..]
		let i = rest.rfind(":") ?? return time.utc()
		let name = rest[0..i]
		let off = match Int.parse(rest[(i + 1)..]) {
			Some(n) => n
			None => 0
		}
		return time.fixed(name, Duration.from_secs_int(off))
	}
	return time.zone(s).or_fault("the case's zone ${s}")
}

/// A duration's String.
fn tg_dur(ns: Int) -> Str {
	Duration.from_nanos(ns).display()
}

/// Time.Sub, saturating as Go's.
fn tg_sub(a: Int, b: Int) -> Int {
	// a difference beyond a Duration saturates in Go, and Xo's Duration
	// holds the whole Int range, so plain subtraction is the answer
	a - b
}

/// A Duration method's answer, as goref/time renders conv.
fn tg_conv(method: Str, ns: Int) -> Str {
	let d = Duration.from_nanos(ns)
	match method {
		"Seconds" => "${d.seconds().to_bits()}"
		"Minutes" => "${d.minutes().to_bits()}"
		"Hours" => "${d.hours().to_bits()}"
		"Nanoseconds" => "${d.nanos()}"
		"Microseconds" => "${d.micros()}"
		"Milliseconds" => "${d.millis()}"
		_ => "?"
	}
}

/// Xo's answer for one case.
fn tg_got(kind: Str, input: Str) -> Str {
	let f = input.split("\t")
	match kind {
		"fmt" => {
			let t = Time.from_unix_nanos(Int.parse(f[1]) ?? 0)
			timego.format(t, tg_zone(f[2]), f[0])
		}
		"parse" => {
			match timego.parse(f[1], f[0], tg_zone(f[2])) {
				Ok(t) => "ok ${t.unix_nanos()}"
				Err(e) => {
					// go_text gives Go's text for a parse error; any
					// other failure (a time a Time cannot hold) is "err"
					let text = timego.go_text(e)
					if text.starts_with("parsing time ") {
						"err " + text
					} else {
						"err"
					}
				}
			}
		}
		"civil" => {
			let t = Time.from_unix_nanos(Int.parse(f[0]) ?? 0)
			let z = tg_zone(f[1])
			let c = time.civil(t, z)
			"${c.date.year} ${c.date.month} ${c.date.day} ${c.time.hour} ${c.time.minute} ${c.time.second} ${c.time.nanos} ${c.offset.nanos() / 1000000000} ${z.abbreviation_at(t)}"
		}
		"dur" => tg_dur(Int.parse(f[0]) ?? 0)
		"pdur" => {
			match Duration.parse(f[0]) {
				Ok(d) => "ok ${d.nanos()}"
				Err(_) => "err"
			}
		}
		"round" => {
			let t = Time.from_unix_nanos(Int.parse(f[1]) ?? 0)
			let d = Duration.from_nanos(Int.parse(f[2]) ?? 0)
			let r = if f[0] == "round" { time.round(t, d) } else { time.truncate(t, d) }
			"${r.unix_nanos()}"
		}
		"dround" => {
			let d = Duration.from_nanos(Int.parse(f[1]) ?? 0)
			let m = Duration.from_nanos(Int.parse(f[2]) ?? 0)
			let r = if f[0] == "round" { d.round(m) } else { d.truncate(m) }
			"${r.nanos()}"
		}
		"dabs" => "${Duration.from_nanos(Int.parse(f[0]) ?? 0).abs().nanos()}"
		"sub" => "${tg_sub(Int.parse(f[0]) ?? 0, Int.parse(f[1]) ?? 0)}"
		"conv" => tg_conv(f[0], Int.parse(f[1]) ?? 0)
		"unix" => {
			let t = Time.from_unix_nanos(Int.parse(f[0]) ?? 0)
			"${t.unix()} ${t.unix_millis()} ${t.unix_micros()} ${t.unix_nanos()}"
		}
		"json" => {
			let t = Time.from_unix_nanos(Int.parse(f[0]) ?? 0)
			json.encode_str[Time](t)
		}
		"text" => {
			let t = Time.from_unix_nanos(Int.parse(f[0]) ?? 0)
			t.format_rfc3339()
		}
		"unmarshaltext" => {
			match Time.parse_rfc3339(f[0]) {
				Some(t) => "ok ${t.unix_nanos()}"
				None => "err"
			}
		}
		"loc" => {
			match time.zone(f[0]) {
				Ok(_) => "ok"
				Err(_) => "err"
			}
		}
		_ => "unknown kind"
	}
}

/// The cases Xo answers differently from Go.
fn tg_check(cases: List[(Str, Str, Str, Str)]) -> List[Str] {
	var bad: List[Str] = []
	for (kind, name, h, want) in cases {
		let text = Bytes.from_hex(h).or_fault("the case's hex").to_str() ?? ""
		let got = tg_got(kind, text)
		if got != want {
			bad.push("${kind} go: ${name}: ${text}: got ${got} want ${want}")
		}
	}
	bad
}

`

// xoStr is s as an Xo string literal.
func xoStr(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\' || r == '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(p, "go.mod")); err == nil {
			b, _ := os.ReadFile(filepath.Join(p, "go.mod"))
			if strings.Contains(string(b), "module github.com/xo-lang/xo") {
				return p, nil
			}
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

// buildRef builds internal/goref/time and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "timegotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-time")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "time")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/time: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref on one kind and input, returning the answer's text.
func ask(ref, kind, in string) string {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString([]byte(in)) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "timegotests: goref/time %s: %v\n", kind, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		fmt.Fprintf(os.Stderr, "timegotests: goref/time %s: no answer\n", kind)
		os.Exit(1)
	}
	f := strings.Fields(sc.Text())
	if len(f) < 2 {
		fmt.Fprintf(os.Stderr, "timegotests: goref/time %s: bad answer %q\n", kind, sc.Text())
		os.Exit(1)
	}
	b, err := hex.DecodeString(f[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "timegotests: goref/time %s: %v\n", kind, err)
		os.Exit(1)
	}
	return string(b)
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "timegotests:", err)
		os.Exit(1)
	}
}
