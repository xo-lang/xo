package repotest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"testing"
)

// TestSqlitePrebuiltReproducible: scripts/sqlite-prebuilt.sh gives the
// same object twice, and the object names no path of its work directory
// (task #2320). Before, the compile read unit.c from a fresh mktemp
// directory and the object held that path (DWARF on darwin and linux, the
// COFF object on windows), so no two release builds shipped the same
// darwin or windows object and each carried the build Mac's temp path.
// A windows object's COFF header held its build time too. It builds the
// host's own object (a C compile of sqlite3.c, about 15 s each), and the
// windows ones where XO_CLANG and XO_WINSYSROOT name a clang and a
// Windows sysroot (release-win.env), with the object cache off.
func TestSqlitePrebuiltReproducible(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles sqlite3.c twice")
	}
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		t.Skip("needs XO_CLI (the script binds std/sqlite's header with it)")
	}
	host := runtime.GOOS + "-" + runtime.GOARCH
	for _, plat := range []string{host, "windows-amd64", "windows-arm64"} {
		t.Run(plat, func(t *testing.T) { sqlitePrebuiltTwice(t, xo, plat) })
	}
}

func sqlitePrebuiltTwice(t *testing.T, xo, plat string) {
	ext := "o"
	switch plat {
	case "darwin-arm64", "darwin-amd64":
	case "linux-arm64", "linux-amd64":
		if _, err := exec.LookPath("cc"); err != nil && os.Getenv("XO_SQLITE_CC") == "" {
			t.Skip("needs cc or XO_SQLITE_CC")
		}
	case "windows-amd64", "windows-arm64":
		if os.Getenv("XO_CLANG") == "" || os.Getenv("XO_WINSYSROOT") == "" {
			t.Skip("needs XO_CLANG and XO_WINSYSROOT")
		}
		ext = "obj"
	default:
		t.Skipf("no host recipe for %s", plat)
	}
	repo, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	obj := filepath.Join(repo, "lib/xo/sqlite", plat, "sqlite."+ext)
	// a path the object names unit.c by: ./unit.c, never its work
	// directory's (macOS's mktemp -d ignores TMPDIR, so the path is
	// matched, not TMPDIR)
	unitPath := regexp.MustCompile(`[A-Za-z0-9_./-]*/unit\.c`)
	build := func() []byte {
		t.Helper()
		cmd := exec.Command("bash", filepath.Join(repo, "scripts/sqlite-prebuilt.sh"), repo, xo, plat)
		cmd.Env = append(os.Environ(), "XO_SQLITE_CACHE_DIR=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("sqlite-prebuilt.sh %s: %v\n%s", plat, err, out)
		}
		b, err := os.ReadFile(obj)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range unitPath.FindAll(b, -1) {
			if string(m) != "./unit.c" {
				t.Errorf("%s names unit.c by its work directory's path %s", obj, m)
				break
			}
		}
		return b
	}
	a := build()
	b := build()
	if !bytes.Equal(a, b) {
		t.Errorf("two builds of %s differ (%d and %d bytes)", obj, len(a), len(b))
	}
}
