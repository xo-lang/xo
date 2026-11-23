# #678: the trace's per-function index, built once per trace (tier side):
# qualified fn name -> goldens whose compile hit any of its guards, so the
# gate's selection reads one file instead of names.tsv (2.2M lines) and 869
# hit lists. usage: python3 -I goldidx.py TRACE_DIR  (writes TRACE_DIR/index.json)
import json, os, re, sys
out = sys.argv[1]
fn_of = {}
for l in open(os.path.join(out, "names.tsv")):
    i, s = l.rstrip("\n").split("\t", 1)
    s = re.sub(r'\[.*$', '', s); s = re.sub(r'[$#].*$', '', s)
    fn_of[int(i)] = s
# every guarded fn is a key, a fn no golden hit with [] (traced, selects
# nothing), as goldsel2 read names.tsv
hd = os.path.join(out, "hits"); gs = sorted(os.listdir(hd)); idx = {q: [] for q in set(fn_of.values())}
for gi, g in enumerate(gs):
    for q in {fn_of[int(x)] for x in open(os.path.join(hd, g)).read().split() if int(x) in fn_of}:
        idx.setdefault(q, []).append(gi)
json.dump({"goldens": gs, "fns": idx}, open(os.path.join(out, "index.json"), "w"))
print(f"index: {len(idx)} fns, {len(gs)} goldens")
