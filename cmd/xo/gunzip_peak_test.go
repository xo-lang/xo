package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The program gunzips 9 members of 32 MiB of zeros (288 MiB) with a
// max_size of 256 MiB: the max_size error, with the output held up to it.
const gunzipPeak = `use std/compress

fn main(os: Os) {
  let zeros = "\u{0}".repeat(1 << 20).bytes()
  var c = compress.compressor(compress.Format.Gzip)
  var member = BytesBuilder.new()
  for _ in 0..32 {
    member.write(c.write(zeros))
  }
  member.write(c.finish())
  let one = member.freeze()
  var all = BytesBuilder.new()
  for _ in 0..9 {
    all.write(one)
  }
  match compress.gunzip(all.freeze(), max_size: 268435456) {
    Ok(b) => os.stdio.println("ok ${b.len()}")
    Err(e) => os.stdio.println("err ${e}")
  }
}
`

// TestGunzipPeakMemory (task #870, the owner's v0.55.1 evaluation's b55):
// gunzip holds its output once. The inflater grew a full output list by
// moving it to a new list of twice the capacity, so the old and the new
// bytes were held together and the outgrown blocks stayed in the large
// block cache: 1 GiB of output peaked at 2.1 GB (0.51.1: 1.12 GB). The
// bound is decision 0769's memory guard: at most 1.4 times max_size here
// (511 MB before the fix, 270 MB after, for 256 MiB).
func TestGunzipPeakMemory(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("reads the child's peak resident size from rusage")
	}
	if testing.Short() {
		t.Skip("builds and runs a program that holds 256 MiB")
	}
	dir := writeFiles(t, map[string]string{"p/main.xo": gunzipPeak})
	exe := filepath.Join(dir, "p.bin")
	xo(t, "build", "-o", exe, filepath.Join(dir, "p")).want(0)
	cmd := exec.Command(exe)
	var out bytes.Buffer
	cmd.Stdout = &out
	peakOf := peakRSSCommand(t, cmd)
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "err gzip: output exceeds max_size (268435456 bytes)" {
		t.Fatalf("got %q", got)
	}
	if !hasProcPeakRSS {
		t.Skip("no peak resident size on this OS")
	}
	// peakRSSCommand, not syscall.Rusage here: Windows has no Maxrss, and
	// this file has no build constraint (#1056); and Linux's ru_maxrss
	// counts this test process's (#1150)
	peak := peakOf()
	const max = 268435456
	if peak > max*14/10 {
		t.Errorf("peak resident size %d MB for a max_size of %d MB: more than 1.4 times (the output is held more than once)", peak>>20, max>>20)
	}
	t.Logf("peak %d MB", peak>>20)
}
