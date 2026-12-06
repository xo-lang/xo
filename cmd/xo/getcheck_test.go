package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/mod/modtest"
)

// TestGetChecksFetchedVersion (decision 0517, the owner's choice (b)): a
// build checks a dependency's bodies only as it reaches them, so `xo get`
// checks each newly required version in full once and warns about its
// errors; the requirement is still added (exit 0), and a version checked
// before is not checked again.
func TestGetChecksFetchedVersion(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	mod := "module github.com/acme/flaky\nedition preview\n"
	good := "pub fn seven() -> Int {\n  7\n}\n"
	modtest.WriteFiles(t, src, map[string]string{
		"github.com/acme/flaky@v1.0.0/xo.mod": mod,
		"github.com/acme/flaky@v1.0.0/f/f.xo": good + "\npub fn unused() -> Int {\n  \"not an Int\"\n}\n",
		"github.com/acme/flaky@v1.1.0/xo.mod": mod,
		"github.com/acme/flaky@v1.1.0/f/f.xo": good,
	})
	modSetup(t, src)
	ws := t.TempDir()
	app := filepath.Join(ws, "app")
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":       "module example.com/app\nedition preview\n",
		"main/main.xo": "use github.com/acme/flaky/f\n\nfn main(os: Os) {\n  os.stdio.println(\"${f.seven()}\")\n}\n",
	})
	r := xo(t, "get", "--dir", app, "github.com/acme/flaky@v1.0.0").want(0)
	if !strings.Contains(r.err, "flaky@v1.0.0 has errors") || !strings.Contains(r.err, "f.xo") {
		t.Errorf("get of a version with an error: want the warning naming it:\n%s", r.err)
	}
	// the record: the same version required again is not checked again
	modtest.WriteFiles(t, app, map[string]string{"xo.mod": "module example.com/app\nedition preview\n"})
	os.Remove(filepath.Join(app, "xo.lock"))
	r = xo(t, "get", "--dir", app, "github.com/acme/flaky@v1.0.0").want(0)
	if strings.Contains(r.err, "has errors") {
		t.Errorf("get of a version checked before: warned again:\n%s", r.err)
	}
	r = xo(t, "get", "--dir", app, "github.com/acme/flaky@v1.1.0").want(0)
	if strings.Contains(r.err, "has errors") {
		t.Errorf("get of a clean version: warned:\n%s", r.err)
	}
}

// TestGetCheckLockOnly (task #1615): a fetched version whose own xo.lock
// has no hash for a module it requires (an SDK module and its core) fails
// its isolated check with XO1305 before any code is read. That is a lock
// finding, not an error in its code: xo get says so and does not say "has
// errors in its own code"; the app's build, with the app's lock, is clean.
func TestGetCheckLockOnly(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	modtest.WriteFiles(t, src, map[string]string{
		"github.com/acme/core@v1.0.0/xo.mod": "module github.com/acme/core\nedition preview\n",
		"github.com/acme/core@v1.0.0/c/c.xo": "pub fn base() -> Int {\n  40\n}\n",
		"github.com/acme/sdk@v1.0.0/xo.mod":  "module github.com/acme/sdk\nedition preview\n\nrequire github.com/acme/core v1.0.0\n",
		"github.com/acme/sdk@v1.0.0/s/s.xo":  "use github.com/acme/core/c\n\npub fn two_more() -> Int {\n  c.base() + 2\n}\n",
	})
	modSetup(t, src)
	ws := t.TempDir()
	app := filepath.Join(ws, "app")
	modtest.WriteFiles(t, app, map[string]string{
		"xo.mod":       "module example.com/app\nedition preview\n",
		"main/main.xo": "use github.com/acme/sdk/s\n\nfn main(os: Os) {\n  os.stdio.println(\"${s.two_more()}\")\n}\n",
	})
	r := xo(t, "get", "--dir", app, "github.com/acme/sdk@v1.0.0").want(0)
	if strings.Contains(r.err, "has errors in its own code") {
		t.Errorf("get of a version whose only finding is its own lock: reported as code errors:\n%s", r.err)
	}
	if !strings.Contains(r.err, "sdk@v1.0.0's own xo.lock has no hash") || !strings.Contains(r.err, "XO1305") {
		t.Errorf("get: want the lock warning naming XO1305:\n%s", r.err)
	}
	xo(t, "build", "-o", filepath.Join(t.TempDir(), "app"), filepath.Join(app, "main")).want(0)
}
