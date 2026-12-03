package repotest

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestOffloadHasFreeExact runs offload.sh --has-free's host command with a
// stand-in df that rounds up as GNU df does with -B (task #845, host 1
// 2026-11-24: 11418 MB free passed `--has-free 12` as "12G", the gate went
// up, and gate.sh's hostcheck found 9 GB after xobuild).
func TestOffloadHasFreeExact(t *testing.T) {
	needLeadScripts(t)
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	src, err := os.ReadFile(filepath.Join(root, "scripts", "lead", "offload.sh"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`OFFCMD="(test [^"]*)"`).FindAllSubmatch(src, -1)
	if len(m) != 1 {
		t.Fatalf("offload.sh: %d OFFCMD=\"test ...\" lines, want the one of --has-free", len(m))
	}
	dir := t.TempDir()
	// df -BG: whole gigabytes rounded up; df -BM: megabytes
	df := "#!/bin/bash\necho Avail\ncase \" $* \" in *\" -BG \"*) echo \"$(( (FAKE_MB + 1023) / 1024 ))G\" ;; *\" -BM \"*) echo \"${FAKE_MB}M\" ;; *) exit 2 ;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "df"), []byte(df), 0o755); err != nil {
		t.Fatal(err)
	}
	// the local side expands $1 (and $((...))) as offload.sh does; the host
	// side runs the result
	run := "set -- \"$GB\"\nOFFCMD=\"" + string(m[0][1]) + "\"\nbash -c \"$OFFCMD\"\n"
	for _, c := range []struct {
		mb, gb string
		ok     bool
	}{{"11418", "12", false}, {"12288", "12", true}, {"12287", "12", false}, {"40000", "12", true}} {
		cmd := exec.Command("bash", "-c", run)
		cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "FAKE_MB="+c.mb, "GB="+c.gb)
		out, err := cmd.CombinedOutput()
		if ok := err == nil; ok != c.ok {
			t.Errorf("%s MB free, --has-free %s: ok %v, want %v (%v %s)", c.mb, c.gb, ok, c.ok, err, strings.TrimSpace(string(out)))
		}
	}
}
