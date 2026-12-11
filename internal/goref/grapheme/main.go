// Command grapheme is std/grapheme's reference program (decision 0764 item
// 7, task #1988): each `ID KIND HEX` line in, `ID HEX` out.
//
// Kind "graph": the input bytes become Xo's Str as Bytes.to_str_lossy
// makes it (one U+FFFD for each byte that does not start a valid
// sequence, as Go's range), then github.com/rivo/uniseg v0.4.7 answers:
// "ok", the byte offset where each grapheme cluster ends (comma
// separated, "-" for none), the cluster count, and the text's StringWidth
// with EastAsianAmbiguousWidth 1 and then 2.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/rivo/uniseg"
)

// xoText is the Str Xo's Bytes.to_str_lossy makes of b: a byte that does
// not begin a valid sequence is U+FFFD (Go's range).
func xoText(b []byte) string {
	var o strings.Builder
	for i := 0; i < len(b); {
		r, n := utf8.DecodeRune(b[i:])
		o.WriteRune(r)
		i += n
	}
	return o.String()
}

func graphAnswer(in []byte) string {
	s := xoText(in)
	var ends []string
	g := uniseg.NewGraphemes(s)
	for g.Next() {
		_, to := g.Positions()
		ends = append(ends, strconv.Itoa(to))
	}
	e := "-"
	if len(ends) > 0 {
		e = strings.Join(ends, ",")
	}
	uniseg.EastAsianAmbiguousWidth = 1
	w1 := uniseg.StringWidth(s)
	uniseg.EastAsianAmbiguousWidth = 2
	w2 := uniseg.StringWidth(s)
	uniseg.EastAsianAmbiguousWidth = 1
	return fmt.Sprintf("ok %s %d %d %d", e, uniseg.GraphemeClusterCount(s), w1, w2)
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "graph":
		return graphAnswer(in), true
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
		if len(f) < 2 {
			continue
		}
		h := ""
		if len(f) > 2 {
			h = f[2]
		}
		b, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "grapheme: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "grapheme: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
