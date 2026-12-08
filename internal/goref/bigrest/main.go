// Command bigrest is std/big's reference program for the math/big tests
// the existing big corpora do not cover (task #1746): each `ID KIND
// HEX(arg)` line in, Go's math/big answer out as `ID ANSWER`, the answer
// the hex of its text. KIND is
//
//   - shift L|IN|N: Int.Lsh; R|IN|N: Int.Rsh; T|IN|N: Lsh then Rsh
//     equals IN (1 or 0);
//   - jacobi X|Y: Jacobi, or "fault" when it panics;
//   - setbytes HEX: Int.SetBytes(b).Bytes() as hex;
//   - fmantexp FRAC|E: SetMantExp(ParseFloat(frac, 1000), E), Text('g',10);
//   - falias FRAC: x.MantExp(x) aliasing, the mantissa and exponent;
//   - fsetrat RAT: SetRat's automatic precision and the 1000-bit value;
//   - frat X: Float(X, 64 bits).Rat(): the rational or nil, and Accuracy;
//   - fsqrt F: the 53-bit Sqrt of the float64 F, as its bits;
//   - floatprec RAT: Rat.FloatPrec, then FloatString;
//   - ratzero: Rat.SetString("0") String;
//   - nonfinite NAN|INF|-INF: Rat.SetFloat64's nil;
//   - fops OP|X|Y: Float64 operands at 53 bits: the result's bits and
//     Accuracy, or "fault";
//   - foverflow PREC|MODE|OP|X|Y: a PREC-bit result by MODE, Text('p',0)
//     and Accuracy;
//   - fzero Z|X|Y|OP: the zero-value Float table, value and precision;
//   - ratfloat64 RAT: Rat.Float64's bits and exactness.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
)

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		in := ""
		if len(f) > 2 {
			b, err := hex.DecodeString(f[2])
			if err != nil {
				fail(sc.Text())
			}
			in = string(b)
		}
		a, ok := want(f[1], in)
		if !ok {
			fail(sc.Text())
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "bigrest:", err)
		os.Exit(2)
	}
}

func fail(line string) {
	fmt.Fprintf(os.Stderr, "bigrest: bad line %q\n", line)
	os.Exit(2)
}

func parts(in string) []string	{ return strings.Split(in, "|") }

func want(kind, in string) (string, bool) {
	switch kind {
	case "shift":
		p := parts(in)
		if len(p) != 3 {
			return "", false
		}
		x, ok := new(big.Int).SetString(p[1], 10)
		if !ok {
			return "", false
		}
		n, err := strconv.Atoi(p[2])
		if err != nil || n < 0 {
			return "", false
		}
		switch p[0] {
		case "l":
			return x.Lsh(x, uint(n)).String(), true
		case "r":
			return new(big.Int).Rsh(x, uint(n)).String(), true
		case "t":
			y := new(big.Int).Lsh(x, uint(n))
			y.Rsh(y, uint(n))
			if y.Cmp(x) == 0 {
				return "1", true
			}
			return "0", true
		}
		return "", false
	case "jacobi":
		p := parts(in)
		if len(p) != 2 {
			return "", false
		}
		x, ok1 := new(big.Int).SetString(p[0], 10)
		y, ok2 := new(big.Int).SetString(p[1], 10)
		if !ok1 || !ok2 {
			return "", false
		}
		return jacobi(x, y), true
	case "setbytes":
		b, err := hex.DecodeString(in)
		if err != nil {
			return "", false
		}
		return hex.EncodeToString(new(big.Int).SetBytes(b).Bytes()), true
	case "fmantexp":
		p := parts(in)
		if len(p) != 2 {
			return "", false
		}
		e, err := strconv.Atoi(p[1])
		if err != nil {
			return "", false
		}
		var z big.Float
		z.SetMantExp(makeFloat(p[0]), e)
		return z.Text('g', 10), true
	case "falias":
		x := makeFloat(in)
		e := x.MantExp(x)
		return fmt.Sprintf("%s|%d", x.Text('g', 10), e), true
	case "fsetrat":
		var r big.Rat
		if _, ok := r.SetString(in); !ok {
			return "", false
		}
		var f1, f2 big.Float
		f2.SetPrec(1000)
		f1.SetRat(&r)
		f2.SetRat(&r)
		return fmt.Sprintf("%d|%s", f1.Prec(), f2.Text('g', 100)), true
	case "frat":
		x := makeFloat(in).SetPrec(64)
		res, acc := x.Rat(nil)
		got := "nil"
		if res != nil {
			got = res.String()
		}
		return got + "|" + acc.String(), true
	case "fsqrt":
		bits, err := strconv.ParseUint(in, 10, 64)
		if err != nil {
			return "", false
		}
		z := new(big.Float).SetPrec(53)
		z.Sqrt(big.NewFloat(math.Float64frombits(bits)))
		f, acc := z.Float64()
		return strconv.FormatInt(int64(math.Float64bits(f)), 10) + "|" + acc.String(), true
	case "floatprec":
		var r big.Rat
		if in != "zero" {
			if _, ok := r.SetString(in); !ok {
				return "", false
			}
		}
		prec, exact := r.FloatPrec()
		return fmt.Sprintf("%d|%t|%s", prec, exact, r.FloatString(prec)), true
	case "ratzero":
		var r big.Rat
		if _, ok := r.SetString("0"); !ok {
			return "", false
		}
		return r.String(), true
	case "nonfinite":
		var v float64
		switch in {
		case "nan":
			v = math.NaN()
		case "inf":
			v = math.Inf(1)
		case "-inf":
			v = math.Inf(-1)
		default:
			return "", false
		}
		var r big.Rat
		if r.SetFloat64(v) == nil {
			return "none", true
		}
		return "some", true
	case "fops":
		p := parts(in)
		if len(p) != 3 {
			return "", false
		}
		return fops(p[0], p[1], p[2]), true
	case "foverflow":
		p := parts(in)
		if len(p) != 5 {
			return "", false
		}
		prec, err := strconv.Atoi(p[0])
		if err != nil {
			return "", false
		}
		mode, ok := modes[p[1]]
		if !ok {
			return "", false
		}
		x, y := makeFloat(p[3]), makeFloat(p[4])
		z := new(big.Float).SetPrec(uint(prec)).SetMode(mode)
		switch p[2] {
		case "+":
			z.Add(x, y)
		case "-":
			z.Sub(x, y)
		case "*":
			z.Mul(x, y)
		case "/":
			z.Quo(x, y)
		default:
			return "", false
		}
		return z.Text('p', 0) + "|" + z.Acc().String(), true
	case "fzero":
		p := parts(in)
		if len(p) != 4 {
			return "", false
		}
		z, x, y, op := p[0], p[1], p[2], p[3]
		ok := true
		toInt := func(s string) int64 {
			n, err := strconv.ParseInt(s, 10, 64)
			if err != nil {
				ok = false
			}
			return n
		}
		zf, xf, yf := makeZero(toInt(z)), makeZero(toInt(x)), makeZero(toInt(y))
		switch op {
		case "+":
			zf.Add(xf, yf)
		case "-":
			zf.Sub(xf, yf)
		case "*":
			zf.Mul(xf, yf)
		case "/":
			zf.Quo(xf, yf)
		default:
			return "", false
		}
		if !ok {
			return "", false
		}
		return zf.Text('g', -1) + "|" + strconv.FormatUint(uint64(zf.Prec()), 10), true
	case "ratfloat64":
		var r big.Rat
		if _, ok := r.SetString(in); !ok {
			return "", false
		}
		f, exact := r.Float64()
		return strconv.FormatInt(int64(math.Float64bits(f)), 10) + "|" + strconv.FormatBool(exact), true
	}
	return "", false
}

// jacobi is big.Jacobi with a panic caught as "fault".
func jacobi(x, y *big.Int) (out string) {
	defer func() {
		if recover() != nil {
			out = "fault"
		}
	}()
	return strconv.Itoa(big.Jacobi(x, y))
}

func makeFloat(s string) *big.Float {
	x, _, err := big.ParseFloat(s, 0, 1000, big.ToNearestEven)
	if err != nil {
		panic(err)
	}
	return x
}

// makeZero is the float_test.go zero value table's operand: a zero value
// Float for 0, SetInt64 otherwise.
func makeZero(n int64) *big.Float {
	var f big.Float
	if n != 0 {
		f.SetInt64(n)
	}
	return &f
}

var modes = map[string]big.RoundingMode{
	"ToNearestEven": big.ToNearestEven,
	"ToNearestAway": big.ToNearestAway,
	"ToZero":        big.ToZero,
	"AwayFromZero":  big.AwayFromZero,
	"ToNegativeInf": big.ToNegativeInf,
	"ToPositiveInf": big.ToPositiveInf,
}

// fops is TestFloatArithmeticSpecialValues's inner loop, one pair: the
// result's float64 bits and accuracy, or "fault" for the NaN panic (0/0,
// Inf-Inf, 0*Inf, Inf/Inf).
func fops(op, xs, ys string) (out string) {
	x, err1 := strconv.ParseFloat(xs, 64)
	y, err2 := strconv.ParseFloat(ys, 64)
	if err1 != nil || err2 != nil {
		return "bad"
	}
	xx := new(big.Float).SetFloat64(x)
	yy := new(big.Float).SetFloat64(y)
	zz := new(big.Float)
	defer func() {
		if recover() != nil {
			out = "fault"
		}
	}()
	switch op {
	case "+":
		zz.Add(xx, yy)
	case "-":
		zz.Sub(xx, yy)
	case "*":
		zz.Mul(xx, yy)
	case "/":
		zz.Quo(xx, yy)
	default:
		return "bad"
	}
	got, acc := zz.Float64()
	return strconv.FormatInt(int64(math.Float64bits(got)), 10) + "|" + acc.String()
}
