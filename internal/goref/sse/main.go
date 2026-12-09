// Command sse is std/sse's reference program under task #1833: each
// `ID KIND HEX` line in, github.com/tmaxmax/go-sse v0.12.0's answer out as
// `ID ANSWER`, the answer the hex of its text.
//
// One kind. parse: go-sse's sse.Read over the stream; each dispatched event
// with data as "TYPE\x01ID\x01DATA\x02" (TYPE message when empty), then
// "last=ID retry=none". The property draws only streams whose every event
// carries data and whose id fields sit on those events, the shape go-sse and
// std/sse agree on (go-sse also dispatches an event that is only an id or a
// type, and its Event has no retry, which std/sse's parser keeps).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	sse "github.com/tmaxmax/go-sse"
)

// text is s with each byte of an invalid UTF-8 sequence as U+FFFD.
func text(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += n
	}
	return b.String()
}

func parse(in []byte) string {
	var b strings.Builder
	last := ""
	for e, err := range sse.Read(bytes.NewReader(in), &sse.ReadConfig{MaxEventSize: 1 << 20}) {
		if err != nil {
			return "error: " + err.Error()
		}
		if e.Data == "" {
			continue
		}
		t := e.Type
		if t == "" {
			t = "message"
		}
		last = text(e.LastEventID)
		b.WriteString(text(t) + "\x01" + last + "\x01" + text(e.Data) + "\x02")
	}
	b.WriteString("last=" + last + " retry=none")
	return b.String()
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
		in, err := hex.DecodeString(h)
		if err != nil {
			fmt.Fprintf(os.Stderr, "sse: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		var a string
		switch f[1] {
		case "parse":
			a = parse(in)
		default:
			fmt.Fprintf(os.Stderr, "sse: bad kind %q\n", f[1])
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "sse: %v\n", err)
		os.Exit(2)
	}
}
