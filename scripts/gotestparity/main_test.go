package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSplitOwner: the first matching line owns a test; a package without
// lines keeps the old rule (every mapping module counts it); a bad line
// is refused (task #1785).
func TestSplitOwner(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "split.txt")
	os.WriteFile(f, []byte("# c\nnet *UDP* std/udp\nnet TestDNS* std/dns\nnet * std/prelude\n"), 0o644)
	s, err := testSplit(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ pkg, name, want string }{
		{"net", "TestWriteToUDP", "std/udp"},
		{"net", "TestDNSPacketSize", "std/dns"},
		{"net", "TestUDPDNS", "std/udp"},
		{"net", "TestDialTimeout", "std/prelude"},
		{"net/netip", "TestParseAddr", ""},
	} {
		if got := s.owner(c.pkg, c.name); got != c.want {
			t.Errorf("owner(%s, %s) = %q, want %q", c.pkg, c.name, got, c.want)
		}
	}
	for _, bad := range []string{"net TestX\n", "net TestX dns\n", "net [ std/dns\n"} {
		os.WriteFile(f, []byte(bad), 0o644)
		if _, err := testSplit(f); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}

// TestRepoSplitModules: every module testsplit.txt names exists, and each
// of its packages ends with a catch-all, so no test of a split package
// counts under several modules.
func TestRepoSplitModules(t *testing.T) {
	root := filepath.Join("..", "..")
	s, err := testSplit(filepath.Join(root, "scripts", "stdaudit", "testsplit.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s["net"]) == 0 {
		t.Fatal("no rules for net")
	}
	for pkg, rules := range s {
		for _, r := range rules {
			m := strings.TrimPrefix(r.mod, "std/")
			if m == "prelude" {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, "std", m+".xo")); err != nil {
				t.Errorf("%s %s: no module %s", pkg, r.glob, r.mod)
			}
		}
		if last := rules[len(rules)-1]; last.glob != "*" {
			t.Errorf("%s: last line %q is not the catch-all *", pkg, last.glob)
		}
	}
}
