package main

import (
	"bufio"
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/andybalholm/brotli"
)

func openFile(p string) (io.Reader, error) { return os.Open(p) }
func stdout() io.Writer                    { return os.Stdout }

// verify: Go decodes what Xo encoded. Brotli streams must give the input
// back; PNG and GIF must decode to the pixels Go's own encoding decodes
// to; a JPEG must decode, to the same size and model, and within a mean
// difference of 1 of Go's own encoding's pixels (bytes are compared by
// the answers already).
func verify(w string) {
	f, err := os.Open(filepath.Join(w, "cases.txt"))
	die(err)
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 1<<20)
	checked := 0
	bad := func(id string, format string, a ...any) {
		fmt.Printf("%s BAD %s\n", id, fmt.Sprintf(format, a...))
	}
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		id, kind := fs[0], fs[1]
		switch kind {
		case "benc", "bstream", "pngenc", "jpegenc", "gifenc", "gifall":
		default:
			continue
		}
		xo, err := os.ReadFile(filepath.Join(w, "out", id))
		if err != nil {
			continue // Xo gave an error or died: the answers say so
		}
		checked++
		goenc, _ := os.ReadFile(filepath.Join(w, "d", "goenc-"+id))
		switch kind {
		case "benc", "bstream":
			in, err := os.ReadFile(fs[2])
			die(err)
			out, err := io.ReadAll(brotli.NewReader(bytes.NewReader(xo)))
			if err != nil {
				bad(id, "andybalholm: %v", err)
			} else if !bytes.Equal(out, in) {
				bad(id, "decodes to %d bytes, not the %d written", len(out), len(in))
			}
		case "pngenc":
			a, err := png.Decode(bytes.NewReader(xo))
			if err != nil {
				bad(id, "png.Decode: %v", err)
				continue
			}
			b, err := png.Decode(bytes.NewReader(goenc))
			die(err)
			if x, y := pixText(a), pixText(b); x != y {
				bad(id, "decodes to %s, Go's own encoding to %s", x, y)
			}
		case "jpegenc":
			a, err := jpeg.Decode(bytes.NewReader(xo))
			if err != nil {
				bad(id, "jpeg.Decode: %v", err)
				continue
			}
			b, err := jpeg.Decode(bytes.NewReader(goenc))
			die(err)
			if a.Bounds() != b.Bounds() || a.ColorModel() != b.ColorModel() {
				bad(id, "decodes to %v %T, Go's own encoding to %v %T", a.Bounds(), a, b.Bounds(), b)
			} else if d := meanDiff(a, b); d > 1 {
				bad(id, "mean difference %.2f from Go's own encoding", d)
			}
		case "gifenc", "gifall":
			a, err := gif.DecodeAll(bytes.NewReader(xo))
			if err != nil {
				bad(id, "gif.DecodeAll: %v", err)
				continue
			}
			b, err := gif.DecodeAll(bytes.NewReader(goenc))
			die(err)
			if x, y := gifText(a), gifText(b); x != y {
				bad(id, "decodes to %.200s, Go's own encoding to %.200s", x, y)
			}
		}
	}
	fmt.Printf("verified %d\n", checked)
}

func pixText(m image.Image) string {
	name, pix, pal := pixOf(m)
	return fmt.Sprintf("%s %v %s %s", name, m.Bounds(), sh(pix), palHash(pal))
}

func gifText(g *gif.GIF) string {
	var s []string
	for i, m := range g.Image {
		s = append(s, frameText(m), fmt.Sprint(g.Delay[i]))
	}
	return fmt.Sprintf("%d %v %d %v %s", g.LoopCount, g.Disposal, g.BackgroundIndex, g.Config.Width, strings.Join(s, " "))
}

func meanDiff(a, b image.Image) float64 {
	r := a.Bounds()
	x := image.NewRGBA(r)
	y := image.NewRGBA(r)
	draw.Draw(x, r, a, r.Min, draw.Src)
	draw.Draw(y, r, b, r.Min, draw.Src)
	sum := 0
	for i := range x.Pix {
		sum += abs(int(x.Pix[i]) - int(y.Pix[i]))
	}
	if len(x.Pix) == 0 {
		return 0
	}
	return float64(sum) / float64(len(x.Pix))
}
