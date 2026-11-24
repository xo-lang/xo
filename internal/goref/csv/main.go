// Command csv is std/csv's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's encoding/csv answer out as
// `ID ANSWER`, the answer the hex of its text. The input is a header
// line `SEP COMMENT FIELDS LAZY TRIM CRLF` (the runes as numbers, the
// flags 0 or 1), then the CSV text. Kinds:
//
//   - read: a Reader with those options, ReadAll: `err TEXT`, or `ok`
//     and each record as `[HEX,HEX]`, every field the hex of its bytes;
//   - format: the records ReadAll gives, written by a Writer with SEP as
//     Comma and CRLF as UseCRLF, as hex (`readerr` when the read fails;
//     the Xo side asks only after its own read succeeds).
package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type opts struct {
	sep, comment rune
	fields       int
	lazy, trim   bool
	crlf         bool
	text         string
}

func parseOpts(in string) (opts, bool) {
	head, text, ok := strings.Cut(in, "\n")
	f := strings.Fields(head)
	if !ok || len(f) != 6 {
		return opts{}, false
	}
	var n [6]int
	for i, s := range f {
		v, err := strconv.Atoi(s)
		if err != nil {
			return opts{}, false
		}
		n[i] = v
	}
	return opts{rune(n[0]), rune(n[1]), n[2], n[3] == 1, n[4] == 1, n[5] == 1, text}, true
}

func readAll(o opts) ([][]string, error) {
	rd := csv.NewReader(strings.NewReader(o.text))
	rd.Comma, rd.Comment, rd.FieldsPerRecord = o.sep, o.comment, o.fields
	rd.LazyQuotes, rd.TrimLeadingSpace = o.lazy, o.trim
	return rd.ReadAll()
}

func answer(kind string, in string) (string, bool) {
	o, ok := parseOpts(in)
	if !ok {
		return "", false
	}
	recs, err := readAll(o)
	switch kind {
	case "read":
		if err != nil {
			return "err " + err.Error(), true
		}
		var b strings.Builder
		b.WriteString("ok ")
		for _, rec := range recs {
			fs := make([]string, len(rec))
			for i, f := range rec {
				fs[i] = hex.EncodeToString([]byte(f))
			}
			b.WriteString("[" + strings.Join(fs, ",") + "]")
		}
		return b.String(), true
	case "format":
		if err != nil {
			return "readerr", true
		}
		var b bytes.Buffer
		w := csv.NewWriter(&b)
		w.Comma, w.UseCRLF = o.sep, o.crlf
		if err := w.WriteAll(recs); err != nil {
			return "err " + err.Error(), true
		}
		return hex.EncodeToString(b.Bytes()), true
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
		a, ok := answer(f[1], string(b))
		if err != nil || !ok {
			fmt.Fprintf(os.Stderr, "csv: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
