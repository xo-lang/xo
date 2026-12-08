package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A perf row that replaces one from another host or arch says so (task
// #1748, after #1747 read an arm64 row against an amd64 one as a regression).
func TestPerfMachine(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "perf.md")
	if got := perfMachine(p, "m", "linux/amd64 host", "linux/amd64"); got != "arch: linux/amd64\n" {
		t.Errorf("no previous file: %q", got)
	}
	write := func(head string) {
		if err := os.WriteFile(p, []byte("kind: perf\n"+head+"command: x\n\n| table |\nhost: not a header\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ head, want string }{
		{"host: linux/amd64 host\narch: linux/amd64\n", "arch: linux/amd64\n"},
		{"host: linux/amd64 host\n", "arch: linux/amd64\n"}, // an older file without arch: on the same host
		{"host: linux/arm64 host 1\n", "arch: linux/amd64\nreplaces: a row from linux/arm64 host 1, another machine: not comparable with this one (task #1748)\n"},
		{"host: linux/amd64 host\narch: linux/arm64\n", "arch: linux/amd64\nreplaces: a row from linux/amd64 host (linux/arm64), another machine: not comparable with this one (task #1748)\n"},
	} {
		write(tc.head)
		if got := perfMachine(p, "m", "linux/amd64 host", "linux/amd64"); got != tc.want {
			t.Errorf("after %q: got %q, want %q", tc.head, got, tc.want)
		}
	}
}
