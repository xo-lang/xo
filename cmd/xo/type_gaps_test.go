package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestTypeConstructorsAndEffects: xo type resolves Some/Ok/Err to their
// variants (not an empty answer with exit 0), falls back to the
// expression type where an identifier has no declaration (an effect
// label in a closure's uses), and exits 1 with an error when there is
// nothing there (task #2470).
func TestTypeConstructorsAndEffects(t *testing.T) {
	t.Parallel()
	prog := `// gap
fn make(x: Int) -> Option[Int] uses net.dial {
  Some(x)
}

fn res(x: Int) -> Result[Int, Str] uses clock {
  if x > 0 { Ok(x) } else { Err("no") }
}

fn main(os: Os) uses stdio {
  let f = fn() uses net.dial {
    make(1)
  }
  match make(1) {
    Some(v) => os.stdio.println("${v}")
    None => {}
  }
  match res(2) {
    Ok(v) => os.stdio.println("${v}")
    Err(e) => os.stdio.println(e)
  }
  let _ = f
}
`
	dir := writeFiles(t, map[string]string{"main.xo": prog})
	file := filepath.Join(dir, "main.xo")
	pos := func(tok string) string {
		t.Helper()
		off := strings.Index(prog, tok)
		if off < 0 {
			t.Fatalf("token %q not in program", tok)
		}
		line, col := 1, 1
		for i := 0; i < off; i++ {
			if prog[i] == '\n' {
				line++
				col = 1
			} else {
				col++
			}
		}
		return file + ":" + strconv.Itoa(line) + ":" + strconv.Itoa(col)
	}
	for _, tok := range []string{"Some(x)", `Ok(x)`, `Err("no")`} {
		ty := agentJSON(t, 0, "type", pos(tok))
		sig, _ := ty["signature"].(string)
		if sig == "" {
			t.Errorf("type at %s = %v: want the variant", tok, ty)
		}
	}
	// an effect label in a closure's uses has no declaration: the
	// expression's type (as hover falls back) or exit 1 with an error
	var out, errOut bytes.Buffer
	code := run(t, []string{"type", "--json", pos("net.dial {\n    make")}, &out, &errOut)
	if code == 0 {
		var v map[string]any
		if err := json.Unmarshal(out.Bytes(), &v); err != nil || v["signature"].(string) == "" {
			t.Errorf("type at effect label: empty or bad answer %q: %v", out.String(), err)
		}
	} else if code != 1 || strings.TrimSpace(out.String()+errOut.String()) == "" {
		t.Errorf("type at effect label: exit %d, want 0 with a type or 1 with an error: %s%s", code, out.String(), errOut.String())
	}
	// std/amqp.xo: a local's type prints amqp.ConnState, not its effect
	// parameter row; Some(x) is the prelude's variant; the effect label
	// in the closure's uses falls back to the expression type (task
	// #2470, after #2465 checks the std module)
	amqp := filepath.Join(repoRoot, "std", "amqp.xo")
	loc := agentJSON(t, 0, "type", amqp+":557:9")
	if sig, _ := loc["signature"].(string); sig != "s: amqp.ConnState" {
		t.Errorf("type of s at amqp.xo:557:9 = %q, want %q", sig, "s: amqp.ConnState")
	}
	some := agentJSON(t, 0, "type", amqp+":627:17")
	if sig, _ := some["signature"].(string); sig == "" || !strings.Contains(sig, "Some") {
		t.Errorf("type of Some at amqp.xo:627:17 = %v", some)
	}
	eff := agentJSON(t, 0, "type", amqp+":614:77")
	if sig, _ := eff["signature"].(string); sig == "" {
		t.Errorf("type of net at amqp.xo:614:77 = %v", eff)
	}
	// nothing at the position: exit 1, a non-empty error
	out.Reset()
	errOut.Reset()
	if code := run(t, []string{"type", "--json", file + ":1:1"}, &out, &errOut); code != 1 || strings.TrimSpace(out.String()+errOut.String()) == "" {
		t.Errorf("type at an empty position: exit %d, want 1 with an error: %s%s", code, out.String(), errOut.String())
	}
}
