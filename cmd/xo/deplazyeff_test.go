package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestDepLazyEffectsAndTests (task #1518, decision 0517): a fetched
// dependency's reached body with an effect error (a `Rand` parameter stored
// in a `Rand[rand]` field, XO0701, as sts@v0.3.0's new()) fails `xo build`
// of the program by default, as with XO_DEP_LAZY=0; before, the lazy check
// of the body skipped its effect obligations and the build passed. And
// `xo check` of the program does not check the dependency's `_test.xo`
// files (its tests are its own): before, a type error in one failed the
// program's check (credentials' stscreds_test.xo in #1515).
func TestDepLazyEffectsAndTests(t *testing.T) {
	env := modSetup(t, t.TempDir())
	repo := filepath.Join(env.Repos, "github.com", "acme", "cl")
	os.MkdirAll(repo, 0o755)
	modtest.Git(t, repo, "init", "-q", "-b", "main")
	commit := func(files map[string]string, tag string) {
		t.Helper()
		modtest.WriteFiles(t, repo, files)
		modtest.Git(t, repo, "add", "-A")
		modtest.Git(t, repo, "commit", "-q", "-m", tag)
		modtest.Git(t, repo, "tag", tag)
	}
	lib := "pub struct Client {\n  r: Rand[rand]\n}\n\npub fn new(r: Rand) -> Client {\n  Client{r: r}\n}\n\npub fn (c: Client) n() -> Int {\n  3\n}\n"
	commit(map[string]string{"xo.mod": "module github.com/acme/cl\nedition preview\n", "c.xo": lib}, "v1.0.0")
	fixed := strings.Replace(lib, "pub fn new(r: Rand) -> Client", "pub fn new(r: Rand[rand]) -> Client", 1)
	commit(map[string]string{"c.xo": fixed, "c_test.xo": "test \"own\" {\n  let x: Int = \"not an Int\"\n  expect(x) == 1\n}\n"}, "v1.1.0")

	app := filepath.Join(t.TempDir(), "app")
	main := "use github.com/acme/cl\n\nfn main(os: Os) {\n  os.stdio.println(\"${cl.new(os.rand).n()}\")\n}\n"
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":  "module example.com/app\nedition preview\n\nrequire github.com/acme/cl v1.0.0\n",
		"main.xo": main,
	})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	chdir(t, app)
	for _, lazy := range []string{"0", ""} {
		setenv(t, "XO_DEP_LAZY", lazy)
		r := xo(t, "build", "--json", "-o", filepath.Join(t.TempDir(), "bin"), ".")
		if r.code == 0 || !strings.Contains(r.out+r.err, "XO0701") || !strings.Contains(r.out+r.err, "c.xo") {
			t.Errorf("XO_DEP_LAZY=%s: build reaching new()'s XO0701: exit %d, want 1 with XO0701 in c.xo\n%s%s", lazy, r.code, r.out, r.err)
		}
	}
	setenv(t, "XO_DEP_LAZY", "")

	modtest.WriteFiles(t, app, map[string]string{"xo.mod": "module example.com/app\nedition preview\n\nrequire github.com/acme/cl v1.1.0\n"})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	r := xo(t, "check", ".")
	if r.code != 0 || strings.Contains(r.out+r.err, "c_test.xo") {
		t.Errorf("check of the program: exit %d, want 0 and no error in the dependency's c_test.xo\n%s%s", r.code, r.out, r.err)
	}
	xo(t, "build", "-o", filepath.Join(t.TempDir(), "bin"), ".").want(0)
}
