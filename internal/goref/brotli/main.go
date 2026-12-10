// Command brotli is std/brotli's reference program (decision 0764 item 7,
// task #1361): each `ID KIND HEX` line in, andybalholm/brotli v1.2.2's
// answer out as `ID ANSWER`, the answer the hex of its text. KIND is
//
//   - decN: io.ReadAll(brotli.NewReader(input)) with the reader handing out
//     at most N bytes per Read (dec0 and dec: all at once), "ok " and the
//     hex of the bytes, or "err " and the error's text. The step matters:
//     andybalholm's error text depends on how the input arrives (#1902);
//   - enc: the input is a quality byte, a window byte and the data;
//     a Writer with those WriterOptions (LGWin 0 is the default) and one
//     Close, the hex of the stream;
//   - encf: a quality byte, a window byte, a piece count k, k-1 cut points
//     (two bytes each, big endian, ascending), then the data: a Writer that
//     writes each piece with a Flush between each two, then Close (the
//     retired corpus fuzz's flushed streams, task #1539).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/andybalholm/brotli"
)

func answer(kind string, in []byte) (string, bool) {
	if kind == "dec" || strings.HasPrefix(kind, "dec") {
		step := 0
		if len(kind) > 3 {
			v, err := strconv.Atoi(kind[3:])
			if err != nil || v < 0 {
				return "", false
			}
			step = v
		}
		var src io.Reader = bytes.NewReader(in)
		if step > 0 {
			src = &stepReader{b: in, step: step}
		}
		b, err := io.ReadAll(brotli.NewReader(src))
		if err != nil {
			return "err " + err.Error(), true
		}
		return "ok " + hex.EncodeToString(b), true
	}
	switch kind {
	case "enc":
		if len(in) < 2 {
			return "", false
		}
		var o bytes.Buffer
		w := brotli.NewWriterOptions(&o, brotli.WriterOptions{Quality: int(in[0]), LGWin: int(in[1])})
		if _, err := w.Write(in[2:]); err != nil {
			return "err " + err.Error(), true
		}
		if err := w.Close(); err != nil {
			return "err " + err.Error(), true
		}
		return hex.EncodeToString(o.Bytes()), true
	case "encf":
		if len(in) < 3 || len(in) < 3+2*(int(in[2])-1) {
			return "", false
		}
		k := int(in[2])
		data := in[3+2*(k-1):]
		var o bytes.Buffer
		w := brotli.NewWriterOptions(&o, brotli.WriterOptions{Quality: int(in[0]), LGWin: int(in[1])})
		at := 0
		for i := 0; i < k; i++ {
			end := len(data)
			if i < k-1 {
				end = int(in[3+2*i])<<8 | int(in[4+2*i])
			}
			if i > 0 {
				w.Flush()
			}
			w.Write(data[at:end])
			at = end
		}
		w.Close()
		return hex.EncodeToString(o.Bytes()), true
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
			fmt.Fprintf(os.Stderr, "brotli: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}

type stepReader struct {
	b    []byte
	pos  int
	step int
}

// Read hands out at most step bytes, as a streaming peer does (#1902).
func (r *stepReader) Read(p []byte) (int, error) {
	if r.pos >= len(r.b) {
		return 0, io.EOF
	}
	n := len(p)
	if n > r.step {
		n = r.step
	}
	if n > len(r.b)-r.pos {
		n = len(r.b) - r.pos
	}
	copy(p, r.b[r.pos:r.pos+n])
	r.pos += n
	return n, nil
}
