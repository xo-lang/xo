package main

import (
	"os/exec"
	"strings"
	"testing"
)

// TestReferencePortable: the reference answers with Go's portable
// algorithms throughout, so a function that calls exp or log inside gives
// the bits of the portable exp and log the reference answers for them.
// pow called math.Pow, whose Exp is assembly on arm64 and amd64 (fused
// c = r - t*p), while exp was a portable copy: the prelude fuzz compared
// Xo's pow against 0x40a8754b01a0a384 at this input, which the portable
// pow.go answers 0x40a8754b01a0a383, as std does (task #2200, xw decision
// #888). Task #1439's exp row stays the correctly rounded ...27a. The
// program runs as the fuzz harness runs it (go run, which rebuilds it
// with fusion off), since the test binary itself is built with fusion on.
func TestReferencePortable(t *testing.T) {
	cases := []struct{ kind, in, want string }{
		{"pow", "3fe000000001b7b4c027397829cbc14e", "40a8754b01a0a383"},
		{"exp", "3fd1338cc5ba2a28", "3ff4ef06a864b870"},
		{"exp", "3feecd6627e5b567", "4004f288fd75527a"},
	}
	var in strings.Builder
	for i, c := range cases {
		in.WriteString(strings.Join([]string{string(rune('a' + i)), c.kind, c.in}, " ") + "\n")
	}
	cmd := exec.Command("go", "run", ".")
	cmd.Stdin = strings.NewReader(in.String())
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run .: %v\n%s", err, out)
	}
	got := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f := strings.Fields(l); len(f) == 2 {
			got[f[0]] = f[1]
		}
	}
	for i, c := range cases {
		if g := got[string(rune('a'+i))]; g != c.want {
			t.Errorf("%s %s = %q, want %s\n%s", c.kind, c.in, g, c.want, out)
		}
	}
}
