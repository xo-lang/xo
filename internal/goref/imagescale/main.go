// Command imagescale is std/image's scaling reference program (decision
// 0764 item 7): golang.org/x/image v0.46.0's draw package, std/image's
// reference for Image.scale. It is its own module so the repository's
// go.mod has no third-party requirement. Each `ID scale HEX` line in, the
// answer out as `ID ANSWER`, the answer the hex of its text. The input is
// `K DST SRC dx0 dy0 dx1 dy1 sx0 sy0 sx1 sy1 op`: K 0 NearestNeighbor,
// 1 BiLinear, 2 CatmullRom, 3 ApproxBiLinear; an image `MODEL/W/H/PIX/PALETTE`
// as internal/goref/image reads it (no YCbCr); op 0 Over, 1 Src. The
// answer is the destination's pix after Scale, in hex.
//
// It replaces the removed scripts/stdcorpus/imagescaleoracle.
package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"os"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
)

func bad(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "imagescale: "+f+"\n", a...)
	os.Exit(2)
}

func num(s string) int {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		bad("number %q", s)
	}
	return int(v)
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

// mk is the image a field names and its Pix.
func mk(s string) (xdraw.Image, []byte) {
	f := strings.Split(s, "/")
	if len(f) != 5 {
		bad("image %q", s)
	}
	rc := image.Rect(0, 0, num(f[1]), num(f[2]))
	var img xdraw.Image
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
	b := unhex(f[3])
	if len(b) != len(px) {
		bad("pix of %d bytes for %d", len(b), len(px))
	}
	copy(px, b)
	return img, px
}

func answer(kind string, f []string) string {
	if kind != "scale" || len(f) != 12 {
		bad("%s with %d fields", kind, len(f))
	}
	ks := []xdraw.Scaler{xdraw.NearestNeighbor, xdraw.BiLinear, xdraw.CatmullRom, xdraw.ApproxBiLinear}
	dst, px := mk(f[1])
	src, _ := mk(f[2])
	// the rectangles as given, not image.Rect's (which swaps inverted
	// corners): std/image's Rect is empty when inverted
	dr := image.Rectangle{image.Pt(num(f[3]), num(f[4])), image.Pt(num(f[5]), num(f[6]))}
	sr := image.Rectangle{image.Pt(num(f[7]), num(f[8])), image.Pt(num(f[9]), num(f[10]))}
	op := xdraw.Over
	if f[11] == "1" {
		op = xdraw.Src
	}
	k := num(f[0])
	// x/image's kernel scalers panic (newDistrib) on a negative width or
	// height; std/image's scale leaves the destination unchanged there
	if k != 0 && (dr.Dx() < 0 || dr.Dy() < 0 || sr.Dx() < 0 || sr.Dy() < 0) {
		return hex.EncodeToString(px)
	}
	ks[k].Scale(dst, dr, src, sr, op, nil)
	return hex.EncodeToString(px)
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
