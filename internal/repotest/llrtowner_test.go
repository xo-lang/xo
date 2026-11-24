package repotest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Decision 0765 step 4a: every non-test file of std/native/llrt, and every
// std/native file that is no std module's native file (rt.xo, rthttp.xo,
// sys_c.xo...), starts with `// owner: M`: the std module whose code it is,
// or `rt` for runtime that every module shares. xo api-diff counts an owned
// file's changes as the owner's body changes, and stdcov's release check
// charges them to the owner only, so a new file cannot be silently unowned.

// ownerFiles: the files that need the header, relative to the repo.
func ownerFiles(t *testing.T) []string {
	t.Helper()
	var out []string
	ll, err := filepath.Glob(filepath.Join(root, "std", "native", "llrt", "*.xo"))
	if err != nil || len(ll) == 0 {
		t.Fatalf("no std/native/llrt sources: %v", err)
	}
	nat, _ := filepath.Glob(filepath.Join(root, "std", "native", "*.xo"))
	for _, p := range nat {
		b := strings.TrimSuffix(filepath.Base(p), ".xo")
		if _, err := os.Stat(filepath.Join(root, "std", strings.TrimSuffix(b, "_native")+".xo")); err == nil {
			continue
		}
		ll = append(ll, p)
	}
	for _, p := range ll {
		// skip _test.xo files, and .xo, the git-ignored cache directory a
		// native build makes in std/native (Glob's * matches a dot name)
		if fi, err := os.Stat(p); err != nil || fi.IsDir() || strings.HasPrefix(filepath.Base(p), ".") || strings.HasSuffix(p, "_test.xo") {
			continue
		}
		r, _ := filepath.Rel(root, p)
		out = append(out, r)
	}
	return out
}

// ownerProblem: what is wrong with a file's first line, "" when it names
// rt or a std module (mods).
func ownerProblem(first string, mods map[string]bool) string {
	o, ok := strings.CutPrefix(first, "// owner: ")
	if !ok {
		return "no `// owner: M` first line"
	}
	if o != "rt" && !mods[o] {
		return "owner " + o + " is not rt or a std module"
	}
	return ""
}

func TestOwnerProblem(t *testing.T) {
	mods := map[string]bool{"tls": true, "crypto": true}
	for _, c := range []struct{ first, want string }{
		{"// owner: tls", ""},
		{"// owner: rt", ""},
		{"// The TLS 1.3 client", "no `// owner: M` first line"},
		{"//owner: tls", "no `// owner: M` first line"},
		{"// owner: tls13", "owner tls13 is not rt or a std module"},
		{"// owner: ", "owner  is not rt or a std module"},
	} {
		if got := ownerProblem(c.first, mods); got != c.want {
			t.Errorf("ownerProblem(%q) = %q, want %q", c.first, got, c.want)
		}
	}
}

func TestLLRTOwners(t *testing.T) {
	mods := map[string]bool{}
	ms, _ := filepath.Glob(filepath.Join(root, "std", "*.xo"))
	for _, p := range ms {
		if !strings.HasSuffix(p, "_test.xo") {
			mods[strings.TrimSuffix(filepath.Base(p), ".xo")] = true
		}
	}
	files := ownerFiles(t)
	for _, r := range files {
		b, err := os.ReadFile(filepath.Join(root, r))
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := strings.Cut(string(b), "\n")
		if p := ownerProblem(first, mods); p != "" {
			t.Errorf("%s: %s (decision 0765 step 4a: name the std module whose code it is, or rt)", r, p)
		}
	}
	if len(files) < 200 {
		t.Errorf("only %d files checked; the walk missed std/native/llrt", len(files))
	}
}

// TestPreludeReachesOnlyRT: every std/native/llrt file the prelude reaches
// through `use native/...` is `// owner: rt`. The prelude is in every
// module's closure, so a module's file it reaches makes every module use
// that module (task #840: keychain.xo's use of tlscert.xo for the Security
// framework's dlopen pulled x509's and crypto's llrt files into every
// closure; secfw.xo holds that now).
func TestPreludeReachesOnlyRT(t *testing.T) {
	seen := map[string]string{}
	queue := []string{filepath.Join("std", "native", "prelude.xo")}
	seen[queue[0]] = ""
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		b, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range strings.Split(string(b), "\n") {
			u, ok := strings.CutPrefix(l, "use native/")
			if !ok {
				continue
			}
			u, _, _ = strings.Cut(u, " ")
			if strings.Count(u, "/") > 1 {
				continue
			}
			q := filepath.Join("std", "native", filepath.FromSlash(u)+".xo")
			if _, ok := seen[q]; ok {
				continue
			}
			if _, err := os.Stat(filepath.Join(root, q)); err != nil {
				continue
			}
			seen[q] = p
			queue = append(queue, q)
		}
	}
	n := 0
	for q, from := range seen {
		if !strings.HasPrefix(q, filepath.Join("std", "native", "llrt")+string(filepath.Separator)) {
			continue
		}
		n++
		b, _ := os.ReadFile(filepath.Join(root, q))
		first, _, _ := strings.Cut(string(b), "\n")
		if first != "// owner: rt" {
			t.Errorf("the prelude reaches %s (from %s), whose first line is %q: every module would use its owner; move what the runtime needs to an rt file", q, from, first)
		}
	}
	if n < 20 {
		t.Errorf("only %d llrt files reached from the prelude; the walk is broken", n)
	}
}
