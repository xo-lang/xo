package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestDocDependencyModule (task #1516): `xo doc` documents a module the
// program's xo.mod requires, by its local name (`xo doc blob`), by its
// import path, and a declaration in it (`xo doc blob.Client`), whether or
// not the program imports it, as `xo def` finds its declarations. Before,
// `xo doc blob` answered "no declaration named blob", and the import path
// "no module ... under ." in a program that did not import it (the cloud
// SDK evaluation, #1511: `xo doc azblob`).
func TestDocDependencyModule(t *testing.T) {
	env := modSetup(t, t.TempDir())
	repo := filepath.Join(env.Repos, "github.com", "acme", "blob")
	os.MkdirAll(repo, 0o755)
	modtest.Git(t, repo, "init", "-q", "-b", "main")
	modtest.WriteFiles(t, repo, map[string]string{
		"xo.mod":    "module github.com/acme/blob\nedition preview\n",
		"client.xo": "/// A client of one storage account.\npub struct Client {\n  pub name: Str\n}\n\n/// A client named n.\npub fn new_client(n: Str) -> Client { Client{name: n} }\n",
	})
	modtest.Git(t, repo, "add", "-A")
	modtest.Git(t, repo, "commit", "-q", "-m", "v1")
	modtest.Git(t, repo, "tag", "v1.0.0")

	app := filepath.Join(t.TempDir(), "app")
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":  "module example.com/app\nedition preview\n\nrequire github.com/acme/blob v1.0.0\n",
		"main.xo": "use github.com/acme/blob\n\nfn main(os: Os) {\n  os.stdio.println(blob.new_client(\"a\").name)\n}\n",
	})
	xo(t, "mod", "tidy", "--dir", app).want(0)
	chdir(t, app)
	for _, imported := range []bool{true, false} {
		if !imported {
			// the require and the lock stay; the program no longer imports it
			os.WriteFile(filepath.Join(app, "main.xo"), []byte("fn main(os: Os) {\n  os.stdio.println(\"a\")\n}\n"), 0o644)
		}
		for _, c := range []struct{ arg, want string }{
			{"blob", "# Module `github.com/acme/blob`"},
			{"github.com/acme/blob", "# Module `github.com/acme/blob`"},
			{"blob.Client", "A client of one storage account."},
			{"github.com/acme/blob.Client", "A client of one storage account."},
		} {
			r := xo(t, "doc", c.arg)
			if r.code != 0 || !strings.Contains(r.out, c.want) {
				t.Errorf("imported=%v: xo doc %s: exit %d, want %q\nstdout:\n%s\nstderr:\n%s", imported, c.arg, r.code, c.want, r.out, r.err)
			}
		}
	}
	// a bare name that names no required module is still a declaration's
	r := xo(t, "doc", "nosuch")
	if r.code == 0 || !strings.Contains(r.err+r.out, "no declaration named nosuch") {
		t.Errorf("xo doc nosuch: exit %d\nstdout:\n%s\nstderr:\n%s", r.code, r.out, r.err)
	}
}
