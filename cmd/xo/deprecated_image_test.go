package main

import (
	"sort"
	"testing"
)

// TestDeprecatedImageBridges covers the `// xo:deprecated 0.58` markers
// left when std/png and std/jpeg moved to std/image's Image and Model
// (decision 0578 step 6, task #1101, ADR 0775): png.image,
// image.from_png, Image.to_png, image.from_jpeg, Image.to_jpeg and the
// jpeg.Subsample alias are compatibility shims that 0.59 removes. Each
// use is XO0925; std/image's own names and a line under
// `// xo:allow XO0925` are not.
func TestDeprecatedImageBridges(t *testing.T) {
	src := `use std/image
use std/jpeg
use std/png

fn sub(j: jpeg.Subsample) -> Int { if j == image.Subsample.S444 { 1 } else { 0 } }

fn main(os: Os) {
  let p = png.image(1, 1, image.Model.Gray)
  let a = image.from_png(p)
  let b = a.to_png() ?? a
  let c = image.from_jpeg(b)
  let d = c.to_jpeg() ?? c
  let e = image.blank(1, 1, image.Model.Gray)
  // xo:allow XO0925 migrated in the next minor
  let f = image.from_png(e)
  os.stdio.println("${sub(image.Subsample.S444)} ${d.width} ${f.width}")
}
`
	got := vetCodes(t, src)
	g := append([]int(nil), got["XO0925"]...)
	sort.Ints(g)
	// line 5: jpeg.Subsample; 8: png.image; 9: image.from_png; 10: to_png;
	// 11: image.from_jpeg; 12: to_jpeg. Line 13 (image.blank) is the
	// replacement; the allow on line 14 covers line 15.
	want := []int{5, 8, 9, 10, 11, 12}
	if len(g) != len(want) {
		t.Fatalf("XO0925 at lines %v, want %v (all: %v)", g, want, got)
	}
	for i := range want {
		if g[i] != want[i] {
			t.Fatalf("XO0925 at lines %v, want %v (all: %v)", g, want, got)
		}
	}
}
