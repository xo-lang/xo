package xotool

import (
	_ "embed"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// badbuilders.txt lists the commit ranges whose xo miscompiles the
// compiler's own sources (task #913): one line per range, "FROM FIXED
// WHY", where FROM is the first commit whose xo is a bad builder, FIXED
// the commit that fixes the source of the miscompile, and WHY a short
// reason; # starts a comment. A FIXED of "-" marks a range whose fix has
// not landed (the line does nothing yet).
//
//go:embed badbuilders.txt
var badBuildersText string

// BadRange is one line of badbuilders.txt.
type BadRange struct {
	From, Fixed, Why string
}

// BadBuilders parses text in badbuilders.txt's format.
func BadBuilders(text string) []BadRange {
	var out []BadRange
	for _, l := range strings.Split(text, "\n") {
		if i := strings.Index(l, "#"); i >= 0 {
			l = l[:i]
		}
		f := strings.Fields(l)
		if len(f) < 2 || f[1] == "-" {
			continue
		}
		out = append(out, BadRange{From: f[0], Fixed: f[1], Why: strings.Join(f[2:], " ")})
	}
	return out
}

// badBuilder is why the xo seed is a known bad builder of root (the
// range it falls in), or "": seed's recorded commit (BuiltKey)
// descends from the range's FROM and not from its FIXED, and root's HEAD
// has FIXED. Such an xo builds the fixed sources into an xo that is
// itself miscompiled (the hoisted vector leaf of 0afef03454's vec_loops:
// the first bin/xo after #909's fix still faulted on every wasm build),
// so Ensure builds once more with the xo it built (rehop). An xo with no
// recorded commit, a commit this checkout lacks, or a HEAD without the
// fix (a bisect inside the range) is not flagged.
func badBuilder(root, seed string, ranges []BadRange) string {
	if len(ranges) == 0 {
		return ""
	}
	_, c, ok := BuiltKey(seed)
	c = strings.TrimSuffix(c, " with uncommitted changes")
	if !ok || c == "" || !knownCommit(root, c) {
		return ""
	}
	for _, r := range ranges {
		if !knownCommit(root, r.From) || !knownCommit(root, r.Fixed) || !isAncestor(root, r.Fixed) {
			continue
		}
		if descends(root, c, r.From) && !descends(root, c, r.Fixed) {
			return fmt.Sprintf("built from %s, after %s and before its fix %s (%s)", shortCommit(c), shortCommit(r.From), shortCommit(r.Fixed), r.Why)
		}
	}
	return ""
}

// descends reports whether commit c is a or a descendant of a.
func descends(root, c, a string) bool {
	return exec.Command("git", "-C", root, "merge-base", "--is-ancestor", a, c).Run() == nil
}

// rehop builds root's compiler/xo again into out with the xo at out,
// which a known bad builder (why) built: the second stage of a bootstrap,
// so no xo it emitted directly is kept.
func rehop(root, why, out string, log io.Writer) error {
	fmt.Fprintf(log, "xotool: the builder was %s: building again with the xo it built\n", why)
	x1 := filepath.Join(filepath.Dir(out), exeName("xo-hop1"))
	os.Remove(x1)
	if err := os.Rename(out, x1); err != nil {
		return err
	}
	defer os.Remove(x1)
	return BuildXo(root, x1, out)
}
