package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The xo mcp check and query tools of decision 0836 stage (b) keep the
// command line's answer while the files its check read are unchanged on
// disk (the addendum: the command reports them through
// XO_INTERNAL_MCP_READS). A server that keeps nothing
// (XO_INTERNAL_MCP_KEEP=off) is the reference: these tests ask both the
// same questions and require the same text.

// toolText calls a tool and returns its text content as the server wrote
// it, and isError.
func (c *mcpClient) toolText(name string, args map[string]any) (string, bool) {
	c.t.Helper()
	r := c.call("tools/call", map[string]any{"name": name, "arguments": args})
	content := r["content"].([]any)
	return content[0].(map[string]any)["text"].(string), r["isError"] == true
}

type mcpCall struct {
	name string
	args map[string]any
}

// mcpInit starts xo mcp in dir with env and initializes it.
func mcpInit(t *testing.T, dir string, env ...string) (*mcpClient, func() (int, string)) {
	t.Helper()
	c, wait := startMCPEnv(t, dir, env...)
	c.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	return c, wait
}

// sameAsUnkept asks the server in dirA and one that keeps nothing in dirB
// (a copy, when the calls write files) the calls in order and requires
// each answer's text and isError to be equal.
func sameAsUnkept(t *testing.T, dirA, dirB string, calls []mcpCall) {
	t.Helper()
	kept, waitKept := mcpInit(t, dirA)
	defer waitKept()
	unkept, waitUnkept := mcpInit(t, dirB, "XO_INTERNAL_MCP_KEEP=off")
	defer waitUnkept()
	for _, c := range calls {
		a, aErr := kept.toolText(c.name, c.args)
		b, bErr := unkept.toolText(c.name, c.args)
		desc, _ := json.Marshal(c.args)
		if a != b || aErr != bErr {
			t.Errorf("%s %s:\nkept   (isError %v): %s\nunkept (isError %v): %s", c.name, desc, aErr, a, bErr, b)
		}
	}
}

var mcpCheckFiles = func() map[string]string {
	m := map[string]string{
		// an error
		"bad/main.xo": knownErrorModule,
		// an error with a machine fix
		"fixme/main.xo": "fn main(os: Os) uses stdio {\n  let unused = 1\n  os.stdio.println(\"hi\")\n}\n",
	}
	for k, v := range mcpLookupFiles {
		m[k] = v
	}
	return m
}()

func TestMCPCheckQueryMatchChild(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, mcpCheckFiles)
	l, c := at(t, mcpLookupFiles["app/main.xo"], "lib.greet(\"x\")", 4)
	pos := "app/main.xo:" + strconv.Itoa(l) + ":" + strconv.Itoa(c)
	calls := []mcpCall{
		{"check", map[string]any{"dirs": []string{"app"}}},
		{"check", map[string]any{"dirs": []string{"lib"}}},
		{"check", map[string]any{"dirs": []string{"bad"}}},
		{"check", map[string]any{"dirs": []string{"fixme"}}},
		{"check", map[string]any{"dirs": []string{"."}}},
		{"check", map[string]any{"dirs": []string{"app", "lib"}, "no_gc": true}},
		// the kept answer
		{"check", map[string]any{"dirs": []string{"app"}}},
		{"check", map[string]any{"dirs": []string{"bad"}}},
		{"check", map[string]any{"dirs": []string{"nosuchdir"}}},
		{"check", map[string]any{"dirs": []string{"./..."}}},
		{"query", map[string]any{"kind": "def", "arg": "greet"}},
		{"query", map[string]any{"kind": "def", "arg": "Greeting.text"}},
		{"query", map[string]any{"kind": "type", "arg": pos}},
		// the kept answer
		{"query", map[string]any{"kind": "type", "arg": pos}},
		{"query", map[string]any{"kind": "holes"}},
		{"query", map[string]any{"kind": "callers", "arg": "lib.greet"}},
		{"query", map[string]any{"kind": "effects", "arg": "lib.note"}},
		{"query", map[string]any{"kind": "api", "arg": "lib"}},
		{"query", map[string]any{"kind": "deps", "arg": "app"}},
		{"query", map[string]any{"kind": "hash", "arg": "greet", "dir": "lib"}},
		{"query", map[string]any{"kind": "def", "arg": "nosuch"}},
		{"query", map[string]any{"kind": "type", "arg": "app/main.xo:99:1"}},
		{"query", map[string]any{"kind": "bogus"}},
	}
	sameAsUnkept(t, dir, dir, calls)

	// fix=true writes files: each server its own copy
	fixA := writeFiles(t, mcpCheckFiles)
	fixB := writeFiles(t, mcpCheckFiles)
	sameAsUnkept(t, fixA, fixB, []mcpCall{
		{"check", map[string]any{"dirs": []string{"fixme"}}},
		{"check", map[string]any{"dirs": []string{"fixme"}, "fix": true}},
		// after the fix, from the files it wrote
		{"check", map[string]any{"dirs": []string{"fixme"}}},
	})

	// a workspace of two modules
	ws := writeFiles(t, map[string]string{
		"xo.work":        "xo preview\nuse ./app\nuse ./lib\n",
		"app/xo.mod":     "module example.com/app\nedition preview\n",
		"app/main/m.xo":  "use example.com/lib/num\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${num.two()}\")\n}\n",
		"lib/xo.mod":     "module example.com/lib\nedition preview\n",
		"lib/num/num.xo": "pub fn two() -> Int {\n  2\n}\n",
	})
	sameAsUnkept(t, ws, ws, []mcpCall{
		{"check", map[string]any{"dirs": []string{"app/main"}}},
		{"check", map[string]any{"dirs": []string{"lib/num"}}},
		{"check", map[string]any{"dirs": []string{"."}}},
		{"query", map[string]any{"kind": "def", "arg": "num.two"}},
		{"query", map[string]any{"kind": "callers", "arg": "num.two", "dir": "lib/num"}},
	})
}

// TestMCPCheckSeesDiskEdit: a file changed on disk between two calls is
// read by the second (decision 0836 point 2, for the kept check answers
// and query programs): an edit in an imported package, a new file in the
// checked one, and the edit undone.
func TestMCPCheckSeesDiskEdit(t *testing.T) {
	t.Parallel()
	dir := writeFiles(t, mcpLookupFiles)
	c, wait := mcpInit(t, dir)
	defer wait()
	check := func(why string) map[string]any {
		t.Helper()
		got, isErr := c.tool("check", map[string]any{"dirs": []string{"app"}})
		if isErr {
			t.Fatalf("check app (%s): %v", why, got)
		}
		return got
	}
	def := func(why string) string {
		t.Helper()
		got, isErr := c.toolText("query", map[string]any{"kind": "def", "arg": "greet"})
		if isErr {
			t.Fatalf("query def greet (%s): %v", why, got)
		}
		return got
	}
	errs := func(m map[string]any) float64 { return m["errors"].(float64) }
	if e := errs(check("before")); e != 0 {
		t.Fatalf("check app before an edit: %v errors", e)
	}
	if e := errs(check("repeated")); e != 0 {
		t.Fatalf("check app repeated: %v errors", e)
	}
	if d := def("before"); !strings.Contains(d, "name: Str") {
		t.Fatalf("query def greet before an edit: %s", d)
	}
	if d := def("repeated"); !strings.Contains(d, "name: Str") {
		t.Fatalf("query def greet repeated: %s", d)
	}

	// greet renamed in lib, which app imports: app's check fails, and
	// the query finds no greet
	libPath := filepath.Join(dir, "lib", "lib.xo")
	lib := mcpLookupFiles["lib/lib.xo"]
	write := func(p, src string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(libPath, strings.Replace(lib, "pub fn greet(name: Str)", "pub fn greet_renamed(name: Str)", 1))
	if e := errs(check("greet renamed in lib")); e == 0 {
		t.Errorf("check app after lib's greet was renamed on disk: no error")
	}
	if got, isErr := c.toolText("query", map[string]any{"kind": "def", "arg": "greet"}); !isErr {
		t.Errorf("query def greet after it was renamed on disk: %s", got)
	}

	// back as it was, with its doc comment edited
	write(libPath, strings.Replace(lib, "/// greet: the greeting for name.", "/// greet: edited on disk.", 1))
	if e := errs(check("greet back")); e != 0 {
		t.Errorf("check app after lib's greet came back: %v errors", e)
	}
	if d := def("doc edited"); !strings.Contains(d, "edited on disk") {
		t.Errorf("query def greet after its doc comment was edited on disk: %s", d)
	}

	// a new file with an error in the checked directory
	extra := filepath.Join(dir, "app", "extra.xo")
	write(extra, "fn extra() -> Int {\n  \"not an int\"\n}\n")
	if e := errs(check("a new file")); e == 0 {
		t.Errorf("check app after a new file with an error: no error")
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	if e := errs(check("the new file removed")); e != 0 {
		t.Errorf("check app after the new file was removed: %v errors", e)
	}
}

// TestMCPCheckSeesOtherModuleEdit: an edit to a file of another module
// of the workspace, which the checked package imports, makes the next
// check run the command again (the stamp covers every directory the
// command's check read, not only the named one).
func TestMCPCheckSeesOtherModuleEdit(t *testing.T) {
	t.Parallel()
	num := "pub fn two() -> Int {\n  2\n}\n"
	ws := writeFiles(t, map[string]string{
		"xo.work":        "xo preview\nuse ./app\nuse ./lib\n",
		"app/xo.mod":     "module example.com/app\nedition preview\n",
		"app/main/m.xo":  "use example.com/lib/num\n\nfn main(os: Os) uses stdio {\n  os.stdio.println(\"${num.two()}\")\n}\n",
		"lib/xo.mod":     "module example.com/lib\nedition preview\n",
		"lib/num/num.xo": num,
	})
	c, wait := mcpInit(t, ws)
	defer wait()
	errs := func(why string) float64 {
		t.Helper()
		got, isErr := c.tool("check", map[string]any{"dirs": []string{"app/main"}})
		if isErr {
			t.Fatalf("check app/main (%s): %v", why, got)
		}
		return got["errors"].(float64)
	}
	if e := errs("before"); e != 0 {
		t.Fatalf("check app/main before an edit: %v errors", e)
	}
	if e := errs("repeated"); e != 0 {
		t.Fatalf("check app/main repeated: %v errors", e)
	}
	p := filepath.Join(ws, "lib", "num", "num.xo")
	if err := os.WriteFile(p, []byte(strings.Replace(num, "pub fn two()", "pub fn two_renamed()", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if e := errs("lib's two renamed"); e == 0 {
		t.Errorf("check app/main after example.com/lib's num.two was renamed on disk: no error")
	}
	if err := os.WriteFile(p, []byte(num), 0o644); err != nil {
		t.Fatal(err)
	}
	if e := errs("lib's two back"); e != 0 {
		t.Errorf("check app/main after num.two came back: %v errors", e)
	}
}
