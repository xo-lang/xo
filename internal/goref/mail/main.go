// Command mail is std/mail's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's net/mail answer out as `ID ANSWER`,
// the answer the hex of its text. The input is a text; KIND is
//
//   - addr: ParseAddress, "ok NAME|ADDRESS|STRING" (each in hex) or
//     "err " and the error;
//   - list: ParseAddressList, "ok " and each address as for addr, ";"
//     separated, or the error;
//   - msg: ReadMessage, "ok " and each header key in order as KEY= and
//     its values, each ended by ",", the key ended by ";", then "|" and
//     the body, all in hex; or the error;
//   - date: ParseDate, "ok " and the Unix milliseconds, or the error.
//
// A decoded name's bytes that are not UTF-8 are U+FFFD each, as std/mail
// holds them (decision 0259; Go keeps the bytes), and so is an error
// text (one quoting a cut rune). The local zone is UTC: time.Parse gives
// a zone abbreviation the offset it has in time.Local, and std/mail has
// no local zone.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"io"
	"net/mail"
	"os"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// lossy: s with each byte of an invalid UTF-8 sequence as U+FFFD.
func lossy(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && n == 1 {
			b.WriteRune(utf8.RuneError)
		} else {
			b.WriteString(s[i : i+n])
		}
		i += n
	}
	return b.String()
}

func addrText(a *mail.Address) string {
	x := *a
	x.Name = lossy(a.Name)
	return fmt.Sprintf("%x|%x|%x", x.Name, x.Address, x.String())
}

func fail(err error) string { return lossy("err " + err.Error()) }

func want(kind, text string) (string, bool) {
	switch kind {
	case "addr":
		a, err := mail.ParseAddress(text)
		if err != nil {
			return fail(err), true
		}
		return "ok " + addrText(a), true
	case "list":
		as, err := mail.ParseAddressList(text)
		if err != nil {
			return fail(err), true
		}
		var parts []string
		for _, a := range as {
			parts = append(parts, addrText(a))
		}
		return "ok " + strings.Join(parts, ";"), true
	case "msg":
		m, err := mail.ReadMessage(strings.NewReader(text))
		if err != nil {
			return fail(err), true
		}
		body, _ := io.ReadAll(m.Body)
		keys := make([]string, 0, len(m.Header))
		for k := range m.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var o strings.Builder
		o.WriteString("ok ")
		for _, k := range keys {
			fmt.Fprintf(&o, "%x=", k)
			for _, v := range m.Header[k] {
				fmt.Fprintf(&o, "%x,", v)
			}
			o.WriteString(";")
		}
		fmt.Fprintf(&o, "|%x", body)
		return o.String(), true
	case "date":
		t, err := mail.ParseDate(text)
		if err != nil {
			return fail(err), true
		}
		return fmt.Sprintf("ok %d", t.UnixMilli()), true
	}
	return "", false
}

func main() {
	time.Local = time.UTC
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
		a, ok := want(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "mail: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
