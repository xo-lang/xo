// Command idna is std/idna's reference program (decision 0764 item 7,
// task #1385): each `ID KIND HEX` line in, x/net/idna v0.60.0's answer out
// as `ID ANSWER`: "ok HEX", the hex of its text, or "err CODE", the
// error's RFC 5891 code (its unexported code_ field, read by reflection).
// KIND is
//
//   - ascii: ToASCII;
//   - unicode: ToUnicode.
//
// The input is lines: the profile (lookup, registration, display or
// punycode), then the domain (a line, so it may be empty).
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"reflect"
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
	case "registration":
		p = idna.Registration
	case "display":
		p = idna.Display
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
		code := ""
		v := reflect.ValueOf(err)
		if v.Kind() == reflect.Pointer {
			v = v.Elem()
		}
		if v.Kind() == reflect.Struct {
			if c := v.FieldByName("code_"); c.IsValid() {
				code = c.String()
			}
		}
		return "err " + code, true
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
