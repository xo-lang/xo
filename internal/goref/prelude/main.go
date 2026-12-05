// Command prelude is the reference program of the prelude's Str, Int and
// Float text methods (decision 0764 item 7, task #1539, the port of the
// preludefuzz corpus fuzz, scripts/stdcorpus/preludefuzz.go): each
// `ID KIND HEX` line in, `ID ANSWER` out, the answer the hex of its text.
// The input is its fields, each in hex, joined by commas. Kinds:
//
//   - str: s, a, b, n: Split, SplitN, Cut, Fields, Count, Index,
//     LastIndex, Contains, ReplaceAll, Replace, Trim, ToUpper, ToLower and
//     EqualFold, joined by U+001F, lists by U+001E;
//   - num: text, base: ParseInt(text, 10), ParseInt(text, base) and
//     ParseFloat's bits (nan for a NaN), none for an error;
//   - int: n, base: FormatInt(n, base) and FormatInt(n, 10);
//   - flt: bits, prec: FormatFloat 'f', 'e' and 'g' at prec, and the
//     Display text ('g' -1 with ".0" when it reads as an integer).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func opt(i int) string {
	if i < 0 {
		return "none"
	}
	return strconv.Itoa(i)
}

func strs(s, a, b string, n int) string {
	cut := "none"
	if x, y, ok := strings.Cut(s, a); ok {
		cut = x + "\x1e" + y
	}
	return strings.Join([]string{
		strings.Join(strings.Split(s, a), "\x1e"),
		strings.Join(strings.SplitN(s, a, n), "\x1e"),
		cut,
		strings.Join(strings.Fields(s), "\x1e"),
		strconv.Itoa(strings.Count(s, a)),
		opt(strings.Index(s, a)),
		opt(strings.LastIndex(s, a)),
		fmt.Sprint(strings.Contains(s, a)),
		strings.ReplaceAll(s, a, b),
		strings.Replace(s, a, b, n),
		strings.Trim(s, a),
		strings.ToUpper(s),
		strings.ToLower(s),
		fmt.Sprint(strings.EqualFold(s, a)),
	}, "\x1f")
}

func nums(text string, base int) string {
	parse := func(base int) string {
		v, err := strconv.ParseInt(text, base, 64)
		if err != nil {
			return "none"
		}
		return strconv.FormatInt(v, 10)
	}
	fl := "none"
	if v, err := strconv.ParseFloat(text, 64); err == nil {
		if math.IsNaN(v) {
			fl = "nan"
		} else {
			fl = strconv.FormatInt(int64(math.Float64bits(v)), 10)
		}
	}
	return strings.Join([]string{parse(10), parse(base), fl}, "\x1f")
}

func display(f float64) string {
	s := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eIN") {
		s += ".0"
	}
	return s
}

func answer(kind string, f []string) (string, bool) {
	atoi := func(s string) (int64, bool) {
		v, err := strconv.ParseInt(s, 10, 64)
		return v, err == nil
	}
	switch {
	case kind == "str" && len(f) == 4:
		n, ok := atoi(f[3])
		return strs(f[0], f[1], f[2], int(n)), ok
	case kind == "num" && len(f) == 2:
		base, ok := atoi(f[1])
		return nums(f[0], int(base)), ok
	case kind == "int" && len(f) == 2:
		n, ok1 := atoi(f[0])
		base, ok2 := atoi(f[1])
		return strconv.FormatInt(n, int(base)) + "\x1f" + strconv.FormatInt(n, 10), ok1 && ok2 && base >= 2 && base <= 36
	case kind == "flt" && len(f) == 2:
		bits, ok1 := atoi(f[0])
		prec, ok2 := atoi(f[1])
		x := math.Float64frombits(uint64(bits))
		p := int(prec)
		return strings.Join([]string{strconv.FormatFloat(x, 'f', p, 64), strconv.FormatFloat(x, 'e', p, 64), strconv.FormatFloat(x, 'g', p, 64), display(x)}, "\x1f"), ok1 && ok2
	}
	return "", false
}

func main() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(nil, 64<<20)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		var a string
		ok := false
		if len(f) >= 2 && err == nil {
			fs := strings.Split(string(b), ",")
			ok = true
			for i := range fs {
				v, e := hex.DecodeString(fs[i])
				fs[i], ok = string(v), ok && e == nil
			}
			if ok {
				a, ok = answer(f[1], fs)
			}
		}
		if !ok {
			fmt.Fprintf(os.Stderr, "prelude: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
