package llvm

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/testtmp"
	"github.com/xo-lang/xo/internal/xotool"
)

// maxXoIRBlocks caps the basic blocks of any one function in xo's own LLVM
// IR (task #1104, gotchas/golden-trace-build-native-instcombine.md). One
// function of 7,276 blocks (x.build_native) held clang's InstCombine for
// 583 of the 1,351 s of the golden trace's instrumented build of xo (#1093,
// #1096), and the inline_rt chains of 6,880 and 6,147 blocks were the next
// (#1099). Split, the largest is x.arm64.G.regalloc at 3,894 (2026-12-01).
// A function past the cap is split into smaller functions, not a higher cap.
const maxXoIRBlocks = 5000

// irFnBlocks reads LLVM IR text and gives each defined function's count of
// labelled blocks (the lines of its body that are neither indented nor
// comments), as the golden trace's optnone.sh counted them.
func irFnBlocks(r *bufio.Scanner) (map[string]int, error) {
	sizes := map[string]int{}
	name, in := "", false
	for r.Scan() {
		l := r.Text()
		if !in {
			if strings.HasPrefix(l, "define ") {
				name, in = l, true
				if i := strings.Index(name, "@"); i >= 0 {
					name = name[i:]
				}
				if i := strings.Index(name, "("); i >= 0 {
					name = name[:i]
				}
				sizes[name] = 0
			}
			continue
		}
		if strings.HasPrefix(l, "}") {
			in = false
			continue
		}
		if l != "" && l[0] != ' ' && l[0] != ';' {
			sizes[name]++
		}
	}
	return sizes, r.Err()
}

func TestIRFnBlocksCount(t *testing.T) {
	ir := "define i64 @\"x.f\"(i64 %a) {\n  %b = add i64 %a, 1\n  br label %L1\nL1:\n  ; c\n  br label %L2\nL2:\n  ret i64 %b\n}\n\ndefine void @g() {\n  ret void\n}\n"
	sizes, err := irFnBlocks(bufio.NewScanner(strings.NewReader(ir)))
	if err != nil {
		t.Fatal(err)
	}
	if sizes[`@"x.f"`] != 2 || sizes["@g"] != 0 || len(sizes) != 2 {
		t.Errorf("irFnBlocks: %v, want x.f 2, g 0", sizes)
	}
}

// TestXoIRFunctionBlocks fails when a function of xo's own LLVM IR (`xo asm
// --backend=llvm ./compiler/xo`, no clang) has more than maxXoIRBlocks
// blocks. It runs in -short too: about 12 s and 4 GB (the Mac, 2026-12-01).
func TestXoIRFunctionBlocks(t *testing.T) {
	root, err := xotool.Root()
	if err != nil {
		t.Fatal(err)
	}
	cli, err := xotool.Command()
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(t.TempDir(), "xo.ll"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	args := append(append([]string{}, cli[1:]...), "asm", "--backend=llvm", filepath.Join(root, "compiler", "xo"))
	cmd := testtmp.Guard(exec.Command(cli[0], args...))
	cmd.Env = append(os.Environ(), "XO_LLVM_SPLIT=1")
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = f, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("xo %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<30)
	sizes, err := irFnBlocks(sc)
	if err != nil {
		t.Fatal(err)
	}
	if len(sizes) < 1000 {
		t.Fatalf("xo's IR has %d functions: not the whole compiler?", len(sizes))
	}
	type fn struct {
		name string
		n    int
	}
	var all []fn
	for k, v := range sizes {
		all = append(all, fn{k, v})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].n > all[j].n || all[i].n == all[j].n && all[i].name < all[j].name })
	var top []string
	for _, x := range all[:min(5, len(all))] {
		top = append(top, fmt.Sprintf("%s %d", x.name, x.n))
	}
	t.Logf("%d functions; largest: %s", len(all), strings.Join(top, ", "))
	for _, x := range all {
		if x.n <= maxXoIRBlocks {
			break
		}
		t.Errorf("%s has %d IR blocks, over %d: split it into smaller functions (clang's InstCombine is superlinear in one function's size; task #1104, gotchas/golden-trace-build-native-instcombine.md)", x.name, x.n, maxXoIRBlocks)
	}
}
