package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestShortName: map.txt keys a package by its last element, or the one
// before a /vN suffix (decision 0655).
func TestShortName(t *testing.T) {
	for pkg, want := range map[string]string{
		"strings":                        "strings",
		"unicode/utf8":                   "utf8",
		"math/rand/v2":                   "rand",
		"github.com/golang-jwt/jwt/v5":   "jwt",
		"google.golang.org/grpc/health":  "health",
		"github.com/fxamacker/cbor/v2":   "cbor",
		"go.opentelemetry.io/otel/v":     "v",
		"google.golang.org/grpc/codes":   "codes",
		"gopkg.in/yaml.v3":               "yaml",
		"github.com/cenkalti/backoff/v4": "backoff",
	} {
		if got := shortName(pkg); got != want {
			t.Errorf("shortName(%q) = %q, want %q", pkg, got, want)
		}
	}
}

// TestPinOf: a package belongs to the outside.txt module that is its
// path or a prefix of it at a slash.
func TestPinOf(t *testing.T) {
	f := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(f, []byte("# c\ngRPC | grpc | google.golang.org/grpc v1.79.2 | google.golang.org/grpc google.golang.org/grpc/codes\nGo time layouts | timego | go go1.26.1 | time\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := outsideFile
	outsideFile = f
	defer func() { outsideFile = old }()
	for pkg, want := range map[string]bool{
		"google.golang.org/grpc":       true,
		"google.golang.org/grpc/codes": true,
		"google.golang.org/grpcx":      false,
		"net/http":                     false,
		"time":                         false, // a go pin's packages are GOROOT's
	} {
		if _, ok := pinOf(pkg); ok != want {
			t.Errorf("pinOf(%q) = %v, want %v", pkg, ok, want)
		}
	}
	if p, _ := pinOf("google.golang.org/grpc/codes"); p.xoMod != "grpc" || p.version != "v1.79.2" || len(p.pkgs) != 2 {
		t.Errorf("pin = %+v", p)
	}
}

// TestMap: map.txt reads: no key mapped twice (-report refused the whole
// file on two html.EscapeString lines) and no wildcard key (decision 931;
// task #2343).
func TestMap(t *testing.T) {
	if _, err := readMap("map.txt"); err != nil {
		t.Fatal(err)
	}
}

// TestReadMapRefuses: a key mapped twice and a wildcard key are errors.
func TestReadMapRefuses(t *testing.T) {
	for _, c := range []string{"a.B = x\na.B = y\n", "a.T.* = x\n", "a.* = not planned: z\n"} {
		f := filepath.Join(t.TempDir(), "map.txt")
		if err := os.WriteFile(f, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := readMap(f); err == nil {
			t.Errorf("readMap(%q) = nil error, want one", c)
		}
	}
}

// TestMapGapOwners: every gap row names the std module that owns it,
// `gap(MODULE): what`, so stdcov counts it against that module only
// (task #2343: a net.Dialer gap dropped dns, netip and udp with the prelude).
func TestMapGapOwners(t *testing.T) {
	m, err := readMap("map.txt")
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range m {
		if !strings.HasPrefix(v, "gap") {
			continue
		}
		rest, ok := strings.CutPrefix(v, "gap(")
		mod, _, ok2 := strings.Cut(rest, "): ")
		if !ok || !ok2 {
			t.Errorf("%s = %s: want gap(MODULE): what", k, v)
			continue
		}
		if _, err := os.Stat(filepath.Join("..", "..", "std", filepath.FromSlash(mod)+".xo")); err != nil {
			t.Errorf("%s: gap owner %s is not a std module", k, mod)
		}
	}
}
