package main

import (
	"sort"
	"strings"
	"testing"
)

// TestRemovedImageBridges covers the `// xo:removed 0.59` tombstones of
// the image bridges that 0.58 deprecated (decision 0578 step 6, task
// #1101, ADR 0775) and 0.59 removed (task #1234): png.image,
// jpeg.Subsample, image.from_png, Image.to_png, image.from_jpeg and
// Image.to_jpeg. Each use is an error whose note says it was removed in
// 0.59 and what to write; std/image's own names still check.
func TestRemovedImageBridges(t *testing.T) {
	app := `use std/image
use std/jpeg
use std/png

fn sub(j: jpeg.Subsample) -> Int { 1 }
fn a() -> image.Image { png.image(1, 1, image.Model.Gray) }
fn b(e: image.Image) -> image.Image { image.from_png(e) }
fn c(e: image.Image) -> image.Image? { e.to_png() }
fn d(e: image.Image) -> image.Image { image.from_jpeg(e) }
fn f(e: image.Image) -> image.Image? { e.to_jpeg() }
fn g() -> image.Image { image.blank(1, 1, image.Model.Gray) }

fn main(os: Os) {
  os.stdio.println("${g().width} ${image.Subsample.S444}")
}
`
	ds := depCheck(t, map[string]string{
		"xo.mod":      "module example.com/img\n\nxo 0.59\n",
		"app/main.xo": app,
	}, "app")
	notes := map[int]string{}
	var lines []int
	for _, d := range ds {
		if d.Code == "XO0925" {
			t.Errorf("line %d: XO0925 on a removed name", d.Span.Line)
		}
		for _, n := range d.Notes {
			if strings.Contains(n.Message, "was removed in 0.59") {
				lines = append(lines, d.Span.Line)
				notes[d.Span.Line] = n.Message
			}
		}
	}
	sort.Ints(lines)
	// line 5: jpeg.Subsample; 6: png.image; 7: from_png; 8: to_png;
	// 9: from_jpeg; 10: to_jpeg. Line 11 (image.blank) and main's
	// image.Subsample are the replacements.
	want := []int{5, 6, 7, 8, 9, 10}
	if len(lines) != len(want) {
		t.Fatalf("removal notes at lines %v, want %v (all: %+v)", lines, want, ds)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("removal notes at lines %v, want %v (all: %+v)", lines, want, ds)
		}
	}
	for line, w := range map[int]string{5: "write `image.Subsample`", 6: "write `image.blank`", 7: "drop the call", 8: "pass the image itself"} {
		if !strings.Contains(notes[line], w) {
			t.Errorf("line %d note %q, want it to contain %q", line, notes[line], w)
		}
	}
}
