package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// charsetHeapBudget is the most heap, in MB, the front end of a program
// importing std/charset may hold at the end of check.dirs over the same
// program importing std/base64 (task #1521). ca6a406da5 wrote the
// multibyte codecs' tables as about 140,000 (Int, Int) tuples, which the
// parser held as expressions: a program importing std/asn1 (which imports
// std/charset) held 454 MB at check.dirs against 75 MB for one importing
// std/base64. As Bytes literals the difference is 8 MB (71 against 63
// on the Mac, 2026-12-05), and 176 MB with the tuples at e6fca28407
// (smaller expressions since task #1509).
const charsetHeapBudget = 40

// TestCharsetParseHeap guards std/charset's cost to every program that
// imports it (task #1521): heap_mb of check.dirs in --phase-times for a
// program importing std/charset, less that of one importing std/base64,
// is at most charsetHeapBudget.
func TestCharsetParseHeap(t *testing.T) {
	if testing.Short() {
		t.Skip("builds two programs")
	}
	heap := func(mod, use string) int {
		tmp := t.TempDir()
		setenv(t, "XO_BUILD_DIR", filepath.Join(tmp, "build"))
		setenv(t, "XO_BIN_CACHE", "off")
		setenv(t, "XO_BACKEND_CACHE", "off")
		setenv(t, "XO_WHOLE_BUILD", "off")
		dir := filepath.Join(tmp, "prog")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, text := range map[string]string{
			"xo.mod":  "module charsetheap\n",
			"main.xo": "use std/" + mod + "\n\nfn main(os: Os) {\n  os.stdio.println(\"${" + use + "}\")\n}\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		chdir(t, dir)
		var so, se bytes.Buffer
		if code := run(t, []string{"build", "--phase-times", "-o", filepath.Join(tmp, "prog.bin"), "."}, &so, &se); code != 0 {
			t.Fatalf("build importing std/%s: exit %d\n%s%s", mod, code, so.String(), se.String())
		}
		m := regexp.MustCompile(`(?m)^phase check\.dirs \S+ ms heap_mb=([0-9]+) `).FindStringSubmatch(se.String())
		if m == nil {
			t.Fatalf("build importing std/%s: no check.dirs phase line\n%s", mod, se.String())
		}
		mb, _ := strconv.Atoi(m[1])
		return mb
	}
	base := heap("base64", "base64.encode(b\"x\")")
	cs := heap("charset", "charset.lookup(\"utf-8\") != None")
	t.Logf("check.dirs heap: %d MB importing std/base64, %d MB importing std/charset", base, cs)
	if cs-base > charsetHeapBudget {
		t.Errorf("importing std/charset holds %d MB more at check.dirs than importing std/base64, over the budget of %d MB (task #1521: its tables as tuples held about 380 MB)", cs-base, charsetHeapBudget)
	}
}
