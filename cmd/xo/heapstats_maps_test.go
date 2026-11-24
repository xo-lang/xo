package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The program holds a 64 MiB List and has run tasks when it ends through
// os.proc.exit, so the report sees the list's block and the task stacks.
const heapstatsMapsProg = `// xs is read after f returns, so it is live while f runs (the exit).
fn hold[fx: Effects](xs: List[Int], f: fn() uses fx) -> Int uses fx {
  f()
  xs.len()
}

fn main(os: Os) {
  var xs: List[Int] = []
  for i in 0..8388608 {
    xs.push(i)
  }
  var total = 0
  scope s {
    var ts = []
    for k in 0..4 {
      ts.push(s.spawn(fn() -> Int { k * 2 }))
    }
    for t in ts {
      total += t.await
    }
  }
  os.stdio.println("${xs.len()} ${total}")
  let n = hold(xs, fn() { os.proc.exit(0) })
  os.stdio.println("not reached ${n}")
}
`

// TestHeapstatsMaps (decision 0763, task #817): XO_HEAPSTATS=maps,json
// prints every mapping of the process with its owner. The runtime's own
// owners appear (heap with the 64 MiB the program holds, stack, rt), the
// program's image is binary, each owner's total is the sum of its rows,
// and the whole is the sum of the owners. Unset, standard error is empty.
func TestHeapstatsMaps(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("the mapping list is read on Linux and macOS")
	}
	if testing.Short() {
		t.Skip("builds and runs a program")
	}
	dir := writeFiles(t, map[string]string{"p/main.xo": heapstatsMapsProg})
	exe := filepath.Join(dir, "p.bin")
	xo(t, "build", "-o", exe, filepath.Join(dir, "p")).want(0)
	run := func(env ...string) (string, string) {
		cmd := exec.Command(exe)
		cmd.Env = append(os.Environ(), env...)
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v: %v\n%s", env, err, errb.String())
		}
		return out.String(), errb.String()
	}
	if out, errs := run(); out != "8388608 12\n" || errs != "" {
		t.Fatalf("unset: stdout %q, stderr %q", out, errs)
	}
	_, js := run("XO_HEAPSTATS=maps,json")
	type line struct {
		Mapping  string `json:"mapping"`
		Owner    string `json:"owner"`
		Mappings int    `json:"mappings"`
		Size     int64  `json:"size"`
		Resident int64  `json:"resident"`
		Total    bool   `json:"total"`
	}
	rows := map[string]int64{}
	owners := map[string]int64{}
	var total, sum int64
	var n, totalN int
	for _, l := range strings.Split(strings.TrimSpace(js), "\n") {
		var v line
		if err := json.Unmarshal([]byte(l), &v); err != nil {
			t.Fatalf("not JSON: %q: %v", l, err)
		}
		switch {
		case v.Total:
			total, totalN = v.Size, v.Mappings
		case v.Mapping != "":
			rows[v.Owner] += v.Size
			sum += v.Size
			n++
			if v.Resident > v.Size {
				t.Errorf("resident past the size: %s", l)
			}
		default:
			owners[v.Owner] = v.Size
		}
	}
	for _, o := range []string{"heap", "stack", "rt", "binary"} {
		if rows[o] == 0 {
			t.Errorf("no %s mapping:\n%s", o, js)
		}
	}
	// the 64 MiB list is the heap's
	if rows["heap"] < 64<<20 {
		t.Errorf("heap holds %d MiB, less than the list's 64", rows["heap"]>>20)
	}
	for o, s := range rows {
		if owners[o] != s {
			t.Errorf("owner %s: total %d, its rows sum to %d", o, owners[o], s)
		}
	}
	if total != sum || totalN != n {
		t.Errorf("total %d in %d mappings, the rows sum to %d in %d", total, totalN, sum, n)
	}
	// the text form: the same count in its first line
	_, txt := run("XO_HEAPSTATS=maps")
	if !strings.HasPrefix(txt, "xo heapstats maps: ") || !strings.Contains(txt, "\n  heap ") {
		t.Errorf("text report:\n%s", txt)
	}
}
