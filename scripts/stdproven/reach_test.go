package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestReachedRT: an rt file counts as reached when its name is a function
// label prefix in the kept assembly (decision 0789): jwt's test binary
// holds _xo_f_bigmod_2e... labels, otp's none (2026-12-06).
func TestReachedRT(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(root, rel)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("std/native/llrt/bigmod.xo", "// owner: rt\npub fn add() {}\n")
	write("std/native/llrt/tls13.xo", "// owner: tls\npub fn x() {}\n")
	write("std/native/llrt/cpu.xo", "// owner: rt\npub fn y() {}\n")
	write("std/native/llrt/bigmod_test.xo", "// owner: rt\n")
	rt, err := rtFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(rt) != 2 || rt["bigmod"] != "std/native/llrt/bigmod.xo" || rt["cpu"] != "std/native/llrt/cpu.xo" {
		t.Fatalf("rtFiles = %v, want bigmod and cpu", rt)
	}
	write("c1/arm64/p1.s", "_xo_f_bigmod_2eadd__plain:\n\tret\n_xo_f_tls13_2ex:\n\tret\n")
	write("c1/arm64/p2.s", "_xo_f_main_2emain:\n\tbl _xo_f_cpu_2ey\n")
	got, err := reachedRT(filepath.Join(root, "c1"), rt)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "std/native/llrt/bigmod.xo" {
		t.Errorf("reachedRT = %v, want only bigmod.xo (cpu is called, not defined: its label is not at a line start)", got)
	}
}

// TestSetReach: the reach: line goes after host:, replaces an earlier one,
// and an empty reach is `reach:` (reaches no rt file).
func TestSetReach(t *testing.T) {
	in := "kind: scaling\nmodule: m\nresult: pass\ncommit: abc\nsource: s\ndate: d\nhost: h\ncommand: c\nmeasure: x\n\nbody\n"
	got, err := setReach(in, "std/native/llrt/bigmod.xo")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "host: h\nreach: std/native/llrt/bigmod.xo\ncommand: c\n") || !strings.HasSuffix(got, "\n\nbody\n") {
		t.Errorf("setReach =\n%s", got)
	}
	again, _ := setReach(got, "")
	if strings.Count(again, "reach:") != 1 || !strings.Contains(again, "host: h\nreach:\ncommand: c\n") {
		t.Errorf("setReach twice =\n%s", again)
	}
	if _, err := setReach("kind: x\n\nbody\n", "a"); err == nil {
		t.Errorf("setReach with no host: line: no error")
	}
}

// TestFuzzTestFile: a fuzz row's program is the test file its measure
// names when it names one (mime's harnesses live in std/testing_test.xo),
// else the module's own tests.
func TestFuzzTestFile(t *testing.T) {
	for _, c := range []struct{ text, want string }{
		{"kind: fuzz\nmeasure: std/testing_test.xo 285000 cases per backend\n", "testing"},
		{"kind: fuzz\nmeasure: TestMimeFuzz 1000000 cases per backend\n", ""},
	} {
		got := ""
		if m := fuzzTestFile.FindStringSubmatch(c.text); m != nil {
			got = m[1]
		}
		if got != c.want {
			t.Errorf("fuzzTestFile on %q = %q, want %q", c.text, got, c.want)
		}
	}
}
