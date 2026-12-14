// Command png is std/png's reference program (decision 0764 item 7): each
// `ID KIND HEX` line in, Go's image/png answer out as `ID ANSWER`, the
// answer the hex of its text. KIND is png and the input is a PNG file; the
// text is three lines, as std/png_test.xo's pt_answer writes them:
//
//   - Decode: the image type, size, pix (CRC-32 and length) and palette;
//   - DecodeConfig: the image type and size;
//   - Encode of what Decode gave, its CRC-32 and length ("-" when Decode
//     failed).
//
// KIND pngcfg answers only the DecodeConfig line: std/png's decode refuses
// a header past max_pixels (100,000,000) before allocating, which Go does
// not do (task #1530), so those cases compare the config alone.
//
// A failure is `err ` and the error's kind and text, as the removed
// internal/stdtest/pngfuzz_test.go's pfErr wrote it, and any error of the
// pixel data stream is `err stream` (which comes first depends on the
// byte where each shows).
package main

import (
	"bufio"
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strings"
)

func errText(err error) string {
	s := "err flate"
	switch e := err.(type) {
	case png.FormatError:
		s = "err format " + e.Error()
	case png.UnsupportedError:
		s = "err unsupported " + e.Error()
	}
	if err == io.ErrUnexpectedEOF {
		s = "err truncated"
	}
	for _, k := range []string{"pixel data", "bad filter type", "zlib:", "flate:", "unexpected EOF"} {
		if strings.Contains(s, k) {
			return "err stream"
		}
	}
	if s == "err flate" || s == "err truncated" {
		return "err stream"
	}
	return s
}

func crc(b []byte) string {
	return fmt.Sprintf("%d/%d", crc32.ChecksumIEEE(b), len(b))
}

func model(img image.Image) (string, []byte) {
	switch m := img.(type) {
	case *image.Gray:
		return "Gray", m.Pix
	case *image.Gray16:
		return "Gray16", m.Pix
	case *image.Paletted:
		return "Paletted", m.Pix
	case *image.RGBA:
		return "RGBA", m.Pix
	case *image.NRGBA:
		return "NRGBA", m.Pix
	case *image.RGBA64:
		return "RGBA64", m.Pix
	case *image.NRGBA64:
		return "NRGBA64", m.Pix
	}
	return "?", nil
}

func answer(data []byte) string {
	all, enc := "", "-"
	if img, err := png.Decode(bytes.NewReader(data)); err != nil {
		all = errText(err)
	} else {
		name, pix := model(img)
		var pb []byte
		n := 0
		if m, ok := img.(*image.Paletted); ok {
			for _, c := range m.Palette {
				v := color.NRGBAModel.Convert(c).(color.NRGBA)
				pb = append(pb, v.R, v.G, v.B, v.A)
				n++
			}
		}
		b := img.Bounds()
		all = fmt.Sprintf("ok %s %dx%d pix=%s pal=%d/%d", name, b.Dx(), b.Dy(), crc(pix), n, crc32.ChecksumIEEE(pb))
		var out bytes.Buffer
		if err := png.Encode(&out, img); err != nil {
			enc = errText(err)
		} else {
			enc = crc(out.Bytes())
		}
	}
	return all + "\n" + configAnswer(data) + "\n" + enc
}

// configAnswer is the DecodeConfig line alone: a header past std/png's
// max_pixels guard (which Go does not have, task #1530) is still compared
// on the config, which std answers as Go does.
// paethAnswer unfilters one Paeth-filtered row the way Go's image/png does,
// for std/png_test.xo's TestPaethDecode property. data is the bytes per pixel
// (1..8) followed by the previous row and then the filtered row, the two rows
// equal in length; the answer is the unfiltered row as hex.
func paethAnswer(data []byte) string {
	if len(data) < 3 || (len(data)-1)%2 != 0 {
		return "err bad"
	}
	bpp := int(data[0])
	n := (len(data) - 1) / 2
	prev := data[1 : 1+n]
	cdat := data[1+n:]
	if bpp < 1 || bpp > 8 {
		return "err bad"
	}
	want := make([]byte, n)
	for i := 0; i < n; i++ {
		a, c := 0, 0
		if i >= bpp {
			a = int(want[i-bpp])
			c = int(prev[i-bpp])
		}
		want[i] = byte((int(cdat[i]) + paeth(a, int(prev[i]), c)) & 255)
	}
	return hex.EncodeToString(want)
}

// paeth is Go's image/png paeth predictor, the rule Paeth filtering names.
func paeth(a, b, c int) int {
	p := a + b - c
	pa, pb, pc := abs(p-a), abs(p-b), abs(p-c)
	if pa <= pb && pa <= pc {
		return a
	}
	if pb <= pc {
		return b
	}
	return c
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func configAnswer(data []byte) string {
	cfgs := ""
	if cfg, err := png.DecodeConfig(bytes.NewReader(data)); err != nil {
		cfgs = errText(err)
	} else {
		m := "Paletted"
		switch cfg.ColorModel {
		case color.GrayModel:
			m = "Gray"
		case color.Gray16Model:
			m = "Gray16"
		case color.RGBAModel:
			m = "RGBA"
		case color.NRGBAModel:
			m = "NRGBA"
		case color.RGBA64Model:
			m = "RGBA64"
		case color.NRGBA64Model:
			m = "NRGBA64"
		}
		cfgs = fmt.Sprintf("ok %s %dx%d", m, cfg.Width, cfg.Height)
	}
	return cfgs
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
		if err != nil || (f[1] != "png" && f[1] != "pngcfg" && f[1] != "paeth") {
			fmt.Fprintf(os.Stderr, "png: bad line %q\n", sc.Text())
			os.Exit(2)
		}
		a := answer(b)
		switch f[1] {
		case "pngcfg":
			a = configAnswer(b)
		case "paeth":
			a = paethAnswer(b)
		}
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(a)))
	}
}
