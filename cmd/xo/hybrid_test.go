package main

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestHybridRemoved: `xo build --hybrid` is a usage error that names the
// flag (decision 0746 stage 1; it was a plain Go backend build with a
// deprecation warning since 2026-10-22, decision 0084).
func TestHybridRemoved(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"app/xo.mod":  "module app\n",
		"app/main.xo": "fn main(os: Os) {\n  os.stdio.println(\"hi\")\n}\n",
	})
	code, out := xoOut(t, "build", "--hybrid", "-o", filepath.Join(t.TempDir(), "app"), filepath.Join(dir, "app"))
	if code != 2 || !strings.Contains(out, "hybrid") || strings.Contains(out, "deprecated") {
		t.Errorf("exit %d, want 2 and a usage error naming --hybrid\n%s", code, out)
	}
}
