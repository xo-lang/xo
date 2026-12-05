// Command random is std/random's reference program (decision 0764 item
// 7, task #1432): each `ID KIND HEX` line in, Go's math/rand/v2 answers
// out as `ID ANSWER`, the answer a "|"-joined list of draws from one
// rand.New(rand.NewChaCha8(seed)). The input lines are the 32-byte seed
// in hex, then one operation per line: w (Uint64), f (Float64, its bits
// with to_general(17) text), b (Uint64 & 1), n:N (IntN), e (NormFloat64, bits), x
// (ExpFloat64, bits), p:N (Perm, joined by -), s:N (Shuffle of 0..N-1,
// joined by -), z:S:V:IMAX (one draw of Zipf(S, V, IMAX), zipf.go, or
// none for parameters it refuses; task #1539).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// fmtf is strconv.FormatFloat(f, 'g', 17, 64): 17 digits read the
// double back, and std/random_test compares Float.to_general(17)
func fmtf(f float64) string { return strconv.FormatFloat(f, 'g', 17, 64) }

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	if len(f) < 2 {
		return "", false
	}
	seed, err := hex.DecodeString(f[0])
	if err != nil || len(seed) != 32 {
		return "", false
	}
	var s [32]byte
	copy(s[:], seed)
	r := rand.New(rand.NewChaCha8(s))
	sr := &stdRand{Rand: r}
	var out []string
	for _, op := range f[1:] {
		switch {
		case op == "w":
			out = append(out, strconv.FormatInt(int64(r.Uint64()), 10))
		case op == "f":
			out = append(out, fmtf(float64(r.Uint64()>>11)/float64(uint64(1)<<53)))
		case op == "b":
			if r.Uint64()&1 == 1 {
				out = append(out, "true")
			} else {
				out = append(out, "false")
			}
		case op == "e":
			out = append(out, fmtf(sr.normStd()))
		case op == "x":
			out = append(out, fmtf(sr.expStd()))
		case strings.HasPrefix(op, "n:"):
			n, err := strconv.Atoi(op[2:])
			if err != nil || n <= 0 {
				return "", false
			}
			out = append(out, strconv.Itoa(intN(r, n)))
		case strings.HasPrefix(op, "p:"):
			n, err := strconv.Atoi(op[2:])
			if err != nil || n < 0 {
				return "", false
			}
			p := stdPerm(r, n)
			var ps []string
			for _, v := range p {
				ps = append(ps, strconv.Itoa(v))
			}
			out = append(out, strings.Join(ps, "-"))
		case strings.HasPrefix(op, "z:"):
			zf := strings.Split(op[2:], ":")
			if len(zf) != 3 {
				return "", false
			}
			zs, e1 := strconv.ParseFloat(zf[0], 64)
			zv, e2 := strconv.ParseFloat(zf[1], 64)
			zi, e3 := strconv.ParseUint(zf[2], 10, 64)
			if e1 != nil || e2 != nil || e3 != nil {
				return "", false
			}
			z := newZipfStrict(func() float64 { return float64(r.Uint64()>>11) / float64(uint64(1)<<53) }, zs, zv, zi)
			if z == nil {
				out = append(out, "none")
			} else {
				out = append(out, strconv.FormatUint(z.Uint64(), 10))
			}
		case strings.HasPrefix(op, "s:"):
			n, err := strconv.Atoi(op[2:])
			if err != nil || n < 0 {
				return "", false
			}
			xs := make([]int, n)
			for i := range xs {
				xs[i] = i
			}
			stdShuffle(r, xs)
			var ss []string
			for _, v := range xs {
				ss = append(ss, strconv.Itoa(v))
			}
			out = append(out, strings.Join(ss, "-"))
		default:
			return "", false
		}
	}
	return hex.EncodeToString([]byte(strings.Join(out, "|"))), true
}

// intN is std/random's int in [0,n): one word a try, a value below
// limit = max - max%span (std.md 3.4).
func intN(r *rand.Rand, n int) int {
	all := ^uint64(0)
	span := uint64(n)
	limit := all - all%span
	for {
		v := r.Uint64()
		if v < limit {
			return int(v % span)
		}
	}
}

// stdPerm is std/random.perm: Fisher-Yates from the end over intN.
func stdPerm(r *rand.Rand, n int) []int {
	p := make([]int, n)
	for i := range p {
		p[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := intN(r, i+1)
		p[i], p[j] = p[j], p[i]
	}
	return p
}

// stdShuffle is std/random's shuffle over intN(0, i+1).
func stdShuffle(r *rand.Rand, xs []int) {
	for i := len(xs) - 1; i > 0; i-- {
		j := intN(r, i+1)
		xs[i], xs[j] = xs[j], xs[i]
	}
}

// stdRand is a math/rand/v2 Rand whose float draws are std/random's.
type stdRand struct{ *rand.Rand }

func (r *stdRand) stdFloat() float64 {
	return float64(r.Uint64()>>11) / float64(uint64(1)<<53)
}

// noFMA runs this program built with fusion off, once per process tree
// (decision 0287: Go's pure algorithms, every operation rounded, are the
// reference; the compiler fuses x*y + z on arm64).
func noFMA() {
	if os.Getenv("XO_GOREF_RANDOM_NOFMA") == "1" {
		return
	}
	_, file, _, _ := runtime.Caller(0)
	dir, err := os.MkdirTemp("", "xo-goref-random")
	if err != nil {
		fmt.Fprintln(os.Stderr, "random:", err)
		os.Exit(2)
	}
	defer os.RemoveAll(dir)
	bin := filepath.Join(dir, "random")
	b := exec.Command("go", "build", "-gcflags=all=-d=fmahash=n", "-o", bin, ".")
	b.Dir = filepath.Dir(file)
	if out, err := b.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "random: go build with fusion off: %v\n%.2000s\n", err, out)
		os.Exit(2)
	}
	c := exec.Command(bin)
	c.Env = append(os.Environ(), "XO_GOREF_RANDOM_NOFMA=1")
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "random: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
