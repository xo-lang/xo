package main

import "testing"

// TestNeedsNewerGo: the x509 corpora follow Go 1.27.4 (task #1065), so an
// older Go hands them to that toolchain, and a newer or development Go,
// or any other module, runs itself.
func TestNeedsNewerGo(t *testing.T) {
	for _, c := range []struct{ m, have, want string }{
		{"x509", "go1.26.11", "go1.27.4"},
		{"x509create", "go1.26.1", "go1.27.4"},
		{"x509", "go1.27.3", "go1.27.4"},
		{"x509", "go1.27.4", ""},
		{"x509", "go1.28rc1", ""},
		{"x509", "devel go1.28-abcdef", ""},
		{"x509keys", "go1.26.11", ""},
		{"json", "go1.26.11", ""},
	} {
		if got := needsNewerGo(c.m, c.have); got != c.want {
			t.Errorf("needsNewerGo(%q, %q) = %q, want %q", c.m, c.have, got, c.want)
		}
	}
}
