// Command regexp is std/regexp's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's regexp answer out as `ID ANSWER`. KIND
// rx: the input is a pattern and its inputs, NUL separated; the answer is
// the hex of "err:" and syntax.Error's code and expression when Compile
// rejects the pattern, else per input (joined by 0x1f) the leftmost
// match's indexes, every match's submatch indexes, Split(s, -1) and
// ReplaceAllString(s, "<$1|${n}>").
package main

import (
	"bufio"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"regexp"
	"regexp/syntax"
	"strings"
)

func idx(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = fmt.Sprint(x)
	}
	return strings.Join(parts, ",")
}

func one(re *regexp.Regexp, s string) string {
	first := "none"
	if m := re.FindStringIndex(s); m != nil {
		first = idx(m)
	}
	var all []string
	for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
		all = append(all, idx(m))
	}
	return first + ";" + strings.Join(all, "/") + ";" + strings.Join(re.Split(s, -1), "\x1e") + ";" + re.ReplaceAllString(s, "<$1|${n}>")
}

func answer(kind string, in []byte) (string, bool) {
	if kind != "rx" {
		return "", false
	}
	parts := strings.Split(string(in), "\x00")
	re, err := regexp.Compile(parts[0])
	if err != nil {
		var se *syntax.Error
		if !errors.As(err, &se) {
			return hex.EncodeToString([]byte("err:" + err.Error())), true
		}
		return hex.EncodeToString([]byte("err:" + string(se.Code) + ": `" + se.Expr + "`")), true
	}
	var ans []string
	for _, s := range parts[1:] {
		ans = append(ans, one(re, s))
	}
	return hex.EncodeToString([]byte(strings.Join(ans, "\x1f"))), true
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
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "regexp: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
