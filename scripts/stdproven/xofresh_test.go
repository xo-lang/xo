package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeXo writes an executable that answers `version --json` with key.
func fakeXo(t *testing.T, key string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "xo")
	body := "#!/bin/sh\necho '{\"version\":\"0.0.0\",\"commit\":\"c0ffee\",\"dirty\":false,\"source_key\":\"" + key + "\"}'\n"
	if err := os.WriteFile(p, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestFreshXo (task #2054): a stale $XO_CLI is refused before a run, and
// bin/xo is made the tree's (xotool.Ensure) on every run, failing as a
// toolchain error when it cannot be.
func TestFreshXo(t *testing.T) {
	saveKey, saveEnsure := treeKey, ensureXo
	defer func() { treeKey, ensureXo = saveKey, saveEnsure }()
	const tree = "0123456789abcdef"
	treeKey = func(string) (string, error) { return tree, nil }
	ensured := 0
	ensureXo = func(root string, _ io.Writer) (string, error) {
		ensured++
		return filepath.Join(root, "bin", "xo"), nil
	}

	t.Setenv("XO_CLI", fakeXo(t, "fedcba9876543210"))
	err := freshXo("/tree", io.Discard)
	if err == nil || !strings.Contains(err.Error(), "XO_CLI is stale") || !strings.Contains(err.Error(), "fedcba9876543210") {
		t.Errorf("stale XO_CLI: err = %v, want refused naming its key", err)
	}

	t.Setenv("XO_CLI", fakeXo(t, tree))
	if err := freshXo("/tree", io.Discard); err != nil {
		t.Errorf("current XO_CLI: %v", err)
	}

	t.Setenv("XO_CLI", "")
	before := ensured
	if err := freshXo("/tree", io.Discard); err != nil || ensured != before+1 {
		t.Errorf("no XO_CLI: err %v, Ensure calls %d, want bin/xo ensured once", err, ensured-before)
	}

	ensureXo = func(string, io.Writer) (string, error) { return "", errors.New("no seed") }
	if err := freshXo("/tree", io.Discard); err == nil || !strings.HasPrefix(err.Error(), "toolchain:") {
		t.Errorf("bin/xo not rebuildable: err = %v, want a toolchain error", err)
	}
}

// TestToolchainFailure: xo's diagnostic for a std file is a toolchain
// failure (ds-3's websocket interop, 2026-12-12); a failing check of the
// module's own behavior is not.
func TestToolchainFailure(t *testing.T) {
	for _, c := range []struct {
		out  string
		want bool
	}{
		{"building\nstd/native/log.xo:41:5: error XO0702: `caller` is not an effect\n", true},
		{"/work/x/std/websocket.xo:3:1: error XO0401: undefined: f\n", true},
		{"--- FAIL: echo frames (websocket_test.xo:10:1)\n    expect 3 == 4\n", false},
		{"interop: 12 of 13 cases agree; case 7: Go closed, Xo sent 1002\n", false},
		{"cmd/app/main.xo:3:1: error XO0401: undefined: f\n", false},
	} {
		if got := toolchainFailure(c.out) != ""; got != c.want {
			t.Errorf("toolchainFailure(%q) = %v, want %v", c.out, got, c.want)
		}
	}
}
