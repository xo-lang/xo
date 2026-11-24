package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
	"github.com/xo-lang/xo/internal/xotool"
)

// repoWorld writes module versions ("<module path>@<version>/<file>" ->
// text) into a temporary source tree and makes git repositories of them
// (modtest.Setup).
func repoWorld(t *testing.T, files map[string]string) *modtest.Env {
	t.Helper()
	src := t.TempDir()
	modtest.WriteFiles(t, src, files)
	return modSetup(t, src)
}

// TestVouchesC checks `use c` in a dependency (native check): its own
// `uses none` is not trusted (XO1316, and the binding performs ffi, so
// its pure pub function is XO0701); the consumer's vouch decides the
// binding's effects.
func TestVouchesC(t *testing.T) {
	t.Parallel()
	if _, err := xotool.Clang(); err != nil {
		t.Skip(err)
	}
	setenv(t, "XO_CBIND_DIR", "")
	repoWorld(t, map[string]string{
		"github.com/acme/cz@v1.0.0/xo.mod": "module github.com/acme/cz\nedition preview\n",
		"github.com/acme/cz@v1.0.0/tiny.h": "int tiny_add(int a, int b);\n",
		"github.com/acme/cz@v1.0.0/tiny.c": "int tiny_add(int a, int b) { return a + b; }\n",
		"github.com/acme/cz@v1.0.0/cz.xo":  "use c \"tiny.h\" link \"tiny.c\" uses none\n\npub fn add(a: Int32, b: Int32) -> Int32 { tiny.tiny_add(a, b) }\n",
	})
	ws := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(ws, ".build"))
	app := filepath.Join(ws, "app")
	xomod := "module example.com/app\nedition preview\n\nrequire github.com/acme/cz v1.0.0\n"
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":       xomod,
		"main/main.xo": "use github.com/acme/cz\n\nfn main(os: Os) {\n  os.stdio.println(\"${cz.add(2, 40)}\")\n}\n",
	})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	r := xo(t, "check", "--no-gc", "--json", app+"/...").want(1)
	if got := diagCodes(t, r.out); got != "XO1316,XO0701" && got != "XO0701,XO1316" {
		t.Fatalf("unvouched use c: %s\n%s", got, r.out)
	}
	for _, tc := range []struct{ vouch, want string }{
		{"vouch github.com/acme/cz v1.0.0 c \"tiny.h\" uses none", ""},
		{"vouch github.com/acme/cz v1.0.0 c \"tiny.h\"", "XO0701"},          // the consumer says ffi
		{"vouch github.com/acme/cz v1.0.0 c \"tiny.h\" uses net", "XO0701"}, // the consumer disagrees
	} {
		os.WriteFile(filepath.Join(app, "xo.mod"), []byte(xomod+"\n"+tc.vouch+"\n"), 0o644)
		r := xo(t, "check", "--no-gc", "--json", app+"/...")
		if got := diagCodes(t, r.out); got != tc.want {
			t.Errorf("%s: %s, want %q\n%s", tc.vouch, got, tc.want, r.out)
		}
	}
	if !testing.Short() {
		os.WriteFile(filepath.Join(app, "xo.mod"), []byte(xomod+"\nvouch github.com/acme/cz v1.0.0 c \"tiny.h\" uses none\n"), 0o644)
		r := xo(t, "run", "--no-gc", filepath.Join(app, "main")).want(0)
		if r.out != "42\n" {
			t.Errorf("run with a vouched C dependency printed %q", r.out)
		}
	}
}
