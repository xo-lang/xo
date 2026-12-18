package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestSymbolsStdFile: xo symbols --file on a std file lists that file's
// own declarations, not another std module's declaration of the same
// name (task #2465): std/png.xo's Compression kept std/metrics.xo's
// Identity/Gzip enum, and std/time.xo's ParseErr lost its fields to the
// parser modules' ParseErr.
func TestSymbolsStdFile(t *testing.T) {
	t.Parallel()
	names := func(file string) (map[string]string, []string) {
		t.Helper()
		syms := agentJSON(t, 0, "symbols", "--file="+filepath.Join(repoRoot, "std", file))["symbols"].([]any)
		out := map[string]string{}
		var ns []string
		for _, s := range syms {
			m := s.(map[string]any)
			n := m["name"].(string)
			ns = append(ns, n)
			out[n] = m["signature"].(string)
		}
		return out, ns
	}
	sig, ns := names("png.xo")
	for _, w := range []string{"Compression", "Compression.Default", "Compression.None", "Compression.Speed", "Compression.Best"} {
		if !slices.Contains(ns, w) {
			t.Errorf("std/png.xo symbols missing %s: %v", w, ns)
		}
	}
	if sig["Compression"] == "" || strings.Contains(sig["Compression"], "Identity") || !strings.Contains(sig["Compression"], "Default") {
		t.Errorf("std/png.xo Compression signature: %q", sig["Compression"])
	}
	sig, ns = names("time.xo")
	for _, w := range []string{"ParseErr", "ParseErr.input", "ParseErr.layout", "ParseErr.msg"} {
		if !slices.Contains(ns, w) {
			t.Errorf("std/time.xo symbols missing %s", w)
		}
	}
	if sig["ParseErr"] == "" || strings.Contains(sig["ParseErr"], "struct ParseErr {") && !strings.Contains(sig["ParseErr"], "input") {
		t.Errorf("std/time.xo ParseErr signature: %q", sig["ParseErr"])
	}
	sig, ns = names("cookiejar.xo")
	for _, w := range []string{"Entry", "Entry.name", "Entry.domain", "Entry.path"} {
		if !slices.Contains(ns, w) {
			t.Errorf("std/cookiejar.xo symbols missing %s", w)
		}
	}
	if sig["Entry"] == "" || !strings.Contains(sig["Entry"], "domain") {
		t.Errorf("std/cookiejar.xo Entry signature: %q", sig["Entry"])
	}
}
