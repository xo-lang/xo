package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSharedScopeWarnings (task #2061): a shared-harness fuzz row without
// run: is named; one with run: and a module's own harness row are not.
func TestSharedScopeWarnings(t *testing.T) {
	save := repo
	defer func() { repo = save }()
	repo = t.TempDir()
	rows := map[string]string{
		"a": "kind: fuzz\nmeasure: std/testing_test.xo 1000000 cases per backend\n\n- std/testing_test.xo seed 2: 5000 cases\n",
		"b": "kind: fuzz\nmeasure: std/testing_test.xo 1000000 cases per backend\nrun: std/b\nproperties: 1 (std/b reads x)\n\nbody\n",
		"c": "kind: fuzz\nmeasure: std/c_test.xo 1000000 cases per backend\n\nbody run: std/c\n",
	}
	for m, body := range rows {
		d := filepath.Join(repo, "std", "evidence", m)
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "fuzz.md"), []byte(body), 0o644)
	}
	w := sharedScopeWarnings([]string{"a", "b", "c", "none"})
	if len(w) != 1 || !strings.HasPrefix(w[0], "std/evidence/a/fuzz.md:") {
		t.Errorf("warnings = %q, want only std/evidence/a/fuzz.md", w)
	}
}
