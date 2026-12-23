// Package devgoldens holds the thin Go tests over `xo dev` (decision
// 0209): each runs one harness of the xo the tests use (internal/xotool)
// and fails with the programs that failed. The harness logic (building,
// running, comparing byte for byte, the pass cache, the workers) is in
// Xo, compiler/cli/dev; these tests only keep `go test` tiers and the EC2
// batches running it. -short samples every 25th golden program; the
// default runs all with the pass cache; XO_DEV_FORCE=1 (the full tier,
// releases) ignores the cache.
package devgoldens

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/runfilter"
	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// outcome is one program line of `xo dev goldens --json`.
type outcome struct {
	Name    string `json:"name"`
	Dir     string `json:"dir"`
	Status  string `json:"status"`
	Why     string `json:"why"`
	BuildMS int    `json:"build_ms"`
	RunMS   int    `json:"run_ms"`
}

// summary is its last line.
type summary struct {
	Programs int `json:"programs"`
	Pass     int `json:"pass"`
	Cached   int `json:"cached"`
	Fail     int `json:"fail"`
	WallMS   int `json:"wall_ms"`
}

func jobs() string {
	if v := os.Getenv("XO_DEV_JOBS"); v != "" {
		return v
	}
	return strconv.Itoa(cpuJobs())
}

// cpuJobs is the workers a run takes by CPUs: GOMAXPROCS, which follows a
// container's CPU quota where NumCPU does not (host 4 is an 8-CPU
// container that shows its VM's 20 CPUs, task #1165), at most 8.
func cpuJobs() int {
	return max(1, min(runtime.GOMAXPROCS(0), 8))
}

// llvmJobMB is the memory one worker of the LLVM goldens is counted at:
// ctier f8fc40a00c on the 24 GB host ran 8 workers, its tree peaked at
// 22,180 MB (2,772 MB a worker: xo with std parsed, then clang's -O2
// -flto link), the host at 23,383 of 23,993 MB, and 13 builds were
// killed (task #731). It was 3,500 MB (a quarter more than that) until
// #1170's sample 3 on host 4: 6 workers over all 1,037 programs peaked the
// cgroup at 23,928 MB with 22,290 MB available at the start, 3,988 MB a
// worker. A worker's xo grows with the programs it builds (1.1 to 2.65 GB
// over 591 programs, the heap it maps, not the live heap, and
// debug.mem_trim between builds does not return it: task #1177), so a
// worker was counted at what a whole run reached, 4,000 MB. That cgroup
// peak counted page cache (memory.current: #1179's peak4 reached the
// 24 GB limit 270 s in, with no build yet at its peak). Since task #1179
// a worker's xo is recycled every 10 builds, and peak5 on host 4 (all
// 1,037 programs, 6 workers, backend and pass caches off, 5 s samples)
// measured the summed RSS of the xo workers and their clang and ld
// children at 12,759 MB (2,126 MB a worker; the cgroup's anon peak
// 12,036 MB, one xo 1,578 MB at most). A worker is counted at 2,700 MB,
// 27% above that peak. Task #1186 ended the recycle (region records
// borrow the main heap's free blocks): one worker over 80 builds reached
// 1,333 MB maxrss (hs27 on host 2), below peak5's one xo at 1,578 MB.
const llvmJobMB = 2700

// llvmWorkerPeakMB is the memory a worker's tree (xo and its clang links)
// reached over a whole run of the LLVM goldens with workers recycled
// every 10 builds (task #1179, before #1186 ended the recycle): #1179 peak5's summed RSS over its 6
// workers.
const llvmWorkerPeakMB = 12759 / 6

// goldensJobs is jobs for a run of xo dev goldens with args: the LLVM
// goldens also take no more workers than the memory the host has free
// holds (XO_DEV_JOBS still decides when set).
func goldensJobs(args []string) string {
	if v := os.Getenv("XO_DEV_JOBS"); v != "" {
		return v
	}
	n := cpuJobs()
	for _, a := range args {
		if a == "--backend=llvm" {
			n = capJobs(n, availMB(), llvmJobMB)
		}
	}
	return strconv.Itoa(n)
}

// capJobs is n workers cut to what availMB of free memory holds at
// perJobMB each, one at least; n when the free memory is not known (0).
func capJobs(n, availMB, perJobMB int) int {
	if availMB <= 0 || perJobMB <= 0 {
		return n
	}
	return max(1, min(n, availMB/perJobMB))
}

// availMB is the memory the host can give new work, in MB: Linux's
// MemAvailable, or less when the cgroup's memory.max leaves less (a
// container's /proc/meminfo is its VM's: host 4 showed 51 GB available
// in a 24 GB container, so 8 LLVM workers ran and builds timed out or were
// killed, task #1165); 0 where it is not known (the Mac's gates run on a
// 96 GB machine and are not cut).
func availMB() int {
	meminfo, _ := os.ReadFile("/proc/meminfo")
	cgMax, _ := os.ReadFile("/sys/fs/cgroup/memory.max")
	cgCur, _ := os.ReadFile("/sys/fs/cgroup/memory.current")
	cgStat, _ := os.ReadFile("/sys/fs/cgroup/memory.stat")
	return availFrom(string(meminfo), string(cgMax), string(cgCur), string(cgStat))
}

// availFrom is availMB from the text of /proc/meminfo and the cgroup's
// memory.max, memory.current and memory.stat (each "" when it cannot be
// read). The cgroup's use leaves out its inactive_file pages: page cache
// the kernel reclaims before it fails an allocation. memory.current
// counts them, and after a gate's earlier steps they filled most of host
// 4's 24 GB, so the LLVM goldens were cut to 1 worker and ran past the
// lease (task #1170).
func availFrom(meminfo, cgMax, cgCur, cgStat string) int {
	avail := 0
	for _, l := range strings.Split(meminfo, "\n") {
		if f := strings.Fields(l); len(f) >= 2 && f[0] == "MemAvailable:" {
			kb, _ := strconv.Atoi(f[1])
			avail = kb / 1024
		}
	}
	limit, err1 := strconv.ParseInt(strings.TrimSpace(cgMax), 10, 64)
	used, err2 := strconv.ParseInt(strings.TrimSpace(cgCur), 10, 64)
	if err1 != nil || err2 != nil || limit <= 0 {
		return avail // "max" (no limit), or no cgroup v2
	}
	for _, l := range strings.Split(cgStat, "\n") {
		if f := strings.Fields(l); len(f) == 2 && f[0] == "inactive_file" {
			if n, err := strconv.ParseInt(f[1], 10, 64); err == nil {
				used = max(0, used-n)
			}
		}
	}
	free := int(max(0, limit-used) >> 20)
	if avail <= 0 {
		return max(1, free)
	}
	return min(avail, max(1, free))
}

// TestGoldensJobsFitMemory: the LLVM goldens take fewer workers on a host
// with little free memory, and no other run is cut (task #731: 8 workers
// on the 24 GB host had 13 builds killed).
func TestGoldensJobsFitMemory(t *testing.T) {
	for _, c := range []struct{ n, avail, per, want int }{
		{8, 20000, 3500, 5}, // the 24 GB host with 20 GB free
		{8, 52000, 3500, 8}, // the 52 GB host: not cut
		{8, 3000, 3500, 1},  // one at least
		{8, 0, 3500, 8},     // not known: not cut
		{4, 96000, 3500, 4}, // never more than asked
		{8, 28000, 3500, 8}, // exactly enough
		{8, 27999, 3500, 7},
	} {
		if got := capJobs(c.n, c.avail, c.per); got != c.want {
			t.Errorf("capJobs(%d, %d, %d) = %d, want %d", c.n, c.avail, c.per, got, c.want)
		}
	}
	t.Setenv("XO_DEV_JOBS", "")
	cpus := strconv.Itoa(max(1, min(runtime.GOMAXPROCS(0), 8)))
	if got := goldensJobs([]string{"--backend=arm64", "dir"}); got != cpus {
		t.Errorf("goldensJobs of the arm64 goldens = %s, want %s (only the LLVM goldens are cut)", got, cpus)
	}
	if got, _ := strconv.Atoi(goldensJobs([]string{"--backend=llvm", "dir"})); got < 1 || got > 8 {
		t.Errorf("goldensJobs of the LLVM goldens = %d, want 1 to 8", got)
	}
	t.Setenv("XO_DEV_JOBS", "3")
	if got := goldensJobs([]string{"--backend=llvm"}); got != "3" {
		t.Errorf("goldensJobs with XO_DEV_JOBS=3 = %s, want 3", got)
	}
}

// TestAvailMBFollowsCgroup: a container's memory limit caps the memory
// the LLVM goldens are sized by (task #1165: host 4's /proc/meminfo showed
// its VM's 51 GB in a 24 GB container, so 8 workers ran where 5 fit).
func TestAvailMBFollowsCgroup(t *testing.T) {
	const host4 = "MemTotal:       57466336 kB\nMemAvailable:   51510484 kB\n"
	for _, c := range []struct {
		name, meminfo, cgMax, cgCur string
		want                        int
	}{
		{"host 4 container", host4, "25769803776\n", "3862777856\n", 20892},
		{"no limit", host4, "max\n", "3862777856\n", 50303},
		{"no cgroup", host4, "", "", 50303},
		{"limit above the VM", "MemAvailable: 1024000 kB\n", "25769803776\n", "0\n", 1000},
		{"over the limit", host4, "1048576\n", "2097152\n", 1},
		{"no meminfo", "", "25769803776\n", "3862777856\n", 20892},
		{"nothing known", "", "", "", 0},
	} {
		if got := availFrom(c.meminfo, c.cgMax, c.cgCur, ""); got != c.want {
			t.Errorf("%s: availFrom = %d, want %d", c.name, got, c.want)
		}
	}
	if got := capJobs(8, availFrom(host4, "25769803776", "3862777856", ""), llvmJobMB); got != 7 {
		t.Errorf("host 4's LLVM goldens take %d workers, want 7", got)
	}
}

// TestAvailMBLeavesOutPageCache: reclaimable page cache in the cgroup is
// not counted as used (task #1170: after a gate's earlier steps host 4's
// memory.current was mostly inactive_file, the LLVM goldens were cut to
// 1 worker and devllvm ran past its 95-minute lease).
func TestAvailMBLeavesOutPageCache(t *testing.T) {
	const host4 = "MemTotal:       57466336 kB\nMemAvailable:   51510484 kB\n"
	const gb = int64(1) << 30
	limit, cur := 24*gb, 23*gb
	stat := fmt.Sprintf("anon %d\nfile %d\nactive_file %d\ninactive_file %d\n", 3*gb, 20*gb, 2*gb, 18*gb)
	got := availFrom(host4, strconv.FormatInt(limit, 10), strconv.FormatInt(cur, 10), stat)
	if want := int((limit - (cur - 18*gb)) >> 20); got != want {
		t.Errorf("availFrom with 18 GB of inactive page cache = %d MB, want %d", got, want)
	}
	if n := capJobs(8, got, llvmJobMB); n != 7 {
		t.Errorf("a cache-filled 24 GB host's LLVM goldens take %d workers, want 7", n)
	}
	// no memory.stat, or one without inactive_file: memory.current as is
	if got := availFrom(host4, "25769803776", "3862777856", "anon 1\n"); got != 20892 {
		t.Errorf("availFrom without inactive_file = %d, want 20892", got)
	}
}

// devGoldens runs `xo dev goldens --json` with args from the repository
// root and fails t with each failing program.
// loadScaled is args with --timeout=N multiplied by scale, a load factor
// in thousandths (XO_GATE_LOAD_SCALE, offload-gate.sh: heavyd's lease
// limit scaled for the Mac's load over the unscaled one), at most 4
// times. A container on the Mac reads the Docker VM's load, not the
// Mac's, so --timeout-load alone left 24 of ctier 16187d9d98's LLVM
// builds at 480 s on host 4 (task #1158). An empty, bad or at most 1000
// scale leaves args as they are.
func loadScaled(args []string, scale string) []string {
	k, err := strconv.Atoi(scale)
	if err != nil || k <= 1000 {
		return args
	}
	if k > 4000 {
		k = 4000
	}
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = a
		if v, ok := strings.CutPrefix(a, "--timeout="); ok {
			if n, err := strconv.Atoi(v); err == nil {
				out[i] = "--timeout=" + strconv.Itoa((n*k+999)/1000)
			}
		}
	}
	return out
}

func devGoldens(t *testing.T, args ...string) {
	t.Helper()
	devGoldensSkip(t, nil, args...)
}

// devGoldensSkip is devGoldens where a failing program for which skip
// returns a reason is skipped instead (a program the run cannot build by
// design, such as a C binding under --ld=macho).
func devGoldensSkip(t *testing.T, skip func(xo, root, dir string) string, args ...string) {
	t.Helper()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	args = loadScaled(args, os.Getenv("XO_GATE_LOAD_SCALE"))
	j := goldensJobs(args)
	// the worker count in the step's log, so a run cut to one worker shows
	// from its start (task #1170)
	t.Logf("xo dev goldens: %s workers (GOMAXPROCS %d, available %d MB)", j, runtime.GOMAXPROCS(0), availMB())
	full := []string{"dev", "goldens", "--json", "-j", j}
	if testing.Short() {
		full = append(full, "--sample=25")
	}
	if os.Getenv("XO_DEV_FORCE") == "1" {
		full = append(full, "--force")
	}
	// -run TestDevGoldensX/NAME (and -skip) choose the programs built,
	// not only the subtests reported: --only keeps the directories that
	// contain /NAME (a longer name that starts with NAME is built too and
	// not reported)
	sel, filtered := runfilter.Sub(t)
	chosen := map[string]bool{}
	if filtered {
		var only []string
		for _, a := range args {
			if strings.HasPrefix(a, "-") {
				continue
			}
			ents, _ := os.ReadDir(filepath.Join(root, a))
			for _, e := range ents {
				if e.IsDir() && sel(e.Name()) {
					chosen[e.Name()] = true
					only = append(only, "/"+e.Name())
				}
			}
		}
		if len(only) == 0 {
			t.Skip("-run selects no program")
		}
		full = append(full, "--only="+strings.Join(only, ","))
	}
	full = append(full, args...)
	cmd := testtmp.Guard(exec.Command(xo, full...))
	cmd.Dir = root
	// xo takes its working directory from $PWD, which go test leaves at
	// the package directory; a wrong one hid gc_config's xo.mod gc lines
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var sum summary
	var fails []string
	sc := bufio.NewScanner(bytes.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		line := sc.Bytes()
		if bytes.Contains(line, []byte(`"programs":`)) {
			if jerr := json.Unmarshal(line, &sum); jerr != nil {
				t.Fatalf("summary %q: %v", line, jerr)
			}
			continue
		}
		var o outcome
		if jerr := json.Unmarshal(line, &o); jerr != nil {
			t.Fatalf("line %q: %v", line, jerr)
		}
		if filtered && !chosen[filepath.Base(o.Dir)] && o.Name != "(discovery)" {
			continue
		}
		if o.Status == "fail" && timingGoldens[filepath.Base(o.Dir)] {
			first := o.Why
			o = rerunTiming(o, func() (outcome, error) { return runOne(xo, root, full, o.Dir) })
			if o.Status != "fail" {
				t.Logf("%s: the first run failed, the second passed (a timing golden under load): %s", o.Dir, first)
			}
		}
		skipped := ""
		if o.Status == "fail" && skip != nil {
			skipped = skip(xo, root, o.Dir)
		}
		if o.Status == "fail" && skipped == "" {
			fails = append(fails, o.Dir+": "+o.Why)
		}
		// one subtest a program, so -run selects programs as it does for
		// the other golden drivers
		t.Run(filepath.Base(o.Dir), func(t *testing.T) {
			if skipped != "" {
				t.Skip(skipped)
			}
			if o.Status == "fail" {
				t.Errorf("%s: %s", o.Dir, o.Why)
			}
		})
	}
	if sum.Programs == 0 {
		t.Fatalf("xo %s: no summary (%v)\n%s%s", strings.Join(full, " "), err, out, stderr.String())
	}
	t.Logf("%d programs: %d pass (%d cached), %d fail, %d ms", sum.Programs, sum.Pass, sum.Cached, sum.Fail, sum.WallMS)
	if len(fails) > 0 {
		t.Logf("%d failing:\n%s", len(fails), strings.Join(fails, "\n"))
	}
}

// timingGoldens print whether a time bound held, so a difference counts
// only when it repeats (public CI run 51427539636: fair_pairs' "median
// wake under 300 ms late: false" on a 4 vCPU runner beside other builds;
// the rule of internal/llvm matchesOnRerun and internal/arm64
// timingGoldens). Every other golden must match on its first run: a rerun
// would hide a race.
var timingGoldens = map[string]bool{"fair_pairs": true}

// rerunTiming is the outcome of a failed timing golden: the second run's
// when it ran, else the first's.
func rerunTiming(o outcome, rerun func() (outcome, error)) outcome {
	if !strings.HasPrefix(o.Why, "differs: ") {
		return o // a build that failed, a crash or a timeout is no late line
	}
	if again, err := rerun(); err == nil {
		return again
	}
	return o
}

// runOne is the outcome of the one program dir, run by xo with the
// arguments of the whole run.
func runOne(xo, root string, full []string, dir string) (outcome, error) {
	// a flag after the first directory is read as a directory; full
	// starts with "dev goldens"
	args := []string{full[0], full[1], "--only=/" + filepath.Base(dir)}
	for _, a := range full[2:] {
		if !strings.HasPrefix(a, "--only=") && !strings.HasPrefix(a, "--sample=") {
			args = append(args, a)
		}
	}
	cmd := testtmp.Guard(exec.Command(xo, args...))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root)
	out, _ := cmd.Output() // a failing program exits 1; its line says why
	for _, line := range bytes.Split(out, []byte("\n")) {
		var o outcome
		if json.Unmarshal(line, &o) == nil && o.Dir == dir {
			return o, nil
		}
	}
	return outcome{}, fmt.Errorf("no outcome of %s", dir)
}

// TestTimingGoldenRerun: a timing golden's different output counts only
// when it repeats, and any other failure counts at once.
func TestTimingGoldenRerun(t *testing.T) {
	late := outcome{Name: "fair_pairs", Status: "fail", Why: "differs: line 4"}
	killed := outcome{Name: "fair_pairs", Status: "fail", Why: "build: killed"}
	pass := outcome{Name: "fair_pairs", Status: "pass"}
	for _, c := range []struct {
		name        string
		first, next outcome
		err         error
		want        string
	}{
		{"the second run matches", late, pass, nil, "pass"},
		{"the second run differs too", late, late, nil, "fail"},
		{"no second run", late, outcome{}, fmt.Errorf("none"), "fail"},
		{"not a difference", killed, pass, nil, "fail"},
	} {
		if got := rerunTiming(c.first, func() (outcome, error) { return c.next, c.err }); got.Status != c.want {
			t.Errorf("%s: %s, want %s", c.name, got.Status, c.want)
		}
	}
}

func nativeArm64(t *testing.T) {
	if runtime.GOARCH != "arm64" || (runtime.GOOS != "darwin" && runtime.GOOS != "linux") {
		t.Skip("the arm64 backend builds on darwin/arm64 and linux/arm64 hosts")
	}
}

// TestDevLLVMShards: the devllvm step's shards
// (testdata/devllvm-shards.txt, scripts/gate.sh XO_GATE_DEVLLVM_SHARD;
// task #1170) together run every program of TestDevGoldensLLVM exactly
// once, and none holds more than half of them, so each fits its lease.
// A new program directory whose name no pattern matches fails here, not
// as a program the full tier silently never builds.
func TestDevLLVMShards(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "devllvm-shards.txt"))
	if err != nil {
		t.Fatal(err)
	}
	var shards []*regexp.Regexp
	for _, l := range strings.Split(string(data), "\n") {
		if l = strings.TrimSpace(l); l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if strings.Contains(l, "/") {
			t.Errorf("pattern %q has a /, which go test -run splits at", l)
		}
		shards = append(shards, regexp.MustCompile(l))
	}
	if len(shards) < 2 {
		t.Fatalf("%d shards, want at least 2", len(shards))
	}
	count := make([]int, len(shards))
	total := 0
	for _, dir := range []string{"internal/llvm/testdata/golden", "internal/arm64/testdata/run"} {
		ents, err := os.ReadDir(filepath.Join("..", "..", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if !e.IsDir() {
				continue
			}
			total++
			var in []int
			for i, re := range shards {
				if re.MatchString(e.Name()) {
					in = append(in, i+1)
					count[i]++
				}
			}
			if len(in) != 1 {
				t.Errorf("%s/%s is in shards %v, want exactly one", dir, e.Name(), in)
			}
		}
	}
	if total < 1000 {
		t.Fatalf("%d programs, want the 1,000 or more of TestDevGoldensLLVM", total)
	}
	for i, c := range count {
		if 2*c > total {
			t.Errorf("shard %d has %d of %d programs, more than half", i+1, c, total)
		}
	}
	t.Logf("%d programs, shards %v", total, count)
}

// TestDevGoldensArm64 is scripts/selfhost-goldens.py's arm64 run.
func TestDevGoldensArm64(t *testing.T) {
	nativeArm64(t)
	// 240 s a build, as for LLVM: crypto_prims timed out at 120 s at load
	// 49 to 71 on the Mac (2026-10-19), 4.0 s when idle
	devGoldens(t, "--backend=arm64", "--timeout=240", "internal/llvm/testdata/golden", "internal/arm64/testdata/run")
}

// TestDevGoldensLLVM is scripts/selfhost-goldens.py with XO1_BACKEND=llvm.
func TestDevGoldensLLVM(t *testing.T) {
	if _, err := xotool.Clang(); err != nil {
		t.Skip(err)
	}
	// 480 s a build, not xo dev's 120: http_tls took 71 s at load 47 on
	// the Mac (2026-10-16), and clang's -O pass dominates under load; at
	// 240 s the hourly at fa8b12204 (2026-10-22) timed out in the -O2 -flto
	// link of http_stream_body_h2 (clang 2.5 minutes, then ld still
	// running at 1.5), xo itself fine. On an overloaded host the limit
	// grows with the load per CPU, to 4 times at most (--timeout-load,
	// task #583: 23 builds of ctier 8cfdb4e0d timed out at 480 s on host 4
	// beside two other gates; alone on host 3 the same run passed with
	// its slowest builds at 220 to 269 s, 40 to 50 s each built alone, and
	// pass_const_edges, one 1,600 line function, at 235 s alone)
	devGoldens(t, "--backend=llvm", "--timeout=480", "--timeout-load=4", "internal/llvm/testdata/golden", "internal/arm64/testdata/run")
}

// TestDevGoldensELF is scripts/elf-goldens.py on a linux/arm64 host: the
// programs linked by compiler/macho with no C toolchain (and, since
// decision 0234, no C runtime), run directly.
func TestDevGoldensELF(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "arm64" {
		t.Skip("runs the linux/arm64 executables on a linux/arm64 host")
	}
	devGoldensSkip(t, usesC, "--backend=arm64", "--flags=--target=linux/arm64 --ld=macho", "internal/llvm/testdata/golden", "internal/arm64/testdata/run")
}

// usesC says why the program in dir cannot link with --ld=macho: one of
// its inputs is a C binding (`use c`, which `xo build --list-inputs`
// lists as a file in a cbind directory, .xo/cbind or under go test the
// cache's test-cbind: the program's own or a std module's, such as
// std/sqlite's), whose C sources only cc compiles. "" for any other
// program. native_sqlite_file failed TestDevGoldensELF whenever the short
// run's sample drew it (2026-11-17, latent since 42932f374).
func usesC(xo, root, dir string) string {
	cmd := testtmp.Guard(exec.Command(xo, "build", "--list-inputs", dir))
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root)
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" && strings.HasSuffix(filepath.Base(filepath.Dir(line)), "cbind") {
			return "uses C (" + filepath.Base(line) + "): --ld=macho links no C sources"
		}
	}
	return ""
}

// devRun runs another `xo dev` harness that prints `FAIL` lines and a
// count, from the repository root.
func devRun(t *testing.T, args ...string) {
	t.Helper()
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	cmd := testtmp.Guard(exec.Command(xo, append([]string{"dev"}, args...)...))
	cmd.Dir = root
	// xo takes its working directory from $PWD, which go test leaves at
	// the package directory; a wrong one hid gc_config's xo.mod gc lines
	cmd.Env = append(os.Environ(), "XO_STD="+filepath.Join(root, "std"), "PWD="+root)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", bytes.TrimSpace(out))
	if err != nil {
		t.Fatalf("xo dev %s: %v", strings.Join(args, " "), err)
	}
}

// TestDevErrorcheck is the error check suite (decision 0217).
func TestDevErrorcheck(t *testing.T) {
	devRun(t, "errorcheck", "-j", jobs(), "test/errorcheck")
}

// TestDevCodegen is the codegen pattern suite (decision 0217).
func TestDevCodegen(t *testing.T) {
	// not in -short (owner 2026-11-22, xw decision #313, task #749): 104
	// builds, 170 s of CPU of the short run's 1,480 on a 12 core host, and
	// the same suite runs by itself where it matters: scripts/gate.sh's
	// codegen step for every push that changes compiler/ssa, arm64 or llvm
	// (pushq.sh refuses one without it) and scripts/lead/hourly.sh on main
	if testing.Short() {
		t.Skip("the pattern suite runs in the codegen gate step and in main's tier (xo dev codegen test/codegen), not in -short")
	}
	backends := "llvm"
	if runtime.GOARCH == "arm64" && (runtime.GOOS == "darwin" || runtime.GOOS == "linux") {
		backends = "arm64,llvm"
	}
	devRun(t, "codegen", "--backend="+backends, "-j", jobs(), "test/codegen")
}

// TestUsesC: usesC finds a C binding a std module brings (native_sqlite_file
// uses std/sqlite, whose C is not in the golden's directory) and none in a
// program without one, so TestDevGoldensELF skips the first and still fails
// the second.
func TestUsesC(t *testing.T) {
	xo, err := xotool.Path()
	if err != nil {
		t.Fatal(err)
	}
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	if why := usesC(xo, root, filepath.Join(root, "internal/llvm/testdata/golden/native_sqlite_file")); !strings.Contains(why, "uses C (c_xo_sqlite_") {
		t.Errorf("native_sqlite_file: usesC = %q, want a C binding of std/sqlite", why)
	}
	if why := usesC(xo, root, filepath.Join(root, "internal/llvm/testdata/golden/arith")); why != "" {
		t.Errorf("arith: usesC = %q, want none", why)
	}
}

// TestLoadScaled: XO_GATE_LOAD_SCALE stretches --timeout (task #1158).
func TestLoadScaled(t *testing.T) {
	for _, c := range []struct {
		scale, want string
	}{
		{"", "--timeout=480"},
		{"x", "--timeout=480"},
		{"1000", "--timeout=480"},
		{"1355", "--timeout=651"},
		{"9000", "--timeout=1920"},
	} {
		got := loadScaled([]string{"--backend=llvm", "--timeout=480", "--timeout-load=4"}, c.scale)
		if got[1] != c.want || got[0] != "--backend=llvm" || got[2] != "--timeout-load=4" {
			t.Errorf("scale %q: %v, want %s", c.scale, got, c.want)
		}
	}
}

// TestLLVMWorkersFitMeasuredPeak: the workers the LLVM goldens take on a
// host, each at the peak a worker's tree reached over a whole run, fit in
// the memory the host had free (task #1177: #1170 sample 3 started 6
// workers with 22,290 MB available and the cgroup peaked at 23,928 MB).
func TestLLVMWorkersFitMeasuredPeak(t *testing.T) {
	for _, avail := range []int{22290, 20892, 19456, 52000, 4000} {
		n := capJobs(8, avail, llvmJobMB)
		if avail >= llvmWorkerPeakMB && n*llvmWorkerPeakMB > avail {
			t.Errorf("%d MB available: %d LLVM workers reach %d MB at their measured peak (%d MB each)", avail, n, n*llvmWorkerPeakMB, llvmWorkerPeakMB)
		}
	}
}
