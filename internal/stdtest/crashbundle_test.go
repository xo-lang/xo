package stdtest

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// TestNativeCrashBundle (task #738 stage 1, core 11.2): a native program
// that ends with an uncaught error or a fault writes a crash bundle into
// $XO_CRASH_DIR and names it on stderr, as the Go backend does. The
// bundle's stage 1 fields (kind, error or fault, code, location, detail,
// the arguments after the name, target) are the Go backend's; frames and
// stack are each backend's own and only checked to be there; time parses
// as RFC 3339 and the file's name ends with it.
func TestNativeCrashBundle(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("crash bundles are written on Linux and macOS")
	}
	xotool.EnableTestBinCache()
	for _, name := range []string{"error", "fault"} {
		dir := filepath.Join("testdata", "crashbundle", name)
		var want map[string]any
		if _, err := exec.LookPath("go"); err == nil {
			want, _ = runCrashCase(t, dir, xotool.BackendGo)
		}
		for _, be := range backends() {
			if be == xotool.BackendGo {
				continue
			}
			t.Run(be+"/"+name, func(t *testing.T) {
				if why := xotool.Arm64Skip(be); why != "" {
					t.Skip(why)
				}
				got, file := runCrashCase(t, dir, be)
				if got == nil {
					t.Fatal("no crash bundle written")
				}
				var keys []string
				for k := range got {
					keys = append(keys, k)
				}
				wantKeys := map[string][]string{
					"error": {"args", "error", "frames", "kind", "target", "time"},
					"fault": {"args", "code", "fault", "kind", "location", "stack", "target", "time"},
				}[name]
				if strings.Join(sorted(keys), " ") != strings.Join(wantKeys, " ") {
					t.Errorf("keys %v, want %v", sorted(keys), wantKeys)
				}
				ts, _ := got["time"].(string)
				if _, err := timeParse(ts); err != nil {
					t.Errorf("time %q: %v", ts, err)
				}
				if !strings.HasPrefix(file, "prog-") || !strings.HasSuffix(file, ".xocrash") {
					t.Errorf("file name %q", file)
				}
				if want == nil {
					return
				}
				for _, k := range []string{"kind", "error", "fault", "code", "location", "detail", "target"} {
					if !reflect.DeepEqual(got[k], want[k]) {
						t.Errorf("%s = %#v, the Go backend's %#v", k, got[k], want[k])
					}
				}
				ga, _ := got["args"].([]any)
				wa, _ := want["args"].([]any)
				if len(ga) == 0 || len(wa) == 0 || !reflect.DeepEqual(ga[1:], wa[1:]) {
					t.Errorf("args %v, the Go backend's %v", ga, wa)
				}
				lines := "frames"
				if name == "fault" {
					lines = "stack"
				}
				if l, _ := got[lines].([]any); name == "fault" && len(l) == 0 {
					t.Errorf("%s empty", lines)
				}
			})
		}
	}
}

// runCrashCase builds dir on be as prog, runs it with two arguments and a
// fresh XO_CRASH_DIR, and returns the bundle it wrote (nil for none) and
// its file name; the stderr line must name that file.
func runCrashCase(t *testing.T, dir, be string) (map[string]any, string) {
	t.Helper()
	res, err := xotool.Build([]string{dir}, xotool.Options{Backend: be})
	if err != nil || res.Failed {
		t.Fatalf("build %s: %v %s", be, err, res.Output)
	}
	src := res.Binaries[xotool.Host()]
	if src == "" {
		t.Fatalf("build %s made no %s binary", be, xotool.Host())
	}
	work := t.TempDir()
	bin := filepath.Join(work, "prog")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, data, 0o755); err != nil {
		t.Fatal(err)
	}
	crash := filepath.Join(work, "crash")
	if err := os.Mkdir(crash, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(bin, "a1", "b 2"))
	cmd.Env = append(os.Environ(), "XO_CRASH_DIR="+crash)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	var ee *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &ee) {
		t.Fatalf("%s: run did not fail: %v", be, err)
	}
	ms, _ := filepath.Glob(filepath.Join(crash, "*.xocrash"))
	if len(ms) != 1 {
		t.Fatalf("%s: %d bundles in XO_CRASH_DIR; stderr:\n%s", be, len(ms), stderr.String())
	}
	if !strings.Contains(stderr.String(), "crash bundle: "+ms[0]+"\n") {
		t.Errorf("%s: stderr does not name %s:\n%s", be, ms[0], stderr.String())
	}
	raw, err := os.ReadFile(ms[0])
	if err != nil {
		t.Fatal(err)
	}
	var b map[string]any
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatalf("%s: bundle is not JSON: %v\n%s", be, err, raw)
	}
	return b, filepath.Base(ms[0])
}

func sorted(xs []string) []string {
	out := append([]string(nil), xs...)
	sort.Strings(out)
	return out
}

func timeParse(s string) (time.Time, error) { return time.Parse(time.RFC3339Nano, s) }
