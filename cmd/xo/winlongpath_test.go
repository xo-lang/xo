package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The program makes a directory chain whose path (with the working
// directory) is at least the length given, then writes, reads, lists,
// renames and removes a file in it, relative and absolute.
const winLongPath = `fn chain(n: Int) -> Str {
  var p = "d"
  while p.len() < n {
    p = p + "\\" + "x".repeat(40)
  }
  p
}

fn run(fs: Fs, dir: Str) -> Str ! FsErr uses fs {
  fs.create_dir_all(dir)?
  let f = dir + "\\file.txt"
  fs.write(f, b"hello")?
  if fs.read(f)? != b"hello" {
    return Ok("read differs")
  }
  let st = fs.stat(f)?
  if st.is_none() {
    return Ok("stat: missing")
  }
  if !fs.exists(dir)? {
    return Ok("exists: false")
  }
  let g = dir + "\\moved.txt"
  fs.rename(f, g)?
  let names = fs.read_dir(dir)?.map(fn(i) { i.name })
  if names != ["moved.txt"] {
    return Ok("read_dir: ${names:?}")
  }
  fs.remove(g)?
  fs.remove(dir)?
  if fs.exists(dir)? {
    return Ok("remove left the directory")
  }
  Ok("ok")
}

fn main(os: Os) {
  let cwd = os.fs.cwd_path().or_fault("cwd")
  for n in [100, 300, 454] {
    // relative: the working directory's length counts
    let rel = chain(n - cwd.len() - 1)
    match run(os.fs, rel) {
      Ok(s) => os.stdio.println("relative ${n}: ${s}")
      Err(e) => os.stdio.println("relative ${n}: error ${e}")
    }
    let abs = cwd + "\\" + chain(n - cwd.len() - 1)
    match run(os.fs, abs) {
      Ok(s) => os.stdio.println("absolute ${n} (${abs.len()}): ${s}")
      Err(e) => os.stdio.println("absolute ${n} (${abs.len()}): error ${e}")
    }
  }
  os.fs.remove_all("d").ignore_err("the test's own directory is removed with its temp dir")
}
`

// TestWindowsLongPaths (task #864, the owner's Windows report's bug 25):
// file calls take paths past MAX_PATH, as Go's do (fixLongPath).
// create_dir_all failed at 249 characters with "input/output error".
func TestWindowsLongPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("MAX_PATH: windows only (std/native/llrt/windows_test.xo checks the path form on every host)")
	}
	if testing.Short() {
		t.Skip("builds a program")
	}
	dir := writeFiles(t, map[string]string{"p/main.xo": winLongPath})
	exe := filepath.Join(dir, "p.exe")
	xo(t, "build", "-o", exe, filepath.Join(dir, "p")).want(0)
	cmd := exec.Command(exe)
	cmd.Dir = dir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v\n%s\n%s", err, out.String(), errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(out.String(), "\r\n", "\n")), "\n")
	if len(lines) != 6 {
		t.Fatalf("want 6 lines:\n%s\n%s", out.String(), errOut.String())
	}
	for _, l := range lines {
		if !strings.HasSuffix(l, ": ok") {
			t.Errorf("%s", l)
		}
	}
}
