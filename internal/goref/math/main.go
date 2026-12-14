// Command math is the prelude Float math's reference program (decision
// 0764 item 7, task #865): each `ID KIND HEX` line in, Go's answer out as
// `ID ANSWER`. KIND is a math function's
// lower case name; the input is its arguments' bits, 8 bytes big endian
// each, and the answer the result's bits as 16 hex digits. For parse the
// input is a text and the answer strconv.ParseFloat's bits, or "none"
// for any error (Float.parse is None out of range too).
//
// Go's portable algorithms with every operation rounded are the
// reference (decision 0287). The Go compiler fuses x*y + z on arm64 (and
// amd64 v3, ppc64, s390x, riscv64), which changes the last bit of erfinv
// and others, so the program first rebuilds itself with fusion off
// (-gcflags=all=-d=fmahash=n) and runs that build. NaN bits are the
// CPU's (decision 0361); Xo and Go run on the same one.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"

	"github.com/xo-lang/xo/internal/goref/math/portable"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var unary = map[string]func(float64) float64{
	"exp": portable.Exp, "exp2": portable.Exp2, "expm1": portable.Expm1,
	"log": portable.Log, "log2": portable.Log2, "log10": portable.Log10, "log1p": portable.Log1p,
	"sin": portable.Sin, "cos": portable.Cos, "tan": portable.Tan,
	"asin": portable.Asin, "acos": portable.Acos, "atan": portable.Atan,
	"sinh": portable.Sinh, "cosh": portable.Cosh, "tanh": portable.Tanh, "cbrt": portable.Cbrt,
	"asinh": portable.Asinh, "acosh": portable.Acosh, "atanh": portable.Atanh,
	"erf": portable.Erf, "erfc": portable.Erfc, "erfinv": portable.Erfinv, "erfcinv": portable.Erfcinv,
	"gamma": portable.Gamma,
}

var binaryFns = map[string]func(float64, float64) float64{
	"pow": portable.Pow, "atan2": portable.Atan2, "hypot": portable.Hypot,
	"mod": portable.Mod, "remainder": portable.Remainder,
}

func want(kind string, in []byte) (string, bool) {
	if kind == "parse" {
		f, err := strconv.ParseFloat(string(in), 64)
		if err != nil {
			return "none", true
		}
		return fmt.Sprintf("%016x", math.Float64bits(f)), true
	}
	arg := func(i int) float64 { return math.Float64frombits(binary.BigEndian.Uint64(in[8*i:])) }
	if f, ok := unary[kind]; ok && len(in) == 8 {
		return fmt.Sprintf("%016x", math.Float64bits(f(arg(0)))), true
	}
	if f, ok := binaryFns[kind]; ok && len(in) == 16 {
		return fmt.Sprintf("%016x", math.Float64bits(f(arg(0), arg(1)))), true
	}
	return "", false
}

// noFMA runs this program built with fusion off, once per process tree.
func noFMA() {
	if os.Getenv("XO_GOREF_MATH_NOFMA") == "1" {
		return
	}
	_, file, _, _ := runtime.Caller(0)
	dir, err := os.MkdirTemp("", "xo-goref-math")
	if err != nil {
		fmt.Fprintln(os.Stderr, "math:", err)
		os.Exit(2)
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "math")
	b := exec.Command("go", "build", "-gcflags=all=-d=fmahash=n", "-o", bin, ".")
	b.Dir = filepath.Dir(file)
	if out, err := b.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "math: go build with fusion off: %v\n%.2000s\n", err, out)
		os.Exit(2)
	}
	c := exec.Command(bin)
	c.Env = append(os.Environ(), "XO_GOREF_MATH_NOFMA=1")
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	err = c.Run()
	code := 0
	if err != nil {
		code = 2
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		}
	}
	os.RemoveAll(dir)
	os.Exit(code)
}

func main() {
	noFMA()
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := want(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "math: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
