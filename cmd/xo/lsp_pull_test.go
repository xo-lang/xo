package main

import (
	"path/filepath"
	"testing"
)

// TestLSPDiagnosticLinksAndPull: each diagnostic code with an explain page
// carries codeDescription.href to it, initialize advertises pull
// diagnostics, and textDocument/diagnostic and workspace/diagnostic
// answer the same items as publishDiagnostics (task #2476).
func TestLSPDiagnosticLinksAndPull(t *testing.T) {
	t.Parallel()
	src := "fn f() -> Int {\n  \"not an int\"\n}\n\nfn main(os: Os) uses stdio {\n  let x = dbg(f())\n  os.stdio.println(\"${x}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lsppull\n", "main.xo": src})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c := startLSP(t, dir)
	init := c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}}).(map[string]any)
	caps, _ := init["capabilities"].(map[string]any)
	dp, _ := caps["diagnosticProvider"].(map[string]any)
	if dp == nil || dp["workspaceDiagnostics"] != true {
		t.Errorf("capabilities diagnosticProvider = %v", caps["diagnosticProvider"])
	}
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": src}})
	published := c.diagnosticsMaps(uri)
	if len(published) == 0 {
		t.Fatal("no published diagnostics")
	}
	codes := map[string]bool{}
	for _, d := range published {
		code, _ := d["code"].(string)
		if code == "" {
			continue
		}
		codes[code] = true
		cd, _ := d["codeDescription"].(map[string]any)
		href, _ := cd["href"].(string)
		if href == "" {
			t.Errorf("%s has no codeDescription.href: %v", code, d)
		}
	}
	for _, want := range []string{"XO0401", "XO0901"} {
		if !codes[want] {
			t.Errorf("published diagnostics missing %s: %v", want, published)
		}
	}
	// a pull report for the document
	rep := c.request("textDocument/diagnostic", map[string]any{"textDocument": map[string]any{"uri": uri}}).(map[string]any)
	if rep["kind"] != "full" {
		t.Errorf("report kind = %v", rep["kind"])
	}
	if rep["resultId"] == nil || rep["resultId"] == "" {
		t.Errorf("report resultId = %v", rep["resultId"])
	}
	items, _ := rep["items"].([]any)
	if len(items) != len(published) {
		t.Errorf("pull report has %d items, publishDiagnostics %d", len(items), len(published))
	}
	// a workspace report over the open document
	ws := c.request("workspace/diagnostic", map[string]any{}).(map[string]any)
	witems, _ := ws["items"].([]any)
	found := false
	for _, it := range witems {
		m, _ := it.(map[string]any)
		if m["uri"] == uri {
			found = true
			if m["kind"] != "full" || m["version"] != float64(1) {
				t.Errorf("workspace report = %v", m)
			}
			if its, _ := m["items"].([]any); len(its) != len(published) {
				t.Errorf("workspace report has %d items, publishDiagnostics %d", len(its), len(published))
			}
		}
	}
	if !found {
		t.Errorf("workspace/diagnostic has no report for %s: %v", uri, ws)
	}
}

// diagnosticsMaps waits for the publishDiagnostics of uri and returns the
// diagnostic objects.
func (c *lspClient) diagnosticsMaps(uri string) []map[string]any {
	c.t.Helper()
	for {
		msg, ok := <-c.msgs
		if !ok {
			c.t.Fatalf("server closed its output before diagnostics of %s", uri)
		}
		if msg["method"] != "textDocument/publishDiagnostics" {
			continue
		}
		p, _ := msg["params"].(map[string]any)
		if p["uri"] != uri {
			continue
		}
		var out []map[string]any
		ds, _ := p["diagnostics"].([]any)
		for _, d := range ds {
			m, _ := d.(map[string]any)
			out = append(out, m)
		}
		return out
	}
}
