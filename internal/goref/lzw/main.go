// Command lzw is std/compress's LZW reference program (decision 0764 item
// 7): each `ID KIND HEX` line in, Go's compress/lzw answer out as `ID
// ANSWER`, the answer the hex of its text. The input is `ORDER,WIDTH,DATA`
// (ORDER msb or lsb, WIDTH the literal width in decimal, DATA hex). KIND is
//
//   - enc: NewWriter's output for DATA after Close, as `ok HEX`, or `err
//     TEXT` with Go's error;
//   - dec: io.ReadAll of NewReader over DATA, as `ok HEX` or `err TEXT`.
package main

import (
	"bufio"
	"bytes"
	"compress/lzw"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func answer(kind string, in []byte) (string, bool) {
	f := strings.SplitN(string(in), ",", 3)
	if len(f) != 3 || (f[0] != "msb" && f[0] != "lsb") {
		return "", false
	}
	order := lzw.LSB
	if f[0] == "msb" {
		order = lzw.MSB
	}
	width, err := strconv.Atoi(f[1])
	if err != nil {
		return "", false
	}
	d, err := hex.DecodeString(f[2])
	if err != nil {
		return "", false
	}
	var out []byte
	switch kind {
	case "enc":
		var buf bytes.Buffer
		w := lzw.NewWriter(&buf, order, width)
		_, err = w.Write(d)
		if cerr := w.Close(); err == nil {
			err = cerr
		}
		out = buf.Bytes()
	case "dec":
		r := lzw.NewReader(bytes.NewReader(d), order, width)
		out, err = io.ReadAll(r)
		r.Close()
	default:
		return "", false
	}
	if err != nil {
		return "err " + err.Error(), true
	}
	return "ok " + hex.EncodeToString(out), true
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
			fmt.Fprintf(os.Stderr, "lzw: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
