package main

import (
	"regexp"
	"strings"
	"testing"
)

// TestUnwindStepCode (task #1574): llrt unwind's step, the fault
// unwinder's hottest function (bench/perf/fault), as the native backend
// writes it for linux/amd64 and linux/arm64. Each pattern is a codegen
// change that took instructions out of its loops:
//   - x86_disp folds `S_VAL + o`, a checked add the value ranges prove
//     safe, into the load's displacement (no `leaq 768(`);
//   - the backend folds sp_off() / 8 and % 64 after inlining has_rule
//     (no `sarq $3` / `asr ..., #3`);
//   - fuse_shift_add makes `wo + 8 * rt.ctz(m)` one shifted add (a
//     scaled lea, `,8)`; arm64 `lsl #3` in an add).
func TestUnwindStepCode(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a program")
	}
	t.Parallel()
	dir := writeFiles(t, map[string]string{
		"xo.mod":  "module example.com/unwindcode\n",
		"main.xo": "fn main(os: Os) {\n  let xs: List[Int] = [1, 2]\n  os.stdio.println(\"${xs[os.env.args().len()]}\")\n}\n",
	})
	chdir(t, dir)
	cases := []struct {
		backend, target string
		want, not       []string
	}{
		{"amd64", "linux/amd64", []string{`leaq \(%r[a-z0-9]+,%r[a-z0-9]+,8\), %r`}, []string{`leaq 768\(`, `sarq \$3,`}},
		{"arm64", "linux/arm64", []string{`add x[0-9]+, x[0-9]+, x[0-9]+, lsl #3`}, []string{`asr x[0-9]+, x[0-9]+, #3`}},
	}
	for _, c := range cases {
		out := xo(t, "asm", "--backend="+c.backend, "--targets="+c.target, "--fn=unwind.step", ".").want(0).out
		if !strings.Contains(out, "func unwind.step") {
			t.Fatalf("%s: xo asm --fn=unwind.step has no unwind.step:\n%s", c.target, firstLines(out, 5))
		}
		for _, p := range c.want {
			if !regexp.MustCompile(p).MatchString(out) {
				t.Errorf("%s: unwind.step lacks %q", c.target, p)
			}
		}
		for _, p := range c.not {
			if m := regexp.MustCompile(p).FindString(out); m != "" {
				t.Errorf("%s: unwind.step has %q (%s)", c.target, m, p)
			}
		}
	}
}
