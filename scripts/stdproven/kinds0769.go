package main

// Decision 0769's run.sh kinds (task #873): interop and invariants. The
// module's owner writes std/evidence/MODULE/KIND/run.sh; the runner runs
// it from the checkout's root with XO_CLI set to the checkout's bin/xo and
// MODULE to the module, and writes std/evidence/MODULE/KIND.md with 0616's
// header. The script exits 0 for a pass and prints one line
// "measure: WHAT WAS CHECKED" (the header's measure); its last 40 lines of
// output are the evidence body.
//
// interop (0769 item 1): a property test against the real library through
// internal/goref, plus the real peer in both roles where the module speaks
// a protocol. A module that ports nothing writes `stdproven interop -na
// REASON MODULE`: result n/a, the reason as its measure.
//
// invariants (0769 item 4): whole-program checks of a security or privacy
// rule the module's spec states (std/ui: a server field never leaves the
// server, decision 0719).

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// evHead: the header fields every evidence file shares.
type evHead struct {
	module, commit, src string
}

// evidenceHead reads the module's source hash and the commit, and refuses
// a tree with uncommitted std or compiler changes (evidence names a
// commit).
func evidenceHead(module string) (evHead, error) {
	src, _, err := sourceHash(module)
	if err != nil {
		return evHead{}, err
	}
	commit, err := evidenceCommit(module)
	if err != nil {
		return evHead{}, err
	}
	if dirty, _ := gitOut("status", "--porcelain", "--", "std", ":(exclude)std/evidence", "compiler"); dirty != "" {
		return evHead{}, fmt.Errorf("std or compiler has uncommitted changes: evidence names a commit:\n%s", dirty)
	}
	return evHead{module: module, commit: commit, src: src}, nil
}

// resultOf: "pass" or "fail".
func resultOf(ok bool) string {
	if ok {
		return "pass"
	}
	return "fail"
}

// evidenceText is a KIND.md file's text.
func evidenceText(h evHead, kind, result, host, command, measure, body, date string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "kind: %s\nmodule: %s\nresult: %s\ncommit: %s\nsource: %s\ndate: %s\nhost: %s\n", kind, h.module, result, h.commit, h.src, date, host)
	fmt.Fprintf(&b, "command: %s\nmeasure: %s\n\n", command, measure)
	b.WriteString(body)
	if !strings.HasSuffix(body, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}

// writeEvidence writes std/evidence/MODULE/KIND.md.
func writeEvidence(h evHead, kind, result, host, command, measure, body string) error {
	text := evidenceText(h, kind, result, host, command, measure, body, time.Now().UTC().Format("2006-01-02"))
	return os.WriteFile(filepath.Join("std", "evidence", h.module, kind+".md"), []byte(text), 0o644)
}

// runScriptMeasure: the last "measure: " line of a run.sh's output.
func runScriptMeasure(out string) string {
	m := ""
	for _, l := range strings.Split(out, "\n") {
		if r, ok := strings.CutPrefix(strings.TrimSpace(l), "measure: "); ok {
			m = strings.TrimSpace(r)
		}
	}
	return m
}

// lastLines: the last n lines of s.
func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, "\n")
}

// runKindScript runs dir/run.sh for a module; it returns the output, the
// measure line and whether the script passed. A script that passes without
// a measure line fails: the header must say what was checked.
func runKindScript(root, xo, dir, module string) (string, string, bool, error) {
	script := filepath.Join(dir, "run.sh")
	if _, err := os.Stat(script); err != nil {
		return "", "", false, fmt.Errorf("%s: no run.sh; the module's owner writes it (decision 0769)", dir)
	}
	cmd := exec.Command("bash", script)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_CLI="+xo, "MODULE="+module)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return "", "", false, fmt.Errorf("%s: %v", script, err)
	}
	text := out.String()
	m := runScriptMeasure(text)
	ok := err == nil
	if ok && m == "" {
		ok = false
		text += "\nstdproven: run.sh passed but printed no \"measure: \" line\n"
	}
	return text, m, ok, nil
}

// runKind is `stdproven interop|invariants [-host H] [-na REASON] MODULE`.
func runKind(kind string, args []string) error {
	fs := flag.NewFlagSet(kind, flag.ExitOnError)
	hostLabel := fs.String("host", "", "the host's name in the evidence")
	na := ""
	if kind == "interop" {
		fs.StringVar(&na, "na", "", "the module ports nothing: write result n/a with this reason")
	}
	fs.Parse(args)
	if fs.NArg() != 1 {
		usage()
	}
	module := fs.Arg(0)
	head, err := evidenceHead(module)
	if err != nil {
		return err
	}
	host := *hostLabel
	if host == "" {
		host = runtime.GOOS + "/" + runtime.GOARCH
	}
	if na != "" {
		cmd := fmt.Sprintf("go run ./scripts/stdproven %s -na %q %s", kind, na, module)
		body := fmt.Sprintf("Interop evidence (decision 0769): not applicable. %s\n", na)
		return writeEvidence(head, kind, "n/a", host, cmd, na, body)
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	dir := filepath.Join("std", "evidence", module, kind)
	start := time.Now()
	out, measure, ok, err := runKindScript(root, filepath.Join(root, "bin", "xo"), dir, module)
	if err != nil {
		return err
	}
	if !ok {
		if line := toolchainFailure(out); line != "" {
			return fmt.Errorf("toolchain: xo could not compile std itself, so %s/run.sh tested nothing and no evidence was written (task #2054): %s", dir, line)
		}
	}
	if measure == "" {
		measure = "run.sh printed no measure line"
	}
	measure += fmt.Sprintf(", %s", time.Since(start).Round(time.Second))
	body := fmt.Sprintf("%s evidence (decision 0769): %s/run.sh, the last 40 lines of its output.\n\n```\n%s\n```\n", strings.ToUpper(kind[:1])+kind[1:], dir, lastLines(out, 40))
	cmd := fmt.Sprintf("go run ./scripts/stdproven %s -host %q %s", kind, host, module)
	if err := writeEvidence(head, kind, resultOf(ok), host, cmd, measure, body); err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("std/%s: %s failed:\n%s", module, kind, lastLines(out, 20))
	}
	return nil
}
