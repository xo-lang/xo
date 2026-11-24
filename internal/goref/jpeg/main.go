// Command jpeg is std/jpeg's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's image/jpeg answer out as `ID ANSWER`,
// the answer the hex of its text. Kind enc: the input is `KIND W H MODE
// SEED Q` (KIND gray, rgba, cmyk or ycbcr:S444 to ycbcr:S410), the image
// of that kind and size whose planes come from pix (the same generator as
// std/jpeg_test.xo's je_pix), encoded at quality Q; the answer is `ok `
// and the hex of Go's whole output, or `err ` and its error text. Kind
// dec (decision 0764 stage F; was internal/stdtest/jpegfuzz_test.go): the
// input is std/jpeg's decode answer, a newline, its decode_config answer,
// a newline, then the file; the answer is "ok" when both are Go's Decode
// and DecodeConfig answers in the same form (a file Go panics on, or one
// std refuses as too large, has no answer and is "ok"), else what differed.
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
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

func crop(pix []byte, stride, w, h, bpp int) []byte {
	var out []byte
	for y := 0; y < h; y++ {
		out = append(out, pix[y*stride:y*stride+w*bpp]...)
	}
	return out
}

func errKind(err error) string {
	var fe jpeg.FormatError
	var ue jpeg.UnsupportedError
	switch {
	case errors.As(err, &fe):
		return "format " + err.Error()
	case errors.As(err, &ue):
		return "unsupported " + err.Error()
	case err == io.ErrUnexpectedEOF:
		return "truncated"
	}
	return "other " + err.Error()
}

var ratioNames = map[image.YCbCrSubsampleRatio]string{
	image.YCbCrSubsampleRatio444: "S444", image.YCbCrSubsampleRatio440: "S440", image.YCbCrSubsampleRatio422: "S422",
	image.YCbCrSubsampleRatio420: "S420", image.YCbCrSubsampleRatio411: "S411", image.YCbCrSubsampleRatio410: "S410",
}

// describe is the removed harness's jxDescribe: Go's Decode and
// DecodeConfig answers in std's form; ok is false when Go panics or gives
// an image type std has no model for.
func describe(data []byte) (desc, cfg string, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		desc = "err " + errKind(err)
	} else {
		b := img.Bounds()
		w, h := b.Dx(), b.Dy()
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
		rc := crc32.ChecksumIEEE(rgba.Pix)
		switch m := img.(type) {
		case *image.Gray:
			p := crop(m.Pix, m.Stride, w, h, 1)
			desc = fmt.Sprintf("ok Gray %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
		case *image.YCbCr:
			cw, ch := w, h
			switch m.SubsampleRatio {
			case image.YCbCrSubsampleRatio440:
				ch = (h + 1) / 2
			case image.YCbCrSubsampleRatio422:
				cw = (w + 1) / 2
			case image.YCbCrSubsampleRatio420:
				cw, ch = (w+1)/2, (h+1)/2
			case image.YCbCrSubsampleRatio411:
				cw = (w + 3) / 4
			case image.YCbCrSubsampleRatio410:
				cw, ch = (w+3)/4, (h+1)/2
			}
			yp := crop(m.Y, m.YStride, w, h, 1)
			cb := crop(m.Cb, m.CStride, cw, ch, 1)
			cr := crop(m.Cr, m.CStride, cw, ch, 1)
			desc = fmt.Sprintf("ok YCbCr %dx%d %s y=%d/%d cb=%d cr=%d pix=0/0 rgba=%d", w, h, ratioNames[m.SubsampleRatio], crc32.ChecksumIEEE(yp), len(yp), crc32.ChecksumIEEE(cb), crc32.ChecksumIEEE(cr), rc)
		case *image.CMYK:
			p := crop(m.Pix, m.Stride, w, h, 4)
			desc = fmt.Sprintf("ok CMYK %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
		case *image.RGBA:
			p := crop(m.Pix, m.Stride, w, h, 4)
			desc = fmt.Sprintf("ok RGBA %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
		default:
			return "", "", false
		}
	}
	c, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		cfg = "err " + errKind(err)
	} else {
		m := "YCbCr"
		switch c.ColorModel {
		case color.GrayModel:
			m = "Gray"
		case color.CMYKModel:
			m = "CMYK"
		case color.RGBAModel:
			m = "RGBA"
		}
		cfg = fmt.Sprintf("ok %s %dx%d", m, c.Width, c.Height)
	}
	return desc, cfg, true
}

func dec(in string) (string, bool) {
	gotDesc, rest, ok1 := strings.Cut(in, "\n")
	gotCfg, data, ok2 := strings.Cut(rest, "\n")
	if !ok1 || !ok2 {
		return "", false
	}
	desc, cfg, ok := describe([]byte(data))
	if !ok {
		return "ok", true
	}
	if gotDesc != desc && !strings.HasSuffix(gotDesc, "image too large") {
		return "decode " + gotDesc + " want " + desc, true
	}
	if gotCfg != cfg && !strings.HasSuffix(gotCfg, "image too large") {
		return "decode_config " + gotCfg + " want " + cfg, true
	}
	return "ok", true
}

func answer(kind string, in string) (string, bool) {
	switch kind {
	case "enc":
		return enc(in)
	case "dec":
		return dec(in)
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
