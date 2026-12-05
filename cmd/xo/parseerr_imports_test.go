package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

// TestParseErrorNoUnusedImport (task #1503): in a file whose parse reported
// an error, an import is not "never used" (XO0110): the use may be in the
// part the parse lost. `xo build` printed XO0110 for std/json ahead of the
// real XO0169 (a `,` between match arms inside a lambda argument), while
// `xo check` printed the XO0169 alone; both must print only the XO0169.
func TestParseErrorNoUnusedImport(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"xo.mod": "module ex\n",
		"main.xo": "use std/json\n\n" +
			"fn apply(x: Int, f: fn(Int) -> Bool = fn(n: Int) -> Bool { true }) -> Bool {\n  f(x)\n}\n\n" +
			"fn main(os: Os) ! {\n" +
			"  let b = apply(1, f: fn(n: Int) -> Bool { match n { 1 => true, _ => false } })\n" +
			"  os.stdio.println(json.encode(b).to_str_lossy())\n}\n",
	})
	for _, args := range [][]string{{"build", "-o", filepath.Join(dir, "prog"), dir}, {"check", dir}} {
		var out, errOut bytes.Buffer
		code := run(t, args, &out, &errOut)
		all := out.String() + errOut.String()
		if code == 0 {
			t.Errorf("xo %s: exit 0, want the parse error\n%s", args[0], all)
		}
		if !strings.Contains(all, "XO0169") {
			t.Errorf("xo %s: no XO0169 (match arms separated by `,`)\n%s", args[0], all)
		}
		if strings.Contains(all, "XO0110") {
			t.Errorf("xo %s: reported XO0110 (never used) in a file whose parse failed (task #1503)\n%s", args[0], all)
		}
	}
}
