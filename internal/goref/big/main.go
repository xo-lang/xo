// Command big is std/big's reference program (decision 0764 item 7): each
// `ID KIND HEX` line in, Go's math/big answer out as `ID ANSWER`, the
// answer the hex of its text, as std/big_test.xo's property test writes
// its own:
//
//   - op: `OP A B K` (A and B in hex): the result as the removed
//     scripts/stdcorpus/big.go's bigOp wrote it (a number in hex, a count,
//     a Float as its bits, none), "-" where Go's call panics or returns nil;
//     cmp adds the order of the two numbers (Go's Cmp again);
//   - parse: `BASE TEXT`: SetString's value in hex and decimal, or "bad"
//     and the error std/big documents for it (Go reports only ok, so the
//     wording is Xo's, pinned since the corpus);
//   - jacobi: `X Y` in hex: big.Jacobi.
//   - itext: `BASE HEX`: Int.Text(BASE), the digits in that base ("-" where
//     Go panics for the base).
//   - rparse: `TEXT`: Rat.SetString's RatString ("bad" when it refuses).
//   - rfloat: `PREC TEXT`: Rat.SetString(TEXT) then FloatString(PREC).
//   - rop: `OP A B`: the rationals A and B (RatString forms) through Add,
//     Sub, Mul or Quo ("-" for a refused operand or a zero divisor).
//   - ftext: `PREC FORMAT DIGITS TEXT`: ParseFloat(TEXT, 0, PREC) then
//     Text(FORMAT, DIGITS) ("bad" when it refuses).
//   - ffloat: `PREC TEXT`: ParseFloat(TEXT, 0, PREC) then Float64, as the
//     float64's bits in decimal ("bad" when it refuses).
//   - f64text: `BITS FORMAT DIGITS`: the float64 of BITS (go's
//     Float64bits) through SetFloat64 and Text(FORMAT, DIGITS).
//   - fsettext: `PREC MODE FORMAT DIGITS TEXT`: SetString(TEXT) rounded to
//     PREC bits, SetMode(MODE) unless MODE is "default", then
//     Text(FORMAT, DIGITS).
//   - fop: `OP A B PREC MODE`: the floats A and B (Text('p', -1) forms)
//     parsed at PREC bits with MODE, through Add, Sub, Mul or Quo; the
//     result as "PREC TEXT MODE ACC" (Text('p', -1)), "-" where Go refuses.
//
// It replaces scripts/stdcorpus/big.go's generator and
// internal/stdtest/bigfuzz_test.go.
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

func bad(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "big: "+f+"\n", a...)
	os.Exit(2)
}

func num(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		bad("number %q", s)
	}
	return v
}

func h(s string) *big.Int {
	z, ok := new(big.Int).SetString(s, 16)
	if !ok {
		bad("hex %q", s)
	}
	return z
}

func hx(z *big.Int) string { return z.Text(16) }

func op(name string, a, b *big.Int, k int) string {
	z := new(big.Int)
	switch name {
	case "quo", "rem", "div", "mod", "modinv", "expmod":
		if b.Sign() == 0 {
			return "-"
		}
	case "sqrt":
		if a.Sign() < 0 {
			return "-"
		}
	}
	switch name {
	case "add":
		return hx(z.Add(a, b))
	case "sub":
		return hx(z.Sub(a, b))
	case "mul":
		return hx(z.Mul(a, b))
	case "quo":
		return hx(z.Quo(a, b))
	case "rem":
		return hx(z.Rem(a, b))
	case "div":
		return hx(z.Div(a, b))
	case "mod":
		return hx(z.Mod(a, b))
	case "gcd":
		return hx(z.GCD(nil, nil, new(big.Int).Abs(a), new(big.Int).Abs(b)))
	case "modinv":
		if z.ModInverse(a, b) == nil {
			return "none"
		}
		return hx(z)
	case "expmod":
		if z.Exp(a, big.NewInt(int64(k)), b) == nil {
			return "-"
		}
		return hx(z)
	case "sqrt":
		return hx(z.Sqrt(a))
	case "lsh":
		return hx(z.Lsh(a, uint(k)))
	case "rsh":
		return hx(z.Rsh(a, uint(k)))
	case "and":
		return hx(z.And(a, b))
	case "or":
		return hx(z.Or(a, b))
	case "xor":
		return hx(z.Xor(a, b))
	case "andnot":
		return hx(z.AndNot(a, b))
	case "not":
		return hx(z.Not(a))
	case "bit":
		return strconv.Itoa(int(a.Bit(k)))
	case "bitlen":
		return strconv.Itoa(a.BitLen())
	case "tz":
		return strconv.Itoa(int(a.TrailingZeroBits()))
	case "text":
		return a.Text(k)
	case "bytes":
		return fmt.Sprintf("%x", a.Bytes())
	case "toint":
		if !a.IsInt64() {
			return "none"
		}
		return strconv.FormatInt(a.Int64(), 10)
	case "tofloat":
		f, _ := a.Float64()
		return strconv.FormatInt(int64(math.Float64bits(f)), 10)
	case "cmp":
		c := a.Cmp(b)
		return fmt.Sprintf("%d %d", c, c)
	case "cmpabs":
		return strconv.Itoa(a.CmpAbs(b))
	case "abs":
		return hx(z.Abs(a))
	case "neg":
		return hx(z.Neg(a))
	case "sign":
		return strconv.Itoa(a.Sign())
	case "prime":
		return strconv.FormatBool(a.ProbablyPrime(k))
	}
	bad("op %q", name)
	return ""
}

// setString is SetString, false where it panics (a base it refuses).
func setString(s string, base int) (z *big.Int, ok bool) {
	defer func() {
		if recover() != nil {
			z, ok = nil, false
		}
	}()
	return new(big.Int).SetString(s, base)
}

// parse is SetString's answer; the error text is std/native/big.xo's (the
// removed scripts/stdcorpus/big.go's bigParseDisplay).
func parse(s string, base int) string {
	if z, ok := setString(s, base); ok {
		return hx(z) + " " + z.Text(10)
	}
	if base < 0 || base == 1 || base > 62 {
		return fmt.Sprintf("bad invalid base %d", base)
	}
	return fmt.Sprintf("bad invalid number %q in base %d", s, base)
}

// intText is Int.Text(BASE), "-" where Go panics for the base.
func intText(z *big.Int, base int) (s string) {
	defer func() {
		if recover() != nil {
			s = "-"
		}
	}()
	return z.Text(base)
}

// rat is Rat.SetString.
func rat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil
	}
	return r
}

// rop is the rational operation.
func rop(name, a, b string) string {
	x, y := rat(a), rat(b)
	if x == nil || y == nil {
		return "-"
	}
	z := new(big.Rat)
	switch name {
	case "add":
		z.Add(x, y)
	case "sub":
		z.Sub(x, y)
	case "mul":
		z.Mul(x, y)
	case "quo":
		if y.Sign() == 0 {
			return "-"
		}
		z.Quo(x, y)
	case "cmp":
		return strconv.Itoa(x.Cmp(y))
	case "sign":
		return strconv.Itoa(x.Sign())
	case "isint":
		return strconv.FormatBool(x.IsInt())
	default:
		bad("rop %q", name)
	}
	return z.RatString()
}

// fparse is ParseFloat(TEXT, 0, PREC).
func fparse(s string, prec uint) (f *big.Float, ok bool) {
	defer func() {
		if recover() != nil {
			f, ok = nil, false
		}
	}()
	f, _, err := big.ParseFloat(s, 0, prec, big.ToNearestEven)
	return f, err == nil
}

// frender is a Float canonically: precision, Text('p', -1), mode, accuracy.
func frender(f *big.Float) string {
	return fmt.Sprintf("%d %s %s %s", f.Prec(), f.Text('p', -1), f.Mode(), f.Acc())
}

// fop is the float operation on A and B at PREC bits with MODE.
func fop(name, a, b string, prec uint, mode big.RoundingMode) string {
	x, ok1 := fparse(a, big.MaxPrec)
	y, ok2 := fparse(b, big.MaxPrec)
	if !ok1 || !ok2 {
		return "-"
	}
	switch name {
	case "add", "sub":
		// Go panics for infinities of opposite signs
		if x.IsInf() && y.IsInf() && x.Signbit() != y.Signbit() {
			return "-"
		}
	case "mul":
		// Go panics for an infinity times zero
		if (x.IsInf() && y.Sign() == 0) || (y.IsInf() && x.Sign() == 0) {
			return "-"
		}
	case "quo":
		// Go panics for 0/0 and Inf/Inf
		if y.Sign() == 0 || (x.IsInf() && y.IsInf()) {
			return "-"
		}
	case "cmp":
		return strconv.Itoa(x.Cmp(y))
	default:
		bad("fop %q", name)
	}
	z := new(big.Float).SetPrec(prec).SetMode(mode)
	switch name {
	case "add":
		z.Add(x, y)
	case "sub":
		z.Sub(x, y)
	case "mul":
		z.Mul(x, y)
	default:
		z.Quo(x, y)
	}
	return frender(z)
}

// fmode is a mode's name.
func fmode(name string) big.RoundingMode {
	switch name {
	case "ToNearestEven":
		return big.ToNearestEven
	case "ToNearestAway":
		return big.ToNearestAway
	case "ToZero":
		return big.ToZero
	case "AwayFromZero":
		return big.AwayFromZero
	case "ToNegativeInf":
		return big.ToNegativeInf
	case "ToPositiveInf":
		return big.ToPositiveInf
	}
	bad("mode %q", name)
	return 0
}

func answer(kind string, in string) string {
	switch kind {
	case "op":
		f := strings.Fields(in)
		if len(f) != 4 {
			bad("op %q", in)
		}
		return op(f[0], h(f[1]), h(f[2]), num(f[3]))
	case "parse":
		b, s, _ := strings.Cut(in, " ")
		return parse(s, num(b))
	case "itext":
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("itext %q", in)
		}
		return intText(h(f[1]), num(f[0]))
	case "rparse":
		if r := rat(in); r != nil {
			return r.RatString()
		}
		return "bad"
	case "rfloat":
		fs := strings.Fields(in)
		if len(fs) != 2 {
			bad("rfloat %q", in)
		}
		r := rat(fs[1])
		if r == nil {
			return "bad"
		}
		return r.FloatString(num(fs[0]))
	case "rop":
		f := strings.Fields(in)
		if len(f) != 3 {
			bad("rop %q", in)
		}
		return rop(f[0], f[1], f[2])
	case "ftext":
		f := strings.Fields(in)
		if len(f) != 4 {
			bad("ftext %q", in)
		}
		x, ok := fparse(f[3], uint(num(f[0])))
		if !ok {
			return "bad"
		}
		return x.Text(byte(num(f[1])), num(f[2]))
	case "ffloat":
		f := strings.SplitN(in, " ", 2)
		if len(f) != 2 {
			bad("ffloat %q", in)
		}
		x, ok := fparse(f[1], uint(num(f[0])))
		if !ok {
			return "bad"
		}
		v, _ := x.Float64()
		return strconv.FormatInt(int64(math.Float64bits(v)), 10)
	case "f64text":
		f := strings.Fields(in)
		if len(f) != 3 {
			bad("f64text %q", in)
		}
		z, _ := strconv.ParseInt(f[0], 10, 64)
		x := new(big.Float).SetFloat64(math.Float64frombits(uint64(z)))
		return x.Text(byte(num(f[1])), num(f[2]))
	case "fsettext":
		f := strings.SplitN(in, " ", 5)
		if len(f) != 5 {
			bad("fsettext %q", in)
		}
		x, _, err := big.ParseFloat(f[4], 0, uint(num(f[0])), big.ToNearestEven)
		if err != nil {
			return "bad"
		}
		if f[1] != "default" {
			x.SetMode(fmode(f[1]))
		}
		return x.Text(byte(num(f[2])), num(f[3]))
	case "fop":
		f := strings.Fields(in)
		if len(f) != 5 {
			bad("fop %q", in)
		}
		return fop(f[0], f[1], f[2], uint(num(f[3])), fmode(f[4]))
	case "jacobi":
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("jacobi %q", in)
		}
		return strconv.Itoa(big.Jacobi(h(f[0]), h(f[1])))
	}
	bad("kind %q", kind)
	return ""
}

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
		hs := ""
		if len(f) > 2 {
			hs = f[2]
		}
		b, err := hex.DecodeString(hs)
		if err != nil {
			bad("line %q", sc.Text())
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], string(b)))))
	}
}
