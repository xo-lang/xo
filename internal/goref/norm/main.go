// Command norm is std/norm's reference program (decision 0764 item 7,
// task #1417): each `ID KIND HEX` line in, `ID HEX` out.
//
// Kind "form": the input is a form byte (0 NFC, 1 NFD, 2 NFKC, 3 NFKD)
// then bytes. A Str is valid UTF-8, so the bytes become Xo's Str as
// Bytes.to_str_lossy makes it (one U+FFFD for each byte that does not
// start a valid sequence, as Go's range), then x/text normalizes it:
// "ok", the normalized text in hex, whether it is normalized, and
// whether the input was.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

var forms = []norm.Form{norm.NFC, norm.NFD, norm.NFKC, norm.NFKD}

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

func formAnswer(in []byte) string {
	if len(in) < 1 {
		return "err short input"
	}
	f := forms[int(in[0])%len(forms)]
	s := xoText(in[1:])
	out := f.String(s)
	return fmt.Sprintf("ok %s %t %t", hex.EncodeToString([]byte(out)), f.IsNormalString(out), f.IsNormalString(s))
}

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "form":
		return formAnswer(in), true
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
			fmt.Fprintf(os.Stderr, "norm: bad hex: %v\n", err)
			os.Exit(2)
		}
		a, ok := answer(f[1], b)
		if !ok {
			fmt.Fprintf(os.Stderr, "norm: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
