package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFlagsAfterArgs: check, parse, vet, build and test take their
// flags after the directory as well as before it, as xo query and the
// agent lookups do (task #2299: `xo build . -o X` failed "stat -o" and
// `xo check . --json` "stat --json", reading the flags as directories);
// a lone -- still ends the flags, and `xo run`'s arguments after its
// directory stay the program's.
func TestFlagsAfterArgs(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"main.xo":      "fn main(os: Os) ! {\n  os.stdio.println(\"hi ${os.env.args().join(\" \")}\")\n}\n",
		"main_test.xo": "test \"one\" {\n  expect(1 + 1) == 2\n}\n",
	})
	isJSON := func(s string) bool {
		var v any
		return json.Unmarshal([]byte(strings.TrimSpace(s)), &v) == nil || json.Unmarshal([]byte(strings.SplitN(strings.TrimSpace(s), "\n", 2)[0]), &v) == nil
	}
	for _, cmd := range []string{"check", "parse", "vet"} {
		var out, errOut bytes.Buffer
		if code := run(t, []string{cmd, dir, "--json"}, &out, &errOut); code != 0 || !isJSON(out.String()) {
			t.Errorf("xo %s DIR --json: exit %d, want 0 and JSON:\n%s%s", cmd, code, out.String(), errOut.String())
		}
	}
	// a lone -- ends the flags: --json after it is a directory
	var out, errOut bytes.Buffer
	if code := run(t, []string{"check", dir, "--", "--json"}, &out, &errOut); code == 0 {
		t.Errorf("xo check DIR -- --json: exit 0, want --json read as a directory after --:\n%s%s", out.String(), errOut.String())
	}
	bin := filepath.Join(t.TempDir(), "prog")
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"build", dir, "-o", bin}, &out, &errOut); code != 0 {
		t.Errorf("xo build DIR -o BIN: exit %d:\n%s%s", code, out.String(), errOut.String())
	} else if _, err := os.Stat(bin); err != nil {
		t.Errorf("xo build DIR -o BIN wrote no BIN: %v", err)
	}
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"test", dir, "--run=one", "-v"}, &out, &errOut); code != 0 || !strings.Contains(out.String()+errOut.String(), "one") {
		t.Errorf("xo test DIR --run=one -v: exit %d:\n%s%s", code, out.String(), errOut.String())
	}
	// xo run: what follows the directory is the program's
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"run", dir, "-o", "x"}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "hi -o x") {
		t.Errorf("xo run DIR -o x: exit %d, want the program to get -o x:\n%s%s", code, out.String(), errOut.String())
	}
}

// TestDevHelp: `xo dev -h` prints dev's usage and exits 0 (task #2299:
// it was an unknown command "-h", while `xo dev X -h` worked).
func TestDevHelp(t *testing.T) {
	t.Parallel()
	for _, h := range []string{"-h", "--help", "help"} {
		var out, errOut bytes.Buffer
		if code := run(t, []string{"dev", h}, &out, &errOut); code != 0 || !strings.Contains(out.String(), "goldens") || strings.Contains(out.String()+errOut.String(), "unknown command") {
			t.Errorf("xo dev %s: exit %d:\n%s%s", h, code, out.String(), errOut.String())
		}
	}
}
