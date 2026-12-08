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
//   - fprec: `TEXT PREC`: makeFloat(TEXT).SetPrec(PREC), as "PREC ACC".
//   - fminprec: `TEXT`: makeFloat(TEXT).SetPrec(100).MinPrec().
//   - fsign: `TEXT`: Sign, Signbit and IsInf, as "SIGN SIGNBIT INF".
//   - fmant: `TEXT`: MantExp, as "MANT EXP" (MANT as Text('p', -1)).
//   - fisint: `TEXT`: IsInt, "t" or "f".
//   - fround: `PREC X MODE`: SetMode(MODE).SetInt64(X).SetPrec(PREC), as
//     "INT64 PREC ACC".
//   - ftoi: `TEXT`: makeFloat(TEXT).Int64(), as "INT64 ACC".
//   - fseti: `X PREC MODE`: SetPrec(PREC).SetMode(MODE).SetInt64(X).Int64().
//   - ftobig: `TEXT`: makeFloat(TEXT).Int(nil), as "INT|nil ACC".
//   - fsetbig: `DECIMAL`: SetInt(the integer), as "PREC TEXT(g, 100)".
//   - ftof: `TEXT`: makeFloat(TEXT).Float64(), as "BITS ACC".
//   - icmpabs, icmp: `A B`: a.CmpAbs(b) and a.Cmp(b).
//   - ijacobi: `X Y`: big.Jacobi(x, y).
//   - imodinv: `ELEMENT MODULUS`: (inverse * element) mod modulus, or none.
//   - isqrt: `N`: the square root of the non-negative integer.
//   - iexp: `X Y M`: x**y mod m ("-" for none), nil when there is none.
//   - ifill: `N SIZE`: N's bytes in a SIZE-byte buffer (FillBytes).
//   - ijson: `TEXT` (decimal): encoding/json's marshal of a *big.Int
//     parsed from TEXT, as it writes the field of an `{"i":...}` object.
//   - fjson: `PREC TEXT`: the float parsed at PREC bits, as its JSON
//     field (`{"f":"..."}`, MarshalText).
//   - rjson: `TEXT` (a/b): the rational, as its JSON field.
//   - idecode, fdecode, rdecode: `DOC`: encoding/json's unmarshal of DOC
//     into a struct whose `i`, `f` or `r` field is the type, as "ok VALUE"
//     (Int.Text(10), Float.Text('g', -1), Rat.RatString) or "err WHY".
//
// It replaces scripts/stdcorpus/big.go's generator and
// internal/stdtest/bigfuzz_test.go.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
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
	case "quo", "rem", "div", "mod", "modinv", "expmod", "quorem", "divmod":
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
	case "quorem":
		r := new(big.Int)
		z.QuoRem(a, b, r)
		return hx(z) + " " + hx(r)
	case "divmod":
		r := new(big.Int)
		z.DivMod(a, b, r)
		return hx(z) + " " + hx(r)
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

// fmake is the tests' makeFloat: ParseFloat(TEXT, 0, 1000, ToNearestEven).
func fmake(s string) *big.Float {
	f, _, err := big.ParseFloat(s, 0, 1000, big.ToNearestEven)
	if err != nil {
		bad("float %q", s)
	}
	return f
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

// The JSON shapes the corpus sends: one field each, as std/big's derived
// records declare them (json field names i, f, r).
type iM struct {
	I *big.Int `json:"i"`
}

type fM struct {
	F *big.Float `json:"f"`
}

type rM struct {
	R *big.Rat `json:"r"`
}

// ijson is encoding/json's marshal of the Int TEXT parses to (base 10, as
// TestIntJSONEncoding parses it).
func ijson(s string) string {
	z, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return "bad"
	}
	b, err := json.Marshal(iM{z})
	if err != nil {
		return "bad"
	}
	return string(b)
}

// fjson is encoding/json's marshal of TEXT parsed at PREC bits, as
// TestFloatJSONEncoding parses it (SetPrec(PREC).Parse(TEXT, 0)).
func fjson(prec uint, s string) string {
	var f big.Float
	if _, _, err := f.SetPrec(prec).Parse(s, 0); err != nil {
		return "bad"
	}
	b, err := json.Marshal(fM{&f})
	if err != nil {
		return "bad"
	}
	return string(b)
}

// rjson is encoding/json's marshal of the rational TEXT (a/b).
func rjson(s string) string {
	r := rat(s)
	if r == nil {
		return "bad"
	}
	b, err := json.Marshal(rM{r})
	if err != nil {
		return "bad"
	}
	return string(b)
}

// idecode, fdecode and rdecode are encoding/json's unmarshal of DOC into
// the one-field structs, rendered "ok VALUE" or "err WHY".
func idecode(doc string) string {
	var m iM
	if err := json.Unmarshal([]byte(doc), &m); err != nil {
		return "err " + err.Error()
	}
	if m.I == nil {
		return "ok <nil>"
	}
	return "ok " + m.I.Text(10)
}

func fdecode(doc string) string {
	var m fM
	if err := json.Unmarshal([]byte(doc), &m); err != nil {
		return "err " + err.Error()
	}
	if m.F == nil {
		return "ok <nil>"
	}
	return "ok " + m.F.Text('g', -1)
}

func rdecode(doc string) string {
	var m rM
	if err := json.Unmarshal([]byte(doc), &m); err != nil {
		return "err " + err.Error()
	}
	if m.R == nil {
		return "ok <nil>"
	}
	return "ok " + m.R.RatString()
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
	case "fprec":
		// TEXT PREC: makeFloat(TEXT).SetPrec(PREC), as "PREC ACC"
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("fprec %q", in)
		}
		x := fmake(f[0]).SetPrec(uint(num(f[1])))
		return fmt.Sprintf("%d %s", x.Prec(), x.Acc())
	case "fminprec":
		// TEXT: makeFloat(TEXT).SetPrec(100).MinPrec()
		return strconv.Itoa(int(fmake(in).SetPrec(100).MinPrec()))
	case "fsign":
		// TEXT: Sign, Signbit and IsInf, as "SIGN SIGNBIT INF"
		x := fmake(in)
		sb, inf := 0, 0
		if x.Signbit() {
			sb = 1
		}
		if x.IsInf() {
			inf = 1
		}
		return fmt.Sprintf("%d %d %d", x.Sign(), sb, inf)
	case "fmant":
		// TEXT: MantExp, as "MANT EXP" (MANT as Text('p', -1))
		m := new(big.Float)
		e := fmake(in).MantExp(m)
		return m.Text('p', -1) + " " + strconv.Itoa(e)
	case "fisint":
		// TEXT: IsInt, as "t" or "f"
		if fmake(in).IsInt() {
			return "t"
		}
		return "f"
	case "fround":
		// PREC X MODE: new(Float).SetMode(MODE).SetInt64(X).SetPrec(PREC),
		// as "INT64 PREC ACC"
		f := strings.Fields(in)
		if len(f) != 3 {
			bad("fround %q", in)
		}
		v, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			bad("fround value %q", f[1])
		}
		x := new(big.Float).SetMode(fmode(f[2])).SetInt64(v).SetPrec(uint(num(f[0])))
		r, _ := x.Int64()
		return fmt.Sprintf("%d %d %s", r, x.Prec(), x.Acc())
	case "ftoi":
		// TEXT: makeFloat(TEXT).Int64(), as "INT64 ACC"
		x, acc := fmake(in).Int64()
		return fmt.Sprintf("%d %s", x, acc)
	case "fseti":
		// X PREC MODE: SetPrec(PREC).SetMode(MODE).SetInt64(X).Int64()
		f := strings.Fields(in)
		if len(f) != 3 {
			bad("fseti %q", in)
		}
		v, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			bad("fseti value %q", f[0])
		}
		z := new(big.Float).SetPrec(uint(num(f[1]))).SetMode(fmode(f[2])).SetInt64(v)
		r, _ := z.Int64()
		return strconv.FormatInt(r, 10)
	case "ftobig":
		// TEXT: makeFloat(TEXT).Int(nil), as "INT|nil ACC"
		x, acc := fmake(in).Int(nil)
		if x == nil {
			return "nil " + acc.String()
		}
		return x.Text(10) + " " + acc.String()
	case "fsetbig":
		// DECIMAL: SetInt(the integer), as "PREC TEXT(g, 100)"
		x, ok := new(big.Int).SetString(in, 10)
		if !ok {
			bad("fsetbig value %q", in)
		}
		z := new(big.Float).SetInt(x)
		return fmt.Sprintf("%d %s", z.Prec(), z.Text('g', 100))
	case "ftof":
		// TEXT: makeFloat(TEXT).Float64(), as "BITS ACC"
		x, acc := fmake(in).Float64()
		return fmt.Sprintf("%d %s", math.Float64bits(x), acc)
	case "fuint64":
		// TEXT: makeFloat(TEXT).Uint64(), as "N ACC"
		u, acc := fmake(in).Uint64()
		return fmt.Sprintf("%d %s", u, acc)
	case "fabs":
		// TEXT: makeFloat(TEXT).Abs's value, as Text('p', -1)
		return new(big.Float).Abs(fmake(in)).Text('p', -1)
	case "fneg":
		// TEXT: makeFloat(TEXT).Neg's value, as Text('p', -1)
		return new(big.Float).Neg(fmake(in)).Text('p', -1)
	case "fcmp":
		// "X Y": makeFloat(X).Cmp(makeFloat(Y))
		f := strings.Fields(in)
		if len(f) != 2 {
			return "bad"
		}
		return strconv.Itoa(fmake(f[0]).Cmp(fmake(f[1])))
	case "fop2":
		// "MODE PREC OP X Y": Go's z := SetPrec(prec).SetMode(mode); z OP x y,
		// as Text('p', -1) and the accuracy
		f := strings.Fields(in)
		if len(f) != 5 {
			return "bad"
		}
		x, y := fmake(f[3]), fmake(f[4])
		z := new(big.Float).SetPrec(uint(num(f[1]))).SetMode(fmode(f[0]))
		switch f[2] {
		case "add":
			z.Add(x, y)
		case "sub":
			z.Sub(x, y)
		case "mul":
			z.Mul(x, y)
		case "quo":
			z.Quo(x, y)
		default:
			return "bad"
		}
		return z.Text('p', -1) + " " + z.Acc().String()
	case "fsqrt":
		// "PREC TEXT": SetPrec(prec).Sqrt(makeFloat(TEXT)), as Text('p', -1)
		f := strings.Fields(in)
		if len(f) != 2 {
			return "bad"
		}
		z := new(big.Float).SetPrec(uint(num(f[0]))).Sqrt(fmake(f[1]))
		return z.Text('p', -1)
	case "fsqrt_special":
		// TEXT: Sqrt's sign, infinity and value
		z := new(big.Float).Sqrt(fmake(in))
		return fmt.Sprintf("%t %t %s", z.Signbit(), z.IsInf(), z.Text('p', -1))
	case "finf":
		// "SIGNBIT PREC": SetInf's prec and String
		f := strings.Fields(in)
		if len(f) != 2 {
			return "bad"
		}
		z := new(big.Float).SetPrec(uint(num(f[1]))).SetInf(f[0] == "true")
		return fmt.Sprintf("%d %s", z.Prec(), z.String())
	case "if64":
		// TEXT: SetString(TEXT, 0).Float64(), as its bits (std's BigInt
		// to_float does not return the accuracy)
		i, ok := new(big.Int).SetString(in, 0)
		if !ok {
			return "bad"
		}
		f, _ := i.Float64()
		return strconv.FormatInt(int64(math.Float64bits(f)), 10)
	case "rsetfrac":
		// "A B": SetFrac64(A, B).RatString()
		f := strings.Fields(in)
		if len(f) != 2 {
			return "bad"
		}
		a, err1 := strconv.ParseInt(f[0], 10, 64)
		b, err2 := strconv.ParseInt(f[1], 10, 64)
		if err1 != nil || err2 != nil || b == 0 {
			return "bad"
		}
		return new(big.Rat).SetFrac64(a, b).RatString()
	case "rsetint":
		// TEXT: SetInt64(TEXT).RatString()
		n, err := strconv.ParseInt(in, 10, 64)
		if err != nil {
			return "bad"
		}
		return new(big.Rat).SetInt64(n).RatString()
	case "rsetbig":
		// TEXT: SetInt(SetString(TEXT, 10)).RatString()
		i, ok := new(big.Int).SetString(in, 10)
		if !ok {
			return "bad"
		}
		return new(big.Rat).SetInt(i).RatString()
	case "fuset":
		// "VALUE PREC MODE": SetPrec(prec).SetMode(mode).SetUint64(VALUE),
		// then Uint64: the value and accuracy
		f := strings.Fields(in)
		if len(f) != 3 {
			return "bad"
		}
		v, err := strconv.ParseUint(f[0], 10, 64)
		if err != nil {
			return "bad"
		}
		z := new(big.Float).SetPrec(uint(num(f[1]))).SetMode(fmode(f[2]))
		z.SetUint64(v)
		u, acc := z.Uint64()
		return strconv.FormatUint(u, 10) + " " + acc.String()
	case "fiset":
		// "VALUE PREC MODE": SetPrec(prec).SetMode(mode).SetInt64(VALUE),
		// then Int64: the value and accuracy
		f := strings.Fields(in)
		if len(f) != 3 {
			return "bad"
		}
		v, err := strconv.ParseInt(f[0], 10, 64)
		if err != nil {
			return "bad"
		}
		z := new(big.Float).SetPrec(uint(num(f[1]))).SetMode(fmode(f[2]))
		z.SetInt64(v)
		i, acc := z.Int64()
		return strconv.FormatInt(i, 10) + " " + acc.String()
	case "fsetf64":
		// TEXT: SetFloat64(parsed TEXT), then Float64: bits and accuracy
		x, err := strconv.ParseFloat(in, 64)
		if err != nil {
			return "bad"
		}
		z := new(big.Float).SetFloat64(x)
		got, acc := z.Float64()
		return strconv.FormatInt(int64(math.Float64bits(got)), 10) + " " + acc.String()
	case "icmpabs":
		// A B: a.CmpAbs(b)
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("icmpabs %q", in)
		}
		a, ok1 := new(big.Int).SetString(f[0], 10)
		b, ok2 := new(big.Int).SetString(f[1], 10)
		if !ok1 || !ok2 {
			bad("icmpabs value %q", in)
		}
		return strconv.Itoa(a.CmpAbs(b))
	case "icmp":
		// A B: a.Cmp(b)
		f := strings.Fields(in)
		a, ok1 := new(big.Int).SetString(f[0], 10)
		b, ok2 := new(big.Int).SetString(f[1], 10)
		if len(f) != 2 || !ok1 || !ok2 {
			bad("icmp %q", in)
		}
		return strconv.Itoa(a.Cmp(b))
	case "ijacobi":
		// X Y: big.Jacobi(x, y)
		f := strings.Fields(in)
		x, err1 := strconv.ParseInt(f[0], 10, 64)
		y, err2 := strconv.ParseInt(f[1], 10, 64)
		if len(f) != 2 || err1 != nil || err2 != nil {
			bad("ijacobi %q", in)
		}
		return strconv.Itoa(big.Jacobi(big.NewInt(x), big.NewInt(y)))
	case "imodinv":
		// ELEMENT MODULUS: (element^-1 * element) mod modulus, or none
		f := strings.Fields(in)
		e, ok1 := new(big.Int).SetString(f[0], 10)
		m, ok2 := new(big.Int).SetString(f[1], 10)
		if len(f) != 2 || !ok1 || !ok2 {
			bad("imodinv %q", in)
		}
		inv := new(big.Int).ModInverse(e, m)
		if inv == nil {
			return "none"
		}
		p := new(big.Int).Mul(inv, e)
		return p.Mod(p, m).Text(10)
	case "isqrt":
		// N: the square root of the non-negative integer
		x, ok := new(big.Int).SetString(in, 10)
		if !ok {
			bad("isqrt %q", in)
		}
		return new(big.Int).Sqrt(x).Text(10)
	case "iexp":
		// X Y M: x**y mod m, with "-" for no modulus; nil for no result
		f := strings.Fields(in)
		if len(f) != 3 {
			bad("iexp %q", in)
		}
		x, ok1 := new(big.Int).SetString(f[0], 10)
		y, ok2 := new(big.Int).SetString(f[1], 10)
		if !ok1 || !ok2 {
			bad("iexp value %q", in)
		}
		var m *big.Int
		if f[2] != "-" {
			var ok bool
			m, ok = new(big.Int).SetString(f[2], 10)
			if !ok {
				bad("iexp modulus %q", in)
			}
			if m.Sign() == 0 {
				m = nil
			}
		}
		z := new(big.Int).Exp(x, y, m)
		if z == nil {
			return "nil"
		}
		return z.Text(10)
	case "ifill":
		// N SIZE: N's bytes in a SIZE-byte buffer (FillBytes, absolute value)
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("ifill %q", in)
		}
		x, ok := new(big.Int).SetString(f[0], 10)
		if !ok {
			bad("ifill value %q", in)
		}
		buf := make([]byte, num(f[1]))
		x.FillBytes(buf)
		return fmt.Sprintf("%x", buf)
	case "jacobi":
		f := strings.Fields(in)
		if len(f) != 2 {
			bad("jacobi %q", in)
		}
		return strconv.Itoa(big.Jacobi(h(f[0]), h(f[1])))
	case "ijson":
		return ijson(in)
	case "fjson":
		f := strings.SplitN(in, " ", 2)
		if len(f) != 2 {
			bad("fjson %q", in)
		}
		return fjson(uint(num(f[0])), f[1])
	case "rjson":
		return rjson(in)
	case "idecode":
		return idecode(in)
	case "fdecode":
		return fdecode(in)
	case "rdecode":
		return rdecode(in)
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
