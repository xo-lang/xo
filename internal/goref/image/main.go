// Command image is std/image's reference program (decision 0764 item 7):
// each `ID KIND HEX` line in, Go's image, image/color and image/draw
// answer out as `ID ANSWER`, the answer the hex of its text. The input is
// space separated fields; an image is one field,
// `MODEL/W/H/PIX/PALETTE` (PIX hex, PALETTE 0xRRGGBBAA values in decimal
// joined by commas) or `YCbCr/W/H/RATIO/Y/CB/CR` (RATIO S444 to S410),
// its bounds (0, 0) to (W, H). A color is `r g b a`, 16 bit and
// premultiplied. KIND is
//
//   - color: Go's Gray, Gray16 and NRGBA models of the color, then its
//     Alpha, Alpha16, RGBA, NRGBA64, CMYK, YCbCr and NYCbCrA models;
//   - types: `a b c d e f g h`, the RGBA() of Gray{a}, Gray16{e},
//     Alpha{a}, Alpha16{e}, RGBA{a b c d}, RGBA64{e f g h}, NRGBA64{e f g h},
//     CMYK{a b c d}, YCbCr{a b c} and NYCbCrA{a b c d};
//   - chan: `a b c d v`, RGBToYCbCr(a b c), YCbCrToRGB(a b c),
//     RGBToCMYK(a b c), CMYKToRGB(a b c d) and NRGBA(v).RGBA();
//   - palette: `PALETTE COLOR` (`-` for none), Palette.Index (0 for none)
//     and Convert's RGBA() or `nil`;
//   - convert: `MODEL COLOR`, the image model's Convert (Paletted's palette
//     is draw_pal);
//   - at: `IMAGE`, At over the bounds and a pixel around them;
//   - set: `IMAGE` and `x y COLOR` sets, the pix after;
//   - sub: `IMAGE x0 y0 x1 y1`, SubImage's size, corner, stride and pix
//     (not for YCbCr) and At over its bounds and a pixel around them;
//   - conv: `IMAGE`, its pixels through RGBAModel and NRGBAModel;
//   - draw: `DST SRC rect sp op` (op 0 Over, 1 Src), draw.Draw's pix after;
//   - mask: `DST SRC MASK rect sp mp op`, draw.DrawMask's pix after;
//   - fill: `DST COLOR rect op`, draw.Draw from a Uniform;
//   - fs: `W H SRC rect sp`, draw.FloydSteinberg onto a W by H Paletted
//     image of palette.WebSafe;
//   - named: palette.WebSafe and palette.Plan9.
//
// It replaces the removed scripts/stdcorpus/image.go's generator.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/color/palette"
	"image/draw"
	"os"
	"strconv"
	"strings"
)

var drawPal = color.Palette{color.NRGBA{10, 20, 30, 255}, color.NRGBA{200, 100, 50, 128}, color.NRGBA{0, 0, 0, 0}, color.NRGBA{255, 255, 255, 255}}

func num(s string) int {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		bad("number %q", s)
	}
	return int(v)
}

func bad(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "image: "+f+"\n", a...)
	os.Exit(2)
}

func unhex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		bad("hex %q", s)
	}
	return b
}

func pal(s string) color.Palette {
	var p color.Palette
	if s == "" || s == "-" {
		return p
	}
	for _, f := range strings.Split(s, ",") {
		v := num(f)
		p = append(p, color.NRGBA{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)})
	}
	return p
}

func ratio(s string) image.YCbCrSubsampleRatio {
	switch s {
	case "S444":
		return image.YCbCrSubsampleRatio444
	case "S422":
		return image.YCbCrSubsampleRatio422
	case "S420":
		return image.YCbCrSubsampleRatio420
	case "S440":
		return image.YCbCrSubsampleRatio440
	case "S411":
		return image.YCbCrSubsampleRatio411
	case "S410":
		return image.YCbCrSubsampleRatio410
	}
	bad("ratio %q", s)
	return 0
}

// mk is the image a field names.
func mk(s string) image.Image {
	f := strings.Split(s, "/")
	if len(f) < 4 {
		bad("image %q", s)
	}
	rc := image.Rect(0, 0, num(f[1]), num(f[2]))
	if f[0] == "YCbCr" {
		if len(f) != 7 {
			bad("image %q", s)
		}
		v := image.NewYCbCr(rc, ratio(f[3]))
		fillPix(v.Y, f[4])
		fillPix(v.Cb, f[5])
		fillPix(v.Cr, f[6])
		return v
	}
	if len(f) != 5 {
		bad("image %q", s)
	}
	var img image.Image
	var px []byte
	switch f[0] {
	case "Gray":
		v := image.NewGray(rc)
		img, px = v, v.Pix
	case "Gray16":
		v := image.NewGray16(rc)
		img, px = v, v.Pix
	case "NRGBA":
		v := image.NewNRGBA(rc)
		img, px = v, v.Pix
	case "NRGBA64":
		v := image.NewNRGBA64(rc)
		img, px = v, v.Pix
	case "CMYK":
		v := image.NewCMYK(rc)
		img, px = v, v.Pix
	case "RGBA":
		v := image.NewRGBA(rc)
		img, px = v, v.Pix
	case "RGBA64":
		v := image.NewRGBA64(rc)
		img, px = v, v.Pix
	case "Paletted":
		v := image.NewPaletted(rc, pal(f[4]))
		img, px = v, v.Pix
	default:
		bad("model %q", f[0])
	}
	fillPix(px, f[3])
	return img
}

func fillPix(px []byte, h string) {
	b := unhex(h)
	if len(b) != len(px) {
		bad("pix of %d bytes for %d", len(b), len(px))
	}
	copy(px, b)
}

// pixOf is an image's Pix and Stride.
func pixOf(img image.Image) ([]byte, int) {
	switch v := img.(type) {
	case *image.Gray:
		return v.Pix, v.Stride
	case *image.Gray16:
		return v.Pix, v.Stride
	case *image.NRGBA:
		return v.Pix, v.Stride
	case *image.NRGBA64:
		return v.Pix, v.Stride
	case *image.CMYK:
		return v.Pix, v.Stride
	case *image.RGBA:
		return v.Pix, v.Stride
	case *image.RGBA64:
		return v.Pix, v.Stride
	case *image.Paletted:
		return v.Pix, v.Stride
	}
	return nil, 0
}

func rgba(c color.Color) string {
	if c == nil {
		return "nil"
	}
	r, g, b, a := c.RGBA()
	return fmt.Sprintf("%d %d %d %d", r, g, b, a)
}

func col(f []string) color.RGBA64 {
	return color.RGBA64{uint16(num(f[0])), uint16(num(f[1])), uint16(num(f[2])), uint16(num(f[3]))}
}

// rect is the rectangle of four fields as given, not image.Rect's
// (which swaps inverted corners): std/image's Rect is empty when inverted.
func rect(f []string) image.Rectangle {
	return image.Rectangle{image.Pt(num(f[0]), num(f[1])), image.Pt(num(f[2]), num(f[3]))}
}

func op(s string) draw.Op {
	if s == "1" {
		return draw.Src
	}
	return draw.Over
}

// probes is At over b and a pixel around it, `r g b a` joined by commas.
func probes(img image.Image, b image.Rectangle) string {
	var ps []string
	for y := b.Min.Y - 1; y <= b.Max.Y; y++ {
		for x := b.Min.X - 1; x <= b.Max.X; x++ {
			ps = append(ps, rgba(img.At(x, y)))
		}
	}
	return strings.Join(ps, ",")
}

func palText(p color.Palette) string {
	var s []string
	for _, c := range p {
		n := c.(color.RGBA)
		s = append(s, fmt.Sprint(int(n.R)<<24|int(n.G)<<16|int(n.B)<<8|int(n.A)))
	}
	return strings.Join(s, ",")
}

func answer(kind string, f []string) string {
	need := func(n int) {
		if len(f) < n {
			bad("%s: %d fields, want %d", kind, len(f), n)
		}
	}
	switch kind {
	case "color":
		need(4)
		c := col(f)
		g := color.GrayModel.Convert(c).(color.Gray).Y
		g16 := color.Gray16Model.Convert(c).(color.Gray16).Y
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		al := color.AlphaModel.Convert(c).(color.Alpha)
		al16 := color.Alpha16Model.Convert(c).(color.Alpha16)
		rg := color.RGBAModel.Convert(c).(color.RGBA)
		n64 := color.NRGBA64Model.Convert(c).(color.NRGBA64)
		cm := color.CMYKModel.Convert(c).(color.CMYK)
		yc := color.YCbCrModel.Convert(c).(color.YCbCr)
		ny := color.NYCbCrAModel.Convert(c).(color.NYCbCrA)
		return fmt.Sprintf("%d %d %d | %d %d | %d %d %d %d | %d %d %d %d | %d %d %d %d | %d %d %d | %d %d %d %d",
			g, g16, int(n.R)<<24|int(n.G)<<16|int(n.B)<<8|int(n.A), al.A, al16.A, rg.R, rg.G, rg.B, rg.A,
			n64.R, n64.G, n64.B, n64.A, cm.C, cm.M, cm.Y, cm.K, yc.Y, yc.Cb, yc.Cr, ny.Y, ny.Cb, ny.Cr, ny.A)
	case "types":
		need(8)
		var v [8]int
		for i := range v {
			v[i] = num(f[i])
		}
		a, b, c, d := uint8(v[0]), uint8(v[1]), uint8(v[2]), uint8(v[3])
		e, ff, g, h := uint16(v[4]), uint16(v[5]), uint16(v[6]), uint16(v[7])
		return strings.Join([]string{
			rgba(color.Gray{a}), rgba(color.Gray16{e}), rgba(color.Alpha{a}), rgba(color.Alpha16{e}),
			rgba(color.RGBA{a, b, c, d}), rgba(color.RGBA64{e, ff, g, h}), rgba(color.NRGBA64{e, ff, g, h}),
			rgba(color.CMYK{a, b, c, d}), rgba(color.YCbCr{a, b, c}), rgba(color.NYCbCrA{YCbCr: color.YCbCr{a, b, c}, A: d}),
		}, ";")
	case "chan":
		need(5)
		a, b, c, d := uint8(num(f[0])), uint8(num(f[1])), uint8(num(f[2])), uint8(num(f[3]))
		v := uint32(num(f[4]))
		y, cb, cr := color.RGBToYCbCr(a, b, c)
		r1, g1, b1 := color.YCbCrToRGB(a, b, c)
		cc, cm, cy, ck := color.RGBToCMYK(a, b, c)
		r2, g2, b2 := color.CMYKToRGB(a, b, c, d)
		return fmt.Sprintf("%d %d %d ; %d %d %d ; %d %d %d %d ; %d %d %d ; %s", y, cb, cr, r1, g1, b1, cc, cm, cy, ck, r2, g2, b2,
			rgba(color.NRGBA{uint8(v >> 24), uint8(v >> 16), uint8(v >> 8), uint8(v)}))
	case "palette":
		need(5)
		p := pal(f[0])
		c := col(f[1:])
		idx := 0
		if len(p) > 0 {
			idx = p.Index(c)
		}
		return fmt.Sprintf("%d %s", idx, rgba(p.Convert(c)))
	case "convert":
		need(5)
		var m color.Model
		switch f[0] {
		case "Gray":
			m = color.GrayModel
		case "Gray16":
			m = color.Gray16Model
		case "Paletted":
			m = drawPal
		case "RGBA":
			m = color.RGBAModel
		case "NRGBA":
			m = color.NRGBAModel
		case "RGBA64":
			m = color.RGBA64Model
		case "NRGBA64":
			m = color.NRGBA64Model
		case "CMYK":
			m = color.CMYKModel
		case "YCbCr":
			m = color.YCbCrModel
		default:
			bad("model %q", f[0])
		}
		return rgba(m.Convert(col(f[1:])))
	case "at":
		need(1)
		img := mk(f[0])
		return probes(img, img.Bounds())
	case "set":
		need(1)
		img := mk(f[0]).(draw.Image)
		for k := 1; k+6 <= len(f); k += 6 {
			img.Set(num(f[k]), num(f[k+1]), col(f[k+2:]))
		}
		px, _ := pixOf(img)
		return hex.EncodeToString(px)
	case "sub":
		need(5)
		img := mk(f[0])
		sub := img.(interface {
			SubImage(image.Rectangle) image.Image
		}).SubImage(rect(f[1:]))
		b := sub.Bounds()
		if b.Empty() {
			return fmt.Sprintf("%d %d", b.Dx(), b.Dy())
		}
		if _, ok := sub.(*image.YCbCr); ok {
			return fmt.Sprintf("%d %d %d %d ; %s", b.Dx(), b.Dy(), b.Min.X, b.Min.Y, probes(sub, b))
		}
		px, stride := pixOf(sub)
		return fmt.Sprintf("%d %d %d %d %d %x ; %s", b.Dx(), b.Dy(), b.Min.X, b.Min.Y, stride, px, probes(sub, b))
	case "conv":
		need(1)
		img := mk(f[0])
		b := img.Bounds()
		var rg, ng []byte
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c1 := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				rg = append(rg, c1.R, c1.G, c1.B, c1.A)
				c2 := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
				ng = append(ng, c2.R, c2.G, c2.B, c2.A)
			}
		}
		return fmt.Sprintf("%x %x", rg, ng)
	case "draw":
		need(9)
		dst := mk(f[0]).(draw.Image)
		draw.Draw(dst, rect(f[2:]), mk(f[1]), image.Pt(num(f[6]), num(f[7])), op(f[8]))
		px, _ := pixOf(dst)
		return hex.EncodeToString(px)
	case "mask":
		need(12)
		dst := mk(f[0]).(draw.Image)
		draw.DrawMask(dst, rect(f[3:]), mk(f[1]), image.Pt(num(f[7]), num(f[8])), mk(f[2]), image.Pt(num(f[9]), num(f[10])), op(f[11]))
		px, _ := pixOf(dst)
		return hex.EncodeToString(px)
	case "fill":
		need(10)
		dst := mk(f[0]).(draw.Image)
		draw.Draw(dst, rect(f[5:]), image.NewUniform(col(f[1:])), image.Point{}, op(f[9]))
		px, _ := pixOf(dst)
		return hex.EncodeToString(px)
	case "fs":
		need(9)
		pd := image.NewPaletted(image.Rect(0, 0, num(f[0]), num(f[1])), palette.WebSafe)
		draw.FloydSteinberg.Draw(pd, rect(f[3:]), mk(f[2]), image.Pt(num(f[7]), num(f[8])))
		return hex.EncodeToString(pd.Pix)
	case "named":
		return palText(palette.WebSafe) + " ; " + palText(palette.Plan9)
	}
	bad("unknown kind %q", kind)
	return ""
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
		fmt.Fprintf(w, "%s %s\n", f[0], hex.EncodeToString([]byte(answer(f[1], strings.Fields(string(unhex(h)))))))
	}
}
