package main

// Part 6 of task #1643: net/http's TestShouldCopyHeaderOnRedirect
// (client_test.go) through the client's redirect rule
// (std/native/llrt/http1.xo copy_on_redirect). Go's
// shouldCopyHeaderOnRedirect is unexported (the test reaches it through
// export_test.go), so a row's answer is the test's own want, the value
// Go's test asserts for it.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type redirRow struct {
	From, To string
	Want     bool
}

func redirectInputs(dir string) ([]redirRow, error) {
	fset := token.NewFileSet()
	ct, err := parser.ParseFile(fset, filepath.Join(dir, "client_test.go"), nil, 0)
	if err != nil {
		return nil, err
	}
	tl := testsLit(funcBody(ct, "TestShouldCopyHeaderOnRedirect"))
	if tl == nil {
		return nil, fmt.Errorf("TestShouldCopyHeaderOnRedirect has no tests literal")
	}
	var rows []redirRow
	for _, e := range tl.Elts {
		el := e.(*ast.CompositeLit)
		a, ok1 := strExpr(el.Elts[0])
		b, ok2 := strExpr(el.Elts[1])
		w, ok3 := el.Elts[2].(*ast.Ident)
		if !ok1 || !ok2 || !ok3 {
			return nil, fmt.Errorf("TestShouldCopyHeaderOnRedirect: a row is not literal")
		}
		rows = append(rows, redirRow{From: a, To: b, Want: w.Name == "true"})
	}
	return rows, nil
}

const redirBegin = "// BEGIN scripts/httpgotests redirect rows"
const redirEnd = "// END scripts/httpgotests redirect rows"

func redirBlock(rows []redirRow, goVersion string) string {
	var b strings.Builder
	b.WriteString(redirBegin + "\n")
	fmt.Fprintf(&b, `// net/http's TestShouldCopyHeaderOnRedirect (%s; Go's net/http tests
// are Copyright 2009 The Go Authors, BSD-style license) through
// copy_on_redirect (task #1643, part 6): whether a redirect from the
// first URL to the second keeps Authorization and cookies. Go's
// shouldCopyHeaderOnRedirect is unexported, so each want is the one Go's
// test asserts. Do not edit: regenerate with go run ./scripts/httpgotests
// -write.

/// (initial URL, redirect URL, Go's answer)
const RD_GO: List[(Str, Str, Bool)] = [
`, goVersion)
	for _, r := range rows {
		fmt.Fprintf(&b, "  // go: TestShouldCopyHeaderOnRedirect\n  (%s, %s, %t),\n", xoStr(r.From), xoStr(r.To), r.Want)
	}
	b.WriteString(`]

/// The host field of an absolute URL (between "//" and the next "/").
fn rd_host(u: Str) -> Str {
  let rest = match u.find("//") {
    Some(i) => u[i + 2..]
    None => u
  }
  match rest.find("/") {
    Some(i) => rest[..i]
    None => rest
  }
}

test "net/http's TestShouldCopyHeaderOnRedirect agrees with copy_on_redirect (task #1643)" {
  var bad: List[Str] = []
  for r in RD_GO {
    if copy_on_redirect(rd_host(r.0), rd_host(r.1)) != r.2 {
      bad.push("${r.0} => ${r.1}: Go ${r.2}")
    }
  }
  expect(bad) == []
}
`)
	b.WriteString(redirEnd + "\n")
	return b.String()
}

// runRedirect writes the rows into std/native/llrt/http1_test.xo's
// marked block (appended the first time).
func runRedirect(root, dir, goVersion string, write bool) error {
	rows, err := redirectInputs(dir)
	if err != nil {
		return err
	}
	block := redirBlock(rows, goVersion)
	if !write {
		fmt.Print(block)
		return nil
	}
	p := filepath.Join(root, "std", "native", "llrt", "http1_test.xo")
	old, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	s := string(old)
	i, j := strings.Index(s, redirBegin), strings.Index(s, redirEnd)
	switch {
	case i < 0 && j < 0:
		s = strings.TrimRight(s, "\n") + "\n\n" + block
	case i >= 0 && j > i:
		s = s[:i] + block + s[j+len(redirEnd)+1:]
	default:
		return fmt.Errorf("%s: unbalanced %q markers", p, redirBegin)
	}
	return os.WriteFile(p, []byte(s), 0o644)
}
