// Command biggotests writes the corpus that runs math/big's own table tests
// through std/big (task #1617): the literal tables of the exported-API
// tests of the Go release's math/big, each case put to std/big and to Go
// through internal/goref/big, with the Go test named (// go: TestName, which
// scripts/gotestparity counts). The corpus is
// internal/stdtest/testdata/corpus/biggotests, which TestStdCorpora runs.
//
//	go run ./scripts/biggotests          # print the corpus
//	go run ./scripts/biggotests -write   # write it
//
// Ported tables (the test that holds each):
//
//	intconv_test.go stringTests     TestSetString (SetString's value and refusal),
//	                                TestIntText (Text(base) of the value)
//	ratconv_test.go setStringTests  TestRatSetString
//	ratconv_test.go setStringTests2 TestRatSetString
//	ratconv_test.go floatStringTests TestFloatString
//	floatconv_test.go TestFloatSetFloat64String's table
//	floatconv_test.go TestFloat64Text's table
//	floatconv_test.go TestFloatText's table
//	rat_test.go ratBinTests         TestRatBin (Add, Sub, Mul, Quo)
//	int_test.go sumZZ, prodZZ        TestSumZZ (Add, Sub), TestProdZZ (Mul)
//	float_test.go bitsList, precList TestFloatAdd (Add, Sub), TestFloatMul, TestFloatQuo:
//	                                 each pair of Bits at a precision and mode cycled
//	                                 from precList and the three modes the tests draw
//	intmarsh_test.go encodingTests   TestIntJSONEncoding (marshal and unmarshal)
//	floatmarsh_test.go floatVals     TestFloatJSONEncoding (each sign and precision)
//	ratmarsh_test.go ratNums, ratDenoms TestRatJSONEncoding
//
// The marshalling rows follow the three JSON tests: each table value is
// encoded as its Go test encodes it (SetString base 10; SetPrec(prec).Parse;
// Rat.SetString) and the JSON text Go's encoding/json writes is compared.
// The decode rows send JSON documents through both decoders: the table's
// own texts read back, and one document per refusal shape. Go's round trip
// sets the receiving Float's precision before Unmarshal; std's decoder makes
// a default-precision Float, so only the default-precision decode is compared
// (std/big_test.xo pins the rest).
//
// Skipped, with reasons:
//
//	intconv_test.go TestFormat          Go's Format verbs (%#x, %08b): std/big declares
//	                                    text(base), Rat.Text and Float.text, not Format
//	TestFloatFormat                     same: Go's Format verbs; Text is ported (TestFloatText)
//	intconv_test.go TestScan            fmt.Fscan: not std/big's surface
//	TestGetString, TestAppendText       the same stringTests; the Text they check is covered by iparse
//	TestIntGobEncoding, TestIntXMLEncoding, TestFloatGobEncoding,
//	TestRatGobEncoding, TestRatXMLEncoding, TestFloatGobDecodeShortBuffer,
//	TestFloatGobDecodeInvalid, TestRatGobDecodeShortBuffer
//	                                    gob and XML: not std/big's surface
//	TestGobEncodingNilIntInSlice, TestGobEncodingNilRatInSlice
//	                                    a nil pointer in a slice; std/big's values have no nil
//	TestIntJSONEncodingNil, TestIntAppendTextNil, TestFloatAppendTextNil
//	                                    Go marshals a nil *Int as null or "<nil>"; no value type has one
//	TestIntAppendText, TestFloatAppendText, TestRatAppendText
//	                                    the same text the JSON rows compare (MarshalText)
//	prime_test.go, arith_test.go, nat_test.go            internals (nat arithmetic) or randomized tests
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
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// kase is one corpus case: the Go test, the kind, the input and the want.
type kase struct {
	test, kind, in, want string
}

// portedTables are the Go tables the builders below read. Every Test*
// function whose body refers to one of them is cited in the corpus header
// (task #1680): the same rows answer its checks.
var portedTables = []string{
	"stringTests", "setStringTests", "setStringTests2", "floatStringTests",
	"ratBinTests", "sumZZ", "prodZZ", "bitsList", "precList",
	"encodingTests", "floatVals", "ratNums", "ratDenoms",
}

// tableUsers returns, for each table variable, the Test* functions of the
// math/big test package whose body refers to it.
func tableUsers(dir string, vars []string) map[string][]string {
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	check(err)
	users := map[string][]string{}
	for _, f := range files {
		af, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			continue
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || !strings.HasPrefix(fd.Name.Name, "Test") || fd.Body == nil {
				continue
			}
			for _, v := range vars {
				hit := false
				ast.Inspect(fd.Body, func(x ast.Node) bool {
					if id, ok := x.(*ast.Ident); ok && id.Name == v {
						hit = true
					}
					return !hit
				})
				if hit {
					users[v] = append(users[v], fd.Name.Name)
				}
			}
		}
	}
	for v := range users {
		sort.Strings(users[v])
	}
	return users
}

func main() {
	write := flag.Bool("write", false, "write the corpus file (else print it)")
	flag.Parse()
	goroot, err := goEnv("GOROOT")
	check(err)
	root, err := repoRoot()
	check(err)
	ref, err := buildRef(root)
	check(err)
	dir := filepath.Join(goroot, "src", "math", "big")

	var ks []kase
	add := func(k testKind) {
		for _, c := range k {
			kind := c.kind
			if kind == "iparse" {
				// the reference's parse kind (the corpus renders its answer
				// differently: this kind is std's parse)
				kind = "parse"
			}
			ans := ask(ref, kind, []byte(c.in))
			if ans == nil {
				fmt.Fprintf(os.Stderr, "biggotests: %s %q: no answer\n", c.kind, c.in)
				continue
			}
			ks = append(ks, kase{test: c.test, kind: c.kind, in: c.in, want: string(ans)})
		}
	}

	add(intConvStrings(dir))
	add(ratStrings(dir))
	add(ratFloatStrings(dir))
	add(floatSetFloat64String(dir))
	add(float64Text(dir))
	add(floatText(dir))
	add(ratBin(dir))
	add(intOps(dir))
	add(intTables(dir))
	add(intTables2(dir))
	add(ratCmp(dir))
	add(floatOps(dir))
	add(floatPredicates(dir))
	add(floatRound(dir))
	add(floatConversions(dir))
	add(intMethodTables(dir))
	add(expAndFill(dir))
	add(floatUint64(dir))
	add(floatUnaryAndArith(dir))
	add(floatSqrtAndInf(dir))
	add(ratSet(dir))
	add(floatSet(dir))
	add(intJSON(dir))
	add(floatJSON(dir))
	add(ratJSON(dir))

	sort.Slice(ks, func(i, j int) bool {
		if ks[i].test != ks[j].test {
			return ks[i].test < ks[j].test
		}
		if ks[i].kind != ks[j].kind {
			return ks[i].kind < ks[j].kind
		}
		return ks[i].in < ks[j].in
	})
	text := corpus(ks, tableUsers(dir, portedTables))
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "biggotests", "biggotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(text), 0o644))
		fmt.Fprintf(os.Stderr, "biggotests: wrote %s (%d cases)\n", p, len(ks))
		return
	}
	os.Stdout.WriteString(text)
}

// testKind is one table's cases.
type testKind []struct{ test, kind, in string }

// floatPredicates is float_test.go's TestFloatSetPrec, TestFloatMinPrec,
// TestFloatSign, TestFloatMantExp, TestFloatPredicates and TestFloatIsInt
// through internal/goref/big's fprec, fminprec, fsign, fmant and fisint.
func floatPredicates(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatSetPrec") {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetPrec", "fprec",
			fmt.Sprintf("%s %d", str(r, "x"), num(r, "prec"))})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatMinPrec") {
		out = append(out, struct{ test, kind, in string }{"TestFloatMinPrec", "fminprec", str(r, "x")})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatSign") {
		out = append(out, struct{ test, kind, in string }{"TestFloatSign", "fsign", str(r, "x")})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatMantExp") {
		out = append(out, struct{ test, kind, in string }{"TestFloatMantExp", "fmant", str(r, "x")})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatPredicates") {
		out = append(out, struct{ test, kind, in string }{"TestFloatPredicates", "fsign", str(r, "x")})
	}
	for _, s := range inlineStrings(dir, "float_test.go", "TestFloatIsInt") {
		out = append(out, struct{ test, kind, in string }{"TestFloatIsInt", "fisint",
			strings.TrimSuffix(s, " int")})
	}
	return out
}

// inlineStrings reads a []string literal inside the named test function.
func inlineStrings(dir, file, test string) []string {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file), nil, 0)
	check(err)
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != test {
			return true
		}
		ast.Inspect(fd, func(y ast.Node) bool {
			cl, ok := y.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if _, ok := cl.Type.(*ast.ArrayType); !ok {
				return true
			}
			for _, e := range cl.Elts {
				if lit, ok := e.(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil {
						out = append(out, s)
					}
				}
			}
			return false
		})
		return false
	})
	if len(out) == 0 {
		fmt.Fprintf(os.Stderr, "biggotests: %s's %s: no strings\n", file, test)
	}
	return out
}

// floatRound is float_test.go's TestFloatRound: each table row's binary
// value at its precision under the six modes the test calls (the four
// table columns plus the two infinite modes it derives from them).
func floatRound(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatRound") {
		prec := num(r, "prec")
		x, err := strconv.ParseInt(str(r, "x"), 2, 64)
		if err != nil {
			continue
		}
		for _, m := range []struct{ name, col string }{
			{"ToZero", "zero"}, {"ToNearestEven", "neven"}, {"ToNearestAway", "naway"},
			{"AwayFromZero", "away"}, {"ToNegativeInf", "zero"}, {"ToPositiveInf", "away"},
		} {
			out = append(out, struct{ test, kind, in string }{"TestFloatRound", "fround",
				fmt.Sprintf("%d %d %s", prec, x, m.name)})
		}
	}
	return out
}

// floatConversions is float_test.go's TestFloatInt64, TestFloatSetInt64,
// TestFloatInt, TestFloatSetInt and TestFloatFloat64 through
// internal/goref/big's ftoi, fseti, ftobig, fsetbig and ftof.
func floatConversions(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatInt64") {
		out = append(out, struct{ test, kind, in string }{"TestFloatInt64", "ftoi", str(r, "x")})
	}
	// TestFloatSetInt64's two loops: the value list at full precision, then
	// x = 0x7654321076543210 at each precision 1 to 63, ToZero.
	for _, v := range []int64{0, 1, 2, 10, 100, 1<<32 - 1, 1 << 32, 1<<63 - 1} {
		for _, s := range []int64{1, -1} {
			out = append(out, struct{ test, kind, in string }{"TestFloatSetInt64", "fseti",
				fmt.Sprintf("%d 64 ToNearestEven", s*v)})
		}
	}
	const x int64 = 0x7654321076543210
	for prec := 1; prec <= 63; prec++ {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetInt64", "fseti",
			fmt.Sprintf("%d %d ToZero", x, prec)})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatInt") {
		out = append(out, struct{ test, kind, in string }{"TestFloatInt", "ftobig", str(r, "x")})
	}
	for _, s := range inlineStrings(dir, "float_test.go", "TestFloatSetInt") {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetInt", "fsetbig", s})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatFloat64") {
		out = append(out, struct{ test, kind, in string }{"TestFloatFloat64", "ftof", str(r, "x")})
	}
	return out
}

// intTables is int_test.go's table-driven tests whose rows exercise std's
// BigInt methods: the comparison tables (cmpAbsTests at every sign
// combination), Jacobi's int64 table, ModInverse's element and modulus
// pairs, Sqrt over 0 to 9999 and the powers of ten, and NewInt at the
// minimum Int64.
func intMethodTables(dir string) testKind {
	var out testKind
	vals := varStrings(dir, "int_test.go", "cmpAbsTests")
	for _, a := range vals {
		for _, b := range vals {
			for k := 0; k < 4; k++ {
				x, y := a, b
				if k&1 != 0 {
					x = "-" + x
				}
				if k&2 != 0 {
					y = "-" + y
				}
				out = append(out, struct{ test, kind, in string }{"TestCmpAbs", "icmpabs", x + " " + y})
			}
		}
		out = append(out, struct{ test, kind, in string }{"TestIntCmpSelf", "icmp", a + " " + a})
	}
	for _, r := range inlineTable(dir, "int_test.go", "TestJacobi") {
		out = append(out, struct{ test, kind, in string }{"TestJacobi", "ijacobi",
			fmt.Sprintf("%d %d", num(r, "x"), num(r, "y"))})
	}
	for _, r := range table(dir, "int_test.go", "modInverseTests") {
		out = append(out, struct{ test, kind, in string }{"TestModInverse", "imodinv",
			str(r, "element") + " " + str(r, "modulus")})
	}
	for i := 0; i < 10000; i++ {
		out = append(out, struct{ test, kind, in string }{"TestSqrt", "isqrt", strconv.Itoa(i)})
	}
	for i := 0; i < 1000; i += 10 {
		out = append(out, struct{ test, kind, in string }{"TestSqrt", "isqrt", "1" + strings.Repeat("0", i)})
	}
	out = append(out, struct{ test, kind, in string }{"TestNewIntMinInt64", "op", "toint " + decHex("-9223372036854775808") + " 0 0"})
	return out
}

// varStrings reads a `var NAME = []string{...}` table.
func varStrings(dir, file, name string) []string {
	f, err := parser.ParseFile(token.NewFileSet(), filepath.Join(dir, file), nil, 0)
	check(err)
	var out []string
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range cl.Elts {
			lit, ok := e.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			s, err := strconv.Unquote(lit.Value)
			check(err)
			out = append(out, s)
		}
		return false
	})
	if len(out) == 0 {
		fmt.Fprintf(os.Stderr, "biggotests: %s: %s not found\n", file, name)
	}
	return out
}

// expAndFill ports int_test.go's expTests (minus the one row whose result
// is nil) and TestFillBytes' value list at the exact and 100-byte sizes.
func expAndFill(dir string) testKind {
	var out testKind
	dec := func(s string) string {
		z, ok := new(big.Int).SetString(s, 0)
		if !ok {
			panic("expAndFill: " + s)
		}
		return z.Text(10)
	}
	for _, r := range table(dir, "int_test.go", "expTests") {
		if str(r, "out") == "" {
			continue
		}
		m := "-"
		if s := str(r, "m"); s != "" {
			m = dec(s)
		}
		out = append(out, struct{ test, kind, in string }{"TestExp", "iexp",
			dec(str(r, "x")) + " " + dec(str(r, "y")) + " " + m})
	}
	for _, s := range []string{
		"0", "1000", "0xffffffff", "-0xffffffff", "0xffffffffffffffff",
		"0x10000000000000000",
		"0xabababababababababababababababababababababababababa",
		"0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
	} {
		z, ok := new(big.Int).SetString(s, 0)
		if !ok {
			panic("expAndFill: " + s)
		}
		for _, n := range []int{(z.BitLen() + 7) / 8, 100} {
			out = append(out, struct{ test, kind, in string }{"TestFillBytes", "ifill",
				fmt.Sprintf("%s %d", z.Text(10), n)})
		}
	}
	return out
}

// floatUint64 ports float_test.go's TestFloatUint64: each text, and Go's
// Uint64 value and accuracy.
func floatUint64(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatUint64") {
		out = append(out, struct{ test, kind, in string }{"TestFloatUint64", "fuint64", str(r, "x")})
	}
	return out
}

// floatUnaryAndArith ports float_test.go's TestFloatAbs, TestFloatNeg,
// TestFloatCmpSpecialValues and TestFloatArithmeticRounding.
func floatUnaryAndArith(dir string) testKind {
	var out testKind
	for _, s := range inlineStrings(dir, "float_test.go", "TestFloatAbs") {
		out = append(out, struct{ test, kind, in string }{"TestFloatAbs", "fabs", s})
	}
	for _, s := range inlineStrings(dir, "float_test.go", "TestFloatNeg") {
		out = append(out, struct{ test, kind, in string }{"TestFloatNeg", "fneg", s})
	}
	for _, x := range []string{"-Inf", "-2.71828", "-1", "-0", "0", "1", "2.71828", "Inf"} {
		for _, y := range []string{"-Inf", "-2.71828", "-1", "-0", "0", "1", "2.71828", "Inf"} {
			out = append(out, struct{ test, kind, in string }{"TestFloatCmpSpecialValues", "fcmp", x + " " + y})
		}
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatArithmeticRounding") {
		op := map[rune]string{'+': "add", '-': "sub", '*': "mul", '/': "quo"}[runeValue(r, "op")]
		out = append(out, struct{ test, kind, in string }{"TestFloatArithmeticRounding", "fop2",
			fmt.Sprintf("%s %d %s %d %d", modeValue(r, "mode"), num(r, "prec"), op, num(r, "x"), num(r, "y"))})
	}
	return out
}

// floatSqrtAndInf ports sqrt_test.go's TestFloatSqrt and
// TestFloatSqrtSpecial, float_test.go's TestFloatSetInf, and int_test.go's
// TestFloat64 (an Int's float64 and its accuracy).
func floatSqrtAndInf(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "sqrt_test.go", "TestFloatSqrt") {
		x := str(r, "x")
		for _, p := range []int{24, 53, 64, 65, 100, 128, 129, 200, 256, 400, 600, 800, 1000} {
			out = append(out, struct{ test, kind, in string }{"TestFloatSqrt", "fsqrt",
				fmt.Sprintf("%d %s", p, x)})
		}
	}
	for _, s := range []string{"0", "-0", "Inf"} {
		out = append(out, struct{ test, kind, in string }{"TestFloatSqrtSpecial", "fsqrt_special", s})
	}
	for _, r := range inlineTable(dir, "float_test.go", "TestFloatSetInf") {
		sb := "false"
		if b(r, "signbit") {
			sb = "true"
		}
		out = append(out, struct{ test, kind, in string }{"TestFloatSetInf", "finf",
			fmt.Sprintf("%s %d", sb, num(r, "prec"))})
	}
	for _, r := range inlineTable(dir, "int_test.go", "TestFloat64") {
		out = append(out, struct{ test, kind, in string }{"TestFloat64", "if64", str(r, "istr")})
	}
	return out
}

// ratSet ports rat_test.go's TestRatSetFrac64Rat, TestRatSetInt64 and
// TestRatSetUint64: the Rat those setters build, as RatString. The
// SetFrac64 table's pairs are written out: its min-int64 row overflows the
// table reader's int64.
func ratSet(dir string) testKind {
	var out testKind
	for _, p := range [][2]string{
		{"0", "1"}, {"0", "-1"}, {"1", "1"}, {"-1", "1"}, {"1", "-1"},
		{"-1", "-1"}, {"-9223372036854775808", "-9223372036854775808"},
	} {
		out = append(out, struct{ test, kind, in string }{"TestRatSetFrac64Rat", "rsetfrac", p[0] + " " + p[1]})
	}
	for _, n := range []string{"0", "1", "-1", "12345", "-98765", "9223372036854775807", "-9223372036854775808"} {
		out = append(out, struct{ test, kind, in string }{"TestRatSetInt64", "rsetint", n})
	}
	for _, n := range []string{"0", "1", "12345", "18446744073709551615"} {
		out = append(out, struct{ test, kind, in string }{"TestRatSetUint64", "rsetbig", n})
	}
	return out
}

// floatSet ports float_test.go's TestFloatSetUint64, TestFloatSetInt64 and
// TestFloatSetFloat64: each setter's value and accuracy, and the two
// rounding loops at every precision with ToZero.
func floatSet(dir string) testKind {
	var out testKind
	for _, v := range []string{"0", "1", "2", "10", "100", "4294967295", "4294967296", "18446744073709551615"} {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetUint64", "fuset",
			v + " 64 ToNearestEven"})
	}
	xu := fmt.Sprintf("%d", uint64(0x8765432187654321))
	for p := 1; p <= 64; p++ {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetUint64", "fuset",
			fmt.Sprintf("%s %d ToZero", xu, p)})
	}
	for _, v := range []string{"0", "1", "-1", "2", "-2", "10", "-10", "100", "-100", "4294967295", "-4294967295", "4294967296", "-4294967296", "9223372036854775807", "-9223372036854775808"} {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetInt64", "fiset",
			v + " 64 ToNearestEven"})
	}
	xi := fmt.Sprintf("%d", int64(0x7654321076543210))
	for p := 1; p <= 63; p++ {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetInt64", "fiset",
			fmt.Sprintf("%s %d ToZero", xi, p)})
	}
	// SetFloat64's exact values; its expression and constant entries
	// (1.0/3, math.MaxFloat32, math.MaxFloat64, math.SmallestNonzero*)
	// are skipped, and so is its ToZero rounding loop, which rounds at a
	// precision from_float does not take.
	for _, v := range []string{"0", "1", "-1", "2", "-2", "12345", "-12345", "1e10", "-1e10", "1e100", "-1e100", "3.14159265e10", "-3.14159265e10", "2.718281828e-123", "-2.718281828e-123"} {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetFloat64", "fsetf64", v})
	}
	return out
}

// ---- end of tables --------------------------------------------------------

// intConvStrings is intconv_test.go's stringTests through SetString (iparse:
// base, input) and TestIntText's check that Text(base) is the table's out.
func intConvStrings(dir string) testKind {
	var out testKind
	for _, r := range table(dir, "intconv_test.go", "stringTests") {
		in := str(r, "in")
		base := num(r, "base")
		line := fmt.Sprintf("%d %s", base, in)
		out = append(out, struct{ test, kind, in string }{"TestSetString", "iparse", line})
		if b(r, "ok") {
			out = append(out, struct{ test, kind, in string }{"TestIntText", "iparse", line})
		}
	}
	return out
}

// ratStrings is ratconv_test.go's setStringTests and setStringTests2
// through Rat.SetString.
func ratStrings(dir string) testKind {
	var out testKind
	for _, v := range []string{"setStringTests", "setStringTests2"} {
		for _, r := range table(dir, "ratconv_test.go", v) {
			out = append(out, struct{ test, kind, in string }{"TestRatSetString", "rparse", str(r, "in")})
		}
	}
	return out
}

// ratFloatStrings is ratconv_test.go's floatStringTests through
// Rat.FloatString.
func ratFloatStrings(dir string) testKind {
	var out testKind
	for _, r := range table(dir, "ratconv_test.go", "floatStringTests") {
		out = append(out, struct{ test, kind, in string }{"TestFloatString", "rfloat",
			fmt.Sprintf("%d %s", num(r, "prec"), str(r, "in"))})
	}
	return out
}

// floatSetFloat64String is floatconv_test.go's TestFloatSetFloat64String
// table: each s through Float.SetString at 53 bits, answered as the
// Float64 bits (or "bad").
func floatSetFloat64String(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "floatconv_test.go", "TestFloatSetFloat64String") {
		out = append(out, struct{ test, kind, in string }{"TestFloatSetFloat64String", "ffloat",
			"53 " + str(r, "s")})
	}
	return out
}

// float64Text is floatconv_test.go's TestFloat64Text table: a float64 and
// a format, through Str.SetFloat64 and Text.
func float64Text(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "floatconv_test.go", "TestFloat64Text") {
		x := float64Value(r, "x")
		out = append(out, struct{ test, kind, in string }{"TestFloat64Text", "f64text",
			fmt.Sprintf("%d %d %d", int64(math.Float64bits(x)), int(runeValue(r, "format")), num(r, "prec"))})
	}
	return out
}

// floatText is floatconv_test.go's TestFloatText table: a decimal string
// parsed at a precision, the mode, then Text(format, digits).
func floatText(dir string) testKind {
	var out testKind
	for _, r := range inlineTable(dir, "floatconv_test.go", "TestFloatText") {
		mode := modeValue(r, "round")
		out = append(out, struct{ test, kind, in string }{"TestFloatText", "fsettext",
			fmt.Sprintf("%d %s %d %d %s", num(r, "prec"), mode, int(runeValue(r, "format")), num(r, "digits"), str(r, "x"))})
	}
	return out
}

// ratBin is rat_test.go's ratBinTests: Add both ways, Sub from the sum,
// Mul both ways, Quo from the product.
func ratBin(dir string) testKind {
	var out testKind
	// testRatBin compares x op y with z: Add x y = sum, Sub sum x = y,
	// Mul x y = prod, Quo prod x = y (and the symmetric forms)
	for _, r := range table(dir, "rat_test.go", "ratBinTests") {
		x, y, sum, prod := str(r, "x"), str(r, "y"), str(r, "sum"), str(r, "prod")
		for _, c := range [][3]string{
			{"add", x, y}, {"add", y, x},
			{"sub", sum, x}, {"sub", sum, y},
			{"mul", x, y}, {"mul", y, x},
		} {
			if strings.Contains(c[1], " ") || strings.Contains(c[2], " ") {
				continue
			}
			out = append(out, struct{ test, kind, in string }{"TestRatBin", "rop", c[0] + " " + c[1] + " " + c[2]})
		}
		if x != "0" {
			out = append(out, struct{ test, kind, in string }{"TestRatBin", "rop", "quo " + prod + " " + x})
		}
		if y != "0" {
			out = append(out, struct{ test, kind, in string }{"TestRatBin", "rop", "quo " + prod + " " + y})
		}
	}
	return out
}

// intOps is int_test.go's sumZZ (Add and Sub permutations) and prodZZ
// (Mul), whose NewInt literals give the operands.
func intOps(dir string) testKind {
	var out testKind
	add := func(test, op string, a, b int64) {
		out = append(out, struct{ test, kind, in string }{test, "op",
			fmt.Sprintf("%s %x %x 0", op, bigHex(a), bigHex(b))})
	}
	for _, r := range table(dir, "int_test.go", "sumZZ") {
		z, x, y := num(r, "z"), num(r, "x"), num(r, "y")
		add("TestSumZZ", "add", x, y)
		add("TestSumZZ", "add", y, x)
		add("TestSumZZ", "sub", z, x)
		add("TestSumZZ", "sub", z, y)
	}
	for _, r := range table(dir, "int_test.go", "prodZZ") {
		x, y := num(r, "x"), num(r, "y")
		add("TestProdZZ", "mul", x, y)
		add("TestProdZZ", "mul", y, x)
	}
	return out
}

// intTables ports int_test.go's literal tables the Int methods answer
// (task #1680): lshTests and rshTests (Lsh, Rsh), notTests (Not),
// bitLenTests (BitLen), tzbTests (TrailingZeroBits), and int64Tests (Int64,
// "none" past its range).
func intTables(dir string) testKind {
	var out testKind
	add := func(test, op, a string, k int64) {
		out = append(out, struct{ test, kind, in string }{test, "op",
			fmt.Sprintf("%s %s 0 %d", op, decHex(a), k)})
	}
	for _, r := range table(dir, "int_test.go", "lshTests") {
		add("TestLsh", "lsh", str(r, "in"), num(r, "shift"))
	}
	for _, r := range table(dir, "int_test.go", "rshTests") {
		add("TestRsh", "rsh", str(r, "in"), num(r, "shift"))
	}
	for _, r := range table(dir, "int_test.go", "notTests") {
		add("TestNot", "not", str(r, "in"), 0)
	}
	for _, r := range table(dir, "int_test.go", "bitLenTests") {
		add("TestBitLen", "bitlen", str(r, "in"), 0)
	}
	for _, r := range table(dir, "int_test.go", "tzbTests") {
		add("TestTrailingZeroBits", "tz", str(r, "in"), 0)
	}
	for _, s := range literalStrings(dir, "int_test.go", "int64Tests") {
		add("TestInt64", "toint", s, 0)
	}
	return out
}

// ratCmp is rat_test.go's ratCmpTests through Rat.Cmp.
func ratCmp(dir string) testKind {
	var out testKind
	for _, r := range table(dir, "rat_test.go", "ratCmpTests") {
		out = append(out, struct{ test, kind, in string }{"TestRatCmp", "rop",
			"cmp " + str(r, "rat1") + " " + str(r, "rat2")})
	}
	return out
}

// decHex is a Go numeric literal string (base 0) as the reference reads
// op operands: base 16 digits.
func decHex(s string) string {
	z, ok := new(big.Int).SetString(s, 0)
	if !ok {
		panic("decHex: " + s)
	}
	return z.Text(16)
}

// intJSON is intmarsh_test.go's encodingTests through TestIntJSONEncoding:
// each sign of each value encoded at base 10, and the documents the test's
// round trip sends back.
func intJSON(dir string) testKind {
	var out testKind
	for _, v := range literalStrings(dir, "intmarsh_test.go", "encodingTests") {
		for _, sign := range []string{"", "+", "-"} {
			out = append(out, struct{ test, kind, in string }{"TestIntJSONEncoding", "ijson", sign + v})
		}
	}
	for _, doc := range []string{
		`{"i":0}`, `{"i":-0}`, `{"i":1234567890}`, `{"i":18446744073709551616}`,
		`{"i":-18446744073709551616}`, `{"i":1.5}`, `{"i":1e3}`, `{"i":0.0}`,
		`{"i":-1.5e-3}`,
	} {
		out = append(out, struct{ test, kind, in string }{"TestIntJSONEncoding", "idecode", doc})
	}
	return out
}

// intTables2 ports int_test.go's divisionSignsTests (Quo, Rem, Div, Mod and
// both pairs), bitwiseTests (And, Or, Xor, AndNot), gcdTests (GCD) and
// prime_test.go's primes and composites (ProbablyPrime at 20 rounds).
func intTables2(dir string) testKind {
	var out testKind
	add := func(test, op, a, b string, k int64) {
		out = append(out, struct{ test, kind, in string }{test, "op",
			fmt.Sprintf("%s %s %s %d", op, a, b, k)})
	}
	for _, r := range table(dir, "int_test.go", "divisionSignsTests") {
		x := big.NewInt(num(r, "x")).Text(16)
		y := big.NewInt(num(r, "y")).Text(16)
		for _, op := range []string{"quo", "rem", "div", "mod", "quorem", "divmod"} {
			add("TestDivisionSigns", op, x, y, 0)
		}
	}
	for _, r := range table(dir, "int_test.go", "bitwiseTests") {
		x, y := decHex(str(r, "x")), decHex(str(r, "y"))
		for _, op := range []string{"and", "or", "xor", "andnot"} {
			add("TestBitwise", op, x, y, 0)
		}
	}
	for _, r := range table(dir, "int_test.go", "gcdTests") {
		add("TestGcd", "gcd", decHex(str(r, "a")), decHex(str(r, "b")), 0)
	}
	for _, s := range literalStrings(dir, "prime_test.go", "primes") {
		add("TestProbablyPrime", "prime", decHex(s), "0", 20)
	}
	for _, s := range literalStrings(dir, "prime_test.go", "composites") {
		// the source's strings.Map(cutSpace, s) before SetString
		add("TestProbablyPrime", "prime", decHex(strings.Join(strings.Fields(s), "")), "0", 20)
	}
	return out
}

// floatJSON is floatmarsh_test.go's floatVals through TestFloatJSONEncoding:
// each sign of each value at each precision the test parses it at, and the
// documents its round trip sends back.
func floatJSON(dir string) testKind {
	var out testKind
	precs := []int64{0, 1, 2, 10, 53, 64, 100, 1000}
	for _, v := range literalStrings(dir, "floatmarsh_test.go", "floatVals") {
		for _, sign := range []string{"", "+", "-"} {
			for _, prec := range precs {
				out = append(out, struct{ test, kind, in string }{"TestFloatJSONEncoding", "fjson",
					fmt.Sprintf("%d %s", prec, sign+v)})
			}
		}
	}
	for _, doc := range []string{
		`{"f":"0.1"}`, `{"f":"1e100"}`, `{"f":"-Inf"}`, `{"f":"+Inf"}`,
		`{"f":"0x1p-3"}`, `{"f":"abc"}`, `{"f":"1e999999999999"}`,
		`{"f":""}`, `{"f":"1.5e"}`,
	} {
		out = append(out, struct{ test, kind, in string }{"TestFloatJSONEncoding", "fdecode", doc})
	}
	return out
}

// ratJSON is ratmarsh_test.go's ratNums and ratDenoms through
// TestRatJSONEncoding, and the documents its round trip sends back.
func ratJSON(dir string) testKind {
	var out testKind
	for _, n := range literalStrings(dir, "ratmarsh_test.go", "ratNums") {
		for _, d := range literalStrings(dir, "ratmarsh_test.go", "ratDenoms") {
			out = append(out, struct{ test, kind, in string }{"TestRatJSONEncoding", "rjson", n + "/" + d})
		}
	}
	for _, doc := range []string{
		`{"r":"-3/4"}`, `{"r":"1.25"}`, `{"r":"0x10"}`, `{"r":"1/2"}`,
		`{"r":"1/0"}`, `{"r":"abc"}`, `{"r":"1/2/3"}`, `{"r":""}`,
	} {
		out = append(out, struct{ test, kind, in string }{"TestRatJSONEncoding", "rdecode", doc})
	}
	return out
}

// literalStrings is the []string var NAME of a Go file.
func literalStrings(dir, file, name string) []string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	var out []string
	found := false
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		found = true
		for _, e := range cl.Elts {
			lit, ok := e.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				continue
			}
			if s, err := strconv.Unquote(lit.Value); err == nil {
				out = append(out, s)
			}
		}
		return false
	})
	if !found {
		fmt.Fprintf(os.Stderr, "biggotests: %s: %s not found\n", file, name)
	}
	return out
}

// bigHex is an int64 as a big.Int's base 16 text.
func bigHex(v int64) string { return big.NewInt(v).Text(16) }

// floatOps is float_test.go's bitsList through the four operations, each
// pair at a precision and mode cycled from the source's precList and the
// three modes its test draws (TestFloatAdd, TestFloatMul, TestFloatQuo).
func floatOps(dir string) testKind {
	bits := bitsList(dir)
	var out testKind
	precModes := [][2]string{}
	modes := []string{"ToZero", "ToNearestEven", "AwayFromZero"}
	for i, p := range prec64(dir) {
		precModes = append(precModes, [2]string{fmt.Sprint(p), modes[i%len(modes)]})
	}
	testOf := map[string]string{"add": "TestFloatAdd", "sub": "TestFloatAdd", "mul": "TestFloatMul", "quo": "TestFloatQuo"}
	n := 0
	for _, xb := range bits {
		for _, yb := range bits {
			x, xp := bitsText(xb)
			y, _ := bitsText(yb)
			if xp > 1024 {
				continue
			}
			for _, op := range []string{"add", "sub", "mul", "quo"} {
				if op == "quo" && y == "0" {
					continue
				}
				pm := precModes[n%len(precModes)]
				n++
				out = append(out, struct{ test, kind, in string }{testOf[op], "fop",
					fmt.Sprintf("%s %s %s %s %s", op, x, y, pm[0], pm[1])})
			}
		}
	}
	return out
}

// bitsList is float_test.go's bitsList: each entry's exponents.
func bitsList(dir string) [][]int64 {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, "float_test.go"), nil, 0)
	check(err)
	var out [][]int64
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "bitsList" || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range cl.Elts {
			ec, ok := e.(*ast.CompositeLit)
			if !ok {
				out = append(out, nil)
				continue
			}
			var bits []int64
			for _, b := range ec.Elts {
				if v, ok := eval(b, map[string]any{}).(int64); ok {
					bits = append(bits, v)
				}
			}
			out = append(out, bits)
		}
		return false
	})
	return out
}

// prec64 is float_test.go's precList.
func prec64(dir string) []int64 {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, "float_test.go"), nil, 0)
	check(err)
	var out []int64
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != "precList" || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, e := range cl.Elts {
			if v, ok := eval(e, map[string]any{}).(int64); ok {
				out = append(out, v)
			}
		}
		return false
	})
	return out
}

// bitsText is a Bits entry as an exact float: its Text('p', -1) and the
// precision it needs.
func bitsText(b []int64) (string, int64) {
	f := new(big.Float).SetPrec(4096)
	for _, e := range b {
		t := new(big.Float).SetPrec(4096)
		if e >= 0 {
			t.SetInt(new(big.Int).Lsh(big.NewInt(1), uint(e)))
		} else {
			t.SetRat(new(big.Rat).SetFrac(big.NewInt(1), new(big.Int).Lsh(big.NewInt(1), uint(-e))))
		}
		f.Add(f, t)
	}
	return f.Text('p', -1), int64(f.MinPrec())
}

// ---- reading the Go tables ------------------------------------------------

// row is one table row: field name to evaluated value (nil for zero).
type row map[string]any

// fieldOrder is a table's struct field order for positional rows.
var fieldOrder = map[string][]string{}

// table reads the package-level variable's table literal.
func table(dir, file, name string) []row {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	env := consts(f)
	var out []row
	ast.Inspect(f, func(x ast.Node) bool {
		vs, ok := x.(*ast.ValueSpec)
		if !ok || len(vs.Names) != 1 || vs.Names[0].Name != name || len(vs.Values) != 1 {
			return true
		}
		cl, ok := vs.Values[0].(*ast.CompositeLit)
		if !ok {
			return true
		}
		order := fieldNames(cl.Type)
		if order == nil {
			order = structTypes(f)[typeName(cl.Type)]
		}
		for _, e := range cl.Elts {
			out = append(out, decodeRow(fset, e, order, env))
		}
		return false
	})
	if len(out) == 0 {
		fmt.Fprintf(os.Stderr, "biggotests: %s's %s: no rows\n", file, name)
	}
	return out
}

// inlineTable reads the []struct{...}{...} literal inside the named test
// function (its loop's range expression).
func inlineTable(dir, file, test string) []row {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(dir, file), nil, 0)
	check(err)
	env := consts(f)
	var out []row
	done := false
	ast.Inspect(f, func(x ast.Node) bool {
		fd, ok := x.(*ast.FuncDecl)
		if !ok || fd.Name.Name != test {
			return true
		}
		ast.Inspect(fd, func(y ast.Node) bool {
			if done {
				return false
			}
			cl, ok := y.(*ast.CompositeLit)
			if !ok {
				return true
			}
			if _, ok := cl.Type.(*ast.ArrayType); !ok {
				return true
			}
			order := fieldNames(cl.Type)
			for _, e := range cl.Elts {
				out = append(out, decodeRow(fset, e, order, env))
			}
			done = true
			return false
		})
		return false
	})
	if len(out) == 0 {
		fmt.Fprintf(os.Stderr, "biggotests: %s's %s: no rows\n", file, test)
	}
	return out
}

// fieldNames is a struct type's field names in order (the slice a
// composite literal has unwrapped).
func fieldNames(t ast.Expr) []string {
	if at, ok := t.(*ast.ArrayType); ok {
		t = at.Elt
	}
	st, ok := t.(*ast.StructType)
	if !ok {
		return nil
	}
	var out []string
	for _, f := range st.Fields.List {
		if len(f.Names) == 0 {
			out = append(out, "_")
			continue
		}
		for _, n := range f.Names {
			out = append(out, n.Name)
		}
	}
	return out
}

// typeName is the identifier of a table's element type (T, *T or []T).
func typeName(t ast.Expr) string {
	for {
		switch x := t.(type) {
		case *ast.ArrayType:
			t = x.Elt
		case *ast.StarExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return ""
		}
	}
}

// structTypes maps the file's named struct types to their field names.
func structTypes(f *ast.File) map[string][]string {
	out := map[string][]string{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}
		for _, sp := range gd.Specs {
			ts, ok := sp.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if names := fieldNames(ts.Type); names != nil {
				out[ts.Name.Name] = names
			}
		}
	}
	return out
}

// decodeRow evaluates one element: keyed fields by name, or positional in
// the struct's order.
func decodeRow(fset *token.FileSet, e ast.Expr, order []string, env map[string]any) row {
	r := row{}
	cl, ok := e.(*ast.CompositeLit)
	if !ok {
		return r
	}
	pos := 0
	for _, el := range cl.Elts {
		if kv, ok := el.(*ast.KeyValueExpr); ok {
			if id, ok := kv.Key.(*ast.Ident); ok {
				r[id.Name] = eval(kv.Value, env)
			}
			continue
		}
		if pos < len(order) {
			r[order[pos]] = eval(el, env)
		}
		pos++
	}
	return r
}

// consts reads the file's package-level const and simple var values.
func consts(f *ast.File) map[string]any {
	env := map[string]any{}
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || (gd.Tok != token.CONST && gd.Tok != token.VAR) {
			continue
		}
		for _, sp := range gd.Specs {
			vs, ok := sp.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, n := range vs.Names {
				if i < len(vs.Values) {
					if v := eval(vs.Values[i], env); v != nil {
						env[n.Name] = v
					}
				}
			}
		}
	}
	return env
}

// eval evaluates the literal expressions the tables use: literals, unary
// and binary arithmetic, other constants, and math.Inf, math.NaN,
// math.Copysign and big.NewInt.
func eval(e ast.Expr, env map[string]any) any {
	switch x := e.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.INT:
			v, err := strconv.ParseInt(x.Value, 0, 64)
			if err != nil {
				return nil
			}
			return v
		case token.FLOAT:
			v, err := strconv.ParseFloat(x.Value, 64)
			if err != nil {
				return nil
			}
			return v
		case token.STRING:
			s, err := strconv.Unquote(x.Value)
			if err != nil {
				return nil
			}
			return s
		case token.CHAR:
			r, _, _, err := strconv.UnquoteChar(x.Value[1:len(x.Value)-1], '\'')
			if err != nil {
				return nil
			}
			return rune(r)
		}
	case *ast.ParenExpr:
		return eval(x.X, env)
	case *ast.UnaryExpr:
		v := eval(x.X, env)
		switch x.Op {
		case token.SUB:
			switch n := v.(type) {
			case int64:
				return -n
			case float64:
				return -n
			}
		case token.XOR:
			if n, ok := v.(int64); ok {
				return ^n
			}
		case token.ADD:
			return v
		}
	case *ast.BinaryExpr:
		a, b := eval(x.X, env), eval(x.Y, env)
		if ai, ok := a.(int64); ok {
			if bi, ok := b.(int64); ok {
				switch x.Op {
				case token.ADD:
					return ai + bi
				case token.SUB:
					return ai - bi
				case token.MUL:
					return ai * bi
				case token.QUO:
					if bi != 0 {
						return ai / bi
					}
				case token.SHL:
					return ai << uint(bi)
				case token.SHR:
					return ai >> uint(bi)
				}
			}
		}
		if af, ok := a.(float64); ok {
			if bf, ok := b.(float64); ok {
				switch x.Op {
				case token.ADD:
					return af + bf
				case token.SUB:
					return af - bf
				case token.MUL:
					return af * bf
				case token.QUO:
					return af / bf
				}
			}
		}
	case *ast.Ident:
		if x.Name == "true" {
			return true
		}
		if x.Name == "false" {
			return false
		}
		if v, ok := env[x.Name]; ok {
			return v
		}
		if isModeName(x.Name) {
			return "mode:" + x.Name
		}
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok {
			return id.Name + "." + x.Sel.Name
		}
	case *ast.CallExpr:
		fn := eval(x.Fun, env)
		name, _ := fn.(string)
		var args []any
		for _, a := range x.Args {
			args = append(args, eval(a, env))
		}
		switch name {
		case "math.Inf":
			if len(args) == 1 {
				if s, ok := args[0].(int64); ok && s < 0 {
					return math.Inf(-1)
				}
				return math.Inf(1)
			}
		case "math.NaN":
			return math.NaN()
		case "math.Copysign":
			if len(args) == 2 {
				a, _ := args[0].(float64)
				b, _ := args[1].(float64)
				return math.Copysign(a, b)
			}
		case "big.NewInt":
			if len(args) == 1 {
				return args[0]
			}
		case "NewInt":
			if len(args) == 1 {
				return args[0]
			}
		}
		if strings.HasSuffix(name, "RoundingMode") || strings.HasPrefix(name, "To") || strings.HasPrefix(name, "Away") {
			return "mode:" + strings.TrimPrefix(strings.TrimPrefix(name, "big."), "mode:")
		}
	}
	return nil
}

// isModeName reports a big.RoundingMode name the tables write bare.
func isModeName(s string) bool {
	switch s {
	case "ToNearestEven", "ToNearestAway", "ToZero", "AwayFromZero", "ToNegativeInf", "ToPositiveInf":
		return true
	}
	return false
}

// ---- field accessors ------------------------------------------------------

func str(r row, k string) string {
	if v, ok := r[k].(string); ok {
		return v
	}
	return ""
}

func num(r row, k string) int64 {
	switch v := r[k].(type) {
	case int64:
		return v
	case rune:
		return int64(v)
	case float64:
		return int64(v)
	}
	return 0
}

func b(r row, k string) bool {
	v, _ := r[k].(bool)
	return v
}

func runeValue(r row, k string) rune {
	if v, ok := r[k].(rune); ok {
		return v
	}
	return rune(num(r, k))
}

func float64Value(r row, k string) float64 {
	if v, ok := r[k].(float64); ok {
		return v
	}
	return float64(num(r, k))
}

// modeValue is the row's rounding mode: "default" for defaultRound, a
// mode's name for the others.
func modeValue(r row, k string) string {
	switch v := r[k].(type) {
	case string:
		if v == "" {
			return "default"
		}
		if s, ok := strings.CutPrefix(v, "mode:"); ok {
			return s
		}
		return v
	}
	return "default"
}

// ---- the reference and the corpus ----------------------------------------

// repoRoot is the checkout's root, found from the working directory.
func repoRoot() (string, error) {
	p, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if b, err := os.ReadFile(filepath.Join(p, "go.mod")); err == nil && strings.Contains(string(b), "module github.com/xo-lang/xo") {
			return p, nil
		}
		up := filepath.Dir(p)
		if up == p {
			return "", fmt.Errorf("no repository root above the working directory")
		}
		p = up
	}
}

func goEnv(k string) (string, error) {
	out, err := exec.Command("go", "env", k).Output()
	return strings.TrimSpace(string(out)), err
}

// buildRef builds internal/goref/big and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "biggotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-big")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "big")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/big: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs the reference on one kind and input.
func ask(ref, kind string, in []byte) []byte {
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader("0 " + kind + " " + hex.EncodeToString(in) + "\n")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil
	}
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	if !sc.Scan() {
		return nil
	}
	f := strings.Fields(sc.Text())
	if len(f) == 1 {
		// the answer is the empty string (an empty FillBytes buffer)
		return []byte{}
	}
	if len(f) < 2 {
		return nil
	}
	bs, err := hex.DecodeString(f[1])
	if err != nil {
		return nil
	}
	return bs
}

// corpus renders the generated Xo test file.
func corpus(ks []kase, users map[string][]string) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/biggotests from go's math/big table tests (BSD): the\n")
	b.WriteString("// literal tables of intconv_test.go, ratconv_test.go, floatconv_test.go,\n")
	b.WriteString("// rat_test.go, intmarsh_test.go, floatmarsh_test.go and ratmarsh_test.go,\n")
	b.WriteString("// each case's answer asked of go through internal/goref/big.\n")
	b.WriteString("// Each case carries its Go test name: the // go: citation scripts/gotestparity\n")
	b.WriteString("// counts. The marshalling rows encode each table value as its Go test does\n")
	b.WriteString("// (SetString base 10; SetPrec(prec).Parse; Rat.SetString) and compare the\n")
	b.WriteString("// JSON text Go's encoding/json writes; the decode rows send JSON documents\n")
	b.WriteString("// through both decoders. Only JSON numbers reach the Int decoder: std's\n")
	b.WriteString("// BigInt field is a json.Number, where Go's UnmarshalJSON would also see a\n")
	b.WriteString("// string token's quotes, so the string shapes are left out. Go's round trip\n")
	b.WriteString("// sets the receiving Float's precision before Unmarshal; std's decoder makes\n")
	b.WriteString("// a default-precision Float, so only that decode is compared (std/big_test.xo\n")
	b.WriteString("// pins the rest). Skipped, with reasons:\n")
	b.WriteString("//   int_test.go's binOpTests: operands are NewInt/helper calls over composites, not\n")
	b.WriteString("//     literals (the fuzz property already covers Int operations)\n")
	b.WriteString("//   float_test.go's arithmetic: operands are the bitsList cross product with\n")
	b.WriteString("//     precList and modes; scripts/bigfloat handles them\n")
	b.WriteString("//   TestFormat and TestFloatFormat: Go's Format verbs; std/big declares text(base),\n")
	b.WriteString("//     text() and Float.text, and Text is ported (TestIntText, TestFloat64Text, TestFloatText)\n")
	b.WriteString("//   TestScan, TestScanExponent: fmt.Fscan, not std/big's surface\n")
	b.WriteString("//   the *GobEncoding, *XMLEncoding and *GobDecode tests: gob and XML, not\n")
	b.WriteString("//     std/big's surface\n")
	b.WriteString("//   the AppendText and nil tests: the text the JSON rows compare, or a nil\n")
	b.WriteString("//     pointer no std/big value has\n")
	b.WriteString("//   TestExp's one row whose result is nil: std's exp has no nil result to compare\n")
	b.WriteString("//   TestFillBytes' too-small buffer: Go panics, std's fill_bytes has no panic\n")
	b.WriteString("//   primetest, arith_test, nat_test: randomized, or nat internals\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/biggotests -write\n")
	b.WriteString("// The tables the rows come from are read by these Go tests too, so the\n")
	b.WriteString("// same rows answer their checks (task #1680):\n")
	for _, t := range portedTables {
		if len(users[t]) == 0 {
			continue
		}
		fmt.Fprintf(&b, "//   %s: %s\n", t, strings.Join(users[t], ", "))
	}
	b.WriteString("\nuse std/big\nuse std/json\n\n")
	b.WriteString("struct MI { i: big.BigInt } derive Json\n")
	b.WriteString("struct MF { f: big.BigFloat } derive Json\n")
	b.WriteString("struct MR { r: big.BigRat } derive Json\n\n")
	b.WriteString("/// (the Go test, the kind, the input, go's answer)\n")
	b.WriteString("const BG: List[(Str, Str, Str, Str)] = [\n")
	for _, k := range ks {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", k.test, xoStr(k.test), xoStr(k.kind), xoStr(k.in), xoStr(k.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(`/// The answer std/big gives to one case, rendered as the reference does.
fn bg_run(kind: Str, input: Str) -> Str {
	if kind == "iparse" {
		let f = input.split_n(" ", 2)
		let base = Int.parse(f[0]) ?? 10
		let text = if f.len() > 1 { f[1] } else { "" }
		match big.parse(text, base) {
			Ok(x) => x.text(16) + " " + x.text(10)
			Err(e) => "bad " + e.display()
		}
	} else if kind == "rparse" {
		match big.parse_rat(input) {
			Ok(x) => x.rat_text()
			Err(_) => "bad"
		}
	} else if kind == "rfloat" {
		let f = input.split_n(" ", 2)
		let prec = Int.parse(f[0]) ?? 0
		match big.parse_rat(f[1]) {
			Ok(x) => x.float_text(prec)
			Err(_) => "bad"
		}
	} else if kind == "rop" {
		let f = input.split_n(" ", 3)
		bg_rop(f[0], f[1], f[2])
	} else if kind == "ffloat" {
		let f = input.split_n(" ", 2)
		let prec = Int.parse(f[0]) ?? 0
		match big.parse_float(f[1], 0, prec) {
			Ok(x) => "${x.to_float().0.to_bits()}"
			Err(_) => "bad"
		}
	} else if kind == "f64text" {
		let f = input.split_n(" ", 3)
		let bits = Int.parse(f[0]) ?? 0
		let format = Int.parse(f[1]) ?? 103
		let digits = Int.parse(f[2]) ?? 0
		big.from_float(Float.from_bits(bits), 53).text(format, digits)
	} else if kind == "fsettext" {
		let f = input.split_n(" ", 5)
		let prec = Int.parse(f[0]) ?? 0
		let mode = bg_mode(f[1])
		let format = Int.parse(f[2]) ?? 103
		let digits = Int.parse(f[3]) ?? 0
		let x = big.parse_float(f[4], 0, prec).or_fault("the case's float")
		let y = if f[1] == "default" { x } else { x.with_mode(mode) }
		y.text(format, digits)
	} else if kind == "op" {
		let f = input.split_n(" ", 4)
		let a = big.parse(f[1], 16).or_fault("an operand")
		let b = big.parse(f[2], 16).or_fault("an operand")
		match f[0] {
			"add" => a.add(b).text(16)
			"sub" => a.sub(b).text(16)
			"mul" => a.mul(b).text(16)
			"quo" => a.quo(b).text(16)
			"rem" => a.rem(b).text(16)
			"div" => a.div(b).text(16)
			"mod" => a.mod(b).text(16)
			"quorem" => {
				let (q, r) = a.quo_rem(b)
				"${q.text(16)} ${r.text(16)}"
			}
			"divmod" => {
				let (q, r) = a.div_mod(b)
				"${q.text(16)} ${r.text(16)}"
			}
			"and" => a.and(b).text(16)
			"or" => a.or(b).text(16)
			"xor" => a.xor(b).text(16)
			"andnot" => a.and_not(b).text(16)
			"gcd" => a.gcd(b).text(16)
			"prime" => "${a.probably_prime(Int.parse(f[3]) ?? 0)}"
			"lsh" => a.lsh(Int.parse(f[3]) ?? 0).text(16)
			"rsh" => a.rsh(Int.parse(f[3]) ?? 0).text(16)
			"not" => a.not().text(16)
			"bit" => "${a.bit(Int.parse(f[3]) ?? 0)}"
			"bitlen" => "${a.bit_len()}"
			"tz" => "${a.trailing_zeros()}"
			"abs" => a.abs().text(16)
			"neg" => a.neg().text(16)
			"sign" => "${a.sign()}"
			"toint" => match a.to_int() {
				Some(v) => "${v}"
				None => "none"
			}
			_ => fault("unknown op ${f[0]}")
		}
	} else if kind == "fop" {
		let f = input.split_n(" ", 5)
		let prec = Int.parse(f[3]) ?? 0
		let x = big.parse_float(f[1], 0, 1024).or_fault("an operand")
		let y = big.parse_float(f[2], 0, 1024).or_fault("an operand")
		let xm = x.with_mode(bg_mode(f[4]))
		let z = match f[0] {
			"add" => xm.add(y, prec)
			"sub" => xm.sub(y, prec)
			"mul" => xm.mul(y, prec)
			"quo" => xm.quo(y, prec)
			_ => fault("unknown op ${f[0]}")
		}
		"${z.prec()} ${z.text(112, -1)} ${z.mode()} ${z.acc()}"
	} else if kind == "fprec" {
		let f = input.split_n(" ", 2)
		let x = big.parse_float(f[0], 0, 1000).or_fault("the case's float").with_prec(Int.parse(f[1]) ?? 0)
		"${x.prec()} ${x.acc()}"
	} else if kind == "fminprec" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float").with_prec(100)
		"${x.min_prec()}"
	} else if kind == "fsign" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		let sb = if x.signbit() { 1 } else { 0 }
		let inf = if x.is_inf() { 1 } else { 0 }
		"${x.sign()} ${sb} ${inf}"
	} else if kind == "fmant" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		let (m, e) = x.mant_exp()
		"${m.text(112, -1)} ${e}"
	} else if kind == "fisint" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		if x.is_int() { "t" } else { "f" }
	} else if kind == "fround" {
		let f = input.split_n(" ", 3)
		let prec = Int.parse(f[0]) ?? 0
		let x = big.parse_float(f[1], 0, 53, bg_mode(f[2])).or_fault("the case's float").with_prec(prec)
		let (v, _) = x.to_int()
		"${v} ${x.prec()} ${x.acc()}"
	} else if kind == "ftoi" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		let (v, acc) = x.to_int()
		"${v} ${acc}"
	} else if kind == "fseti" {
		let f = input.split_n(" ", 3)
		let prec = Int.parse(f[1]) ?? 0
		let x = big.parse_float(f[0], 0, prec, bg_mode(f[2])).or_fault("the case's float")
		let (v, _) = x.to_int()
		"${v}"
	} else if kind == "ftobig" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		let (b, acc) = x.to_big()
		match b {
			Some(v) => "${v.text()} ${acc}"
			None => "nil ${acc}"
		}
	} else if kind == "fsetbig" {
		let x = big.parse(input, 10).or_fault("the case's int")
		let z = x.to_big_float()
		"${z.prec()} ${z.text(103, 100)}"
	} else if kind == "ftof" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		let (f, acc) = x.to_float()
		"${f.to_bits()} ${acc}"
	} else if kind == "fuint64" {
		let x = big.parse_float(input, 0, 1000).or_fault("the case's float")
		if x.is_inf() {
			if x.signbit() { "0 Above" } else { "18446744073709551615 Below" }
		} else {
			let max = big.parse("18446744073709551615", 10).or_fault("max")
			let (v, acc) = x.to_big()
			match v {
				None => "0 Above"
				Some(n) => if n.sign() < 0 { "0 Above" } else if n.cmp(max) > 0 { "18446744073709551615 Below" } else { n.text() + " " + acc.display() }
			}
		}
	} else if kind == "fabs" {
		big.parse_float(input, 0, 1000).or_fault("the case's float").abs().text(112, -1)
	} else if kind == "fneg" {
		big.parse_float(input, 0, 1000).or_fault("the case's float").neg().text(112, -1)
	} else if kind == "fcmp" {
		let f = input.split_n(" ", 2)
		let x = big.parse_float(f[0], 0, 1000).or_fault("x")
		let y = big.parse_float(f[1], 0, 1000).or_fault("y")
		"${x.cmp(y)}"
	} else if kind == "fop2" {
		let f = input.split_n(" ", 5)
		let prec = Int.parse(f[1]) ?? 0
		let x = big.parse_float(f[3], 0, 1000).or_fault("x").with_mode(bg_mode(f[0]))
		let y = big.parse_float(f[4], 0, 1000).or_fault("y")
		let z = match f[2] {
			"add" => x.add(y, prec)
			"sub" => x.sub(y, prec)
			"mul" => x.mul(y, prec)
			_ => x.quo(y, prec)
		}
		z.text(112, -1) + " " + z.acc().display()
	} else if kind == "fsqrt" {
		let f = input.split_n(" ", 2)
		big.parse_float(f[1], 0, 1000).or_fault("x").sqrt(Int.parse(f[0]) ?? 0).text(112, -1)
	} else if kind == "fsqrt_special" {
		let z = big.parse_float(input, 0, 1000).or_fault("x").sqrt()
		"${z.signbit()} ${z.is_inf()} ${z.text(112, -1)}"
	} else if kind == "finf" {
		let f = input.split_n(" ", 2)
		let z = big.inf(f[0] == "true").with_prec(Int.parse(f[1]) ?? 0)
		"${z.prec()} ${z.display()}"
	} else if kind == "if64" {
		let x = big.parse(input, 0).or_fault("the case's int")
		"${x.to_float().to_bits()}"
	} else if kind == "rsetfrac" {
		let f = input.split_n(" ", 2)
		let a = big.parse(f[0], 10).or_fault("a")
		let b = big.parse(f[1], 10).or_fault("b")
		big.rat(a, b).rat_text()
	} else if kind == "rsetint" {
		big.rat(big.parse(input, 10).or_fault("n"), big.from_int(1)).rat_text()
	} else if kind == "rsetbig" {
		let x = big.parse(input, 10).or_fault("the case's int")
		big.rat(x, big.from_int(1)).rat_text()
	} else if kind == "fuset" {
		let f = input.split_n(" ", 3)
		let x = big.parse_float(f[0], 0, Int.parse(f[1]) ?? 0, bg_mode(f[2])).or_fault("v")
		if x.is_inf() {
			if x.signbit() { "0 Above" } else { "18446744073709551615 Below" }
		} else {
			let max = big.parse("18446744073709551615", 10).or_fault("max")
			let (v, acc) = x.to_big()
			match v {
				None => "0 Above"
				Some(n) => if n.sign() < 0 { "0 Above" } else if n.cmp(max) > 0 { "18446744073709551615 Below" } else { n.text() + " " + acc.display() }
			}
		}
	} else if kind == "fiset" {
		let f = input.split_n(" ", 3)
		let x = big.parse_float(f[0], 0, Int.parse(f[1]) ?? 0, bg_mode(f[2])).or_fault("v")
		if x.is_inf() {
			if x.signbit() { "-9223372036854775808 Above" } else { "9223372036854775807 Below" }
		} else {
			let min = big.parse("-9223372036854775808", 10).or_fault("min")
			let max = big.parse("9223372036854775807", 10).or_fault("max")
			let (v, acc) = x.to_big()
			match v {
				None => "0 Exact"
				Some(n) => if n.cmp(min) < 0 { "-9223372036854775808 Above" } else if n.cmp(max) > 0 { "9223372036854775807 Below" } else { n.text() + " " + acc.display() }
			}
		}
	} else if kind == "fsetf64" {
		let x = big.from_float(Float.parse(input) ?? 0.0)
		let (fl, acc) = x.to_float()
		"${fl.to_bits()} ${acc.display()}"
	} else if kind == "icmpabs" {
		let f = input.split_n(" ", 2)
		let a = big.parse(f[0]).or_fault("the case's int")
		let b = big.parse(f[1]).or_fault("the case's int")
		"${a.cmp_abs(b)}"
	} else if kind == "icmp" {
		let f = input.split_n(" ", 2)
		let a = big.parse(f[0]).or_fault("the case's int")
		let b = big.parse(f[1]).or_fault("the case's int")
		"${a.cmp(b)}"
	} else if kind == "ijacobi" {
		let f = input.split_n(" ", 2)
		let a = Int.parse(f[0]) ?? 0
		let b = Int.parse(f[1]) ?? 0
		"${big.jacobi(big.from_int(a), big.from_int(b))}"
	} else if kind == "imodinv" {
		let f = input.split_n(" ", 2)
		let e = big.parse(f[0]).or_fault("the case's int")
		let m = big.parse(f[1]).or_fault("the case's int")
		match e.mod_inverse(m) {
			Some(inv) => inv.mul(e).mod(m).text()
			None => "none"
		}
	} else if kind == "isqrt" {
		big.parse(input).or_fault("the case's int").sqrt().text()
	} else if kind == "iexp" {
		let f = input.split_n(" ", 3)
		let x = big.parse(f[0]).or_fault("the case's int")
		let y = big.parse(f[1]).or_fault("the case's int")
		let m = if f[2] == "-" || f[2] == "0" { None } else { Some(big.parse(f[2]).or_fault("the case's int")) }
		x.exp(y, m: m).text()
	} else if kind == "ifill" {
		let f = input.split_n(" ", 2)
		let x = big.parse(f[0]).or_fault("the case's int")
		x.fill_bytes(Int.parse(f[1]) ?? 0).to_hex()
	} else if kind == "ijson" {
		let x = big.parse(input, 10).or_fault("the case's int")
		json.encode_str(MI{i: x})
	} else if kind == "fjson" {
		let f = input.split_n(" ", 2)
		let prec = Int.parse(f[0]) ?? 0
		let x = big.parse_float(f[1], 0, prec).or_fault("the case's float")
		json.encode_str(MF{f: x})
	} else if kind == "rjson" {
		let x = big.parse_rat(input).or_fault("the case's rat")
		json.encode_str(MR{r: x})
	} else if kind == "idecode" {
		match json.decode_str[MI](input) {
			Ok(t) => "ok " + t.i.text()
			Err(e) => "err " + e.msg
		}
	} else if kind == "fdecode" {
		match json.decode_str[MF](input) {
			Ok(t) => "ok " + t.f.text('g', -1)
			Err(e) => "err " + e.msg
		}
	} else if kind == "rdecode" {
		match json.decode_str[MR](input) {
			Ok(t) => "ok " + t.r.rat_text()
			Err(e) => "err " + e.msg
		}
	} else {
		fault("unknown kind ${kind}")
	}
}

fn bg_mode(name: Str) -> big.RoundingMode {
	match name {
		"ToNearestEven" => big.RoundingMode.ToNearestEven
		"ToNearestAway" => big.RoundingMode.ToNearestAway
		"ToZero" => big.RoundingMode.ToZero
		"AwayFromZero" => big.RoundingMode.AwayFromZero
		"ToNegativeInf" => big.RoundingMode.ToNegativeInf
		"ToPositiveInf" => big.RoundingMode.ToPositiveInf
		_ => big.RoundingMode.ToNearestEven
	}
}

fn bg_rat(s: Str) -> big.BigRat? {
	match big.parse_rat(s) {
		Ok(x) => Some(x)
		Err(_) => None
	}
}

fn bg_rop(op: Str, a: Str, b: Str) -> Str {
	let x = bg_rat(a)
	let y = bg_rat(b)
	if x.is_none() || y.is_none() {
		return "-"
	}
	let p = x.or_fault("a rational")
	let q = y.or_fault("a rational")
	match op {
		"add" => p.add(q).rat_text()
		"sub" => p.sub(q).rat_text()
		"mul" => p.mul(q).rat_text()
		"quo" => if q.sign() == 0 { "-" } else { p.quo(q).rat_text() }
		"cmp" => "${p.cmp(q)}"
		"sign" => "${p.sign()}"
		"isint" => "${p.is_int()}"
		_ => fault("unknown op ${op}")
	}
}

test "go's math/big table tests answer as go does (task #1617)" {
	var bad: List[Str] = []
	for (name, kind, input, want) in BG {
		let got = bg_run(kind, input)
		if got != want {
			bad.push("go: ${name}: ${kind} ${input}: got ${got} want ${want}")
		}
	}
	if !bad.is_empty() {
		fault("${bad.len()} of ${BG.len()} cases differ, first: ${bad[0]}")
	}
}
`)
	return b.String()
}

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

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "biggotests:", err)
		os.Exit(1)
	}
}
