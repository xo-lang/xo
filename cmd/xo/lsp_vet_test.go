package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLSPVetDiagnostics: xo lsp publishes the vet checks' warnings as
// diagnostic warnings (XO0901 dbg, XO0703 unused declared effect) and
// their machine fixes as codeAction quick fixes (task #2475).
func TestLSPVetDiagnostics(t *testing.T) {
	t.Parallel()
	src := "fn main(os: Os) uses stdio, clock {\n  let x = dbg(1 + 2)\n  os.stdio.println(\"${x}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspvet\nedition preview\n", "main.xo": src})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	// collect the published diagnostics
	var ds []map[string]any
	timeout := time.After(3 * time.Minute)
wait:
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				t.Fatal("server closed its output before publishDiagnostics")
			}
			if msg["method"] != "textDocument/publishDiagnostics" {
				continue
			}
			p, _ := msg["params"].(map[string]any)
			if p["uri"] != uri {
				continue
			}
			raw, _ := p["diagnostics"].([]any)
			for _, d := range raw {
				m, _ := d.(map[string]any)
				ds = append(ds, m)
			}
			break wait
		case <-timeout:
			t.Fatal("no publishDiagnostics")
		}
	}
	codes := map[string]map[string]any{}
	for _, d := range ds {
		if code, _ := d["code"].(string); code != "" {
			codes[code] = d
		}
	}
	for _, code := range []string{"XO0901", "XO0703"} {
		d, ok := codes[code]
		if !ok {
			t.Errorf("missing vet warning %s in %v", code, ds)
			continue
		}
		if d["severity"] != float64(2) {
			t.Errorf("%s severity = %v, want warning 2", code, d["severity"])
		}
	}
	// the dbg line: its quick fix removes dbg and keeps the expression
	l, ch := lspAt(t, src, "dbg(1 + 2)")
	acts, _ := c.request("textDocument/codeAction", map[string]any{
		"textDocument": map[string]any{"uri": uri},
		"range":        map[string]any{"start": map[string]any{"line": l, "character": ch}, "end": map[string]any{"line": l, "character": ch + 1}},
		"context":      map[string]any{"diagnostics": []any{codes["XO0901"]}},
	}).([]any)
	found := false
	for _, a := range acts {
		m, _ := a.(map[string]any)
		title, _ := m["title"].(string)
		if strings.Contains(title, "dbg") && m["kind"] == "quickfix" && m["edit"] != nil {
			found = true
		}
	}
	if !found {
		t.Errorf("no quick fix for XO0901 in %v", acts)
	}
}
