package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, s := range files {
		f := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestRacelongUnits: the rotation's units in their fixed order, a long
// chunk per longChunk short-skipped tests, and each unit's command.
func TestRacelongUnits(t *testing.T) {
	root := t.TempDir()
	var long strings.Builder
	for _, n := range []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF", "TestG"} {
		long.WriteString("func " + n + "(t *testing.T) {\n\tif testing.Short() {\n\t\tt.Skip()\n\t}\n}\n")
	}
	long.WriteString("func TestQuick(t *testing.T) {}\nfunc helper() {\n\tif testing.Short() {}\n}\n")
	writeTree(t, root, map[string]string{
		"std/json.xo":                      "",
		"std/json_test.xo":                 "",
		"std/native/net.xo":                "",
		"std/native/net_test.xo":           "test \"dial\" uses net {}\n",
		"compiler/ssa/opt_test.xo":         "",
		"compiler/cli/dev/x_test.xo":       "",
		"compiler/ssa/testdata/t_test.xo":  "",
		"cmd/xo/a_test.go":                 "package main\n\nimport \"testing\"\n\n" + long.String(),
		"internal/llvm/b_test.go":          "package llvm\n\nfunc TestH(t *testing.T) { if testing.Short() { return } }\n",
		"internal/llvm/testdata/c_test.go": "func TestNo(t *testing.T) { testing.Short() }\n",
	})
	got, err := racelongUnits(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"race:std:json", "race:std:net", "race:compiler:cli/dev", "race:compiler:ssa", "long:cmd/xo:0", "long:cmd/xo:1", "long:internal/llvm:0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("units:\n got %q\nwant %q", got, want)
	}
	xo := filepath.Join(root, "bin", "xo")
	cmds := map[string][][]string{
		"race:std:net":          {{xo, "test", "--race", "--backend=llvm", "--timeout=30m", "--real", "--std-module=native/net"}},
		"race:compiler:cli/dev": {{xo, "test", "--race", "--backend=llvm", "--timeout=30m", filepath.Join("compiler", "cli", "dev")}},
		"long:cmd/xo:0":         {{"go", "test", "-count=1", "-timeout=30m", "-run", "^(TestA|TestB|TestC|TestD|TestE|TestF)$", "./cmd/xo"}},
		"long:cmd/xo:1":         {{"go", "test", "-count=1", "-timeout=30m", "-run", "^(TestG)$", "./cmd/xo"}},
	}
	for u, w := range cmds {
		c, err := unitCommands(root, u, "llvm", "30m")
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		if !reflect.DeepEqual(c, w) {
			t.Errorf("%s:\n got %q\nwant %q", u, c, w)
		}
	}
	for _, u := range []string{"long:cmd/xo:2", "race:std:nope", "race:compiler:nope", "fuzz:std:json", "long:cmd/xo:x", "race:std"} {
		if _, err := unitCommands(root, u, "llvm", "30m"); err == nil {
			t.Errorf("%s: no error", u)
		}
	}
}
