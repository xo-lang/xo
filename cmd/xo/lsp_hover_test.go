package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// hoverProg uses std/base64 (a free fn, a method, a type), a prelude
// method with a doc comment (Str.split_where) and one without
// (List.sort_by), and a fn of its own.
const hoverProg = `use std/base64

fn helper() -> Int {
  1
}

fn main(os: Os) {
  let enc = base64.Base64.Std
  match base64.decode("aGk=", enc) {
    Ok(b) => os.stdio.println(b.to_str_lossy().split_where(fn(r: Rune) -> Bool { r == ' ' }).join(","))
    Err(e) => os.stdio.println(e.display())
  }
  let xs = [3, 1, 2].sort_by(fn(x: Int) -> Int { x })
  os.stdio.println("${helper()} ${xs}")
}
`

// TestLSPHoverDocLinks: hover on a std declaration ends with a link to
// its page of the std reference, as gopls links pkg.go.dev: the id is the
// declaration's name ("#CharsetErr.display"). The prelude, documented in
// the spec, and the program's own code get none; a client turns the links
// off with initializationOptions.hoverDocLinks false.
func TestLSPHoverDocLinks(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/hov\nedition preview\n", "main.xo": hoverProg})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	session := func(opts map[string]any) *lspClient {
		c := startLSP(t, dir)
		c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}, "initializationOptions": opts})
		c.notify("initialized", map[string]any{})
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": hoverProg}})
		return c
	}
	hover := func(c *lspClient, mark string) string {
		l, ch := lspAt(t, hoverProg, mark)
		h, _ := c.request("textDocument/hover", lspPos(uri, l, ch-1)).(map[string]any)
		return fmt.Sprint(h["contents"])
	}
	const site = "https://xolang.dev/docs/stdlib/"
	c := session(map[string]any{})
	for _, k := range []struct{ mark, sig, link string }{
		{"base64.decode", "fn decode", "[base64.decode](" + site + "base64/#decode) on xolang.dev"},
		{"e.display", "display", "[base64.DecodeErr.display](" + site + "base64/#DecodeErr.display) on xolang.dev"},
		{"base64.Base64", "Base64", "[base64.Base64](" + site + "base64/#Base64) on xolang.dev"},
	} {
		if got := hover(c, k.mark); !strings.Contains(got, k.sig) || !strings.Contains(got, k.link) {
			t.Errorf("hover on %s = %s\nwant %q and the link %s", k.mark, got, k.sig, k.link)
		}
	}
	// the prelude: its doc comment, no link
	if got := hover(c, "b.to_str_lossy().split_where"); !strings.Contains(got, "strings.FieldsFunc") || strings.Contains(got, "xolang.dev") {
		t.Errorf("hover on Str.split_where = %s\nwant its doc comment (strings.FieldsFunc) and no link", got)
	}
	if got := hover(c, "].sort_by"); !strings.Contains(got, "sort_by") || strings.Contains(got, "xolang.dev") {
		t.Errorf("hover on List.sort_by = %s\nwant its signature and no link", got)
	}
	if got := hover(c, "${helper"); !strings.Contains(got, "fn helper") || strings.Contains(got, "xolang.dev") {
		t.Errorf("hover on the program's helper = %s\nwant its signature and no link", got)
	}
	off := session(map[string]any{"hoverDocLinks": false})
	if got := hover(off, "base64.decode"); !strings.Contains(got, "fn decode") || strings.Contains(got, "xolang.dev") {
		t.Errorf("hoverDocLinks false: hover on base64.decode = %s\nwant no link", got)
	}
}

// TestLSPHoverPreludeDeclaration: hover on a prelude member declared in
// std/prelude.xo (Str.bytes, the type List) gives its signature and doc
// comment, as xo type does. The check after a change (check_view_cached)
// reads std's declarations from the record xo check writes (decision
// 0388): no file and no syntax for them, so hover answered only the name
// ("Str.bytes", "List") until the declaration is parsed from its std file
// (task #2468, found by the #2463 audit: 12 of 150 compiler positions).
func TestLSPHoverPreludeDeclaration(t *testing.T) {
	t.Parallel()
	src := "fn main(os: Os) {\n  let b = \"hi\".bytes()\n  let xs: List[Int] = [b.len()]\n  os.stdio.println(\"${xs}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/hovprelude\n", "main.xo": src})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	if ds := c.diagnostics(uri); len(ds) != 0 {
		t.Fatalf("diagnostics = %v, want none", ds)
	}
	hover := func(mark string) string {
		l, ch := lspAt(t, src, mark)
		h, _ := c.request("textDocument/hover", lspPos(uri, l, ch-1)).(map[string]any)
		return fmt.Sprint(h["contents"])
	}
	if got := hover(".byt"); !strings.Contains(got, "fn (s: Str) bytes() -> Bytes") || !strings.Contains(got, "UTF-8") {
		t.Errorf("hover on Str.bytes = %s\nwant its signature and its doc comment (UTF-8)", got)
	}
	if got := hover("xs: Lis"); !strings.Contains(got, "struct List[T]") {
		t.Errorf("hover on List = %s\nwant its declaration (struct List[T])", got)
	}
}
