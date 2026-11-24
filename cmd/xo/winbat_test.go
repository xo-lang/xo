package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The child prints each of its arguments followed by a NUL, as the child
// of Rust's tests/ui/std/windows-bat-args.rs does.
const winBatChild = `fn main(os: Os) {
  var out = BytesBuilder.new()
  for a in os.env.args() {
    out.write(a.bytes())
    out.write_byte(0)
  }
  os.stdio.write(out.freeze()).ignore_err("the test reads what arrived")
}
`

// The parent runs every case through each batch file with os.proc.run and
// compares what the child got. The cases are Rust's (tests/ui/std/
// windows-bat-args.rs, Rust 1.83.0; Copyright the Rust Project Developers,
// MIT or Apache-2.0) plus the owner's report's (an argument with a quote
// and an ampersand, and %VAR%).
const winBatParent = `fn nul_split(b: Bytes) -> List[Str] {
  var out: List[Str] = []
  var cur = BytesBuilder.new()
  for x in b {
    if x == 0 {
      out.push(cur.freeze().to_str_lossy())
      cur = BytesBuilder.new()
    } else {
      cur.write_byte(x)
    }
  }
  // the third batch file passes nine quoted arguments: the empty ones at the end are its own
  while out.len() > 0 && out[out.len() - 1] == "" {
    let _ = out.pop()
  }
  out
}

fn trimmed(args: List[Str]) -> List[Str] {
  var a = args
  while a.len() > 0 && a[a.len() - 1] == "" {
    let _ = a.pop()
  }
  a
}

fn main(os: Os) {
  // by path: a bare name is looked up in PATH only, as Go's exec.LookPath
  let bats = [".\\args1.bat", ".\\args2.bat", ".\\args3.bat", ".\\args1.bat .. ", ".\\ARGS4.CMD"]
  let cases: List[List[Str]] = [
    ["a", "b"],
    ["c is for cat", "d is for dog"],
    ["\"", " \""],
    ["\\", "\\"],
    [">file.txt"],
    ["whoami.exe"],
    ["&a.exe"],
    ["&echo hello "],
    ["&echo hello", "&whoami", ">file.txt"],
    ["!TMP!"],
    ["key=value"],
    ["\"key=value\""],
    ["key = value"],
    ["key=[\"value\"]"],
    ["", "a=b"],
    ["key=\"foo bar\""],
    ["key=[\"my_value]"],
    ["key=[\"my_value\",\"other-value\"]"],
    ["key\\=value"],
    ["key=\"&whoami\""],
    ["key=\"value\"=5"],
    ["key=[\">file.txt\"]"],
    ["%hello"],
    ["%PATH%"],
    ["%%cd:~,%"],
    ["%PATH%PATH%"],
    ["\">file.txt"],
    ["abc\"&echo hello"],
    ["123\">file.txt"],
    ["\"&echo hello&whoami.exe"],
    ["hello^\"world", "hello &echo oh no >file.txt"],
    // the owner's report: a second command and a variable
    ["x\" & echo INJECTED > file.txt & rem \""],
    ["%USERNAME%", "%OS%"],
  ]
  var bad = 0
  for bat in bats {
    for args in cases {
      match os.proc.run(bat, args) {
        Ok(o) => {
          let got = nul_split(o.stdout)
          if o.code != 0 || got != trimmed(args) {
            bad += 1
            os.stdio.println("MISMATCH ${bat} ${args:?}: exit ${o.code} got ${got:?}")
          }
        }
        Err(e) => {
          bad += 1
          os.stdio.println("ERROR ${bat} ${args:?}: ${e}")
        }
      }
    }
    // a line end cannot be passed safely: an error, and nothing runs
    for args in [["\n"], ["\r"], ["ok", "a\nb"]] {
      match os.proc.run(bat, args) {
        Ok(o) => {
          bad += 1
          os.stdio.println("RAN ${bat} ${args:?}: exit ${o.code}")
        }
        Err(e) => {
          if !"${e}".contains("batch file arguments are invalid") {
            bad += 1
            os.stdio.println("WRONG ERROR ${bat} ${args:?}: ${e}")
          }
        }
      }
    }
  }
  if os.fs.exists("file.txt").ok() ?? false {
    bad += 1
    os.stdio.println("file.txt was written: an argument ran as a command")
  }
  os.stdio.println("bad ${bad}")
}
`

// TestWindowsBatArgs (task #872; CVE-2024-24576, "BatBadBut"): arguments
// passed to a .bat or .cmd file reach the batch file's program as written,
// none runs as a command or expands as a variable, and one that cannot be
// passed safely is an error. Before the fix `x" & echo INJECTED > file.txt
// & rem "` wrote file.txt and %OS% arrived as Windows_NT.
func TestWindowsBatArgs(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd.exe's command line: windows only (std/native/llrt/windows_test.xo checks the text on every host)")
	}
	if testing.Short() {
		t.Skip("builds two programs")
	}
	dir := writeFiles(t, map[string]string{
		"child/main.xo":  winBatChild,
		"parent/main.xo": winBatParent,
		"run/args1.bat":  "@a.exe %*\r\n",
		"run/args2.bat":  "@a.exe %1 %2 %3 %4 %5 %6 %7 %8 %9\r\n",
		"run/args3.bat":  "@a.exe \"%~1\" \"%~2\" \"%~3\" \"%~4\" \"%~5\" \"%~6\" \"%~7\" \"%~8\" \"%~9\"\r\n",
		"run/ARGS4.CMD":  "@a.exe %*\r\n",
	})
	run := filepath.Join(dir, "run")
	xo(t, "build", "-o", filepath.Join(run, "a.exe"), filepath.Join(dir, "child")).want(0)
	parent := filepath.Join(dir, "parent.exe")
	xo(t, "build", "-o", parent, filepath.Join(dir, "parent")).want(0)
	cmd := exec.Command(parent)
	cmd.Dir = run
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("parent: %v\n%s\n%s", err, out.String(), errOut.String())
	}
	if !strings.HasSuffix(strings.TrimSpace(out.String()), "bad 0") {
		t.Fatalf("batch file arguments did not round trip:\n%s\n%s", out.String(), errOut.String())
	}
	if _, err := os.Stat(filepath.Join(run, "file.txt")); err == nil {
		t.Fatal("file.txt was written: an argument ran as a command")
	}
}
