// Command regexp is std/regexp's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's regexp answer out as `ID ANSWER`. KIND
// rx: the input is a pattern and its inputs, NUL separated; the answer is
// the hex of "err:" and syntax.Error's code and expression when Compile
// rejects the pattern, else per input (joined by 0x1f) the leftmost
// match's indexes, every match's submatch indexes, Split(s, -1) and
// ReplaceAllString(s, "<$1|${n}>").
//
// The corpus kinds (task #1642) take the input as JSON, so no text can
// collide with a separator: err: the syntax error's "code: `expr`" ("ok"
// when the pattern compiles); quote: QuoteMeta; f: firstAll; rep:
// ReplaceAllString; repl: ReplaceAllLiteralString; split: Split(s, -1)
// joined by 0x1e.
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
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

// firstAll is a pattern's answer for one text: the leftmost match's
// indexes ("none" for no match), then every match's submatch indexes.
func firstAll(re *regexp.Regexp, s string) string {
	first := "none"
	if m := re.FindStringIndex(s); m != nil {
		first = idx(m)
	}
	var all []string
	for _, m := range re.FindAllStringSubmatchIndex(s, -1) {
		all = append(all, idx(m))
	}
	return first + ";" + strings.Join(all, "/")
}

// answerCase answers the corpus kinds of scripts/regexpgotests (task
// #1642); rx above stays as the fuzz property's.
func answerCase(kind string, in []byte) (string, bool) {
	var parts []string
	if err := json.Unmarshal(in, &parts); err != nil {
		return hex.EncodeToString([]byte("bad:" + err.Error())), true
	}
	switch kind {
	case "err":
		_, err := regexp.Compile(parts[0])
		if err == nil {
			return hex.EncodeToString([]byte("ok")), true
		}
		var se *syntax.Error
		if !errors.As(err, &se) {
			return hex.EncodeToString([]byte(err.Error())), true
		}
		return hex.EncodeToString([]byte(string(se.Code) + ": `" + se.Expr + "`")), true
	case "quote":
		return hex.EncodeToString([]byte(regexp.QuoteMeta(parts[0]))), true
	}
	re, err := regexp.Compile(parts[0])
	if err != nil {
		return hex.EncodeToString([]byte("err:" + err.Error())), true
	}
	switch kind {
	case "f":
		return hex.EncodeToString([]byte(firstAll(re, parts[1]))), true
	case "rep":
		return hex.EncodeToString([]byte(re.ReplaceAllString(parts[1], parts[2]))), true
	case "repl":
		return hex.EncodeToString([]byte(re.ReplaceAllLiteralString(parts[1], parts[2]))), true
	case "split":
		return hex.EncodeToString([]byte(strings.Join(re.Split(parts[1], -1), "\x1e"))), true
	}
	return "", false
}

func answer(kind string, in []byte) (string, bool) {
	if kind != "rx" {
		return answerCase(kind, in)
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
