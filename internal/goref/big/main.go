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
