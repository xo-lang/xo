# gguf_index.py GGUF_DIR: writes GGUF_DIR/xo-experts.json, where each layer's expert tensors are in the
# directory's .gguf files: {"files": [names], "layers": [[[file, absolute byte offset, type], x3 (gate, up, down)], ...]}
# (types as GGUF numbers: 10 Q2_K, 11 Q3_K, 12 Q4_K, 17 IQ2_XS, 18 IQ3_XXS, 23 IQ4_XS). qwen.xo's and glm5.xo's
# XO_QWEN_GGUF read it.
import glob, json, os, struct, sys
gdir = sys.argv[1]
def rd(b, o, f):
    n = struct.calcsize(f)
    return struct.unpack_from("<" + f, b, o) + (o + n,)
def rstr(b, o):
    n, o = rd(b, o, "Q")
    return b[o : o + n].decode("utf8", "replace"), o + n
def rval(b, o, t):
    fm = {0: "B", 1: "b", 2: "H", 3: "h", 4: "I", 5: "i", 6: "f", 7: "?", 10: "Q", 11: "q", 12: "d"}
    if t in fm:
        v, o = rd(b, o, fm[t]); return v, o
    if t == 8:
        return rstr(b, o)
    et, o = rd(b, o, "I"); n, o = rd(b, o, "Q")
    for _ in range(n):
        _v, o = rval(b, o, et)
    return None, o
files = sorted(os.path.basename(p) for p in glob.glob(os.path.join(gdir, "*.gguf")))
layers = {}
for fi, name in enumerate(files):
    with open(os.path.join(gdir, name), "rb") as fh:
        b = fh.read(64 * 1024 * 1024)
    magic, ver, nt, nk, o = rd(b, 0, "4sIQQ")
    align = 32
    for _ in range(nk):
        k, o = rstr(b, o); t, o = rd(b, o, "I"); v, o = rval(b, o, t)
        if k == "general.alignment":
            align = v
    infos = []
    for _ in range(nt):
        tn, o = rstr(b, o); nd, o = rd(b, o, "I"); dims = []
        for _ in range(nd):
            d, o = rd(b, o, "Q"); dims.append(d)
        ty, o = rd(b, o, "I"); off, o = rd(b, o, "Q")
        infos.append((tn, dims, ty, off))
    base = (o + align - 1) // align * align
    for tn, dims, ty, off in infos:
        p = tn.split(".")
        if len(p) == 4 and p[0] == "blk" and p[2] in ("ffn_gate_exps", "ffn_up_exps", "ffn_down_exps"):
            layers.setdefault(int(p[1]), {})[p[2]] = [fi, base + off, ty, dims]
# (a row for every layer index up to the largest; [-1, 0, 0] three times for a layer without experts:
# GLM-5.3-Flash's first three layers are dense)
out = []
first = min(layers)
for li in range(max(layers) + 1):
    l = layers.get(li)
    if l is None or len(l) != 3:
        out.append([[-1, 0, 0], [-1, 0, 0], [-1, 0, 0]])
    else:
        out.append([l["ffn_gate_exps"][:3], l["ffn_up_exps"][:3], l["ffn_down_exps"][:3]])
json.dump({"files": files, "layers": out, "shape": layers[first]["ffn_gate_exps"][3]}, open(os.path.join(gdir, "xo-experts.json"), "w"))
print(len(out), "layers,", len(files), "files; layer", first, ":", out[first], "gate dims", layers[first]["ffn_gate_exps"][3])
