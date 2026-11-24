package rt

import "testing"

// TestCorpusDir: capital letters are written lower case (decision 0764
// item 3), as compiler/xo corpus_dir writes them.
func TestCorpusDir(t *testing.T) {
	for in, want := range map[string]string{
		"std/deque answers as a List": "testdata/fuzz/std_deque_answers_as_a_list",
		"Go's hash/adler32":           "testdata/fuzz/go_s_hash_adler32",
		"ref hibits":                  "testdata/fuzz/ref_hibits",
		"é x":                         "testdata/fuzz/_x",
	} {
		if got := CorpusDir(in); got != want {
			t.Errorf("CorpusDir(%q) = %q, want %q", in, got, want)
		}
	}
}
