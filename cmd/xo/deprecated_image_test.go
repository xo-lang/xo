package main

import (
	"sort"
	"testing"
)

// TestDeprecatedImageTypes covers the `// xo:deprecated 0.57` markers of
// std/png and std/jpeg (decision 0775, task #1106; a SINCE one minor past
// std/VERSION is allowed in std) and their XO0925 (decision 0578 step 6,
// task #1101, first written as vet's XO0924): png.Image, png.Model, jpeg.Image and jpeg.Model are deprecated
// one minor before png and jpeg switch to std/image's Image and Model
// (decision 0567). Each place a program writes one is reported, in a type,
// a literal, a variant and a pattern; std/image's own types, the
// conversions, and a line under `// xo:allow XO0925` are not.
func TestDeprecatedImageTypes(t *testing.T) {
	src := `use std/image
use std/jpeg
use std/png

fn pngs(p: png.Image) -> Int {
  let q = png.Image{width: 1, height: 1, model: png.Model.Gray, pix: b"\x00"}
  match p.model {
    png.Model.Gray => 1
    _ => q.width
  }
}

fn jpegs(j: jpeg.Image) -> jpeg.Model { j.model }

fn shared(im: image.Image) -> Int {
  if im.model == image.Model.Gray { 1 } else { 0 }
}

fn kept(j: jpeg.Image) -> Int {
  // xo:allow XO0925 migrated in the next minor
  let m: jpeg.Model = j.model
  if m == jpeg.Model.Gray { 1 } else { 0 }
}

fn main(os: Os) {
  let p = png.Image{width: 1, height: 1, model: png.Model.Gray, pix: b"\x00"}
  os.stdio.println("${pngs(p)} ${shared(image.from_png(p))}")
}
`
	got := vetCodes(t, src)
	g := append([]int(nil), got["XO0925"]...)
	sort.Ints(g)
	// line 5: png.Image; 6: png.Image, png.Model; 8: png.Model; 13:
	// jpeg.Image, jpeg.Model; 19: jpeg.Image; 22: jpeg.Model; 26:
	// png.Image, png.Model. The allow on line 20 covers line 21 (its own
	// line and the next). Line 8, a variant pattern, is found since the
	// checker records a pattern's enum name (it recorded none before)
	want := []int{5, 6, 6, 8, 13, 13, 19, 22, 26, 26}
	if len(g) != len(want) {
		t.Fatalf("XO0925 at lines %v, want %v (all: %v)", g, want, got)
	}
	for i := range want {
		if g[i] != want[i] {
			t.Fatalf("XO0925 at lines %v, want %v (all: %v)", g, want, got)
		}
	}
	for code, lines := range got {
		if code != "XO0925" && code[:4] == "XO09" {
			t.Logf("other vet findings %s at %v", code, lines)
		}
	}
}
