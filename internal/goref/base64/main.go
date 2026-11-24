// Command base64 is std/base64's reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's encoding/base64 answer out as
// `ID ANSWER`. KIND is `encV` or `decV`, V the variant as std/base64's
// test numbers them (0 StdEncoding, 1 URLEncoding, 2 RawStdEncoding,
// 3 RawURLEncoding):
//
//   - encV: EncodeToString of the input;
//   - decV: DecodeString of the input, `ok HEX` or `err TEXT`;
//
// each answer the hex of its text (an encoding may be empty).
package main

import (
	"bufio"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

var encodings = []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawStdEncoding, base64.RawURLEncoding}

func answer(kind string, in []byte) (string, bool) {
	if len(kind) != 4 || kind[3] < '0' || kind[3] > '3' {
		return "", false
	}
	e := encodings[kind[3]-'0']
	switch kind[:3] {
	case "enc":
		return hex.EncodeToString([]byte(e.EncodeToString(in))), true
	case "dec":
		b, err := e.DecodeString(string(in))
		if err != nil {
			return hex.EncodeToString([]byte("err " + err.Error())), true
		}
		return hex.EncodeToString([]byte("ok " + hex.EncodeToString(b))), true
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
			fmt.Fprintf(os.Stderr, "base64: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
