//go:build ignore

// Writes want.txt: Go's image/png Decode of every .png under this
// directory, as std/png_test.xo's corpus test compares it (task #1339).
// Each line: PATH<TAB>MODEL WxH CRC32(pix) NPAL[,0xRRGGBBAA...] or
// PATH<TAB>err TEXT. Run from the repository root:
//
//	go run std/testdata/png/want.go
package main

import (
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func model(im image.Image) (string, []byte) {
	switch m := im.(type) {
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
	return fmt.Sprintf("%T", im), nil
}

func decoded(data []byte) string {
	im, err := png.Decode(strings.NewReader(string(data)))
	if err != nil {
		return "err " + err.Error()
	}
	name, pix := model(im)
	var b strings.Builder
	var pal []color.Color
	if p, ok := im.(*image.Paletted); ok {
		pal = p.Palette
	}
	for _, c := range pal {
		n := color.NRGBAModel.Convert(c).(color.NRGBA)
		fmt.Fprintf(&b, ",%d", uint32(n.R)<<24|uint32(n.G)<<16|uint32(n.B)<<8|uint32(n.A))
	}
	r := im.Bounds()
	return fmt.Sprintf("%s %dx%d %d %d%s", name, r.Dx(), r.Dy(), crc32.ChecksumIEEE(pix), len(pal), b.String())
}

func main() {
	dir := "std/testdata/png"
	var paths []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".png") {
			paths = append(paths, strings.TrimPrefix(p, dir+"/"))
		}
		return err
	})
	sort.Strings(paths)
	var b strings.Builder
	fmt.Fprintf(&b, "# go run std/testdata/png/want.go (Go's image/png, %s)\n", "go1.26.11")
	for _, p := range paths {
		data, err := os.ReadFile(filepath.Join(dir, p))
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(&b, "%s\t%s\n", p, decoded(data))
	}
	if err := os.WriteFile(filepath.Join(dir, "want.txt"), []byte(b.String()), 0o644); err != nil {
		panic(err)
	}
}
