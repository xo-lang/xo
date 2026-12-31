package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestDocMergedStdModule: `xo doc` of a std module merged with its
// implementation (decision 0588, std/merged.txt) shows its pub items
// only, as the checker exports them, and says how many it hides (task
// #1919, xo-lang/xo#9: `xo doc std/png` listed 83 declarations that are not pub,
// constants and helpers, before its 6 pub items: 963 lines; an agent found grepping
// for `pub` faster). The index is a golden (testdata/doc/png_index.md;
// XO_UPDATE_GOLDEN=1 rewrites it when std/png's API changes); `--all`
// still shows every declaration, and a declaration module that writes no
// `pub` (std/http, not merged) is still documented whole.
func TestDocMergedStdModule(t *testing.T) {
	t.Parallel()
	doc := func(args ...string) string {
		var out, errOut bytes.Buffer
		if code := run(t, append([]string{"doc"}, args...), &out, &errOut); code != 0 {
			t.Fatalf("xo doc %v: exit %d\n%s%s", args, code, out.String(), errOut.String())
		}
		return out.String()
	}
	got := doc("std/base64")
	// the header and the index: up to the first section
	head := got
	if i := strings.Index(got, "\n## Types"); i >= 0 {
		head = got[:i+1]
	}
	// the hidden count follows std/base64's internals, not its API
	if !regexp.MustCompile(`\n[1-9][0-9]* declarations that are not pub are not shown`).MatchString(head) {
		t.Errorf("xo doc std/base64: no note of the declarations it hides:\n%s", head)
	}
	head = regexp.MustCompile(`\n[0-9]+ declarations that are not pub`).ReplaceAllString(head, "\nN declarations that are not pub")
	golden := filepath.Join("testdata", "doc", "base64_index.md")
	if os.Getenv("XO_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(head), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if head != string(want) {
		t.Errorf("xo doc std/base64's index:\n%s\nwant (%s):\n%s", head, golden, want)
	}
	for _, private := range []string{"fn [`encode_with`", "fn [`alphabet`", "fn [`is_nl`"} {
		if strings.Contains(got, private) {
			t.Errorf("xo doc std/base64 shows %q, which is not pub", private)
		}
	}
	if all := doc("--all", "std/base64"); !strings.Contains(all, "encode_with") || strings.Contains(all, "not shown") {
		t.Errorf("xo doc --all std/base64: no encode_with, or a hidden note:\n%.600s", all)
	}
	if http := doc("std/http"); !strings.Contains(http, "type [`Router`]") || strings.Contains(http, "not shown") {
		t.Errorf("xo doc std/http (a declaration module, no pub): Router missing or a hidden note:\n%.600s", http)
	}
}
