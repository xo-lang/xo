// Command jpeg is std/jpeg's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's image/jpeg answer out as `ID ANSWER`,
// the answer the hex of its text. Kind enc: the input is `KIND W H MODE
// SEED Q` (KIND gray, rgba, cmyk or ycbcr:S444 to ycbcr:S410), the image
// of that kind and size whose planes come from pix (the same generator as
// std/jpeg_test.xo's je_pix), encoded at quality Q; the answer is `ok `
// and the hex of Go's whole output, or `err ` and its error text.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"strconv"
	"strings"
)

func pix(mode, seed, n, w int) []byte {
	out := make([]byte, n)
	s := uint32(seed)*2654435761 + 1
	for i := range out {
		s = s*1664525 + 1013904223
		v := int(s >> 24)
		x, y := 0, 0
		if w > 0 {
			x, y = i%w, i/w
		}
		switch mode {
		case 0:
			out[i] = byte(v)
		case 1:
			out[i] = byte((x*7+y*3)&255 + v>>5)
		case 2:
			out[i] = byte(128 + seed&63)
		case 4:
			t := x/64 + (y/16)*131
			out[i] = byte(255 * ((((t*2654435761 + (x&3)*40503 + seed) & 0xffffffff) >> 7) & 1))
		default:
			out[i] = byte((((x/4 + y/4) & 1) * 255) ^ (v >> 6))
		}
	}
	return out
}

var ratios = map[string]image.YCbCrSubsampleRatio{
	"ycbcr:S444": image.YCbCrSubsampleRatio444, "ycbcr:S440": image.YCbCrSubsampleRatio440, "ycbcr:S422": image.YCbCrSubsampleRatio422,
	"ycbcr:S420": image.YCbCrSubsampleRatio420, "ycbcr:S411": image.YCbCrSubsampleRatio411, "ycbcr:S410": image.YCbCrSubsampleRatio410,
}

func enc(in string) (string, bool) {
	f := strings.Fields(in)
	if len(f) != 6 {
		return "", false
	}
	var n [5]int
	for i, s := range f[1:] {
		v, err := strconv.Atoi(s)
		if err != nil {
			return "", false
		}
		n[i] = v
	}
	kind, w, h, mode, seed, q := f[0], n[0], n[1], n[2], n[3], n[4]
	var m image.Image
	switch kind {
	case "gray":
		g := image.NewGray(image.Rect(0, 0, w, h))
		copy(g.Pix, pix(mode, seed, w*h, w))
		m = g
	case "rgba":
		g := image.NewRGBA(image.Rect(0, 0, w, h))
		copy(g.Pix, pix(mode, seed, w*h*4, w*4))
		m = g
	case "cmyk":
		g := image.NewCMYK(image.Rect(0, 0, w, h))
		copy(g.Pix, pix(mode, seed, w*h*4, w*4))
		m = g
	default:
		r, ok := ratios[kind]
		if !ok {
			return "", false
		}
		g := image.NewYCbCr(image.Rect(0, 0, w, h), r)
		copy(g.Y, pix(mode, seed, w*h, w))
		cw := 0
		if len(g.Cb) > 0 {
			cw = g.CStride
		}
		copy(g.Cb, pix(mode, seed+1, len(g.Cb), cw))
		copy(g.Cr, pix(mode, seed+2, len(g.Cr), cw))
		m = g
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, m, &jpeg.Options{Quality: q}); err != nil {
		return "err " + err.Error(), true
	}
	return "ok " + hex.EncodeToString(buf.Bytes()), true
}

func answer(kind string, in string) (string, bool) {
	if kind == "enc" {
		return enc(in)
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
			fmt.Fprintf(os.Stderr, "jpeg: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
