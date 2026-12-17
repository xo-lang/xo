package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// stdSummaryMax is the longest first sentence a std module's doc may open
// with: pkg.xolang.org's std index (as pkg.go.dev/std) shows it as the
// module's synopsis, one line on a desktop (task #2382, lead 2026-12-16:
// whole first paragraphs ran 3 to 5 lines).
const stdSummaryMax = 90

// stdFirstSentence is text up to the end of its first sentence: a period,
// question or exclamation mark followed by a space or the end.
func stdFirstSentence(text string) string {
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '.', '?', '!':
			if i+1 == len(text) || text[i+1] == ' ' {
				return text[:i+1]
			}
		}
	}
	return text
}

// stdSummaries checks each std module's summary as `xo doc --json std`
// gives it (the opening paragraph of the module's header, `// std/NAME:
// SENTENCE.` then a blank `//`): its first sentence is at most
// stdSummaryMax bytes, ends a sentence, and does not open with
// "Origin:" (a merged file's provenance note, not what the module is).
func stdSummaries(t *testing.T) {
	t.Helper()
	var out, errOut bytes.Buffer
	if rc := run(t, []string{"doc", "--json", "std"}, &out, &errOut); rc != 0 {
		t.Fatalf("xo doc --json std: exit %d\n%s", rc, errOut.String())
	}
	var mods []struct {
		Module  string `json:"module"`
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal(out.Bytes(), &mods); err != nil {
		t.Fatalf("xo doc --json std: %v\n%s", err, out.String())
	}
	if len(mods) < 50 {
		t.Fatalf("xo doc --json std listed %d modules", len(mods))
	}
	for _, m := range mods {
		first := stdFirstSentence(strings.TrimSpace(m.Summary))
		switch {
		case first == "":
			t.Errorf("%s: no summary: open its header with `// %s: SENTENCE.` and a blank `//`", m.Module, m.Module)
		case strings.HasPrefix(first, "Origin:"):
			t.Errorf("%s: the summary opens with its Origin note: open the header with `// %s: SENTENCE.` saying what the module is", m.Module, m.Module)
		case len(first) > stdSummaryMax || !strings.HasSuffix(first, "."):
			t.Errorf("%s: the summary's first sentence is %d bytes (at most %d, ending with a period): %q", m.Module, len(first), stdSummaryMax, first)
		}
	}
}

// TestStdSummaries runs stdSummaries on its own, so a header edit is
// checked without TestStdChecks' native check of every std body.
func TestStdSummaries(t *testing.T) {
	t.Parallel()
	stdSummaries(t)
}
