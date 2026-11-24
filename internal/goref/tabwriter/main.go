// Command tabwriter is std/tabwriter's reference program (decision 0764
// item 7): each `ID KIND HEX` line in, Go's text/tabwriter answer out as
// `ID ANSWER`. KIND is `fmt`; the input is a header line `MINW TABW PAD
// PADC FLAGS LEN...` and then the text, written to a Writer in pieces of
// those lengths and flushed. The answer is the hex of what the Writer
// wrote (it may be empty).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"
)

func answer(kind string, in []byte) (string, bool) {
	i := bytes.IndexByte(in, '\n')
	if kind != "fmt" || i < 0 {
		return "", false
	}
	f := strings.Fields(string(in[:i]))
	if len(f) < 5 {
		return "", false
	}
	n := make([]int, len(f))
	for j, s := range f {
		v, err := strconv.Atoi(s)
		if err != nil || v < 0 {
			return "", false
		}
		n[j] = v
	}
	var out bytes.Buffer
	w := tabwriter.NewWriter(&out, n[0], n[1], n[2], byte(n[3]), uint(n[4]))
	text := in[i+1:]
	for _, k := range n[5:] {
		if k > len(text) {
			return "", false
		}
		w.Write(text[:k])
		text = text[k:]
	}
	if len(text) != 0 {
		return "", false
	}
	w.Flush()
	return hex.EncodeToString(out.Bytes()), true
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
			fmt.Fprintf(os.Stderr, "tabwriter: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], a)
	}
}
