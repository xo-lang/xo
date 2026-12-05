// Fresh seed fuzz runs of std modules whose corpus generators draw seeded
// random cases from a Go reference (task #116, decision 0616's fuzz kind):
// the generator runs with XO_<MOD>FUZZ_SEED added to each of its seeds
// (0, the default there, is the committed corpus TestStdCorpora runs), and
// Xo must give the reference's answers on the new cases. Each Test<Mod>Fuzz
// runs XO_<MOD>FUZZ_SEED (default 2) on XO_<MOD>FUZZ_BACKENDS (default arm64
// and llvm); its case count is the generated table rows.
//
//   - (brotli, charset, htmlparse, htmltok, publicsuffix, protodesc,
//     migrate, metrics and prototext are Go-reference properties in their
//     modules' tests since task #1539; their corpora stay, and
//     TestBrotliFuzzSeed182 stays as a pinned replay);
//   - protoparse: protoparseoracle (bufbuild/protocompile's parser and its
//     validation), random proto2 and proto3 files, half changed at the
//     token level: the same outline when protocompile accepts, an error
//     when it rejects;
//   - testing: fakenetoracle (net/http's ServeMux), random sets of FakeNet
//     patterns and requests: the pattern ServeMux picks and its wildcards;
//   - protowkt: protowktoracle (protobuf-go's well known types), random
//     Struct, Value, ListValue, Duration and Timestamp values;
//   - embed: embedoracle (Go's io/fs over std/evidence/embed's stress
//     tree), random paths, directories and glob patterns: Dir.read,
//     contains and sub, and fs().glob and read_dir, as fs.ReadFile, Sub,
//     Glob and ReadDir answer;
//   - sqlite: sqliteoracle (mattn/go-sqlite3 over the same SQLite),
//     random tables of mixed values and queries over them: the same rows,
//     storage classes, counts and errors;
//   - term: termoracle (golang.org/x/term's Terminal), random sessions of
//     keys mixed with runes, bytes that are not UTF-8 and escape sequences
//     cut short, at random widths and read sizes, with SetSize, Write,
//     ReadPassword and bracketed paste: the same lines and bytes written;
package stdtest

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/xotool"
)

// corpusFuzz runs scripts/stdcorpus GEN with XO_ENV_SEED and runs the
// GEN_test.xo it writes.
func corpusFuzz(t *testing.T, gen, env string) {
	if testing.Short() {
		t.Skip("a corpus fuzz is a heavy test; its seed 0 corpus runs in TestStdCorpora")
	}
	seed := envInt(t, "XO_"+env+"_SEED", 2)
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	cmd := exec.Command("go", "run", "./scripts/stdcorpus", gen)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_"+env+"_SEED="+strconv.Itoa(seed), "XO_STDCORPUS_OUT="+out)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("scripts/stdcorpus %s: %v\n%s", gen, err, b)
	}
	name := gen + "_test.xo"
	text, err := os.ReadFile(filepath.Join(out, name))
	if err != nil {
		t.Fatal(err)
	}
	runFuzzDir(t, name, string(text), envBackends("XO_"+env+"_BACKENDS", []string{"arm64", "llvm"}), strings.Count(string(text), "\n  ("))
}

func TestRandomFuzz(t *testing.T)     { corpusFuzz(t, "random", "RANDOMFUZZ") }
func TestPreludeFuzz(t *testing.T)    { corpusFuzz(t, "preludefuzz", "PRELUDEFUZZ") }
func TestProtoparseFuzz(t *testing.T) { corpusFuzz(t, "protoparsefuzz", "PROTOPARSEFUZZ") }
func TestFakenetFuzz(t *testing.T)    { corpusFuzz(t, "fakenetfuzz", "FAKENETFUZZ") }
func TestProtowktFuzz(t *testing.T)   { corpusFuzz(t, "protowkt", "PROTOWKTFUZZ") }
func TestEmbedFuzz(t *testing.T)      { corpusFuzz(t, "embedfuzz", "EMBEDFUZZ") }
func TestTermFuzz(t *testing.T)       { corpusFuzz(t, "term", "TERMFUZZ") }
func TestSqliteFuzz(t *testing.T)     { corpusFuzz(t, "sqlite", "SQLITEFUZZ") }

// Seeds that found a bug in a generator, kept as tests of their own (#116).

// TestBrotliFuzzSeed182: a quality 10 input whose stream from Go on arm64
// had a fused multiply-add choose other blocks (the oracle now runs with
// fusion off, as Go on amd64 and Xo run).
func TestBrotliFuzzSeed182(t *testing.T) {
	t.Setenv("XO_BROTLIFUZZ_SEED", "182")
	corpusFuzz(t, "brotli", "BROTLIFUZZ")
}

// TestRandomFuzzSeed4: a Zipf imax past Int's range, which the generator
// wrote as a literal that did not compile.
func TestRandomFuzzSeed4(t *testing.T) {
	t.Setenv("XO_RANDOMFUZZ_SEED", "4")
	corpusFuzz(t, "random", "RANDOMFUZZ")
}

// TestRandomFuzzSeed17: a Zipf draw where Go's arm64 math.Log fused a
// multiply-add (the generator's Zipf now uses strictExp and strictLog).
func TestRandomFuzzSeed17(t *testing.T) {
	t.Setenv("XO_RANDOMFUZZ_SEED", "17")
	corpusFuzz(t, "random", "RANDOMFUZZ")
}

// TestRandomFuzzSeed87: a NormFloat64 draw one ulp apart on arm64 Go
// (scripts/stdcorpus now runs with fusion off, noFMA).
func TestRandomFuzzSeed87(t *testing.T) {
	t.Setenv("XO_RANDOMFUZZ_SEED", "87")
	corpusFuzz(t, "random", "RANDOMFUZZ")
}
