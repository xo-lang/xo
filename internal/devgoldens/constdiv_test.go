package devgoldens

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// constDivProg: keep holds an owned Str across calls of q, which divides
// by constants only (neither 0 nor -1) and adds wrapping, and of r, which
// divides by its argument.
const constDivProg = `fn q(x: Int) -> Int { (x / 10000).wrapping_add(x % 7).wrapping_sub(x / -3) }

fn r(x: Int, y: Int) -> Int { x / y }

fn keep(s: Str, x: Int) -> Str {
  let a = q(x)
  let b = r(x, a + 1)
  s + "${a} ${b}"
}

fn main(os: Os) {
  let n = os.env.args().len()
  os.stdio.println(keep("n", n * 123457))
}
`

// TestConstDivNoLanding: a division by a constant other than 0 and -1
// cannot fault, so a function that only divides so is not one that may
// fault, and a caller holding an owned value across its call needs no
// landing pad there; a division by a variable still does (task #2218:
// num.digits8's `x / 10000` gave num.layout 6 of its 62 landings).
func TestConstDivNoLanding(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.xo"), []byte(constDivProg), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, "dev", "dump", "ssa", "--fn=keep", "--stage=rc", "."))
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "XO_CACHE_HOME="+filepath.Join(dir, "cache"))
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		t.Fatalf("xo dev dump ssa: %v\n%s%s", err, out.String(), errb.String())
	}
	var qline, rline string
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.Contains(l, "call q,") || strings.HasSuffix(strings.TrimSpace(l), "call q") {
			qline = l
		}
		if strings.Contains(l, "call r,") {
			rline = l
		}
	}
	if qline == "" || rline == "" {
		t.Fatalf("no call of q or r in keep's SSA:\n%s", out.String())
	}
	if strings.Contains(qline, "lands") {
		t.Errorf("the call of q, which divides only by constants other than 0 and -1, has a landing pad: %s", strings.TrimSpace(qline))
	}
	if !strings.Contains(rline, "lands") {
		t.Errorf("the call of r, which divides by a variable, has no landing pad: %s", strings.TrimSpace(rline))
	}
}
