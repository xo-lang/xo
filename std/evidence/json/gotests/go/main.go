// Command go is the Go side of std/json's gotests evidence (decision 0720,
// task #403): main CASES prints, for each case line `KIND<TAB>B64...`, the
// base64 of package json's result as text;
// std/evidence/json/gotests/main.xo prints std/json's the same way. See
// scripts/stdproven/gotests.go.
package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func jrun(kind string, in []string) string {
	b := []byte(in[0])
	switch kind {
	case "valid":
		return fmt.Sprint(json.Valid(b))
	case "number":
		// A number is valid when it is one JSON value and a Number.
		var v any
		d := json.NewDecoder(strings.NewReader(in[0]))
		d.UseNumber()
		if d.Decode(&v) != nil || d.More() {
			return "false"
		}
		_, ok := v.(json.Number)
		return fmt.Sprint(ok && v.(json.Number).String() == in[0])
	case "syntax":
		var v any
		if err := json.Unmarshal(b, &v); err != nil {
			// Go's own text: a text ending inside a literal or a number is
			// "invalid character ' ' in literal true", which go_text gives
			// since task #1355 (this adapter rewrote it to the older
			// truncation text until task #1550)
			return "err " + err.Error()
		}
		return "ok"
	case "compact":
		var buf bytes.Buffer
		if err := json.Compact(&buf, b); err != nil {
			return "err " + err.Error()
		}
		return buf.String()
	case "indent":
		var buf bytes.Buffer
		if err := json.Indent(&buf, b, "", "\t"); err != nil {
			return "err " + err.Error()
		}
		return buf.String()
	}
	return "?"
}

func run(kind string, in []string) string {
	switch kind {
	case "valid", "number", "syntax", "compact", "indent":
		return jrun(kind, in)
	}
	return "unknown kind " + kind
}

func main() {
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<24)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		in := make([]string, 0, len(f)-1)
		for _, s := range f[1:] {
			b, err := base64.StdEncoding.DecodeString(s)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			in = append(in, string(b))
		}
		fmt.Fprintln(w, base64.StdEncoding.EncodeToString([]byte(run(f[0], in))))
	}
}
