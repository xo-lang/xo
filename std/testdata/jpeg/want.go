//go:build ignore

// Writes want.txt: Go's image/jpeg Decode and DecodeConfig of every .jpeg
// and .jpg in this directory, as std/jpeg_test.xo's corpus test compares them
// (task #1339). Each line: NAME<TAB>DECODE<TAB>CONFIG, in jx_describe and
// jx_config's form (internal/goref/jpeg describe): the model, size,
// subsampling, CRC-32 and length of each plane, and the CRC-32 of the
// image drawn onto an RGBA; or the error's kind and text. Run from the
// repository root:
//
//	go run std/testdata/jpeg/want.go
package main

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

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
		return "err format " + err.Error()
	case errors.As(err, &ue):
		return "err unsupported " + err.Error()
	case err == io.ErrUnexpectedEOF:
		return "err truncated"
	}
	return "err other " + err.Error()
}

var ratioNames = map[image.YCbCrSubsampleRatio]string{
	image.YCbCrSubsampleRatio444: "S444", image.YCbCrSubsampleRatio440: "S440", image.YCbCrSubsampleRatio422: "S422",
	image.YCbCrSubsampleRatio420: "S420", image.YCbCrSubsampleRatio411: "S411", image.YCbCrSubsampleRatio410: "S410",
}

func describe(data []byte) string {
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		return errKind(err)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rgba := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	rc := crc32.ChecksumIEEE(rgba.Pix)
	switch m := img.(type) {
	case *image.Gray:
		p := crop(m.Pix, m.Stride, w, h, 1)
		return fmt.Sprintf("ok Gray %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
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
		return fmt.Sprintf("ok YCbCr %dx%d %s y=%d/%d cb=%d cr=%d pix=0/0 rgba=%d", w, h, ratioNames[m.SubsampleRatio], crc32.ChecksumIEEE(yp), len(yp), crc32.ChecksumIEEE(cb), crc32.ChecksumIEEE(cr), rc)
	case *image.CMYK:
		p := crop(m.Pix, m.Stride, w, h, 4)
		return fmt.Sprintf("ok CMYK %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
	case *image.RGBA:
		p := crop(m.Pix, m.Stride, w, h, 4)
		return fmt.Sprintf("ok RGBA %dx%d S444 y=0/0 cb=0 cr=0 pix=%d/%d rgba=%d", w, h, crc32.ChecksumIEEE(p), len(p), rc)
	}
	panic(fmt.Sprintf("image type %T", img))
}

func config(data []byte) string {
	c, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return errKind(err)
	}
	m := "YCbCr"
	switch c.ColorModel {
	case color.GrayModel:
		m = "Gray"
	case color.CMYKModel:
		m = "CMYK"
	case color.RGBAModel:
		m = "RGBA"
	}
	return fmt.Sprintf("ok %s %dx%d", m, c.Width, c.Height)
}

func main() {
	dir := "std/testdata/jpeg"
	// *.jpeg: Go's image/testdata; *.jpg: inputs from Go's
	// image/jpeg tests (not seeds of the property test)
	var names []string
	for _, pat := range []string{"*.jpeg", "*.jpg"} {
		m, err := filepath.Glob(filepath.Join(dir, pat))
		if err != nil {
			panic(err)
		}
		names = append(names, m...)
	}
	sort.Strings(names)
	var b strings.Builder
	fmt.Fprintf(&b, "# go run std/testdata/jpeg/want.go (Go's image/jpeg, %s)\n", "go1.26.11")
	for _, p := range names {
		data, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\n", filepath.Base(p), describe(data), config(data))
	}
	if err := os.WriteFile(filepath.Join(dir, "want.txt"), []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
}
