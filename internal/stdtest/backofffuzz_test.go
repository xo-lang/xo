package stdtest

// TestBackoffFuzz (task #1426): std/backoff against cenkalti/backoff
// v4.3.0's ExponentialBackOff. A case is an initial interval, a max
// interval, a multiplier, a randomization factor, a max elapsed time, a
// number of delays before Reset and after it, and the float64 values the
// Rand answers; v4's NextBackOff runs with a clock advanced by each
// returned interval (a randomization factor 0 uses v4 itself, otherwise
// v4's randomValue formula on the given values, as
// scripts/stdcorpus/backoff.go does), and std/backoff's delay with the
// same values and retry's max elapsed rule must answer the same
// intervals, with "stop" where v4 returns Stop.

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/hostile"
	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

var boBits = []float64{0, 0.25, 0.5, 0.75, 0.999}

func boGen(r *rand.Rand, i int) string {
	ini := []int64{1, 2, 500, 1000000, 500000000}[r.Intn(5)]
	maxi := []int64{1, 1000, 500000000, 5000000000}[r.Intn(4)]
	mult := []float64{1.0, 1.5, 2.0}[r.Intn(3)]
	rf := []float64{0, 0.1, 0.25, 0.5}[r.Intn(4)]
	maxe := []int64{0, 1000, 1000000000, 100000000000}[r.Intn(4)]
	k := r.Intn(9)
	k2 := r.Intn(6)
	n := 1 + r.Intn(20)
	f := []string{strconv.FormatInt(ini, 10), strconv.FormatInt(maxi, 10),
		strconv.FormatInt(int64(math.Float64bits(mult)), 10),
		strconv.FormatInt(int64(math.Float64bits(rf)), 10),
		strconv.FormatInt(maxe, 10), strconv.Itoa(k), strconv.Itoa(k2), strconv.Itoa(n)}
	for j := 0; j < n; j++ {
		f = append(f, strconv.FormatInt(int64(math.Float64bits(boBits[r.Intn(len(boBits))])), 10))
	}
	// a share of the cases takes a hostile length (the hostile dictionary)
	if r.Intn(4) == 0 {
		switch r.Intn(3) {
		case 0:
			f[0] = strconv.FormatUint(hostile.Pick(r, hostile.Lengths(63)), 10)
		case 1:
			f[1] = strconv.FormatUint(hostile.Pick(r, hostile.Lengths(63)), 10)
		default:
			f[4] = strconv.FormatUint(hostile.Pick(r, hostile.Lengths(63)), 10)
		}
	}
	return strings.Join(f, " ")
}

func boBlocks(out string, lines []string) map[int]string {
	idx := map[string]int{}
	for i, l := range lines {
		idx[l] = i
	}
	got := map[int]string{}
	cur := -1
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "== ") {
			if i, ok := idx[strings.TrimPrefix(l, "== ")]; ok {
				cur = i
			}
			continue
		}
		if cur >= 0 {
			got[cur] = l
			cur = -1
		}
	}
	return got
}

func TestBackoffFuzz(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the xo client")
	}
	seed := int64(envInt(t, "XO_BACKOFFFUZZ_SEED", 2))
	n := envInt(t, "XO_BACKOFFFUZZ_N", 300)
	backends := envBackends("XO_BACKOFFFUZZ_BACKENDS", []string{"arm64", "llvm"})
	r := rand.New(rand.NewSource(seed))
	lines := make([]string, n)
	for i := range lines {
		lines[i] = boGen(r, i)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	work, err := testtmp.Dir("xo-backofffuzz-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(work)
	// the Go side: internal/goref/backoff, its own module
	ref := filepath.Join(work, "goref-backoff")
	gb := exec.Command("go", "build", "-o", ref, ".")
	gb.Dir = filepath.Join(root, "internal", "goref", "backoff")
	if out, err := gb.CombinedOutput(); err != nil {
		t.Fatalf("go build goref/backoff: %v\n%s", err, out)
	}
	var in bytes.Buffer
	for i, l := range lines {
		fmt.Fprintf(&in, "%d seq %s\n", i, hex.EncodeToString([]byte(strings.ReplaceAll(l, " ", "\n"))))
	}
	var rout bytes.Buffer
	rc := exec.Command(ref)
	rc.Stdin = &in
	rc.Stdout = &rout
	rc.Stderr = os.Stderr
	if err := rc.Run(); err != nil {
		t.Fatalf("goref/backoff: %v", err)
	}
	want := map[int]string{}
	for _, l := range strings.Split(strings.TrimSpace(rout.String()), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		i, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		b, err := hex.DecodeString(f[1])
		if err != nil {
			t.Fatalf("goref answer %q: %v", l, err)
		}
		want[i] = string(b)
	}
	for _, b := range backends {
		bin := filepath.Join(work, "xo-"+b)
		xb := exec.Command(xo, "build", "--backend="+b, "-o", bin, filepath.Join(root, "scripts", "backoffdiff", "xo"))
		xb.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"))
		if out, err := xb.CombinedOutput(); err != nil {
			t.Fatalf("xo build --backend=%s: %v\n%s", b, err, out)
		}
		cmd := exec.Command(bin)
		cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
		var out, errb bytes.Buffer
		cmd.Stdout = &out
		cmd.Stderr = &errb
		if err := cmd.Run(); err != nil {
			t.Fatalf("%s: %v\nstderr:\n%s", b, err, errb.String())
		}
		got := boBlocks(out.String(), lines)
		bad := 0
		for i := 0; i < n; i++ {
			if got[i] == want[i] {
				continue
			}
			if bad < 10 {
				t.Errorf("%s case %d (seed %d): %s\ngot\n%s\nwant\n%s", b, i, seed, lines[i], got[i], want[i])
			}
			bad++
		}
		if bad > 0 {
			t.Fatalf("%s: %d of %d cases differ (seed %d)", b, bad, n, seed)
		}
		t.Logf("%s: %d cases equal v4 (seed %d)", b, n, seed)
	}
}
