package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDefBareNameSeveralStdModules: a bare name that the program does not
// declare but several std modules do (`encode`: std/base32, std/base64)
// is answered with every std declaration, each with its module and file,
// not "no declaration named encode; did you mean ..." with exit 1 (task
// #834; #820 fell back to grep). refs answers the same way, and
// MODULE.NAME still names one.
func TestDefBareNameSeveralStdModules(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "xo.mod"), []byte("module example.com/ambig\n\nxo 0.55\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte("fn main() {\n  println(\"hi\")\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run1 := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, append(args, "--dir="+dir), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	for _, cmd := range []string{"def", "doc"} {
		code, out, errOut := run1(cmd, "encode")
		if code != 0 {
			t.Fatalf("xo %s encode = %d, want 0 with every std match\nstdout:\n%s\nstderr:\n%s", cmd, code, out, errOut)
		}
		for _, want := range []string{"std/jsonrpc.xo:", "std/base64.xo:"} {
			if !strings.Contains(out, want) {
				t.Errorf("xo %s encode: no %s match\n%s", cmd, want, out)
			}
		}
	}
	code, out, errOut := run1("refs", "encode")
	if code != 0 || !strings.Contains(out, "std/jsonrpc.xo:") || !strings.Contains(out, "std/base64.xo:") {
		t.Errorf("xo refs encode = %d, want both std declarations\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	code, out, errOut = run1("def", "base64.encode")
	if code != 0 || !strings.Contains(out, "std/base64.xo:") || strings.Contains(out, "std/jsonrpc.xo:") {
		t.Errorf("xo def base64.encode = %d, want base64's alone\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	// a name no std module declares still misses
	if code, out, errOut := run1("def", "no_such_name_834"); code != 1 {
		t.Errorf("xo def no_such_name_834 = %d, want 1\n%s%s", code, out, errOut)
	}
}

// TestRefsAmbiguousMemberNamesModules: a Type.member two modules declare
// (std/native/llrt's tls12.Client.rin and tls13.Client.rin) is refused
// with a list that names each one apart, MODULE.Type.member, and each
// listed name is answered (task #2006: the list was
// ["Client.rin","Client.rin"], which named neither).
func TestRefsAmbiguousMemberNamesModules(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"xo.mod":  "module example.com/twin\n\nxo 0.55\n",
		"a/a.xo":  "pub struct Client {\n  pub rin: Int\n}\n\npub fn get(c: Client) -> Int { c.rin }\n",
		"b/b.xo":  "pub struct Client {\n  pub rin: Int\n}\n\npub fn get(c: Client) -> Int { c.rin + 1 }\n",
		"main.xo": "use example.com/twin/a\nuse example.com/twin/b\n\nfn main(os: Os) {\n  os.stdio.println(\"${a.get(a.Client{rin: 1}) + b.get(b.Client{rin: 2})}\")\n}\n",
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run1 := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, append(args, "--dir="+dir), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	code, out, errOut := run1("refs", "Client.rin")
	if code == 0 {
		t.Fatalf("xo refs Client.rin = 0, want a refusal naming both\nstdout:\n%s", out)
	}
	if !strings.Contains(errOut, `["a.Client.rin","b.Client.rin"]`) {
		t.Errorf("xo refs Client.rin: the choices do not name each module\nstderr:\n%s", errOut)
	}
	for _, q := range []string{"a.Client.rin", "b.Client.rin"} {
		code, out, errOut := run1("refs", q)
		if code != 0 || !strings.Contains(out, "(declaration)") {
			t.Errorf("xo refs %s = %d, want its references\nstdout:\n%s\nstderr:\n%s", q, code, out, errOut)
		}
	}
	// a value's name (c.rin, as an agent asking for every writer of a
	// field types it) answers every member named rin, by name: there is
	// no c's type to ask by, so the answer says so first (task #2059;
	// #2058 refused it with a hint that named each field apart)
	code, out, errOut = run1("refs", "c.rin")
	if code != 0 {
		t.Fatalf("xo refs c.rin = %d, want every member named rin\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	for _, want := range []string{"answered by name", "a.Client.rin", "b.Client.rin"} {
		if !strings.Contains(out, want) {
			t.Errorf("xo refs c.rin: no %q in the answer\n%s", want, out)
		}
	}
	// a member name no declaration has still misses, exit 1
	if code, out, errOut := run1("refs", "c.no_such_member_2059"); code != 1 {
		t.Errorf("xo refs c.no_such_member_2059 = %d, want 1\n%s%s", code, out, errOut)
	}
}

// TestRefsVariableReceiverMember: `xo refs c.rin` where c is a variable
// (not a type) answers every member named rin, with a note that the
// answer is by name, not by c's type; a type receiver still answers by
// the type, and a name no member has still misses with exit 1 (task
// #2059: an agent asking for every writer of a field writes the value's
// name).
func TestRefsVariableReceiverMember(t *testing.T) {
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module example.com/varrecv\n\nxo 0.55\n",
		"main.xo": "struct Client {\n  rin: Int\n}\n\nfn get(c: Client) -> Int { c.rin }\n\nfn main(os: Os) {\n  os.stdio.println(\"${get(Client{rin: 1})}\")\n}\n",
	})
	run1 := func(args ...string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := run(t, append(args, "--dir="+dir), &out, &errOut)
		return code, out.String(), errOut.String()
	}
	code, out, errOut := run1("refs", "c.rin")
	if code != 0 {
		t.Fatalf("xo refs c.rin = %d, want the field's references\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	for _, want := range []string{"answered by name", "Client.rin"} {
		if !strings.Contains(out, want) {
			t.Errorf("xo refs c.rin: no %q in the answer\n%s", want, out)
		}
	}
	if n := strings.Count(out, "(declaration)"); n != 1 {
		t.Errorf("xo refs c.rin: %d declarations marked, want 1\n%s", n, out)
	}
	// the type receiver is unchanged
	code, out, errOut = run1("refs", "Client.rin")
	if code != 0 || !strings.Contains(out, "(declaration)") || strings.Contains(out, "answered by name") {
		t.Errorf("xo refs Client.rin = %d, want its references by type\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
	}
	// a member name no declaration has still misses
	if code, out, errOut := run1("refs", "c.no_such_member_2059"); code != 1 {
		t.Errorf("xo refs c.no_such_member_2059 = %d, want 1\n%s%s", code, out, errOut)
	}
}
