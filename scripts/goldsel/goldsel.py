# #678 oracle v2: goldsel.py plus xo refs. A changed fn the trace has no
# name for (new since the traced build, or never compiled by a golden) and
# a changed non-fn declaration select the goldens of the traced fns that
# reference them, walking up through untraced callers (depth 6).
# usage: python3 -I goldsel2.py REPO REFS_WT XO BASE HEAD OUT
import json, os, re, subprocess, sys
repo, wt, xo, base, head, out = sys.argv[1:7]
def git(*a, r=repo): return subprocess.run(["git", "-C", r] + list(a), capture_output=True, text=True, check=True).stdout
DECL = re.compile(r'^(?:pub )?(fn|const|struct|enum|type|interface|impl|effect|extern)\b(.*)')
FN = re.compile(r'^\s*(?:\((?:var )?\w+: (?:var )?([A-Za-z_]\w*)[^)]*\)\s*)?([A-Za-z_]\w*)')
ID = re.compile(r'^\s*([A-Za-z_]\w*)')
cache = {}
def decls(rev, path):
    k = (rev, path)
    if k in cache: return cache[k]
    try: src = git("show", f"{rev}:{path}").split("\n")
    except subprocess.CalledProcessError: src = []
    ds = []
    for i, l in enumerate(src, 1):
        m = DECL.match(l)
        if not m: continue
        kind, rest = m.groups(); name = None; col = None
        f = FN.match(rest) if kind == "fn" else ID.match(rest)
        if f:
            short = f.group(2) if kind == "fn" else f.group(1)
            name = ((f.group(1) + ".") if kind == "fn" and f.group(1) else "") + short
            col = l.find(short, len(l) - len(rest)) + 1
        ds.append((i, kind, name, col))
    cache[k] = ds
    return ds
def owner(ds, line):
    o = None
    for d in ds:
        if d[0] <= line: o = d
        else: break
    return o
pkg = lambda f: os.path.basename(os.path.dirname(f))
ix = json.load(open(os.path.join(out, "index.json")))  # goldidx.py
names = ix["fns"]  # every guarded fn -> golden indices
files = [f for f in git("diff", "--name-only", base, head, "--", "compiler").split() if f.endswith(".xo") and not f.endswith("_test.xo")]
traced, todo, unres = set(), [], []
for f in files:
    old, new = decls(base, f), decls(head, f)
    for h in re.finditer(r'^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@', git("diff", "-U0", base, head, "--", f), re.M):
        a, an, b, bn = int(h[1]), int(h[2] if h[2] is not None else 1), int(h[3]), int(h[4] if h[4] is not None else 1)
        for ds, s, n, side in ((old, a, an, "old"), (new, b, bn, "new")):
            for ln in range(s, s + max(n, 1)):
                o = owner(ds, ln)
                if o is None or o[2] is None: unres.append((f, ln)); continue
                q = f"x.{pkg(f)}.{o[2]}"
                if o[1] == "fn" and q in names: traced.add(q)
                elif side == "new": todo.append((f, o))
                # a removed (old side only) untraced decl: its callers changed too
git("checkout", "-q", "--detach", head, r=wt)
seen, depth, via = set(), 0, set()
while todo and depth < 6:
    nxt = []
    tg = sorted({f"{f}:{o[0]}:{o[3]}" for f, o in todo if o[3]} - seen)
    seen |= set(tg)
    # one position per call: a multi-target refs takes names only
    # the calls of one depth run in parallel (#678: 9.7 of 10 s was these calls)
    from concurrent.futures import ThreadPoolExecutor
    run1 = lambda t: subprocess.run([xo, "refs", "--dir=compiler", "--json", t], cwd=wt, capture_output=True, text=True)
    with ThreadPoolExecutor(int(os.environ.get("GOLDSEL_JOBS", "8"))) as ex: outs = list(ex.map(run1, tg))
    for t, r in zip(tg, outs):
        try: js = json.loads(r.stdout)
        except ValueError: unres.append(t); continue
        res = [js]
        for x in res:
            if "error" in x: unres.append(x.get("target")); continue
            for ref in x.get("references", []):
                if ref.get("declaration"): continue
                rf = ref["file"]
                if rf.endswith("_test.xo"): continue
                o = owner(decls(head, rf), ref["line"])
                if o is None or o[2] is None: unres.append((rf, ref["line"])); continue
                q = f"x.{pkg(rf)}.{o[2]}"
                if o[1] == "fn" and q in names: via.add(q)
                else: nxt.append((rf, o))
    todo, depth = nxt, depth + 1
idx = set().union(*[names[q] for q in traced | via]) if traced | via else set()
tot, sel = len(ix["goldens"]), len(idx)
print(f"{head[:10]}: {len(files)} files, traced fns {len(traced)}, via refs {len(via - traced)}, walk depth {depth}, unresolved {len(unres)}{' (todo left)' if todo else ''}")
print(f"selected: {sel}/{tot}")
for u in unres[:5]: print("  unresolved:", u)
# GOLDSEL_NAMES=FILE (the gate's form): the selected goldens' names, one a
# line, or the one word "all" when anything stayed unresolved or the walk
# hit its depth with work left (never a partial guess), "none" for none
nf = os.environ.get("GOLDSEL_NAMES")
if nf:
    with open(nf, "w") as w:
        if unres or todo: w.write("all\n")
        elif not idx: w.write("none\n")
        else: w.write("".join(ix["goldens"][i] + "\n" for i in sorted(idx)))
