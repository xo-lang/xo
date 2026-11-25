# requant.py DIR BITS [HEAT KEEP_FRACTION [BITS2 KEEP2]]
# (with BITS2 and KEEP2: the experts ranked between KEEP_FRACTION and KEEP2
# are rewritten at BITS2, the rest at BITS; REQUANT_CLIP=1 tries narrower
# ranges a group and keeps the one of least squared error)
# Rewrites, in place, the experts' matrices of an MLX 4 bit Qwen3 MoE
# model directory (a clone of an aligned one) as BITS bit values held in
# the 4 bit container: each group of 64 weights is unpacked, given
# 2^BITS levels between its least and greatest value, and stored again
# as 4 bit codes 0..2^BITS-1 with the new scale and bias. With HEAT (a
# run's XO_QWEN_HEAT_SAVE file) the KEEP_FRACTION of experts picked most
# keep their 4 bit values: a pool's hot experts beside low bit stand-ins.
# Prints the mean relative error of the rewritten weights.
import glob, json, os, re, struct, sys
import numpy as np

d, bits = sys.argv[1], int(sys.argv[2])
levels = (1 << bits) - 1
keep = None
tier = None
clip = os.environ.get("REQUANT_CLIP") == "1"
part = None
if os.environ.get("REQUANT_PART"):
    part = tuple(int(x) for x in os.environ["REQUANT_PART"].split("/"))
if len(sys.argv) > 4:
    counts = np.array([int(x) for x in open(sys.argv[3]).read().strip().split(",")], dtype=np.int64)
    frac = float(sys.argv[4])
    order = np.argsort(-counts, kind="stable")
    keep = np.zeros(counts.size, dtype=bool)
    keep[order[: int(counts.size * frac)]] = True
    tier = np.zeros(counts.size, dtype=bool)
    if len(sys.argv) > 6:
        tier[order[int(counts.size * frac) : int(counts.size * float(sys.argv[6]))]] = True
    print("kept at 4 bits: %d of %d experts, %.1f%% of the picks" % (keep.sum(), counts.size, 100.0 * counts[keep].sum() / max(1, counts.sum())))

def bf_dec(u):
    return (u.astype(np.uint32) << 16).view(np.float32)

def bf_enc(f):
    b = f.astype(np.float32).view(np.uint32)
    return ((b + 0x8000) >> 16).astype(np.uint16)

err_n = 0.0
err_d = 0.0
done = 0
# (a matrix's scales and biases may be in another of the model's files)
maps = {}
where = {}
for path in sorted(glob.glob(os.path.join(d, "*.safetensors"))):
    with open(path, "rb") as fh:
        n = struct.unpack("<Q", fh.read(8))[0]
        head = json.loads(fh.read(n))
    maps[path] = np.memmap(path, mode="r+")
    for name, t in head.items():
        if name != "__metadata__":
            where[name] = (path, 8 + n, t)

def view(name, dtype):
    path, base, t = where[name]
    return maps[path][base + t["data_offsets"][0] : base + t["data_offsets"][1]].view(dtype), t

for name in sorted(where):
        m = re.match(r"model\.layers\.(\d+)\.mlp\.switch_mlp\.(gate_proj|up_proj|down_proj)\.weight$", name)
        if not m:
            continue
        li = int(m.group(1))
        # (REQUANT_PART=I/N: the layers whose number is I modulo N, for N processes side by side)
        if part is not None and li % part[1] != part[0]:
            continue
        stem = name[: -len("weight")]
        wv, tw = view(name, np.uint32)
        sv, ts = view(stem + "scales", np.uint16)
        bv, tb = view(stem + "biases", np.uint16)
        E, R, W = tw["shape"]
        G = ts["shape"][2]
        assert tw["dtype"] == "U32" and ts["dtype"] == "BF16" and W == G * 8
        w = wv.reshape(E, R, W)
        s = sv.reshape(E, R, G)
        b = bv.reshape(E, R, G)
        for e in range(E):
            if keep is not None and keep[li * E + e]:
                continue
            we = np.array(w[e])
            q = np.empty((R, W, 8), dtype=np.float32)
            for j in range(8):
                q[:, :, j] = (we >> np.uint32(4 * j)) & np.uint32(15)
            x = q.reshape(R, G, 64) * bf_dec(np.array(s[e]))[:, :, None] + bf_dec(np.array(b[e]))[:, :, None]
            lv = levels
            if tier is not None and tier[li * E + e]:
                lv = (1 << int(sys.argv[5])) - 1
            lo0 = x.min(axis=2)
            hi0 = x.max(axis=2)
            mid = (lo0 + hi0) * 0.5
            half = (hi0 - lo0) * 0.5
            best = None
            if os.environ.get("REQUANT_SLICE") == "1":
                # (the top bits of the 4 bit codes, the group's scale and
                # bias as they are: SliceMoE's high slice. A code's lost
                # low bits are taken at their middle.)
                sh = 4 - (2 if lv == 3 else 3)
                sd0 = bf_dec(np.array(s[e]))
                bd0 = bf_dec(np.array(b[e]))
                qs = np.floor(q.reshape(R, G, 64) / (1 << sh))
                s2 = bf_enc(sd0 * (1 << sh))
                b2 = bf_enc(bd0 + sd0 * ((1 << sh) - 1) * 0.5)
                q2 = qs
                y = qs * bf_dec(s2)[:, :, None] + bf_dec(b2)[:, :, None]
                best = 0
            for c in ([] if best is not None else ([1.0, 0.9, 0.8, 0.7, 0.6, 0.5, 0.4] if clip else [1.0])):
                lo = mid - c * half
                step = (2.0 * c * half) / lv
                step = np.where(step > 0, step, 1.0).astype(np.float32)
                # (the scale and bias as the file will hold them)
                s2c = bf_enc(step)
                b2c = bf_enc(lo)
                sd = bf_dec(s2c)[:, :, None]
                bd = bf_dec(b2c)[:, :, None]
                qc = np.clip(np.rint((x - bd) / sd), 0, lv)
                yc = qc * sd + bd
                ec = ((yc - x) ** 2).sum(axis=2)
                if best is None:
                    best = ec
                    q2, y, s2, b2 = qc, yc, s2c, b2c
                else:
                    better = ec < best
                    best = np.where(better, ec, best)
                    q2 = np.where(better[:, :, None], qc, q2)
                    y = np.where(better[:, :, None], yc, y)
                    s2 = np.where(better, s2c, s2)
                    b2 = np.where(better, b2c, b2)
            err_n += float(np.abs(y - x).sum())
            err_d += float(np.abs(x).sum())
            q2 = q2.astype(np.uint32).reshape(R, W, 8)
            out = np.zeros((R, W), dtype=np.uint32)
            for j in range(8):
                out |= q2[:, :, j] << np.uint32(4 * j)
            w[e] = out
            s[e] = s2
            b[e] = b2
            done += 1
for mm in maps.values():
    mm.flush()
print("rewritten at %d bits: %d expert matrices, mean relative error %.4f" % (bits, done, err_n / max(err_d, 1e-9)))
