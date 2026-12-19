package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestLSPCheckLazy: the editor's check after a change is made as `xo
// check` makes it (task #2434): lazy runtime bodies (decision 0247) and
// std's declarations from the record xo check writes (decision 0388).
// Without them a change to a one-file module took about 1 s to its
// diagnostics on the Mac against xo check's 60 ms, all of it parsing,
// declaring and checking std and the runtime. The guard is relative, so
// the host's speed and load cancel: two servers on the same module, one
// with XO_CHECK_EAGER=1 (the old check), changed in turn, the best of
// five round trips each; the default must take under half the eager
// one's (about 190 ms against 1 s on the Mac, 150 ms of each the
// debounce).
func TestLSPCheckLazy(t *testing.T) {
	if testing.Short() {
		t.Skip("starts two language servers")
	}
	// the record and the module cache live in the backend cache, which
	// the gate turns off (scripts/gate.sh: XO_BACKEND_CACHE=off), and
	// with it off xo lsp checks without the cache, lazily or not (the
	// 5am main check of 2026-12-18 failed 923 ms against 903 ms): a
	// private one, on
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	text := "fn add(a: Int, b: Int) -> Int {\n  a + b\n}\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${add(1, 2)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lsplazy\n", "main.xo": text})
	// xo check writes std's record, as it does before an editor opens
	if out, err := command(t, xoBin(t), "check", dir).CombinedOutput(); err != nil {
		t.Fatalf("xo check: %v\n%s", err, out)
	}
	uri := fileURL(filepath.Join(dir, "main.xo"))
	start := func(env ...string) *lspClient {
		c := startLSPEnv(t, dir, env...)
		c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
		c.notify("initialized", map[string]any{})
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": text}})
		waitPublish(t, c, uri, 1)
		return c
	}
	eager := start("XO_CHECK_EAGER=1")
	lazy := start()
	change := func(c *lspClient, v int) time.Duration {
		t0 := time.Now()
		c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": v}, "contentChanges": []any{map[string]any{"text": text + fmt.Sprintf("\n// edit %d\n", v)}}})
		waitPublish(t, c, uri, v)
		return time.Since(t0)
	}
	var bestEager, bestLazy time.Duration
	for v := 2; v < 7; v++ {
		if d := change(eager, v); v == 2 || d < bestEager {
			bestEager = d
		}
		if d := change(lazy, v); v == 2 || d < bestLazy {
			bestLazy = d
		}
	}
	t.Logf("change to diagnostics: %v, eager %v (best of five each)", bestLazy, bestEager)
	if bestLazy*2 >= bestEager {
		t.Errorf("the editor's check is not lazy: %v after a change against XO_CHECK_EAGER=1's %v, want under half", bestLazy, bestEager)
	}
}

// waitPublish waits for uri's publishDiagnostics of version v.
func waitPublish(t *testing.T, c *lspClient, uri string, v int) {
	t.Helper()
	timeout := time.After(3 * time.Minute)
	for {
		select {
		case msg, ok := <-c.msgs:
			if !ok {
				t.Fatalf("server closed its output before the version %d publish", v)
			}
			if msg["method"] != "textDocument/publishDiagnostics" {
				continue
			}
			p, _ := msg["params"].(map[string]any)
			if p["uri"] != uri {
				continue
			}
			if got, _ := p["version"].(float64); int(got) == v {
				if ds, _ := p["diagnostics"].([]any); len(ds) != 0 {
					t.Fatalf("version %d published %v", v, ds)
				}
				return
			}
		case <-timeout:
			t.Fatalf("no version %d publish", v)
		}
	}
}

// TestLSPVetLatency: running the vet checks on every recheck keeps the
// time from an edit to its diagnostics within 20% of the check without
// them (task #2475; #2463's report: 0.19 s after an edit, one-file
// module). Relative, best of five each, as TestLSPCheckLazy: the server
// with XO_LSP_VET=0 is the baseline.
func TestLSPVetLatency(t *testing.T) {
	if testing.Short() {
		t.Skip("starts two language servers")
	}
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	text := "fn add(a: Int, b: Int) -> Int {\n  a + b\n}\n"
	for i := 0; i < 20; i++ {
		text += fmt.Sprintf("fn f%d(x: Int) -> Int {\n  if x > %d { x - %d } else { x + %d }\n}\n", i, i, i, i)
	}
	text += "\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${add(1, 2)}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspvetlat\n", "main.xo": text})
	if out, err := command(t, xoBin(t), "check", dir).CombinedOutput(); err != nil {
		t.Fatalf("xo check: %v\n%s", err, out)
	}
	uri := fileURL(filepath.Join(dir, "main.xo"))
	start := func(env ...string) *lspClient {
		c := startLSPEnv(t, dir, env...)
		c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
		c.notify("initialized", map[string]any{})
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": text}})
		waitPublish(t, c, uri, 1)
		return c
	}
	base := start("XO_LSP_VET=0")
	vet := start()
	change := func(c *lspClient, v int) time.Duration {
		t0 := time.Now()
		c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": v}, "contentChanges": []any{map[string]any{"text": text + fmt.Sprintf("\n// edit %d\n", v)}}})
		waitPublish(t, c, uri, v)
		return time.Since(t0)
	}
	var bestBase, bestVet time.Duration
	for v := 2; v < 7; v++ {
		if d := change(base, v); v == 2 || d < bestBase {
			bestBase = d
		}
		if d := change(vet, v); v == 2 || d < bestVet {
			bestVet = d
		}
	}
	t.Logf("change to diagnostics: vet %v, baseline %v (best of five each)", bestVet, bestBase)
	if bestVet*5 > bestBase*6 {
		t.Errorf("vet raises the time to diagnostics by over 20%%: %v against %v", bestVet, bestBase)
	}
}

// TestLSPCompletionLazy: completion after `x.` checks the file with a
// placeholder patched in (patched_check) as the diagnostics check does
// (TestLSPCheckLazy): lazy runtime bodies and std's declarations from xo
// check's record (task #2472). It checked std and the runtime eagerly:
// about 850 ms a completion on a one-file module on the Mac, and 1.9 s in
// compiler/, against 33 ms and 0.4 s. The items keep their declaration
// lines (Stdio.println, from std/prelude.xo, which the record holds no
// syntax of). Relative, as TestLSPCheckLazy: the best of five requests
// to each of two servers, one with XO_CHECK_EAGER=1.
func TestLSPCompletionLazy(t *testing.T) {
	if testing.Short() {
		t.Skip("starts two language servers")
	}
	// the record lives in the backend cache, which the gate turns off
	// (TestLSPCheckLazy): a private one, on
	setenv(t, "XO_BACKEND_CACHE", "on")
	setenv(t, "XO_BACKEND_CACHE_DIR", t.TempDir())
	text := "fn main(os: Os) uses stdio {\n  os.stdio.println(\"hi\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspcomplazy\n", "main.xo": text})
	if out, err := command(t, xoBin(t), "check", dir).CombinedOutput(); err != nil {
		t.Fatalf("xo check: %v\n%s", err, out)
	}
	uri := fileURL(filepath.Join(dir, "main.xo"))
	start := func(env ...string) *lspClient {
		c := startLSPEnv(t, dir, env...)
		c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
		c.notify("initialized", map[string]any{})
		c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": text}})
		waitPublish(t, c, uri, 1)
		return c
	}
	eager := start("XO_CHECK_EAGER=1")
	lazy := start()
	l, ch := lspAt(t, text, "os.stdio.p")
	complete := func(c *lspClient) (time.Duration, string) {
		t0 := time.Now()
		r, _ := c.request("textDocument/completion", lspPos(uri, l, ch-1)).(map[string]any)
		d := time.Since(t0)
		items, _ := r["items"].([]any)
		for _, it := range items {
			m, _ := it.(map[string]any)
			if m["label"] == "println" {
				s, _ := m["detail"].(string)
				return d, s
			}
		}
		return d, ""
	}
	var bestEager, bestLazy time.Duration
	for i := 0; i < 5; i++ {
		if d, _ := complete(eager); i == 0 || d < bestEager {
			bestEager = d
		}
		d, detail := complete(lazy)
		if i == 0 || d < bestLazy {
			bestLazy = d
		}
		if !strings.Contains(detail, "fn println(") {
			t.Fatalf("completion item println: detail %q, want its declaration line (fn println(...))", detail)
		}
	}
	t.Logf("completion: %v, eager %v (best of five each)", bestLazy, bestEager)
	if bestLazy*2 >= bestEager {
		t.Errorf("completion's check is not lazy: %v against XO_CHECK_EAGER=1's %v, want under half", bestLazy, bestEager)
	}
}

// TestLSPRefsReuseWideCheck: references (and rename, implementation,
// incoming calls) check the modules under the workspace that spell the
// name (wide_session); with the text unchanged a repeated request reuses
// that check and its identifier sites (task #2473). It checked again per
// request: 300 ms each on a one-file module, 950 ms in compiler/, against
// 48 ms and 120 ms. The best repeat must take under a tenth of the first
// request, and an edit must not answer from the old check: a use added by
// didChange is found.
func TestLSPRefsReuseWideCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("starts a language server")
	}
	text := "fn helper() -> Int {\n  1\n}\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${helper()}\")\n}\n"
	dir := writeFiles(t, map[string]string{"xo.mod": "module example.com/lspwide\n", "main.xo": text})
	uri := fileURL(filepath.Join(dir, "main.xo"))
	c := startLSP(t, dir)
	c.request("initialize", map[string]any{"processId": nil, "rootUri": fileURL(dir), "capabilities": map[string]any{}})
	c.notify("initialized", map[string]any{})
	c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{"uri": uri, "languageId": "xo", "version": 1, "text": text}})
	waitPublish(t, c, uri, 1)
	l, ch := lspAt(t, text, "fn helpe")
	refs := func() (time.Duration, int) {
		t0 := time.Now()
		r, _ := c.request("textDocument/references", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": map[string]any{"line": l, "character": ch - 1}, "context": map[string]any{"includeDeclaration": true}}).([]any)
		return time.Since(t0), len(r)
	}
	first, n := refs()
	if n != 2 {
		t.Fatalf("references to helper = %d locations, want 2 (the declaration and its use)", n)
	}
	var best time.Duration
	for i := 0; i < 5; i++ {
		d, n := refs()
		if n != 2 {
			t.Fatalf("repeated references to helper = %d locations, want 2", n)
		}
		if i == 0 || d < best {
			best = d
		}
	}
	t.Logf("references: first %v, best repeat %v", first, best)
	if best*10 >= first {
		t.Errorf("a repeated references request took %v against the first's %v, want under a tenth: the wide check is not reused", best, first)
	}
	edited := strings.Replace(text, "${helper()}", "${helper()} ${helper()}", 1)
	c.notify("textDocument/didChange", map[string]any{"textDocument": map[string]any{"uri": uri, "version": 2}, "contentChanges": []any{map[string]any{"text": edited}}})
	waitPublish(t, c, uri, 2)
	if _, n := refs(); n != 3 {
		t.Errorf("references to helper after an edit added a use = %d locations, want 3: answered from the old check", n)
	}
}
