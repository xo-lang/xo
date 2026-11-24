package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestVouchCheckCache: removing a vouch line makes the next xo check
// report XO1316 again, with the module check cache on (decision 0351's
// addendum) as with it off. A dependency's `use c` (its `use go` until
// 0.56, decision 0746).
func TestVouchCheckCache(t *testing.T) {
	t.Parallel()
	needClang(t)
	repoWorld(t, map[string]string{
		"github.com/acme/cz@v1.0.0/xo.mod": "module github.com/acme/cz\nedition preview\n",
		"github.com/acme/cz@v1.0.0/tiny.h": "int tiny_add(int a, int b);\n",
		"github.com/acme/cz@v1.0.0/tiny.c": "int tiny_add(int a, int b) { return a + b; }\n",
		"github.com/acme/cz@v1.0.0/cz.xo":  "use c \"tiny.h\" link \"tiny.c\" uses none\n\npub fn add(a: Int32, b: Int32) -> Int32 { tiny.tiny_add(a, b) }\n",
	})
	setenv(t, "XO_CBIND_DIR", "")
	ws := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(ws, ".build"))
	app := filepath.Join(ws, "app")
	xomod := "module example.com/app\nedition preview\n\nrequire github.com/acme/cz v1.0.0\n"
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":       xomod,
		"main/main.xo": "use github.com/acme/cz\n\nfn main(os: Os) {\n  os.stdio.println(\"${cz.add(2, 40)}\")\n}\n",
	})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	b, _ := os.ReadFile(filepath.Join(app, "xo.mod"))
	tidied := string(b)
	// An unvouched use c also counts as ffi in the caller (XO0701), as in
	// TestVouches; codes compare sorted.
	steps := []struct{ vouch, want string }{
		{"", "XO0701,XO1316"},
		{"vouch github.com/acme/cz v1.0.0 c \"tiny.h\" uses none\n", ""},
		{"", "XO0701,XO1316"},
		{"vouch github.com/acme/cz v1.0.0 c \"other.h\" uses none\n", "XO0701,XO1316"},
	}
	for _, cache := range []string{"on", "off"} {
		if cache == "off" {
			setenv(t, "XO_CHK_CACHE", "off")
		}
		for i, st := range steps {
			os.WriteFile(filepath.Join(app, "xo.mod"), []byte(tidied+st.vouch), 0o644)
			r := xo(t, "check", "--json", app+"/...")
			cs := strings.Split(diagCodes(t, r.out), ",")
			sort.Strings(cs)
			if got := strings.Join(cs, ","); got != st.want {
				t.Errorf("check cache %s, step %d (vouch %q): %q, want %q", cache, i, strings.TrimSpace(st.vouch), got, st.want)
			}
		}
	}
}

// TestVouchBuildCache: a build after a vouch line is removed fails with
// XO1316 again, through the native front end cache a build keeps, for a
// dependency's use c (the Go backend's case went with `use go` in 0.56).
func TestVouchBuildCache(t *testing.T) {
	t.Parallel()
	needClang(t)
	repoWorld(t, map[string]string{
		"github.com/acme/cz@v1.0.0/xo.mod": "module github.com/acme/cz\nedition preview\n",
		"github.com/acme/cz@v1.0.0/tiny.h": "int tiny_add(int a, int b);\n",
		"github.com/acme/cz@v1.0.0/tiny.c": "int tiny_add(int a, int b) { return a + b; }\n",
		"github.com/acme/cz@v1.0.0/cz.xo":  "use c \"tiny.h\" link \"tiny.c\" uses none\n\npub fn add(a: Int32, b: Int32) -> Int32 { tiny.tiny_add(a, b) }\n",
	})
	setenv(t, "XO_CBIND_DIR", "")
	ws := t.TempDir()
	setenv(t, "XO_BUILD_DIR", filepath.Join(ws, ".build"))
	type app struct {
		name, dep, ver, vouch, main string
		args                        []string
	}
	apps := []app{{"native", "github.com/acme/cz", "v1.0.0", "vouch github.com/acme/cz v1.0.0 c \"tiny.h\" uses none\n",
		"use github.com/acme/cz\n\nfn main(os: Os) {\n  os.stdio.println(\"${cz.add(2, 40)}\")\n}\n", []string{"--no-gc"}}}
	for _, a := range apps {
		dir := filepath.Join(ws, a.name)
		modtest.WriteFiles(t, dir, map[string]string{
			"xo.mod":       "module example.com/" + a.name + "\nedition preview\n\nrequire " + a.dep + " " + a.ver + "\n",
			"main/main.xo": a.main,
		})
		xo(t, "mod", "tidy", "--dir", dir).want(0)
		b, _ := os.ReadFile(filepath.Join(dir, "xo.mod"))
		tidied := string(b)
		for i, st := range []struct {
			vouch string
			code  int
		}{{"", 1}, {a.vouch, 0}, {"", 1}, {a.vouch, 0}, {"", 1}} {
			os.WriteFile(filepath.Join(dir, "xo.mod"), []byte(tidied+st.vouch), 0o644)
			for _, cmd := range []string{"build", "run"} {
				args := append([]string{cmd}, a.args...)
				if cmd == "build" {
					args = append(args, "-o", filepath.Join(ws, a.name+".bin"))
				}
				r := xo(t, append(args, filepath.Join(dir, "main"))...)
				if r.code != st.code {
					t.Errorf("%s: xo %s, step %d (vouch %q): exit %d, want %d\n%s%s", a.name, cmd, i, strings.TrimSpace(st.vouch), r.code, st.code, r.out, r.err)
				} else if st.code == 1 && !strings.Contains(r.out+r.err, "XO1316") {
					t.Errorf("%s: xo %s, step %d: failed without XO1316\n%s%s", a.name, cmd, i, r.out, r.err)
				}
			}
		}
	}
}
