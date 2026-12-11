// Command width is std/width's reference program (decision 0764 item 7,
// task #1988): each `ID KIND HEX` line in, `ID HEX` out.
//
// Kind "width": the input bytes become Xo's Str as Bytes.to_str_lossy
// makes it (one U+FFFD for each byte that does not start a valid
// sequence, as Go's range), then golang.org/x/text v0.43.0's width package
// answers: "ok", each rune's Kind (0 Neutral, 1 Ambiguous, 2 Wide, 3
// Narrow, 4 Fullwidth, 5 Halfwidth) as one digit, and the hex of the
// text's Fold, Narrow and Widen.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/width"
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

func widthAnswer(in []byte) string {
	s := xoText(in)
	var kinds strings.Builder
	for _, r := range s {
		kinds.WriteByte(byte('0' + int(width.LookupRune(r).Kind())))
	}
	return fmt.Sprintf("ok %s %s %s %s", kinds.String(),
		hex.EncodeToString([]byte(width.Fold.String(s))),
		hex.EncodeToString([]byte(width.Narrow.String(s))),
		hex.EncodeToString([]byte(width.Widen.String(s))))
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "width":
		return widthAnswer(in), true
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
			fmt.Fprintf(os.Stderr, "width: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "width: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
