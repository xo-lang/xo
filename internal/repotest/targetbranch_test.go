package repotest

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/xo-lang/xo/internal/stdcoverage"
)

// The platform-port guard (task #362, class 6 of the 2026-11-18 bug
// survey: 86 fixes, mostly Windows, wasm, FreeBSD and amd64 paths that no
// program built for that target reached). The checker's resolved call
// graph (`xo dev edges`, stdcoverage.SweepDirs: each lane's programs and
// std's bodies) is walked once for each lane's target, with the branches
// on the build's target folded as compiler/ssa folds them (expr.xo
// target_test: `target.os` and `target.arch` tests, a direct call of
// sysio.layer() or netconn.os() compared with a number, the build flag
// calls, and `!`, `&&`, `||` when their left side decides; a `match
// target.os` or `target.arch` builds only its arm). A call site in a
// branch the target does not build is not followed. Two checks read the
// walks:
//
//   - check 1, TestTargetBranchesExercised: each branch taken only on some
//     targets (an `if` or `else` on the target, a `match target` arm, the
//     rest of a function after a taken `if` that returns) of a std
//     function some lane reaches is reached on a lane whose target takes
//     it, or is listed in testdata/target_branches_allow.txt with a reason
//     and a task.
//   - check 2, TestWasmNativeOnlyGuarded: no call site the wasm lane
//     reaches names an rt.* intrinsic the wasm backend lowers no code for
//     (testdata/intrinsic_gaps.txt's wasm lines, but those compiler/ssa
//     lowers itself), unless testdata/wasm_native_only_allow.txt lists it
//     with a reason and a task. 6cac2d436 is the proof: without its
//     `target.os != TargetOs.Wasi`, sysio.fs_read_mapped's mapped path is
//     built for wasm and reached from the fs_read_mapped golden, which
//     only the slow TestSelfhostWasm saw.
//
// The sweep runs `xo dev edges` on every lane program (about 0.3 s each,
// XO_STDCOV_JOBS at a time), so both run where XO_TARGETBR_SWEEP=1 and
// XO_CLI name an xo: gate.sh's targetbr step and the scheduled tier.
// TestTargetFold checks the folding without an xo.

// tgt is a build target as the TargetOs and TargetArch variants name it.
type tgt struct{ os, arch string }

func (t tgt) String() string { return strings.ToLower(t.os) + "/" + strings.ToLower(t.arch) }

// allTargets: every target Xo builds for, the universe of check 1's
// branches.
var allTargets = []tgt{
	{"Linux", "Arm64"}, {"Linux", "Amd64"}, {"Linux", "Riscv64"},
	{"Darwin", "Arm64"}, {"Darwin", "Amd64"},
	{"Windows", "Amd64"}, {"Windows", "Arm64"},
	{"FreeBSD", "Amd64"}, {"FreeBSD", "Arm64"},
	{"Wasi", "Wasm32"},
}

// lane is a scheduled run that builds programs for a target.
type lane struct {
	t      tgt
	set    string // "all" goldens, "wasm" (all but those wasm_unsupported.txt lists for wasip1 and wasip2), or a list file
	source string
}

// lanes: the runs that build goldens for a target on a schedule (2026-12-01:
// ~/xo-lead/xw-schedule.conf and agents/tier.sh; FreeBSD's is xw schedule
// job freebsdsched since 2026-12-02, task #1116; windows/arm64's is
// winarmsched, task #1118).
var lanes = []lane{
	{tgt{"Linux", "Arm64"}, "all", "internal/arm64 TestGoldenRun, offload hosts 2 and 3"},
	{tgt{"Darwin", "Arm64"}, "all", "agents/maindarwin.sh"},
	{tgt{"Linux", "Amd64"}, "all", "agents/tier.sh: amd64-run.sh HEAD all"},
	{tgt{"Windows", "Amd64"}, "scripts/docker-amd64-sample.txt", "agents/tier.sh: amd64-run.sh HEAD sample on offload-win.env"},
	{tgt{"Linux", "Riscv64"}, "scripts/riscv64-sample.txt", "agents/tier.sh: scripts/lead/riscv64-tier.sh"},
	{tgt{"FreeBSD", "Arm64"}, "scripts/freebsd-sample.txt", "agents/freebsdsched.sh: freebsd-tier.sh arm64 on the Mac (task #1116)"},
	{tgt{"FreeBSD", "Amd64"}, "scripts/freebsd-sample.txt", "agents/freebsdsched.sh: freebsd-tier.sh amd64 on the amd64 host (task #1116)"},
	{tgt{"Windows", "Arm64"}, "scripts/winarm-sample.txt", "agents/winarmsched.sh: the goldens on the windows/arm64 VM (task #1118)"},
	{tgt{"Wasi", "Wasm32"}, "wasm", "agents/mainwasm.sh: TestSelfhostWasm (wasip1), TestWasmCommandGoldens (wasip2)"},
}

// --- the functions of std and the lane programs

type xfn struct {
	file  string
	name  string
	line  int      // the fn line
	sig   string   // its text
	body  []string // the lines after it up to its closing brace
	start int      // body[0]'s line number
}

type fnIndex struct {
	at     map[string]*xfn   // "file:line" of the fn line
	byFile map[string][]*xfn // file -> its functions
}

var fnLineRe = regexp.MustCompile(`^(?:pub )?fn (?:\([^)]*\) )?(\w+)`)

func (ix *fnIndex) load(t *testing.T, rel string) {
	t.Helper()
	if _, ok := ix.byFile[rel]; ok {
		return
	}
	ix.byFile[rel] = nil
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		return // an edge into a file of another tree (a module cache)
	}
	var cur *xfn
	for i, ln := range strings.Split(string(data), "\n") {
		if cur == nil {
			if f := fnLineRe.FindStringSubmatch(ln); f != nil && strings.HasSuffix(strings.TrimSpace(codeOf(ln)), "{") {
				cur = &xfn{file: rel, name: f[1], line: i + 1, sig: ln, start: i + 2}
			}
			continue
		}
		if ln == "}" {
			ix.at[fmt.Sprintf("%s:%d", rel, cur.line)] = cur
			ix.byFile[rel] = append(ix.byFile[rel], cur)
			cur = nil
			continue
		}
		cur.body = append(cur.body, ln)
	}
}

func newFnIndex() *fnIndex {
	return &fnIndex{at: map[string]*xfn{}, byFile: map[string][]*xfn{}}
}

// --- folding a condition as compiler/ssa target_test does

const (
	vFalse = iota
	vTrue
	vNone // the build does not decide it
)

type condParser struct {
	s     string
	pos   int
	t     tgt
	file  string
	named []string
}

// foldCond is the build's value of the condition s in file for target t,
// and the target values it compares with.
func foldCond(s, file string, t tgt) (int, []string) {
	p := &condParser{s: strings.TrimSpace(s), t: t, file: file}
	v := p.or()
	return v, p.named
}

func (p *condParser) skip() {
	for p.pos < len(p.s) && (p.s[p.pos] == ' ' || p.s[p.pos] == '\t') {
		p.pos++
	}
}

func (p *condParser) at(tok string) bool {
	p.skip()
	return strings.HasPrefix(p.s[p.pos:], tok)
}

// `a || b`: decided when a is, or a is false and b is (target_test).
func (p *condParser) or() int {
	v := p.and()
	for p.at("||") {
		p.pos += 2
		w := p.and()
		switch v {
		case vTrue:
		case vFalse:
			v = w
		default:
			v = vNone
		}
	}
	return v
}

func (p *condParser) and() int {
	v := p.unary()
	for p.at("&&") {
		p.pos += 2
		w := p.unary()
		switch v {
		case vFalse:
		case vTrue:
			v = w
		default:
			v = vNone
		}
	}
	return v
}

var (
	cmpRe = regexp.MustCompile(`^target\.(os|arch) *(==|!=) *Target(?:Os|Arch)\.(\w+)`)
	// `target.os is TargetOs.A | TargetOs.B` (task #2502): target_test
	// decides an or-pattern of variants as it does ==
	isRe    = regexp.MustCompile(`^target\.(os|arch) +is +(Target(?:Os|Arch)\.\w+(?: *\| *Target(?:Os|Arch)\.\w+)*)`)
	layerRe = regexp.MustCompile(`^(sysio\.layer\(\)|layer\(\)|netconn\.os\(\)|os\(\)) *(==|!=) *([0-9]+)\b`)
	// the build flag calls target_test decides false in a default build
	// (no test world, no --det, --ring, --check)
	falseCallRe = regexp.MustCompile(`^(?:(?:twflags|testworld)\.(?:fake|on)\([^()]*\)|det\.built\(\)|ringdef\.built\(\)|checkdef\.(?:free|leak)\(\)|fxrec\.(?:recording|replaying|keeping)\(\))`)
)

func layerOf(t tgt) string {
	if t.arch == "Wasm32" {
		return "0"
	}
	return map[string]string{"Linux": "1", "Darwin": "2", "Windows": "3", "FreeBSD": "4"}[t.os]
}

func (p *condParser) unary() int {
	p.skip()
	if p.at("!") && !p.at("!=") {
		p.pos++
		v := p.unary()
		if v == vNone {
			return v
		}
		return 1 - v
	}
	if p.at("(") {
		p.pos++
		v := p.or()
		if p.at(")") {
			p.pos++
		}
		return v
	}
	rest := p.s[p.pos:]
	if m := cmpRe.FindStringSubmatch(rest); m != nil {
		p.pos += len(m[0])
		have := p.t.os
		if m[1] == "arch" {
			have = p.t.arch
		}
		p.named = append(p.named, m[3])
		if (m[2] == "==") == (have == m[3]) {
			return vTrue
		}
		return vFalse
	}
	if m := isRe.FindStringSubmatch(rest); m != nil {
		p.pos += len(m[0])
		have := p.t.os
		if m[1] == "arch" {
			have = p.t.arch
		}
		v := vFalse
		for _, alt := range strings.Split(m[2], "|") {
			name := strings.TrimSpace(alt)
			name = name[strings.LastIndex(name, ".")+1:]
			p.named = append(p.named, name)
			if name == have {
				v = vTrue
			}
		}
		return v
	}
	if m := layerRe.FindStringSubmatch(rest); m != nil && (m[1] != "os()" || strings.HasSuffix(p.file, "/netconn.xo")) && (m[1] != "layer()" || strings.HasSuffix(p.file, "/sysio.xo")) {
		p.pos += len(m[0])
		p.named = append(p.named, "layer"+m[3])
		if (m[2] == "==") == (layerOf(p.t) == m[3]) {
			return vTrue
		}
		return vFalse
	}
	if m := falseCallRe.FindString(rest); m != "" {
		p.pos += len(m)
		return vFalse
	}
	// any other operand: up to the next && or || or a closing parenthesis
	// at this depth
	depth := 0
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if depth == 0 && (strings.HasPrefix(p.s[p.pos:], "&&") || strings.HasPrefix(p.s[p.pos:], "||") || c == ')') {
			break
		}
		switch c {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
		case '"':
			for p.pos++; p.pos < len(p.s) && p.s[p.pos] != '"'; p.pos++ {
				if p.s[p.pos] == '\\' {
					p.pos++
				}
			}
		}
		p.pos++
	}
	return vNone
}

// --- runtime layer branches

var (
	layerLetRe   = regexp.MustCompile(`\blet (\w+) = (?:sysio\.layer\(\)|layer\(\)|netconn\.os\(\))`)
	layerParamRe = regexp.MustCompile(`[(,] *(l|layer): Int\b`)
	layerEqRe    = regexp.MustCompile(`^(\w+) == ([0-4])$`)
)

func fnSig(f *xfn) string { return f.sig }

// layerVars: the variables of f that hold the OS layer (sysio.layer(),
// netconn.os()): a `let` of the call, or a parameter l or layer of a
// runtime function (the dispatchers take it: fsops.flock(l, fd, op)).
func layerVars(f *xfn) map[string]bool {
	out := map[string]bool{}
	for _, ln := range f.body {
		if m := layerLetRe.FindStringSubmatch(codeOf(ln)); m != nil {
			out[m[1]] = true
		}
	}
	return out
}

// runtimeLayers: the layers a condition's first conjunct tests a layer
// variable for (`l == 3`, `(l == 1 || l == 2) && ...`). The build does
// not fold it (target_test reads only a direct call), so every target
// builds both sides, but only those layers run the branch: check 1 counts
// it as taken on their targets.
func runtimeLayers(cond string, vars map[string]bool) []string {
	first := cond
	depth := 0
	for i := 0; i+1 < len(cond); i++ {
		switch cond[i] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 && cond[i:i+2] == "&&" {
			first = cond[:i]
			break
		}
	}
	first = strings.TrimSpace(first)
	for strings.HasPrefix(first, "(") && strings.HasSuffix(first, ")") {
		first = strings.TrimSpace(first[1 : len(first)-1])
	}
	var out []string
	for _, part := range strings.Split(first, "||") {
		m := layerEqRe.FindStringSubmatch(strings.TrimSpace(part))
		if m == nil || !vars[m[1]] {
			return nil
		}
		out = append(out, "layer"+m[2])
	}
	return out
}

func hasLayer(t tgt, vals []string) bool {
	for _, v := range vals {
		if v == "layer"+layerOf(t) {
			return true
		}
	}
	return false
}

// --- the lines a target builds

// branch is a block taken only on some targets.
type branch struct {
	line   int
	values []string
}

// fnWalk is f's body for target t: the lines built (by number) and the
// target branches entered.
type fnWalk struct {
	live     map[int]bool
	branches []branch
}

var (
	ifRe      = regexp.MustCompile(`^if (.*) \{$`)
	elseIfRe  = regexp.MustCompile(`^\} else if (.*) \{$`)
	oneIfRe   = regexp.MustCompile(`^if (.*?) \{ *(.*?) *\}$`)
	matchTgt  = regexp.MustCompile(`\bmatch target\.(os|arch) \{$`)
	armRe     = regexp.MustCompile(`^((?:Target(?:Os|Arch)\.\w+ *\|? *)+|_) *=> *(.*)$`)
	armNameRe = regexp.MustCompile(`Target(?:Os|Arch)\.(\w+)`)
)

// codeOf is a line without its comment and with its strings emptied.
func codeOf(ln string) string {
	var b strings.Builder
	in := false
	for i := 0; i < len(ln); i++ {
		c := ln[i]
		if in {
			if c == '\\' {
				i++
				continue
			}
			if c == '"' {
				in = false
				b.WriteByte('"')
			}
			continue
		}
		if c == '/' && i+1 < len(ln) && ln[i+1] == '/' {
			break
		}
		if c == '"' {
			in = true
		}
		b.WriteByte(c)
	}
	return strings.TrimSpace(b.String())
}

type frame struct {
	dead     bool
	chain    bool // an if chain
	decided  bool // every condition of the chain so far was decided
	taken    bool // a branch of the chain was taken
	folded   bool // the chain tests the target
	isMatch  bool // a match on the target: arms follow
	on       string
	armHit   bool
	tgtTaken bool // the taken branch of a target test
}

func walk(f *xfn, t tgt) fnWalk {
	w := fnWalk{live: map[int]bool{}}
	lv := layerVars(f)
	if strings.HasPrefix(f.file, "std/native/llrt/") {
		if m := layerParamRe.FindStringSubmatch(fnSig(f)); m != nil {
			lv[m[1]] = true
		}
	}
	// a runtime layer branch: built on every target, run on its layers
	rtBranch := func(n int, cond string, v int) {
		if v != vNone || len(lv) == 0 {
			return
		}
		if ls := runtimeLayers(cond, lv); ls != nil && hasLayer(t, ls) {
			w.branches = append(w.branches, branch{n, ls})
		}
	}
	stack := []frame{{}}
	dead := func() bool {
		for _, fr := range stack {
			if fr.dead {
				return true
			}
		}
		return false
	}
	braces := func(code string) {
		for d := strings.Count(code, "{") - strings.Count(code, "}"); d != 0; {
			if d > 0 {
				stack = append(stack, frame{})
				d--
			} else {
				if len(stack) > 1 {
					stack = stack[:len(stack)-1]
				}
				d++
			}
		}
	}
	prev := "" // the code line before this one
	for i, ln := range f.body {
		n := f.start + i
		code := codeOf(ln)
		if code == "" {
			continue
		}
		last := prev
		prev = code
		top := &stack[len(stack)-1]
		if top.isMatch {
			if a := armRe.FindStringSubmatch(code); a != nil {
				have := t.os
				if top.on == "arch" {
					have = t.arch
				}
				var vals []string
				hit := false
				if strings.TrimSpace(a[1]) == "_" {
					hit = !top.armHit
					vals = []string{"_"}
				} else {
					for _, v := range armNameRe.FindAllStringSubmatch(a[1], -1) {
						vals = append(vals, v[1])
						hit = hit || v[1] == have
					}
				}
				if hit {
					top.armHit = true
				}
				if hit && !dead() {
					w.branches = append(w.branches, branch{n, vals})
					w.live[n] = true
				}
				if d := strings.Count(a[2], "{") - strings.Count(a[2], "}"); d > 0 {
					stack = append(stack, frame{dead: !hit})
					for ; d > 1; d-- {
						stack = append(stack, frame{})
					}
				}
				continue
			}
		}
		if strings.HasPrefix(code, "}") {
			fr := stack[len(stack)-1]
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
			if code == "} else {" && fr.chain {
				nf := frame{chain: true, decided: fr.decided, taken: fr.taken, folded: fr.folded}
				if fr.decided {
					nf.dead = fr.taken
					if !fr.taken && fr.folded && !dead() {
						w.branches = append(w.branches, branch{n, []string{"else"}})
					}
				}
				stack = append(stack, nf)
				continue
			}
			if e := elseIfRe.FindStringSubmatch(code); e != nil && fr.chain {
				nf := frame{chain: true, decided: fr.decided, taken: fr.taken, folded: fr.folded}
				if fr.decided && fr.taken {
					nf.dead = true
				} else {
					v, named := foldCond(e[1], f.file, t)
					nf.folded = nf.folded || len(named) > 0
					if !dead() {
						rtBranch(n, e[1], v)
					}
					switch v {
					case vFalse:
						nf.dead = true
					case vTrue:
						nf.taken = true
						if len(named) > 0 && !dead() {
							w.branches = append(w.branches, branch{n, named})
						}
					default:
						nf.decided = false
					}
					if !nf.dead && !dead() {
						w.live[n] = true
					}
				}
				stack = append(stack, nf)
				continue
			}
			if code == "}" && fr.tgtTaken && len(stack) == 1 && (strings.HasPrefix(last, "return") || last == "return") {
				// a taken target block that ends in a return: the rest
				// of the function is not built
				break
			}
			rest := code[1:]
			braces(rest)
			if !dead() && rest != "" {
				w.live[n] = true
			}
			continue
		}
		if o := oneIfRe.FindStringSubmatch(code); o != nil && !strings.Contains(o[2], "{") && !strings.Contains(o[1], "{") {
			v, named := foldCond(o[1], f.file, t)
			if v == vFalse || dead() {
				continue
			}
			w.live[n] = true
			rtBranch(n, o[1], v)
			if v == vTrue && len(named) > 0 {
				w.branches = append(w.branches, branch{n, named})
				if len(stack) == 1 && strings.HasPrefix(o[2], "return") {
					break
				}
			}
			continue
		}
		if c := ifRe.FindStringSubmatch(code); c != nil && !strings.Contains(c[1], "{") {
			v, named := foldCond(c[1], f.file, t)
			nf := frame{chain: true, decided: true, folded: len(named) > 0}
			if !dead() {
				rtBranch(n, c[1], v)
			}
			switch v {
			case vFalse:
				nf.dead = true
			case vTrue:
				nf.taken = true
				if len(named) > 0 && !dead() {
					w.branches = append(w.branches, branch{n, named})
				}
			default:
				nf.decided = false
			}
			if !nf.dead && !dead() {
				w.live[n] = true
			}
			nf.tgtTaken = v == vTrue && len(named) > 0
			stack = append(stack, nf)
			continue
		}
		if m := matchTgt.FindStringSubmatch(code); m != nil {
			if !dead() {
				w.live[n] = true
			}
			stack = append(stack, frame{isMatch: true, on: m[1]})
			continue
		}
		if !dead() {
			w.live[n] = true
		}
		braces(code)
	}
	return w
}

// --- the graph and the walks

type site struct {
	line    int
	tgtPath string
	tgtLine int
	tgtName string
}

type graph struct {
	ix    *fnIndex
	out   map[string][]site // "file:line" of a function -> its sites
	walks map[string]fnWalk // "file:line target"
}

func buildGraph(t *testing.T, ix *fnIndex, edges []stdcoverage.Edge) *graph {
	t.Helper()
	g := &graph{ix: ix, out: map[string][]site{}, walks: map[string]fnWalk{}}
	seen := map[string]bool{}
	for _, e := range edges {
		if e.SrcLine == 0 || e.TgtLine == 0 {
			continue
		}
		k := fmt.Sprintf("%s:%d", e.SrcPath, e.SrcLine)
		s := site{e.SiteLine, e.TgtPath, e.TgtLine, e.TgtName}
		sk := fmt.Sprintf("%s %d %s:%d", k, s.line, s.tgtPath, s.tgtLine)
		if seen[sk] {
			continue
		}
		seen[sk] = true
		g.out[k] = append(g.out[k], s)
		if strings.HasSuffix(e.SrcPath, ".xo") {
			ix.load(t, e.SrcPath)
		}
	}
	return g
}

func (g *graph) walkOf(f *xfn, t tgt) fnWalk {
	k := fmt.Sprintf("%s:%d %s", f.file, f.line, t)
	w, ok := g.walks[k]
	if !ok {
		w = walk(f, t)
		g.walks[k] = w
	}
	return w
}

// reached is one lane's walk: the functions reached (with the function
// that first reached each) and the intrinsic sites.
type reached struct {
	t      tgt
	from   map[string]string // function key -> its caller's key ("" a root)
	rtSite []rtSite
}

type rtSite struct {
	fn   string // function key
	line int
	name string
}

func (g *graph) reach(t *testing.T, tg tgt, roots []string) *reached {
	r := &reached{t: tg, from: map[string]string{}}
	type item struct{ k, from string }
	queue := []item{}
	for _, k := range roots {
		queue = append(queue, item{k, ""})
	}
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		if _, ok := r.from[it.k]; ok {
			continue
		}
		r.from[it.k] = it.from
		f := g.ix.at[it.k]
		var w fnWalk
		if f != nil {
			w = g.walkOf(f, tg)
		}
		for _, s := range g.out[it.k] {
			if f != nil && !w.live[s.line] {
				continue
			}
			if s.tgtPath == "std/native/rt.xo" {
				r.rtSite = append(r.rtSite, rtSite{it.k, s.line, s.tgtName})
				continue
			}
			queue = append(queue, item{fmt.Sprintf("%s:%d", s.tgtPath, s.tgtLine), it.k})
			// a std module's declaration and its native body (std/M.xo,
			// std/native/M.xo) are one function
			if filepath.Dir(s.tgtPath) == "std" {
				nat := "std/native/" + filepath.Base(s.tgtPath)
				g.ix.load(t, nat)
				want := s.tgtName
				// decision 0074: a prelude method Type.name is lowered to
				// std/native/prelude.xo's type_name
				if typ, m, ok := strings.Cut(s.tgtName, "."); ok && s.tgtPath == "std/prelude.xo" {
					if i := strings.Index(typ, "["); i >= 0 {
						typ = typ[:i]
					}
					want = strings.ToLower(typ) + "_" + m
				}
				for _, h := range g.ix.byFile[nat] {
					if h.name == want {
						queue = append(queue, item{fmt.Sprintf("%s:%d", h.file, h.line), it.k})
					}
				}
			}
		}
	}
	return r
}

func (r *reached) chain(g *graph, k string) string {
	var parts []string
	for c := k; c != "" && len(parts) < 16; c = r.from[c] {
		if f := g.ix.at[c]; f != nil {
			parts = append(parts, strings.TrimSuffix(f.file, ".xo")+"."+f.name)
		} else {
			parts = append(parts, c)
		}
	}
	for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
		parts[i], parts[j] = parts[j], parts[i]
	}
	return strings.Join(parts, " -> ")
}

// --- the lanes' programs and roots

const goldenDir = "internal/llvm/testdata/golden"

func laneDirs(t *testing.T, l lane) []string {
	t.Helper()
	es, err := os.ReadDir(filepath.Join(root, goldenDir))
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	var all []string
	for _, e := range es {
		if e.IsDir() {
			all = append(all, e.Name())
			have[e.Name()] = true
		}
	}
	keep := func(names []string) []string {
		var out []string
		for _, n := range names {
			if !have[n] {
				t.Errorf("lane %s (%s) names golden %s, which is gone", l.t, l.set, n)
				continue
			}
			out = append(out, filepath.Join(goldenDir, n))
		}
		return out
	}
	switch l.set {
	case "all":
		return keep(all)
	case "wasm":
		un := wasmUnsupported(t)
		var names []string
		for _, n := range all {
			if !un[n] {
				names = append(names, n)
			}
		}
		return keep(names)
	}
	data, err := os.ReadFile(filepath.Join(root, l.set))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, ln := range strings.Split(string(data), "\n") {
		if i := strings.Index(ln, "#"); i >= 0 {
			ln = ln[:i]
		}
		names = append(names, strings.Fields(ln)...)
	}
	return keep(names)
}

// wasmUnsupported: the goldens neither wasm run builds: TestSelfhostWasm
// (wasip1) and TestWasmCommandGoldens (wasip2) both skip them.
func wasmUnsupported(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open(filepath.Join(root, "internal/selfhost/testdata/wasm_unsupported.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		ln := strings.TrimSpace(sc.Text())
		if ln == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		parts := strings.SplitN(ln, "#", 3)
		if len(parts) > 1 && strings.Contains(parts[1], "wasip1") && strings.Contains(parts[1], "wasip2") {
			out[strings.TrimSpace(parts[0])] = true
		}
	}
	return out
}

var (
	llrtFnRe      = regexp.MustCompile(`llrt_fn\("(native/llrt/\w+)", "(\w+)"\)`)
	preludeImplRe = regexp.MustCompile(`prelude_impl\("(\w+)"\)`)
)

// runtimeRoots: what a native build declares beside main
// (compiler/ssa/build.xo): every function of native/llrt/cabi and its
// cabi_<feature> modules (declare_exports), the runtime functions the
// builder names (llrt_fn), and the prelude's llrt_ implementations
// (prelude_impl). A wasm build has none of them (its runtime is
// compiler/wasm's).
func runtimeRoots(t *testing.T, ix *fnIndex) []string {
	t.Helper()
	all, _ := ssaRoots(t, ix)
	return append(cabiRoots(t, ix), all...)
}

// runtimeRootsFor: the runtime roots a build for tg has: on wasm the
// names compiler/ssa takes there, elsewhere all of its names and the C
// ABI entry points.
func runtimeRootsFor(tg tgt, cabi, ssa, ssaWasm []string) []string {
	if tg.arch == "Wasm32" {
		return ssaWasm
	}
	return append(append([]string(nil), cabi...), ssa...)
}

// cabiRoots: the functions of std/native/llrt/cabi*.xo, the C ABI entry
// points a native program's C startup and objects call. A wasm build has
// none (its C exports are compiler/wasm's C_EXPORTS_TEXT).
func cabiRoots(t *testing.T, ix *fnIndex) []string {
	t.Helper()
	var out []string
	cabi, _ := filepath.Glob(filepath.Join(root, "std/native/llrt/cabi*.xo"))
	for _, p := range cabi {
		rel, _ := filepath.Rel(root, p)
		if strings.HasSuffix(rel, "_test.xo") {
			continue
		}
		ix.load(t, rel)
		for _, f := range ix.byFile[rel] {
			out = append(out, fmt.Sprintf("%s:%d", f.file, f.line))
		}
	}
	return out
}

// ssaRoots: the runtime functions compiler/ssa names (llrt_fn,
// prelude_impl). The wasm backend lowers from the same SSA, so a wasm
// build can call them too (twrun.wasm_sleep: Clock.sleep in a WASI test
// module); the names are read unfolded, so every target gets all of them.
func ssaRoots(t *testing.T, ix *fnIndex) (all, wasm []string) {
	t.Helper()
	// named: runtime function -> named only on a native target
	named := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(root, "compiler/ssa/*.xo"))
	for _, p := range files {
		if strings.HasSuffix(p, "_test.xo") {
			continue
		}
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, ln := range strings.Split(string(data), "\n") {
			for _, m := range llrtFnRe.FindAllStringSubmatch(ln, -1) {
				k := "std/" + m[1] + ".xo " + m[2]
				// a name ssa takes only off wasm: `if ... !b.wasm { b.llrt_fn(..) }`
				// or under build.xo's bufd (`wide && !b.wasm`, decision 0688)
				native := strings.Contains(ln, "!b.wasm") || ssaBufdRe.MatchString(ln)
				if !named[k] {
					named[k] = native
				}
				if !native {
					named[k] = false
				}
			}
		}
		for _, m := range preludeImplRe.FindAllStringSubmatch(string(data), -1) {
			named["std/native/prelude.xo llrt_"+m[1]] = false
			named["std/native/prelude.xo "+m[1]] = false
		}
	}
	if len(named) < 20 {
		t.Fatalf("only %d runtime functions named in compiler/ssa: llrt_fn or prelude_impl moved", len(named))
	}
	nativeOnly := 0
	for k, native := range named {
		file, name, _ := strings.Cut(k, " ")
		ix.load(t, file)
		for _, f := range ix.byFile[file] {
			if f.name == name {
				at := fmt.Sprintf("%s:%d", f.file, f.line)
				all = append(all, at)
				if !native {
					wasm = append(wasm, at)
				}
			}
		}
		if native {
			nativeOnly++
		}
	}
	if nativeOnly == 0 {
		t.Fatal("no runtime function compiler/ssa names only off wasm (!b.wasm, bufd): the guard moved; check ssaRoots")
	}
	sort.Strings(all)
	sort.Strings(wasm)
	return all, wasm
}

// ssaBufdRe: build.xo's bufd guard (bufd = wide && !b.wasm).
var ssaBufdRe = regexp.MustCompile(`\bif bufd\b`)

// programRoots: the functions of the programs in dirs.
func programRoots(t *testing.T, ix *fnIndex, dirs []string) []string {
	t.Helper()
	var out []string
	for _, d := range dirs {
		fs, _ := filepath.Glob(filepath.Join(root, d, "*.xo"))
		for _, p := range fs {
			rel, _ := filepath.Rel(root, p)
			if strings.HasSuffix(rel, "_test.xo") {
				continue
			}
			ix.load(t, rel)
			for _, f := range ix.byFile[rel] {
				out = append(out, fmt.Sprintf("%s:%d", f.file, f.line))
			}
		}
	}
	return out
}

// pubRoots: the functions a program can name: each `pub fn` of std
// outside std/native/llrt (std's own modules and their native bodies) and
// every prelude declaration (std/prelude.xo has no `pub`); a declaration
// without a body roots its native body (std/native/M.xo's function of the
// name, or prelude.xo's type_name, decision 0074). What these reach on a
// target is what a build for it can link; a branch outside it is dead
// there (TestTargetBranchesExercised counts it, target_dead_arms.txt).
// The lines are read raw: fnIndex keeps only functions whose fn line
// ends in `{`.
func pubRoots(t *testing.T) []string {
	t.Helper()
	declRe := regexp.MustCompile(`^(pub )?fn (?:\((?:var )?\w+: ([A-Za-z_]\w*)[^)]*\) )?(\w+)`)
	lines := map[string]map[string][]int{} // file -> name -> fn lines
	scan := func(rel string) map[string][]int {
		if m, ok := lines[rel]; ok {
			return m
		}
		m := map[string][]int{}
		lines[rel] = m
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			return m
		}
		for i, ln := range strings.Split(string(data), "\n") {
			if d := declRe.FindStringSubmatch(ln); d != nil {
				m[d[3]] = append(m[d[3]], i+1)
			}
		}
		return m
	}
	var out []string
	err := filepath.WalkDir(filepath.Join(root, "std"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			if rel == "std/native/llrt" || rel == "std/llrt" || d.Name() == "testdata" || d.Name() == "changes" || d.Name() == "evidence" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".xo") || strings.HasSuffix(rel, "_test.xo") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		prelude := rel == "std/prelude.xo"
		for i, ln := range strings.Split(string(data), "\n") {
			m := declRe.FindStringSubmatch(ln)
			if m == nil || (m[1] == "" && !prelude) {
				continue
			}
			out = append(out, fmt.Sprintf("%s:%d", rel, i+1))
			if strings.Contains(codeOf(ln), "{") || filepath.Dir(rel) != "std" {
				continue
			}
			nat, name := "std/native/"+filepath.Base(rel), m[3]
			if prelude && m[2] != "" {
				name = strings.ToLower(m[2]) + "_" + m[3]
			}
			for _, l := range scan(nat)[name] {
				out = append(out, fmt.Sprintf("%s:%d", nat, l))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 2000 {
		t.Fatalf("only %d pub std functions: the layout moved", len(out))
	}
	sort.Strings(out)
	return out
}

// --- the sweep, shared by both checks

type sweepResult struct {
	g     *graph
	walks map[string]*reached // by lane target
	// by target: the functions a build for it can link (pubRoots, the
	// native runtime's roots off wasm, and its lane's programs)
	live map[string]map[string]bool
}

var sweepCache *sweepResult

func targetSweep(t *testing.T) *sweepResult {
	t.Helper()
	if sweepCache != nil {
		return sweepCache
	}
	if os.Getenv("XO_TARGETBR_SWEEP") != "1" {
		t.Skip("the target branch sweep runs in gate.sh's targetbr step and the scheduled tier (XO_TARGETBR_SWEEP=1 with XO_CLI)")
	}
	xo := os.Getenv("XO_CLI")
	if xo == "" {
		t.Fatal("XO_TARGETBR_SWEEP=1 needs XO_CLI, the xo to sweep with")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	var dirs []string
	byLane := map[string][]string{}
	for _, l := range lanes {
		ds := laneDirs(t, l)
		if len(ds) < 5 {
			t.Fatalf("lane %s (%s) has %d programs: its list moved", l.t, l.set, len(ds))
		}
		byLane[l.t.String()] = ds
		for _, d := range ds {
			if !seen[d] {
				seen[d] = true
				dirs = append(dirs, d)
			}
		}
	}
	sort.Strings(dirs)
	edges, failed, err := stdcoverage.SweepDirs(abs, xo, t.TempDir(), stdcoverage.Jobs(), dirs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range failed {
		t.Errorf("xo dev edges failed, so its calls are not followed: %s", f)
	}
	ix := newFnIndex()
	g := buildGraph(t, ix, edges)
	cabi := cabiRoots(t, ix)
	ssa, ssaWasm := ssaRoots(t, ix)
	res := &sweepResult{g: g, walks: map[string]*reached{}, live: map[string]map[string]bool{}}
	pub := pubRoots(t)
	for _, tg := range allTargets {
		roots := append(append([]string(nil), pub...), runtimeRootsFor(tg, cabi, ssa, ssaWasm)...)
		for _, l := range lanes {
			if l.t == tg {
				roots = append(roots, programRoots(t, ix, byLane[l.t.String()])...)
			}
		}
		set := map[string]bool{}
		for k := range g.reach(t, tg, roots).from {
			set[k] = true
		}
		res.live[tg.String()] = set
	}
	for _, l := range lanes {
		roots := programRoots(t, ix, byLane[l.t.String()])
		roots = append(roots, runtimeRootsFor(l.t, cabi, ssa, ssaWasm)...)
		r := g.reach(t, l.t, roots)
		res.walks[l.t.String()] = r
		t.Logf("%s: %d programs, %d functions reached", l.t, len(byLane[l.t.String()]), len(r.from))
	}
	t.Logf("%d edges over %d programs", len(edges), len(dirs))
	// XO_TARGETBR_WHY=FILE:FUNCTION[,...] logs how each lane reaches each
	for _, why := range strings.Split(os.Getenv("XO_TARGETBR_WHY"), ",") {
		if why == "" {
			continue
		}
		file, name, _ := strings.Cut(why, ":")
		for _, f := range ix.byFile[file] {
			if f.name != name {
				continue
			}
			k := fmt.Sprintf("%s:%d", f.file, f.line)
			for _, l := range lanes {
				r := res.walks[l.t.String()]
				if _, ok := r.from[k]; ok {
					t.Logf("why %s on %s: %s", why, l.t, r.chain(g, k))
				} else {
					t.Logf("why %s on %s: not reached", why, l.t)
				}
			}
		}
	}
	sweepCache = res
	return res
}

// allowList reads "KEY # REASON (#TASK)" lines; each needs a reason and a
// task number.
func allowList(t *testing.T, rel string) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	taskRe := regexp.MustCompile(`#[0-9]+\b`)
	for _, ln := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(ln) == "" || strings.HasPrefix(ln, "#") {
			continue
		}
		k, why, ok := strings.Cut(ln, " # ")
		if !ok || strings.TrimSpace(why) == "" || !taskRe.MatchString(why) {
			t.Errorf("%s: %q needs \"KEY # REASON (#TASK)\"", rel, ln)
			continue
		}
		out[strings.TrimSpace(k)] = true
	}
	return out
}

// wasmNativeOnly: the rt.* intrinsics the wasm backend lowers no code for.
func wasmNativeOnly(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "internal/repotest/testdata/intrinsic_gaps.txt"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	// a gap a native backend shares (the SSA builder rewrites the name,
	// or only arm64 lowers it) is not native-only: native code never
	// reaches it on that backend either, so a wasm build is no different
	native := map[string]bool{}
	for _, ln := range strings.Split(string(data), "\n") {
		f := strings.Fields(ln)
		if len(f) >= 2 && (f[0] == "arm64" || f[0] == "llvm") {
			native[f[1]] = true
		}
	}
	for _, ln := range strings.Split(string(data), "\n") {
		f := strings.Fields(ln)
		if len(f) < 2 || f[0] != "wasm" || strings.Contains(ln, "lowered by compiler/ssa itself") || native[f[1]] {
			continue
		}
		out[f[1]] = true
	}
	if len(out) < 5 {
		t.Fatalf("only %d wasm native-only intrinsics in intrinsic_gaps.txt: the format changed", len(out))
	}
	return out
}

func TestWasmNativeOnlyGuarded(t *testing.T) {
	no := wasmNativeOnly(t)
	allow := allowList(t, "internal/repotest/testdata/wasm_native_only_allow.txt")
	s := targetSweep(t)
	r := s.walks[tgt{"Wasi", "Wasm32"}.String()]
	used := map[string]bool{}
	var bad []string
	for _, c := range r.rtSite {
		if !no[c.name] {
			continue
		}
		f := s.g.ix.at[c.fn]
		key := c.fn + " rt." + c.name
		if f != nil {
			key = f.file + " " + f.name + " rt." + c.name
		}
		if allow[key] {
			used[key] = true
			continue
		}
		file, _, _ := strings.Cut(c.fn, ":")
		bad = append(bad, fmt.Sprintf("%s:%d: rt.%s, which the wasm backend lowers no code for, is built for wasm (guard it with a target test the build folds, or allow %q); reached: %s", file, c.line, c.name, key, r.chain(s.g, c.fn)))
	}
	sort.Strings(bad)
	for i, b := range bad {
		if i > 0 && bad[i-1] == b {
			continue
		}
		t.Error(b)
	}
	for k := range allow {
		if !used[k] {
			t.Errorf("wasm_native_only_allow.txt: %s is no longer built for wasm: remove its line", k)
		}
	}
}

func TestTargetBranchesExercised(t *testing.T) {
	allow := allowList(t, "internal/repotest/testdata/target_branches_allow.txt")
	s := targetSweep(t)
	// the std functions some lane reaches
	reachedAny := map[string]bool{}
	for _, r := range s.walks {
		for k := range r.from {
			if f := s.g.ix.at[k]; f != nil && strings.HasPrefix(f.file, "std/") {
				reachedAny[k] = true
			}
		}
	}
	var fns []string
	for k := range reachedAny {
		fns = append(fns, k)
	}
	all, dead := targetBranches(s.g, fns, s.live)
	checkDeadArms(t, dead)
	covered := map[string]bool{}
	for _, l := range lanes {
		for k := range s.walks[l.t.String()].from {
			if !reachedAny[k] {
				continue
			}
			f := s.g.ix.at[k]
			for _, b := range s.g.walkOf(f, l.t).branches {
				covered[fmt.Sprintf("%s:%d", f.file, b.line)] = true
			}
		}
	}
	used := map[string]bool{}
	var bad []string
	for key, b := range all {
		// a branch every target takes is not a target branch, and one
		// no build can link is dead (counted in dead)
		if len(b.on) == len(allTargets) || len(b.live) == 0 || covered[key] {
			continue
		}
		var on []string
		for o := range b.live {
			on = append(on, o)
		}
		sort.Strings(on)
		ak := b.f.file + " " + b.f.name + " " + strings.Join(on, ",")
		if allow[ak] {
			used[ak] = true
			continue
		}
		// "* * TARGET,..." allows every branch taken only on those
		// targets: a lane that is not scheduled yet
		if k := laneWide(allow, on); k != "" {
			used[k] = true
			continue
		}
		bad = append(bad, fmt.Sprintf("%s: the branch of %s taken on %s is reached on no lane that builds for one of them (lanes: %s); add a golden that reaches it to a lane, or allow %q", key, b.f.name, strings.Join(on, " "), laneNames(), ak))
	}
	sort.Strings(bad)
	for _, b := range bad {
		t.Error(b)
	}
	for k := range allow {
		if !used[k] {
			t.Errorf("target_branches_allow.txt: %s is reached on a lane now (or gone): remove its line", k)
		}
	}
	t.Logf("%d target branches in %d reached std functions, %d covered", len(all), len(reachedAny), len(covered))
}

// tbranch is a target branch: the targets that build it (on) and those of
// them whose builds can link its function (live).
type tbranch struct {
	f        *xfn
	on, live map[string]bool
}

// targetBranches: each target branch of the functions fns, by
// "file:line", and by target the branches it builds that no build for it
// can link: a `match target.os` names every OS (spec/core.md, XO0301),
// so a function only the native runtime reaches still has a Wasi arm, and
// it is dead, not a gap.
func targetBranches(g *graph, fns []string, live map[string]map[string]bool) (map[string]*tbranch, map[string][]string) {
	all := map[string]*tbranch{}
	for _, k := range fns {
		f := g.ix.at[k]
		for _, tg := range allTargets {
			for _, b := range g.walkOf(f, tg).branches {
				key := fmt.Sprintf("%s:%d", f.file, b.line)
				x := all[key]
				if x == nil {
					x = &tbranch{f: f, on: map[string]bool{}, live: map[string]bool{}}
					all[key] = x
				}
				x.on[tg.String()] = true
				if live[tg.String()][k] {
					x.live[tg.String()] = true
				}
			}
		}
	}
	dead := map[string][]string{}
	for key, b := range all {
		if len(b.on) == len(allTargets) {
			continue
		}
		for o := range b.on {
			if !b.live[o] {
				dead[o] = append(dead[o], key+" "+b.f.name)
			}
		}
	}
	for _, d := range dead {
		sort.Strings(d)
	}
	return all, dead
}

// checkDeadArms: the dead target branches of each target are at most
// testdata/target_dead_arms.txt's count ("TARGET N" lines), so dead code
// does not pile up unseen; fewer asks for the lower count. XO_TARGETBR_DEAD=1
// lists them.
func checkDeadArms(t *testing.T, dead map[string][]string) {
	t.Helper()
	rel := "internal/repotest/testdata/target_dead_arms.txt"
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	base := map[string]int{}
	for _, ln := range strings.Split(string(data), "\n") {
		f := strings.Fields(strings.SplitN(ln, "#", 2)[0])
		if len(f) == 2 {
			n := 0
			fmt.Sscan(f[1], &n)
			base[f[0]] = n
		}
	}
	for _, tg := range allTargets {
		o := tg.String()
		n := len(dead[o])
		t.Logf("%s: %d dead target branches (no build for it links their function)", o, n)
		if os.Getenv("XO_TARGETBR_DEAD") == "1" {
			for _, d := range dead[o] {
				t.Logf("dead on %s: %s", o, d)
			}
		}
		switch {
		case n > base[o]:
			t.Errorf("%s: %d dead target branches, more than %s's %d: a new arm no %s build can link (XO_TARGETBR_DEAD=1 lists them); remove it or reach it from a pub function", o, n, rel, base[o], o)
		case n < base[o]:
			t.Errorf("%s: %d dead target branches, fewer than %s's %d: lower its line to %d", o, n, rel, base[o], n)
		}
	}
}

// laneWide: the "* * TARGET,..." allow line whose targets include every
// one of on, or "".
func laneWide(allow map[string]bool, on []string) string {
	for k := range allow {
		ts, ok := strings.CutPrefix(k, "* * ")
		if !ok {
			continue
		}
		set := map[string]bool{}
		for _, x := range strings.Split(ts, ",") {
			set[x] = true
		}
		all := true
		for _, o := range on {
			all = all && set[o]
		}
		if all {
			return k
		}
	}
	return ""
}

func laneNames() string {
	var s []string
	for _, l := range lanes {
		s = append(s, l.t.String())
	}
	return strings.Join(s, " ")
}

// TestTargetFold: the folding agrees with compiler/ssa target_test on the
// forms std uses, without an xo.
func TestTargetFold(t *testing.T) {
	wasm, lin, win := tgt{"Wasi", "Wasm32"}, tgt{"Linux", "Arm64"}, tgt{"Windows", "Amd64"}
	sysio := "std/native/llrt/sysio.xo"
	for _, c := range []struct {
		cond string
		file string
		t    tgt
		want int
	}{
		{"target.os == TargetOs.Windows", "x.xo", win, vTrue},
		{"target.os == TargetOs.Windows", "x.xo", lin, vFalse},
		{"target.arch != TargetArch.Wasm32", "x.xo", wasm, vFalse},
		// 6cac2d436: the target test first decides the && on WASI
		{"target.os != TargetOs.Wasi && (l == 1 || l == 2) && !twflags.fake(1)", sysio, wasm, vFalse},
		{"target.os != TargetOs.Wasi && (l == 1 || l == 2) && !twflags.fake(1)", sysio, lin, vNone},
		// before it: a variable holding layer() is not folded
		{"(l == 1 || l == 2) && !twflags.fake(1)", sysio, wasm, vNone},
		// a left side the build does not decide leaves the && undecided
		{"(l == 1 || l == 2) && target.os != TargetOs.Wasi", sysio, wasm, vNone},
		{"layer() == 3", sysio, win, vTrue},
		{"layer() == 3", sysio, wasm, vFalse},
		{"layer() == 3", "std/native/llrt/other.xo", wasm, vNone},
		{"sysio.layer() != 0 && n > 0", "x.xo", wasm, vFalse},
		{"!(target.os == TargetOs.Darwin || target.os == TargetOs.Linux)", "x.xo", lin, vFalse},
		{"twflags.fake(2) || target.os == TargetOs.FreeBSD", "x.xo", tgt{"FreeBSD", "Amd64"}, vTrue},
		{"det.built() && x", "x.xo", lin, vFalse},
		{"concflag.built()", "x.xo", lin, vNone},
		{`s == "a&&b" || target.os == TargetOs.Linux`, "x.xo", lin, vNone},
		// an is-pattern of variants (task #2502), as ==
		{"target.os is TargetOs.Linux | TargetOs.Darwin", "x.xo", lin, vTrue},
		{"target.os is TargetOs.Linux | TargetOs.Darwin", "x.xo", win, vFalse},
		{"target.arch is TargetArch.Wasm32", "x.xo", wasm, vTrue},
		{"target.os is TargetOs.Darwin | TargetOs.FreeBSD || n > 0", "x.xo", win, vNone},
		{"!(target.os is TargetOs.Linux | TargetOs.Darwin) || x", "x.xo", win, vTrue},
	} {
		if got, _ := foldCond(c.cond, c.file, c.t); got != c.want {
			t.Errorf("foldCond(%q, %s, %s) = %d, want %d", c.cond, c.file, c.t, got, c.want)
		}
	}
	// runtime layer branches (df3b7247a's Windows flock is fsops.flock's
	// `if l == 3`)
	lv := map[string]bool{"l": true}
	for _, c := range []struct {
		cond string
		want string
	}{
		{"l == 3", "layer3"},
		{"(l == 1 || l == 2) && !twflags.fake(1)", "layer1 layer2"},
		{"l == 1 || n == 2", ""},
		{"k == 3", ""},
		{"l != 3", ""},
	} {
		if got := strings.Join(runtimeLayers(c.cond, lv), " "); got != c.want {
			t.Errorf("runtimeLayers(%q) = %q, want %q", c.cond, got, c.want)
		}
	}
	fl := &xfn{file: "std/native/llrt/fsops.xo", name: "flock", line: 1, sig: "fn flock(l: Int, fd: Int, op: Int) -> Int {", start: 2, body: strings.Split(`  if l == 3 {
    return windows.flock(fd, op)
  }
  linux.flock(fd, op)`, "\n")}
	if w := walk(fl, win); len(w.branches) != 1 || !w.live[3] || !w.live[5] {
		t.Errorf("windows flock: branches %v, live %v", w.branches, w.live)
	}
	if w := walk(fl, lin); len(w.branches) != 0 || !w.live[3] {
		t.Errorf("linux flock: branches %v, live %v (built, not run)", w.branches, w.live)
	}
	// the walk: an if chain, a match on the target, a return guard
	f := &xfn{file: "x.xo", name: "f", line: 1, start: 2, body: strings.Split(`  if target.os == TargetOs.Windows {
    win()
  } else if target.os == TargetOs.Linux {
    lin()
  } else {
    other()
  }
  let k = match target.arch {
    TargetArch.Wasm32 => 0
    TargetArch.Arm64 | TargetArch.Amd64 => {
      native()
    }
    _ => 2
  }
  if target.arch == TargetArch.Wasm32 {
    // the wasm runtime's
    return 1
  }
  after()`, "\n")}
	for _, c := range []struct {
		t    tgt
		live []int // line numbers (body line 2 is the first)
		dead []int
	}{
		{win, []int{3, 12, 20}, []int{5, 7, 10, 18}},
		{lin, []int{5, 12, 20}, []int{3, 7, 10, 18}},
		{wasm, []int{7, 10, 18}, []int{3, 5, 12, 20}},
	} {
		w := walk(f, c.t)
		for _, n := range c.live {
			if !w.live[n] {
				t.Errorf("%s: line %d not built (%q)", c.t, n, f.body[n-2])
			}
		}
		for _, n := range c.dead {
			if w.live[n] {
				t.Errorf("%s: line %d built (%q)", c.t, n, f.body[n-2])
			}
		}
	}
}

func TestTargetLaneWide(t *testing.T) {
	allow := map[string]bool{"* * freebsd/amd64,freebsd/arm64": true, "std/native/x.xo f wasi/wasm32": true}
	if k := laneWide(allow, []string{"freebsd/arm64"}); k != "* * freebsd/amd64,freebsd/arm64" {
		t.Errorf("freebsd/arm64 alone: got %q", k)
	}
	if k := laneWide(allow, []string{"freebsd/amd64", "wasi/wasm32"}); k != "" {
		t.Errorf("freebsd and wasi: got %q, want no lane-wide line", k)
	}
}

// TestTargetPick (XO_TARGETBR_PICK=OS/ARCH with the sweep): the goldens a
// lane for that target should run, picked greedily so each covers the most
// target branches (taken on some targets only) the ones before it left;
// it logs each pick and what no golden reaches. It builds a lane's list
// (scripts/freebsd-sample.txt, task #1116).
func TestTargetPick(t *testing.T) {
	want := os.Getenv("XO_TARGETBR_PICK")
	if want == "" {
		t.Skip("XO_TARGETBR_PICK=OS/ARCH names the target to pick goldens for")
	}
	var tg tgt
	for _, x := range allTargets {
		if x.String() == want {
			tg = x
		}
	}
	if tg.os == "" {
		t.Fatalf("XO_TARGETBR_PICK=%s is no target", want)
	}
	s := targetSweep(t)
	ix := s.g.ix
	ssa, ssaWasm := ssaRoots(t, ix)
	rt := runtimeRootsFor(tg, cabiRoots(t, ix), ssa, ssaWasm)
	partial := map[string]bool{} // "file:line" of a branch some target does not take
	isPartial := func(f *xfn, line int) bool {
		key := fmt.Sprintf("%s:%d", f.file, line)
		if v, ok := partial[key]; ok {
			return v
		}
		n := 0
		for _, o := range allTargets {
			for _, b := range s.g.walkOf(f, o).branches {
				if b.line == line {
					n++
					break
				}
			}
		}
		partial[key] = n < len(allTargets)
		return partial[key]
	}
	// what the scheduled lanes cover already
	laneCov := map[string]bool{}
	for _, l := range lanes {
		for k := range s.walks[l.t.String()].from {
			if f := ix.at[k]; f != nil {
				for _, b := range s.g.walkOf(f, l.t).branches {
					laneCov[fmt.Sprintf("%s:%d", f.file, b.line)] = true
				}
			}
		}
	}
	isPartial0 := isPartial
	isPartial = func(f *xfn, line int) bool {
		return !laneCov[fmt.Sprintf("%s:%d", f.file, line)] && isPartial0(f, line)
	}
	covers := map[string]map[string]bool{}
	for _, d := range laneDirs(t, lane{tg, "all", ""}) {
		r := s.g.reach(t, tg, append(programRoots(t, ix, []string{d}), rt...))
		set := map[string]bool{}
		for k := range r.from {
			f := ix.at[k]
			if f == nil || !strings.HasPrefix(f.file, "std/") {
				continue
			}
			for _, b := range s.g.walkOf(f, tg).branches {
				if isPartial(f, b.line) {
					set[fmt.Sprintf("%s:%d %s", f.file, b.line, f.name)] = true
				}
			}
		}
		covers[filepath.Base(d)] = set
	}
	// the runtime alone reaches some: every program runs them
	base := map[string]bool{}
	for k := range s.g.reach(t, tg, rt).from {
		if f := ix.at[k]; f != nil && strings.HasPrefix(f.file, "std/") {
			for _, b := range s.g.walkOf(f, tg).branches {
				if isPartial(f, b.line) {
					base[fmt.Sprintf("%s:%d %s", f.file, b.line, f.name)] = true
				}
			}
		}
	}
	got := map[string]bool{}
	for k := range base {
		got[k] = true
	}
	all := map[string]bool{}
	for _, set := range covers {
		for k := range set {
			all[k] = true
		}
	}
	t.Logf("%s: %d target branches reached by some golden, %d by the runtime alone", tg, len(all), len(base))
	for {
		best, bn := "", 0
		var names []string
		for n := range covers {
			names = append(names, n)
		}
		sort.Strings(names)
		for _, n := range names {
			c := 0
			for k := range covers[n] {
				if !got[k] {
					c++
				}
			}
			if c > bn {
				best, bn = n, c
			}
		}
		if bn == 0 {
			break
		}
		for k := range covers[best] {
			got[k] = true
		}
		t.Logf("pick %s +%d", best, bn)
	}
	t.Logf("%d of %d covered", len(got), len(all))
	// per branch, the goldens reaching it (XO_TARGETBR_PICK_WHO=1): for a
	// lane that runs every golden it builds (wasm), a branch only goldens
	// it cannot build reach needs a new golden or is dead there
	if os.Getenv("XO_TARGETBR_PICK_WHO") == "" {
		return
	}
	who := map[string][]string{}
	for n, set := range covers {
		for k := range set {
			who[k] = append(who[k], n)
		}
	}
	var ks []string
	for k := range all {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		ns := who[k]
		sort.Strings(ns)
		if len(ns) > 6 {
			ns = append(ns[:6:6], fmt.Sprintf("+%d", len(who[k])-6))
		}
		t.Logf("who %s: %s", k, strings.Join(ns, " "))
	}
}

// TestTargetDeadArm: a Wasi arm of a function a pub function reaches on
// wasm is live and must be covered; the same arm in a function only the
// native runtime reaches is dead on wasm (task #1117), without an xo.
func TestTargetDeadArm(t *testing.T) {
	body := []string{
		"  match target.os {",
		"    TargetOs.Darwin | TargetOs.Linux | TargetOs.Windows | TargetOs.FreeBSD => {",
		"      native()",
		"    }",
		"    TargetOs.Wasi => {",
		"      fallback()",
		"    }",
		"  }",
	}
	const file = "std/native/llrt/fake.xo"
	ix := newFnIndex()
	mk := func(name string, line int, b []string) string {
		f := &xfn{file: file, name: name, line: line, sig: "fn " + name + "() {", body: b, start: line + 1}
		k := fmt.Sprintf("%s:%d", file, line)
		ix.at[k] = f
		ix.byFile[file] = append(ix.byFile[file], f)
		return k
	}
	pubFn := mk("api", 1, []string{"  shared()"})
	shared := mk("shared", 10, body)
	rtFn := mk("cabi_export", 30, []string{"  native_only()"})
	nativeOnly := mk("native_only", 40, body)
	g := &graph{ix: ix, out: map[string][]site{
		pubFn: {{2, file, 10, "shared"}},
		rtFn:  {{31, file, 40, "native_only"}},
	}, walks: map[string]fnWalk{}}
	live := map[string]map[string]bool{}
	for _, tg := range allTargets {
		roots := []string{pubFn}
		if tg.arch != "Wasm32" {
			roots = append(roots, rtFn)
		}
		set := map[string]bool{}
		for k := range g.reach(t, tg, roots).from {
			set[k] = true
		}
		live[tg.String()] = set
	}
	all, dead := targetBranches(g, []string{shared, nativeOnly}, live)
	wasiArm := func(fn int) *tbranch {
		for _, b := range all {
			if b.f.line == fn && b.on["wasi/wasm32"] && len(b.on) == 1 {
				return b
			}
		}
		t.Fatalf("no Wasi arm found in the function at line %d: %v", fn, all)
		return nil
	}
	if b := wasiArm(10); !b.live["wasi/wasm32"] {
		t.Errorf("shared's Wasi arm (reached from the pub api on wasm) is not live: %v", b.live)
	}
	if b := wasiArm(40); len(b.live) != 0 {
		t.Errorf("native_only's Wasi arm (reached only from a runtime root) is live on %v", b.live)
	}
	if got := dead["wasi/wasm32"]; len(got) != 1 || !strings.HasSuffix(got[0], " native_only") {
		t.Errorf("dead on wasi/wasm32: %v, want native_only's arm alone", got)
	}
	if got := dead["linux/arm64"]; len(got) != 0 {
		t.Errorf("dead on linux/arm64: %v, want none (the runtime root links native_only)", got)
	}
}

// TestTargetLanesPublished (task #1813): the target branch sweep (gate.sh
// targetbr, which public gate.yml runs) reads each lane's program list;
// one under a path the mirror leaves out fails there only. The riscv64
// lane read scripts/lead/riscv64-tier.sh and public run 48169838193 failed
// TestWasmNativeOnlyGuarded and TestTargetBranchesExercised in 0.00s.
func TestTargetLanesPublished(t *testing.T) {
	for _, l := range lanes {
		if !strings.Contains(l.set, "/") {
			continue
		}
		for _, p := range publishRemoved(t) {
			if l.set == p || strings.HasPrefix(l.set, p) {
				t.Errorf("lane %s reads %s, which the public mirror leaves out (%s): move the list to a published file", l.t, l.set, p)
			}
		}
		if _, err := os.Stat(filepath.Join(root, l.set)); err != nil {
			t.Errorf("lane %s: %v", l.t, err)
		}
	}
}
