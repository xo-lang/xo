// Command idna is std/idna's reference program (decision 0764 item 7,
// task #1385): each `ID KIND HEX` line in, x/net/idna v0.60.0's answer out
// as `ID ANSWER`: "ok HEX", the hex of its text, or "err". KIND is
//
//   - ascii: ToASCII;
//   - unicode: ToUnicode.
//
// The input is lines: the profile, lookup or punycode (idna.Lookup,
// idna.Punycode), then the domain (a line, so it may be empty).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	"golang.org/x/net/idna"
)

func answer(kind, in string) (string, bool) {
	f := strings.SplitN(in, "\n", 2)
	if len(f) != 2 {
		return "", false
	}
	p := idna.Lookup
	switch f[0] {
	case "lookup":
	case "punycode":
		p = idna.Punycode
	default:
		return "", false
	}
	var s string
	var err error
	switch kind {
	case "ascii":
		s, err = p.ToASCII(f[1])
	case "unicode":
		s, err = p.ToUnicode(f[1])
	default:
		return "", false
	}
	if err != nil {
		return "err", true
	}
	return "ok " + hex.EncodeToString([]byte(s)), true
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
			fmt.Fprintf(os.Stderr, "idna: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
