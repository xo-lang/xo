// Command html is std/html's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's html package answer out as `ID ANSWER`,
// the hex of EscapeString (KIND esc) or UnescapeString (KIND unesc) of
// the input, or (KIND ent, for std/htmlent) of UnescapeString of "&" and
// the input.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"strings"
)

func answer(kind string, in []byte) (string, bool) {
	switch kind {
	case "esc":
		return hex.EncodeToString([]byte(html.EscapeString(string(in)))), true
	case "unesc":
		return hex.EncodeToString([]byte(html.UnescapeString(string(in)))), true
	case "ent":
		return hex.EncodeToString([]byte(html.UnescapeString("&" + string(in)))), true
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
		a, ok := answer(f[1], b)
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "html: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
