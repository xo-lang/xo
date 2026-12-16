package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for p, s := range files {
		f := filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestRacelongUnits: the rotation's units in their fixed order, a long
// chunk per longChunk short-skipped tests, and each unit's command.
func TestRacelongUnits(t *testing.T) {
	root := t.TempDir()
	var long strings.Builder
	for _, n := range []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF", "TestG"} {
		long.WriteString("func " + n + "(t *testing.T) {\n\tif testing.Short() {\n\t\tt.Skip()\n\t}\n}\n")
	}
	long.WriteString("func TestQuick(t *testing.T) {}\nfunc helper() {\n\tif testing.Short() {}\n}\n")
	writeTree(t, root, map[string]string{
		"std/json.xo":                      "",
		"std/json_test.xo":                 "",
		"std/native/net.xo":                "",
		"std/native/net_test.xo":           "test \"dial\" uses net {}\n",
		"compiler/ssa/opt_test.xo":         "",
		"compiler/cli/dev/x_test.xo":       "",
		"compiler/ssa/testdata/t_test.xo":  "",
		"cmd/xo/a_test.go":                 "package main\n\nimport \"testing\"\n\n" + long.String(),
		"internal/llvm/b_test.go":          "package llvm\n\nfunc TestH(t *testing.T) { if testing.Short() { return } }\n",
		"internal/llvm/testdata/c_test.go": "func TestNo(t *testing.T) { testing.Short() }\n",
	})
	got, err := racelongUnits(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"race:std:json", "race:std:net", "race:compiler:cli/dev", "race:compiler:ssa", "long:cmd/xo:0", "long:cmd/xo:1", "long:internal/llvm:0"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("units:\n got %q\nwant %q", got, want)
	}
	xo := filepath.Join(root, "bin", "xo")
	cmds := map[string][][]string{
		"race:std:net":          {{xo, "test", "--race", "--backend=llvm", "--timeout=30m", "--real", "--std-module=native/net"}},
		"race:compiler:cli/dev": {{xo, "test", "--race", "--backend=llvm", "--timeout=30m", filepath.Join("compiler", "cli", "dev")}},
		"long:cmd/xo:0":         {{"go", "test", "-count=1", "-v", "-timeout=30m", "-run", "^(TestA|TestB|TestC|TestD|TestE|TestF)$", "./cmd/xo"}},
		"long:cmd/xo:1":         {{"go", "test", "-count=1", "-v", "-timeout=30m", "-run", "^(TestG)$", "./cmd/xo"}},
	}
	for u, w := range cmds {
		c, err := unitCommands(root, u, "llvm", "30m")
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		if !reflect.DeepEqual(c, w) {
			t.Errorf("%s:\n got %q\nwant %q", u, c, w)
		}
	}
	for _, u := range []string{"long:cmd/xo:2", "race:std:nope", "race:compiler:nope", "fuzz:std:json", "long:cmd/xo:x", "race:std"} {
		if _, err := unitCommands(root, u, "llvm", "30m"); err == nil {
			t.Errorf("%s: no error", u)
		}
	}
}

// TestLongChunksByTime (task #1983): measured seconds split a package's
// long tests so a chunk stays within longBudget; unmeasured tests keep
// six to a chunk; one test over the budget is a chunk alone.
func TestLongChunksByTime(t *testing.T) {
	names := []string{"TestA", "TestB", "TestC", "TestD", "TestE", "TestF", "TestG"}
	if got := longChunks(names, nil); len(got) != 2 || len(got[0]) != 6 {
		t.Errorf("no times: %q", got)
	}
	secs := map[string]float64{"TestA": 300, "TestB": 200, "TestC": 100, "TestD": 900, "TestE": 10, "TestF": 10}
	got := longChunks(names, secs)
	want := [][]string{{"TestA"}, {"TestB", "TestC"}, {"TestD"}, {"TestE", "TestF", "TestG"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("by time:\n got %q\nwant %q", got, want)
	}
	// TestA 300 + TestB 200 = 500 s > 480: B starts the next chunk
}

// TestParseLongTimes: top-level test times under each long unit's package,
// the most over logs; subtests, other units and race lines are not rows.
func TestParseLongTimes(t *testing.T) {
	log1 := "racelong: long:internal/llvm:2: test -count=1 -v -timeout=25m -run ^(TestA|TestB)$ ./internal/llvm (05:17Z)\n" +
		"=== RUN   TestA\n--- PASS: TestA (12.50s)\n    --- PASS: TestA/sub (3.00s)\n--- FAIL: TestB (30.00s)\n" +
		"racelong: fail long:internal/llvm:2\nracelong: race:std:json: test --race (05:40Z)\n--- PASS: TestX (99.00s)\n"
	log2 := "racelong: long:internal/llvm:2: test -count=1 -v -run ^(TestA)$ ./internal/llvm (06:00Z)\n--- PASS: TestA (40.25s)\nok  \tgithub.com/xo-lang/xo/internal/llvm\t41.000s\n"
	// a golden suite: 0 s for itself, its parallel subtests' wall time on
	// the package line (one test in the unit); with two tests the package
	// line is not one test's
	log3 := "racelong: long:internal/llvm:0: test -count=1 -v -timeout=280m -run ^(TestGolden)$ ./internal/llvm (07:00Z)\n--- PASS: TestGolden (0.00s)\n    --- PASS: TestGolden/a (9.00s)\nok  \tgithub.com/xo-lang/xo/internal/llvm\t612.500s\n" +
		"racelong: long:internal/llvm:1: test -count=1 -v -run ^(TestC|TestD)$ ./internal/llvm (07:20Z)\n--- PASS: TestC (1.00s)\nFAIL\tgithub.com/xo-lang/xo/internal/llvm\t900.000s\n"
	lt := map[string]map[string]float64{}
	parseLongTimes(log1, lt)
	parseLongTimes(log2, lt)
	parseLongTimes(log3, lt)
	want := map[string]map[string]float64{"internal/llvm": {"TestA": 41, "TestB": 30, "TestGolden": 612.5, "TestC": 1}}
	if !reflect.DeepEqual(lt, want) {
		t.Errorf("got %v, want %v", lt, want)
	}
}

// TestParseLongTimesTimeout: a test still running when its unit's go test
// timed out (its parallel subtests in go's "running tests" list) took at
// least the timeout less the tests that finished in that unit (task
// #2369: TestDebugInfoSameOutputLLVM read 0 s, so its chunk kept 25m and
// timed out on every run).
func TestParseLongTimesTimeout(t *testing.T) {
	log := "racelong: long:internal/llvm:0: test -count=1 -v -timeout=25m -run ^(TestA|TestD|TestE)$ ./internal/llvm (17:09Z)\n" +
		"--- PASS: TestA (30.00s)\n--- PASS: TestE (70.00s)\n" +
		"panic: test timed out after 25m0s\n\trunning tests:\n\t\tTestD/aead_diff (1m10s)\n\t\tTestD/grpc_calls (30s)\n\n" +
		"goroutine 1 [running]:\nFAIL\tgithub.com/xo-lang/xo/internal/llvm\t1500.257s\n" +
		"racelong: long:internal/llvm:0: exit status 1\n"
	lt := map[string]map[string]float64{"internal/llvm": {"TestD": 0}}
	parseLongTimes(log, lt)
	want := map[string]map[string]float64{"internal/llvm": {"TestA": 30, "TestD": 1400, "TestE": 70}}
	if !reflect.DeepEqual(lt, want) {
		t.Errorf("got %v, want %v", lt, want)
	}
}

// TestChunkTimeout: a chunk past longBudget gets three times its time, at
// most longOver (50 minutes) over the rotation's timeout (task #1983).
func TestChunkTimeout(t *testing.T) {
	for _, c := range []struct {
		to   string
		secs float64
		want string
	}{
		{"25m", 300, "25m"},  // within the budget
		{"25m", 1089, "54m"}, // 3x 18m
		{"25m", 3420, "75m"}, // 171m capped at 25m + 50m
		{"25m", 500, "25m"},  // 3x is 25m: no change
		{"25m", 600, "30m"},  // 3x 10m
		{"5m", 1200, "55m"},  // capped
		{"bad", 9999, "bad"}, // kept
	} {
		if got := chunkTimeout(c.to, c.secs); got != c.want {
			t.Errorf("chunkTimeout(%s, %v) = %s, want %s", c.to, c.secs, got, c.want)
		}
	}
}
