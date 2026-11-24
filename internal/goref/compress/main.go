// Command compress is std/compress's gzip, DEFLATE and zlib reference
// program (decision 0764 item 7): each `ID KIND HEX` line in, Go's answer
// out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - read: the input is `FORMAT,DATA` (FORMAT gzip, deflate or zlib,
//     DATA hex); the answer is io.ReadAll of gzip.NewReader (every
//     member), flate.NewReader or zlib.NewReader over DATA, as `ok HEX`,
//     or `err TEXT` with Go's error (NewReader's own included);
//   - write: the input is `FORMAT,LEVEL,DATA` (LEVEL -2 to 9 in
//     decimal); the answer is `ok HEX`, the stream Go's writer at LEVEL
//     writes for DATA after Close (gzip with no name and no time).
package main

import (
	"bufio"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func read(format string, s []byte) (string, bool) {
	var rd io.Reader
	switch format {
	case "gzip":
		z, err := gzip.NewReader(bytes.NewReader(s))
		if err != nil {
			return "err " + err.Error(), true
		}
		rd = z
	case "deflate":
		rd = flate.NewReader(bytes.NewReader(s))
	case "zlib":
		z, err := zlib.NewReader(bytes.NewReader(s))
		if err != nil {
			return "err " + err.Error(), true
		}
		rd = z
	default:
		return "", false
	}
	out, err := io.ReadAll(rd)
	if err != nil {
		return "err " + err.Error(), true
	}
	return "ok " + hex.EncodeToString(out), true
}

func write(format string, level int, data []byte) (string, bool) {
	var b bytes.Buffer
	var w io.WriteCloser
	var err error
	switch format {
	case "gzip":
		w, err = gzip.NewWriterLevel(&b, level)
	case "deflate":
		w, err = flate.NewWriter(&b, level)
	case "zlib":
		w, err = zlib.NewWriterLevel(&b, level)
	default:
		return "", false
	}
	if err != nil {
		return "err " + err.Error(), true
	}
	if _, err := w.Write(data); err != nil {
		return "err " + err.Error(), true
	}
	if err := w.Close(); err != nil {
		return "err " + err.Error(), true
	}
	return "ok " + hex.EncodeToString(b.Bytes()), true
}

func answer(kind string, in []byte) (string, bool) {
	f := strings.Split(string(in), ",")
	switch {
	case kind == "read" && len(f) == 2:
		d, err := hex.DecodeString(f[1])
		if err != nil {
			return "", false
		}
		return read(f[0], d)
	case kind == "write" && len(f) == 3:
		level, err := strconv.Atoi(f[1])
		if err != nil {
			return "", false
		}
		d, err := hex.DecodeString(f[2])
		if err != nil {
			return "", false
		}
		return write(f[0], level, d)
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
			fmt.Fprintf(os.Stderr, "compress: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
