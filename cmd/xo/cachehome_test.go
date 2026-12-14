package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestCacheHome: XO_CACHE_HOME moves every cache of xo (decision 0772).
// The test gives xo a HOME under which nothing can be made (a file where
// the directory would be; LocalAppData and XDG_CACHE_HOME the same) and
// clears the caches' own variables: without XO_CACHE_HOME a test run of a
// small module cannot keep its build and fails; with it the run passes
// and everything xo wrote is below XO_CACHE_HOME/xo.
func TestCacheHome(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the unusable home is made with a file in a path, which Windows reports differently")
	}
	dir := writeFiles(t, map[string]string{
		"m/xo.mod":    "module example.com/cachehome\nedition preview\n",
		"m/m.xo":      "fn twice(n: Int) -> Int {\n  n * 2\n}\n",
		"m/m_test.xo": "test \"twice\" {\n  expect(twice(21)) == 42\n}\n",
		"nohome":      "a file where a home directory would be\n",
	})
	chdir(t, filepath.Join(dir, "m"))
	nohome := filepath.Join(dir, "nohome", "home")
	for _, k := range []string{"HOME", "XDG_CACHE_HOME", "LocalAppData"} {
		setenv(t, k, nohome)
	}
	for _, k := range []string{"XO_BIN_CACHE", "XO_BUILD_DIR", "XO_BACKEND_CACHE_DIR", "XO_GOCACHE", "XO_MODCACHE", "XO_CBIND_DIR"} {
		setenv(t, k, "")
	}
	// an inherited XO_CACHE_HOME (the seed cut's, task #2158) would
	// give the first subtest somewhere to write
	unsetenv(t, "XO_CACHE_HOME")
	setenv(t, "TMPDIR", t.TempDir())
	t.Run("without it the caches have nowhere to go", func(t *testing.T) {
		var out, errOut bytes.Buffer
		if code := run(t, []string{"test", "."}, &out, &errOut); code == 0 {
			t.Fatalf("xo test passed with no usable cache directory:\n%s%s", out.String(), errOut.String())
		}
	})
	t.Run("with it the run passes and writes below it", func(t *testing.T) {
		home := filepath.Join(t.TempDir(), "caches")
		setenv(t, "XO_CACHE_HOME", home)
		var out, errOut bytes.Buffer
		if code := run(t, []string{"test", "."}, &out, &errOut); code != 0 {
			t.Fatalf("xo test with XO_CACHE_HOME: exit %d\n%s%s", code, out.String(), errOut.String())
		}
		ents, err := os.ReadDir(filepath.Join(home, "xo"))
		if err != nil || len(ents) == 0 {
			t.Fatalf("nothing below %s/xo: %v", home, err)
		}
		if fis, _ := os.ReadDir(home); len(fis) != 1 {
			t.Errorf("XO_CACHE_HOME holds more than xo's directory: %v", fis)
		}
	})
	t.Run("a relative value is not used", func(t *testing.T) {
		setenv(t, "XO_CACHE_HOME", "caches")
		var out, errOut bytes.Buffer
		if code := run(t, []string{"test", "."}, &out, &errOut); code == 0 {
			t.Fatalf("xo test passed with a relative XO_CACHE_HOME and no usable cache directory")
		}
		if _, err := os.Stat(filepath.Join(dir, "m", "caches")); err == nil {
			t.Errorf("a relative XO_CACHE_HOME made a directory in the module")
		}
	})
}
