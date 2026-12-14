// Command uniclass is std/uniclass's reference program (decision 0764
// item 7, task #1427): each `ID KIND HEX` line in, Go's
// regexp/syntax class resolution out as `ID ANSWER`: "y" or "n" for a
// code point in the table the name resolves to (sign applied), "err" for
// a name Go's regexp does not know. The input lines are the class name
// and the code point in decimal.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func canonicalName(name string) string {
	var b []byte
	first := true
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c == '_' || c == '-' || c == ' ':
			c = ' '
		case first:
			if 'a' <= c && c <= 'z' {
				c -= 'a' - 'A'
			}
			first = false
		default:
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
		}
		if c == ' ' {
			continue // Go drops a separator; keeping it made "_Adlam" miss every key
		}
		b = append(b, c)
	}
	return string(b)
}

var anyTable = &unicode.RangeTable{
	R16: []unicode.Range16{{Lo: 0, Hi: 1<<16 - 1, Stride: 1}},
	R32: []unicode.Range32{{Lo: 1 << 16, Hi: unicode.MaxRune, Stride: 1}},
}

var asciiTable = &unicode.RangeTable{
	R16: []unicode.Range16{{Lo: 0, Hi: 0x7F, Stride: 1}},
}

// unicodeTable is regexp/syntax's.
func unicodeTable(name string) (*unicode.RangeTable, int) {
	name = canonicalName(name)
	switch name {
	case "Any":
		return anyTable, +1
	case "Assigned":
		return unicode.Cn, -1
	case "Ascii":
		return asciiTable, +1
	case "Lc":
		return unicode.Categories["LC"], +1
	}
	if t := unicode.Categories[name]; t != nil {
		return t, +1
	}
	if t := unicode.Scripts[name]; t != nil {
		return t, +1
	}
	// regexp/syntax's own fallback: unicode.CategoryAliases holds names like
	// "Control" and "cntrl" that resolve to a category Go's Categories map
	// does not key directly (parse.go's categoryAliases branch). Without this
	// the program answered "err" for \p{Cntrl}, which Go accepts and matches
	// as Cc, so a correct std/uniclass looked wrong.
	// A key like "Combining_Mark" must canonicalize to this file's canonical
	// name "Combiningmark": canonicalName keeps a separator as a space, which
	// Go's own drops ("Combining mark" never matches), so strip them here.
	for alias, actual := range unicode.CategoryAliases {
		if strings.NewReplacer("_", "", "-", "", " ", "").Replace(alias) == name ||
			canonicalName(strings.NewReplacer("_", "", "-", "", " ", "").Replace(alias)) == name {
			if t := unicode.Categories[actual]; t != nil {
				return t, +1
			}
		}
	}
	// Go 1.27's aliases.scripts: a script by its canonical name, so \p{Old_Italic}
	// is Old_Italic. Go 1.25/1.26 refused the 45 scripts with an underscore
	// (task #871), and std/uniclass follows 1.27, so without this the program
	// answered "err" for names std/uniclass resolves: the same way the
	// CategoryAliases branch above was needed for \p{Cntrl}.
	for script := range unicode.Scripts {
		if canonicalName(script) == name {
			return unicode.Scripts[script], +1
		}
	}
	return nil, 0
}

func answer(kind, in string) (string, bool) {
	f := strings.Split(in, "\n")
	if len(f) != 2 {
		return "", false
	}
	r, err := strconv.ParseInt(f[1], 10, 32)
	if err != nil || r < 0 || r > unicode.MaxRune {
		return "", false
	}
	t, sign := unicodeTable(f[0])
	if sign == 0 {
		return hex.EncodeToString([]byte("err")), true
	}
	in = "n"
	if unicode.Is(t, rune(r)) == (sign > 0) {
		in = "y"
	}
	return hex.EncodeToString([]byte(in)), true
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "uniclass: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
