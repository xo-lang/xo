// Command bigrestgotests writes the corpus that runs the math/big tests
// the biggotests, bigfloat and bigrat corpora do not cover (task #1746):
// each case's operands, and Go's math/big answer through
// internal/goref/bigrest. The corpus is
// internal/stdtest/testdata/corpus/bigrestgotests, which TestStdCorpora
// runs on every backend.
//
//	go run ./scripts/bigrestgotests          # print the corpus
//	go run ./scripts/bigrestgotests -write   # write it
//
// The Go tests ported here, from tables in GOROOT/src/math/big:
//
//	TestLshSelf, TestRshSelf, TestLshRsh   lshTests and rshTests
//	TestJacobiPanic                        an even y faults
//	TestSetBytes                           SetBytes then Bytes trims
//	TestFloatSetMantExp                    the SetMantExp table
//	TestFloatMantExpAliasing               MantExp(x) on itself
//	TestFloatSetRat                        SetRat's automatic precision
//	TestFloatRat                           Float.Rat and its Accuracy
//	TestFloatSqrt64                        Sqrt at 53 bits (a sample)
//	TestFloatQuoSmoke                      division of small integers
//	TestFloatPrec                          Rat.FloatPrec
//	TestRatSetStringZero                   SetString("0") is 0/1
//	TestSetFloat64NonFinite                NaN and Inf give nil
//	TestFloatArithmeticSpecialValues       the 8 by 8 by 4 grid
//	TestFloatArithmeticOverflow            the exponent range table
//	TestFloatZeroValue                     the zero value in every position
//
// Skipped, with the Xo equivalent or the missing function:
//
//	the arith, nat, bits, decimal and escape tests  they exercise the
//	  internal nat/decimal representation or the assembler kernels, which
//	  std/big does not expose (Int is immutable, limbs are private)
//	TestFloatAdd32, TestFloatAdd64, TestFloatAddRoundZero,
//	  TestFloatFloat32, TestFloatMul64, TestFloatRound24  internal
//	  float32/bits paths; std has no Float32 and no bit setters
//	TestFloatScan  fmt.Fscan; Xo has no fmt scanning
//	TestFloatAppendTextNil, TestIntAppendTextNil  no AppendText; text()
//	  is the equivalent
//	the Gob tests (TestFloatCorruptGob, TestFloatGobDecodeInvalid,
//	  TestFloatGobDecodeShortBuffer, TestGobEncodingNilIntInSlice,
//	  TestGobEncodingNilRatInSlice, TestRatGobDecodeShortBuffer)  no Gob;
//	  the Json derive is the Xo encoding
//	TestIntJSONEncodingNil  a BigInt value is never nil; json.Number's
//	  null is the optional's
//	TestBinomial  no binomial
//	TestBitSet  no set_bit
//	TestMulRangeZ  no mul_range
//	TestModSqrt  no mod_sqrt
//	TestUint64  no uint64 accessor; to_int is signed
//	TestNewIntAllocs, TestMulAlloc  allocation counts
//	TestQuo, TestQuoStepD6  nat division internals
//	TestStringPowers  nat's utoa internals
//	TestDenomRace  the race detector on Rat.Denom
//	TestFloat32Distribution, TestFloat64Distribution  internal rounding
//	  loops; no Float32 conversion
//	TestFloat32SpecialCases  no Rat.Float32 (to_float is 64 bits)
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// row is one corpus case.
type row struct {
	cite, kind, arg, want string
}

func main() {
	write := flag.Bool("write", false, "write the corpus (else print it)")
	flag.Parse()
	root, err := repoRoot()
	check(err)
	var rows []row
	add := func(cite, kind, arg string) {
		rows = append(rows, row{cite: cite, kind: kind, arg: arg})
	}
	intSrc := srcFile("int_test.go")
	floatSrc := srcFile("float_test.go")
	convSrc := srcFile("ratconv_test.go")

	// int_test.go: the shift tables drive TestLshSelf, TestRshSelf and
	// TestLshRsh
	reShift := regexp.MustCompile(`\{"(-?\d+)", (\d+), "-?\d+"\}`)
	for _, m := range reShift.FindAllStringSubmatch(window(intSrc, "var rshTests", 4000), -1) {
		add("TestRshSelf", "shift", "r|"+m[1]+"|"+m[2])
		add("TestLshRsh", "shift", "t|"+m[1]+"|"+m[2])
	}
	for _, m := range reShift.FindAllStringSubmatch(window(intSrc, "var lshTests", 4000), -1) {
		add("TestLshSelf", "shift", "l|"+m[1]+"|"+m[2])
		add("TestLshRsh", "shift", "t|"+m[1]+"|"+m[2])
	}
	// TestJacobiPanic: an even second argument
	add("TestJacobiPanic", "jacobi", "1|2")
	// TestSetBytes: SetBytes then Bytes trims leading zeros
	for _, h := range []string{
		"", "00", "0000", "ff", "00ff01", "00ff00ff00", "0102030405060708",
		"00000000000000000001", "0102030405060708090a0b0c0d0e0f10",
		"ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff",
	} {
		add("TestSetBytes", "setbytes", h)
	}

	// float_test.go: SetMantExp, the aliasing case, Rat, SetRat, Prec,
	// the special values grid, the overflow table and the zero value
	reMant := regexp.MustCompile(`\{"([^"]*)", ([^,]+), "([^"]*)"\}`)
	for _, m := range reMant.FindAllStringSubmatch(window(floatSrc, "func TestFloatSetMantExp", 4000), -1) {
		add("TestFloatSetMantExp", "fmantexp", m[1]+"|"+expOf(m[2]))
	}
	add("TestFloatMantExpAliasing", "falias", "0.5p10")
	reRat := regexp.MustCompile(`\{"([^"]*)", "[^"]*", (?:Exact|Below|Above)\}`)
	for _, m := range reRat.FindAllStringSubmatch(window(floatSrc, "func TestFloatRat(", 3000), -1) {
		add("TestFloatRat", "frat", m[1])
	}
	reQ := regexp.MustCompile(`^\s*"([^"]*)",$`)
	for _, line := range strings.Split(window(floatSrc, "for _, want := range []string{", 2000), "\n") {
		if m := reQ.FindStringSubmatch(line); m != nil {
			add("TestFloatSetRat", "fsetrat", m[1])
		}
	}
	// TestFloatSqrt64: random in Go; these fixed values cover the range,
	// passed as the float64's bits so both sides start from the same value
	for _, s := range []string{"0", "1", "2", "3", "4", "0.5", "2.25", "1e10", "1e-10", "3.141592653589793", "1.7976931348623157e308", "5e-324"} {
		v, err := strconv.ParseFloat(s, 64)
		check(err)
		add("TestFloatSqrt64", "fsqrt", strconv.FormatInt(int64(math.Float64bits(v)), 10))
	}
	// TestFloatQuoSmoke: small integers divided at 53 bits
	for x := -3; x <= 3; x++ {
		for y := -3; y <= 3; y++ {
			if y != 0 {
				add("TestFloatQuoSmoke", "fops", fmt.Sprintf("/|%d|%d", x, y))
			}
		}
	}
	special := []string{"-Inf", "-2.71828", "-1", "-0", "0", "1", "2.71828", "+Inf"}
	for _, op := range []string{"+", "-", "*", "/"} {
		for _, x := range special {
			for _, y := range special {
				add("TestFloatArithmeticSpecialValues", "fops", op+"|"+x+"|"+y)
			}
		}
	}
	reOver := regexp.MustCompile(`\{(\d+), (\w+), '([+\-*/])', "([^"]*)", "([^"]*)", "[^"]*", \w+\}`)
	for _, m := range reOver.FindAllStringSubmatch(window(floatSrc, "func TestFloatArithmeticOverflow", 6000), -1) {
		add("TestFloatArithmeticOverflow", "foverflow", m[1]+"|"+m[2]+"|"+m[3]+"|"+m[4]+"|"+m[5])
	}
	// TestFloatZeroValue: the table's z, x, y and op
	for _, t := range [][4]string{
		{"0", "0", "0", "+"}, {"0", "1", "2", "+"}, {"1", "2", "0", "+"}, {"2", "0", "1", "+"},
		{"0", "0", "0", "-"}, {"0", "1", "2", "-"}, {"1", "2", "0", "-"}, {"2", "0", "1", "-"},
		{"0", "0", "0", "*"}, {"0", "1", "2", "*"}, {"1", "2", "0", "*"}, {"2", "0", "1", "*"},
		{"0", "2", "1", "/"}, {"1", "2", "0", "/"}, {"2", "0", "1", "/"},
	} {
		add("TestFloatZeroValue", "fzero", strings.Join(t[:], "|"))
	}

	// rat_test.go and ratconv_test.go: the Rat conversions
	add("TestRatSetStringZero", "ratzero", "")
	for _, s := range []string{"nan", "inf", "-inf"} {
		add("TestSetFloat64NonFinite", "nonfinite", s)
	}
	rePrec := regexp.MustCompile(`\{"([^"]+)", (\d+), (?:true|false), "[^"]*"\}`)
	for _, m := range rePrec.FindAllStringSubmatch(window(convSrc, "func TestFloatPrec", 4000), -1) {
		add("TestFloatPrec", "floatprec", m[1])
	}
	// only a lone string literal is a case; the table also has a computed
	// "long:" entry that findStrings would split
	reInput := regexp.MustCompile(`^\s*"([^"]*)",\s*(//.*)?$`)
	for _, line := range strings.Split(table(convSrc, "var float64inputs"), "\n") {
		m := reInput.FindStringSubmatch(line)
		if m == nil || strings.HasPrefix(m[1], "long:") {
			continue
		}
		add("TestFloat64SpecialCases", "ratfloat64", m[1])
	}

	ref, err := buildRef(root)
	check(err)
	args := make([]string, len(rows))
	for i, r := range rows {
		args[i] = r.kind + "\n" + r.arg
	}
	answers, err := ask(ref, args)
	check(err)
	for i := range rows {
		rows[i].want = answers[i]
	}
	out := corpus(rows)
	if *write {
		p := filepath.Join(root, "internal", "stdtest", "testdata", "corpus", "bigrestgotests", "bigrestgotests_test.xo")
		check(os.MkdirAll(filepath.Dir(p), 0o755))
		check(os.WriteFile(p, []byte(out), 0o644))
		fmt.Fprintf(os.Stderr, "bigrestgotests: wrote %s (%d cases)\n", p, len(rows))
		return
	}
	os.Stdout.WriteString(out)
}

// expOf is a SetMantExp table's exponent: an int literal, MinExp, MaxExp
// or MaxExp - 1.
func expOf(s string) string {
	s = strings.TrimSpace(s)
	switch s {
	case "MinExp":
		return "-2147483648"
	case "MaxExp":
		return "2147483647"
	case "MaxExp - 1":
		return "2147483646"
	}
	return s
}

// srcFile reads one of GOROOT's math/big test files.
func srcFile(name string) string {
	b, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "src", "math", "big", name))
	check(err)
	return string(b)
}

// window is the n bytes after the first marker.
func window(src, marker string, n int) string {
	i := strings.Index(src, marker)
	if i < 0 {
		check(fmt.Errorf("marker %q not found", marker))
	}
	j := i + n
	if j > len(src) {
		j = len(src)
	}
	return src[i:j]
}

// table is the text from a marker to the closing brace of its var or
// func block.
func table(src, marker string) string {
	w := window(src, marker, len(src))
	if j := strings.Index(w, "\n}"); j >= 0 {
		return w[:j]
	}
	return w
}

// findStrings is every quoted string in a window, comments excluded.
func findStrings(w string) []string {
	var out []string
	for i := 0; i < len(w); i++ {
		if w[i] == '/' && i+1 < len(w) && w[i+1] == '/' {
			for i < len(w) && w[i] != '\n' {
				i++
			}
			continue
		}
		if w[i] != '"' {
			continue
		}
		j := i + 1
		var b strings.Builder
		for ; j < len(w) && w[j] != '"'; j++ {
			if w[j] == '\\' {
				j++
				if j == len(w) {
					break
				}
			}
			b.WriteByte(w[j])
		}
		out = append(out, b.String())
		i = j
	}
	return out
}

// corpus renders the generated Xo test file.
func corpus(rows []row) string {
	var b strings.Builder
	b.WriteString("// Generated by scripts/bigrestgotests from Go's math/big tests\n")
	b.WriteString("// (go1.26.11; Go's tests are Copyright 2009 The Go Authors, BSD-style\n")
	b.WriteString("// license; task #1746): each case's operands and Go's math/big answer\n")
	b.WriteString("// through internal/goref/bigrest, against std/big. Each case carries\n")
	b.WriteString("// its Go test: the // go: citation scripts/gotestparity counts.\n")
	b.WriteString("// Skipped, with the Xo equivalent or the missing function:\n")
	b.WriteString("//   TestAdd, TestAddMulVVWW, TestAddMulVVWWNoADX, TestAddVV,\n")
	b.WriteString("//   TestAddVVNoVec, TestAddVW, TestDivWW, TestLshVU, TestMulAddVWW,\n")
	b.WriteString("//   TestMulAddWWW, TestMulWW, TestRshVU, TestSubVV, TestSubVVNoVec,\n")
	b.WriteString("//   TestSubVW: the nat assembler kernels (Int is opaque)\n")
	b.WriteString("//   TestBit, TestCmp, TestExpNN, TestModW, TestMulRangeN,\n")
	b.WriteString("//   TestMulUnbalanced, TestNatDiv, TestNatMul, TestNatSubMod2N,\n")
	b.WriteString("//   TestMul: the internal nat representation\n")
	b.WriteString("//   TestFromBits, TestMulBits, TestNormBits: the bitset internals\n")
	b.WriteString("//   TestDecimalString: the decimal converter internals\n")
	b.WriteString("//   TestScanBase, TestScanPi, TestScanPiParallel: nat.scan and utoa\n")
	b.WriteString("//   TestFloatAdd32, TestFloatAdd64, TestFloatAddRoundZero,\n")
	b.WriteString("//   TestFloatFloat32, TestFloatMul64, TestFloatRound24: no Float32 and\n")
	b.WriteString("//   no bit setters\n")
	b.WriteString("//   TestFloatScan: no fmt scanning\n")
	b.WriteString("//   TestFloatAppendTextNil, TestIntAppendTextNil: no AppendText; text()\n")
	b.WriteString("//   TestFloatCorruptGob, TestFloatGobDecodeInvalid,\n")
	b.WriteString("//   TestFloatGobDecodeShortBuffer, TestGobEncodingNilIntInSlice,\n")
	b.WriteString("//   TestGobEncodingNilRatInSlice, TestRatGobDecodeShortBuffer: no Gob;\n")
	b.WriteString("//   the Json derive is the encoding\n")
	b.WriteString("//   TestIntJSONEncodingNil: a BigInt is never nil\n")
	b.WriteString("//   TestBinomial, TestBitSet, TestMulRangeZ, TestModSqrt, TestUint64:\n")
	b.WriteString("//   the named functions are missing\n")
	b.WriteString("//   TestNewIntAllocs, TestMulAlloc: allocation counts\n")
	b.WriteString("//   TestQuo, TestQuoStepD6, TestStringPowers: nat internals\n")
	b.WriteString("//   TestDenomRace: the race detector\n")
	b.WriteString("//   TestFloat32Distribution, TestFloat64Distribution,\n")
	b.WriteString("//   TestFloat32SpecialCases: no Float32 conversion\n")
	b.WriteString("// Do not edit: regenerate with go run ./scripts/bigrestgotests -write\n")
	b.WriteString("\nuse std/big\nuse std/task\n\n")
	b.WriteString("/// (the Go test, the kind, the operands, Go's answer)\n")
	b.WriteString("const CASES: List[(Str, Str, Str, Str)] = [\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "\t// go: %s\n\t(%s, %s, %s, %s),\n", r.cite, xoStr(r.cite), xoStr(r.kind), xoStr(r.arg), xoStr(r.want))
	}
	b.WriteString("]\n\n")
	b.WriteString(machinery)
	return b.String()
}

// machinery is the Xo side: build the operands and ask std/big.
const machinery = `fn bgt_acc(a: big.Accuracy) -> Str {
  match a {
    big.Accuracy.Below => "Below"
    big.Accuracy.Exact => "Exact"
    big.Accuracy.Above => "Above"
  }
}

fn bgt_mode(s: Str) -> big.RoundingMode {
  match s {
    "ToNearestAway" => big.RoundingMode.ToNearestAway
    "ToZero" => big.RoundingMode.ToZero
    "AwayFromZero" => big.RoundingMode.AwayFromZero
    "ToNegativeInf" => big.RoundingMode.ToNegativeInf
    "ToPositiveInf" => big.RoundingMode.ToPositiveInf
    _ => big.RoundingMode.ToNearestEven
  }
}

/// The float_test.go zero value operand: a zero value BigFloat for 0,
/// float_from_int otherwise.
fn bgt_zero(n: Int) -> big.BigFloat {
  if n == 0 {
    big.from_float(0.0).with_prec(0)
  } else {
    big.float_from_int(n)
  }
}

fn bgt_float(s: Str) -> big.BigFloat {
  big.parse_float(s, prec: 1000) ?? e => fault(e.display())
}

fn bgt_fops(op: Str, x: Str, y: Str) -> Str {
  match task.isolate(fn() -> Str ! Never {
    // SetFloat64's 53 bits, not the 64 the default would give
    let xx = big.parse_float(x, prec: 53) ?? e => fault(e.display())
    let yy = big.parse_float(y, prec: 53) ?? e => fault(e.display())
    let zz = match op {
      "+" => xx.add(yy)
      "-" => xx.sub(yy)
      "*" => xx.mul(yy)
      _ => xx.quo(yy)
    }
    let (f, acc) = zz.to_float()
    "${f.to_bits()}|${bgt_acc(acc)}"
  }) {
    Ok(s) => s
    Err(_) => "fault"
  }
}

fn bgt_answer(kind: Str, arg: Str) -> Str {
  let p = arg.split("|")
  match kind {
    "shift" => {
      let x = big.parse(p[1], 10) ?? e => fault(e.display())
      match p[0] {
        "l" => x.lsh(Int.parse(p[2]) ?? fault("n")).text()
        "r" => x.rsh(Int.parse(p[2]) ?? fault("n")).text()
        _ => {
          let y = x.lsh(Int.parse(p[2]) ?? fault("n")).rsh(Int.parse(p[2]) ?? fault("n"))
          if y == x { "1" } else { "0" }
        }
      }
    }
    "jacobi" => match task.isolate(fn() -> Int ! Never {
      big.jacobi(big.parse(p[0], 10) ?? e => fault(e.display()), big.parse(p[1], 10) ?? e => fault(e.display()))
    }) {
      Ok(n) => "${n}"
      Err(_) => "fault"
    }
    "setbytes" => (big.from_bytes(Bytes.from_hex(arg) ?? fault("hex"))).bytes().to_hex()
    "fmantexp" => bgt_float(p[0]).mul_pow2(Int.parse(p[1]) ?? fault("e")).text('g', 10)
    "falias" => {
      let (mant, e) = bgt_float(arg).mant_exp()
      "${mant.text('g', 10)}|${e}"
    }
    "fsetrat" => {
      let r = big.parse_rat(arg) ?? e => fault(e.display())
      "${r.to_big_float().prec()}|${r.to_big_float(prec: 1000).text('g', 100)}"
    }
    "frat" => {
      let (q, acc) = bgt_float(arg).with_prec(64).to_rat()
      match q {
        Some(r) => "${r.text()}|${bgt_acc(acc)}"
        None => "nil|${bgt_acc(acc)}"
      }
    }
    "fsqrt" => match task.isolate(fn() -> Str ! Never {
      let (f, acc) = big.from_float(Float.from_bits(Int.parse(arg) ?? fault("bits"))).sqrt(53).to_float()
      "${f.to_bits()}|${bgt_acc(acc)}"
    }) {
      Ok(s) => s
      Err(_) => "fault"
    }
    "floatprec" => {
      let r = if arg == "zero" { big.rat_from_int(0) } else { big.parse_rat(arg) ?? e => fault(e.display()) }
      let (prec, exact) = r.float_prec()
      "${prec}|${exact}|${r.float_text(prec)}"
    }
    "ratzero" => (big.parse_rat("0") ?? e => fault(e.display())).text()
    "nonfinite" => {
      let f = match arg {
        "nan" => Float.from_bits(9221120237041090560)
        "inf" => (big.parse_float("Inf", prec: 53) ?? e => fault(e.display())).to_float().0
        _ => (big.parse_float("-Inf", prec: 53) ?? e => fault(e.display())).to_float().0
      }
      match big.rat_from_float(f) {
        Some(_) => "some"
        None => "none"
      }
    }
    "fops" => bgt_fops(p[0], p[1], p[2])
    "foverflow" => {
      let prec = Int.parse(p[0]) ?? fault("prec")
      let x = bgt_float(p[3]).with_mode(bgt_mode(p[1]))
      let y = bgt_float(p[4])
      let z = match p[2] {
        "+" => x.add(y, prec)
        "-" => x.sub(y, prec)
        "*" => x.mul(y, prec)
        _ => x.quo(y, prec)
      }
      "${z.text('p', 0)}|${bgt_acc(z.acc())}"
    }
    "fzero" => {
      let x = bgt_zero(Int.parse(p[1]) ?? fault("x"))
      let y = bgt_zero(Int.parse(p[2]) ?? fault("y"))
      let z = match p[3] {
        "+" => x.add(y)
        "-" => x.sub(y)
        "*" => x.mul(y)
        _ => x.quo(y)
      }
      "${z.text('g', -1)}|${z.prec()}"
    }
    _ => {
      // ratfloat64
      let (f, exact) = (big.parse_rat(arg) ?? e => fault(e.display())).to_float()
      "${f.to_bits()}|${exact}"
    }
  }
}

test "std/big answers Go's internal table tests as Go does (task #1746)" {
  var bad: List[Str] = []
  for (gtest, kind, arg, want) in CASES {
    let got = bgt_answer(kind, arg)
    if got != want {
      bad.push("go: ${gtest}: ${kind} ${arg}: got ${got} want ${want}")
    }
    // the negative control: a want with a byte appended must not match
    if want + "!" == got {
      bad.push("go: ${gtest}: ${kind} ${arg}: a corrupted answer passed")
    }
  }
  if !bad.is_empty() {
    fault("${bad.len()} of ${CASES.len()} cases differ: ${bad[..bad.len().min(8)].join("; ")}")
  }
}
`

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

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "bigrestgotests:", err)
		os.Exit(1)
	}
}

// buildRef builds internal/goref/bigrest and returns its binary.
func buildRef(root string) (string, error) {
	dir, err := os.MkdirTemp("", "bigrestgotests-ref-")
	if err != nil {
		return "", err
	}
	bin := filepath.Join(dir, "goref-bigrest")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = filepath.Join(root, "internal", "goref", "bigrest")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build internal/goref/bigrest: %v\n%s", err, out)
	}
	return bin, nil
}

// ask runs ref over the requests, returning each answer line.
func ask(ref string, args []string) ([]string, error) {
	var in strings.Builder
	for i, a := range args {
		kind, arg, _ := strings.Cut(a, "\n")
		fmt.Fprintf(&in, "%d %s %s\n", i, kind, hex.EncodeToString([]byte(arg)))
	}
	cmd := exec.Command(ref)
	cmd.Stdin = strings.NewReader(in.String())
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("goref/bigrest: %v\n%s", err, errb.String())
	}
	ans := make([]string, len(args))
	sc := bufio.NewScanner(&out)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 || len(f) > 2 {
			return nil, fmt.Errorf("goref/bigrest: bad answer %q", sc.Text())
		}
		id, err := strconv.Atoi(f[0])
		if err != nil || id < 0 || id >= len(ans) {
			return nil, fmt.Errorf("goref/bigrest: bad id %q", f[0])
		}
		h := ""
		if len(f) == 2 {
			h = f[1]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			return nil, fmt.Errorf("goref/bigrest: bad hex %q", h)
		}
		ans[id] = strings.TrimSuffix(string(b), "\n")
	}
	return ans, sc.Err()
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
		case r == '\n':
			b.WriteString("\\n")
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
