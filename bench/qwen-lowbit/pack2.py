# pack2.py SRC DST
# SRC: an MLX 4 bit Qwen3 MoE model directory whose experts' codes are all
# 0..3 (requant.py at 2 bits: 2 bit values in the 4 bit container). DST: the
# same model with those matrices packed as MLX packs 2 bit weights (16 codes
# a uint32, low bits first; the scales and biases as they are), every other
# tensor copied, config.json naming the 2 bit layers. Tensors follow one another on 64 byte
# boundaries (std/safetensors takes no gaps; this model's tensors are all multiples of 64 bytes).
import glob, json, os, re, shutil, struct, sys
import numpy as np

src, dst = sys.argv[1], sys.argv[2]
os.makedirs(dst, exist_ok=True)
ALIGN = 64
pat = re.compile(r"model\.layers\.(\d+)\.mlp\.switch_mlp\.(gate_proj|up_proj|down_proj)\.weight$")
packed = 0
for path in sorted(glob.glob(os.path.join(src, "*.safetensors"))):
    with open(path, "rb") as fh:
        n = struct.unpack("<Q", fh.read(8))[0]
        head = json.loads(fh.read(n))
    base = 8 + n
    mm = np.memmap(path, mode="r")
    names = [k for k in head if k != "__metadata__"]
    names.sort(key=lambda k: head[k]["data_offsets"][0])
    out = {}
    blobs = []
    at = 0
    for name in names:
        t = head[name]
        raw = mm[base + t["data_offsets"][0] : base + t["data_offsets"][1]]
        shape = t["shape"]
        if pat.match(name):
            E, R, W = shape
            w = raw.view(np.uint32).reshape(E, R, W)
            res = np.empty((E, R, W // 2), dtype=np.uint32)
            for e in range(E):
                we = np.array(w[e])
                assert int((we & np.uint32(0xCCCCCCCC)).max()) == 0, name + ": a code over 3"
                # (8 codes of 4 bits a word to 16 codes of 2 bits a word)
                lo = we[:, 0::2]
                hi = we[:, 1::2]
                def squeeze(v):
                    r = np.zeros_like(v)
                    for j in range(8):
                        r |= ((v >> np.uint32(4 * j)) & np.uint32(3)) << np.uint32(2 * j)
                    return r
                res[e] = squeeze(lo) | (squeeze(hi) << np.uint32(16))
            data = res
            shape = [E, R, W // 2]
            packed += 1
        else:
            data = raw
        pad = (-at) % ALIGN
        assert pad == 0, name + ": a tensor that does not end on a 64 byte boundary"
        at += pad
        nb = data.nbytes
        out[name] = {"dtype": t["dtype"], "shape": shape, "data_offsets": [at, at + nb]}
        blobs.append((pad, data))
        at += nb
    if "__metadata__" in head:
        out["__metadata__"] = head["__metadata__"]
    hj = json.dumps(out, separators=(",", ":")).encode()
    # (the header padded so that the data starts on a boundary too)
    hj += b" " * ((-(8 + len(hj))) % ALIGN)
    with open(os.path.join(dst, os.path.basename(path)), "wb") as fo:
        fo.write(struct.pack("<Q", len(hj)))
        fo.write(hj)
        for pad, data in blobs:
            if pad:
                fo.write(b"\0" * pad)
            fo.write(data.tobytes() if isinstance(data, np.ndarray) and not isinstance(data, np.memmap) else bytes(data))
    del mm
for f in os.listdir(src):
    if not f.endswith(".safetensors"):
        shutil.copy(os.path.join(src, f), os.path.join(dst, f))
cfg = json.load(open(os.path.join(src, "config.json")))
for key in ("quantization", "quantization_config"):
    if key in cfg:
        # (every layer: a model whose config names no layer of its own has none listed)
        layers = range(cfg["num_hidden_layers"])
        for li in layers:
            for m in ("gate_proj", "up_proj", "down_proj"):
                cfg[key]["model.layers.%d.mlp.switch_mlp.%s" % (li, m)] = {"group_size": 64, "bits": 2}
json.dump(cfg, open(os.path.join(dst, "config.json"), "w"), indent=2)
print("packed %d expert matrices at 2 bits into %s" % (packed, dst))
