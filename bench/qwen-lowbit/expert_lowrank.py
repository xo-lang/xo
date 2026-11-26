# lowrank991.py MODEL_DIR (task #991): are GLM-5.3-Flash's routed experts low-rank enough for a factorised binary
# form (LittleBit, arXiv 2506.13771)? No training and no model run: for a sample of experts of the MLX 4 bit build
# (their gate and down matrices, dequantised: the reference W), the relative Frobenius error
# |W - W'| / |W| of
#   svd r     the best rank r matrix (the floor of ANY rank r form, real valued)
#   bin r     a binary factor form at rank r made the way I read the paper's Dual-SVID initialisation, NOT checked
#             against its code: U S V^T = svd_r(W), A = U sqrt(S), B = V sqrt(S), W' = diag(h) sign(A) diag(l)
#             sign(B)^T diag(g) with |A| ~ h lu^T and |B| ~ g lv^T (rank 1 fits of the magnitudes), l = lu * lv
#   q2 / q1   an affine quantiser at 2 bits and at 1 bit a weight, min and max a group of 64 along a row (MLX's
#             kind), as the low-bit yardsticks
# for ranks at 0.1, 0.3, 0.5 and 1.0 bits a weight (r = bpw * m * n / (m + n)), and the same for a random
# Gaussian matrix of the shape (what "not low-rank at all" gives). Run with venv-vlm's python3 -I (numpy only).
import json, struct, glob, os, sys
import numpy as np

d = sys.argv[1]
index = {}
for f in sorted(glob.glob(os.path.join(d, "*.safetensors"))):
    with open(f, "rb") as fh:
        hl = struct.unpack("<Q", fh.read(8))[0]
        h = json.loads(fh.read(hl))
    for k, v in h.items():
        if k != "__metadata__" and ".mlp.experts." in k:
            index[k] = (f, 8 + hl + v["data_offsets"][0], v["data_offsets"][1] - v["data_offsets"][0], v["dtype"], v["shape"])

def raw(name):
    f, off, n, dt, shape = index[name]
    with open(f, "rb") as fh:
        fh.seek(off)
        b = fh.read(n)
    return b, dt, shape

def tensor(prefix):
    wb, _, (rows, words) = raw(prefix + ".weight")
    sb, sdt, sshape = raw(prefix + ".scales")
    bb, _, _ = raw(prefix + ".biases")
    ft = {"F16": np.float16, "BF16": None, "F32": np.float32}[sdt]
    def flo(b):
        if ft is None:
            u = np.frombuffer(b, dtype=np.uint16).astype(np.uint32) << 16
            return u.view(np.float32)
        return np.frombuffer(b, dtype=ft).astype(np.float32)
    s = flo(sb).reshape(sshape)
    bi = flo(bb).reshape(sshape)
    groups = sshape[1]
    cols = groups * 64
    bits = words * 32 // cols
    bitsarr = np.unpackbits(np.frombuffer(wb, dtype=np.uint8).reshape(rows, words * 4), axis=1, bitorder="little")
    codes = (bitsarr.reshape(rows, cols, bits) * (1 << np.arange(bits, dtype=np.uint32))).sum(axis=2).astype(np.float32)
    return codes * np.repeat(s, 64, axis=1) + np.repeat(bi, 64, axis=1), bits

def affine(w, bits):
    r, c = w.shape
    g = w.reshape(r, c // 64, 64)
    lo = g.min(axis=2, keepdims=True)
    hi = g.max(axis=2, keepdims=True)
    lv = (1 << bits) - 1
    sc = np.where(hi > lo, (hi - lo) / lv, 1.0)
    return (np.round((g - lo) / sc) * sc + lo).reshape(r, c)

def rank1(m):
    # the leading singular pair of a non-negative matrix by a few power steps
    v = np.ones(m.shape[1], dtype=np.float32)
    for _ in range(12):
        u = m @ v
        u /= np.linalg.norm(u)
        v = m.T @ u
    return u, v

def errs(w, bpws):
    m, n = w.shape
    nw = np.linalg.norm(w)
    U, S, Vt = np.linalg.svd(w, full_matrices=False)
    out = []
    for bpw in bpws:
        r = max(1, min(len(S), int(round(bpw * m * n / (m + n)))))
        e_svd = float(np.sqrt((S[r:] ** 2).sum()) / nw)
        A = U[:, :r] * np.sqrt(S[:r])
        B = Vt[:r].T * np.sqrt(S[:r])
        h, lu = rank1(np.abs(A))
        g, lv = rank1(np.abs(B))
        wp = (h[:, None] * np.sign(A) * (lu * lv)[None, :]) @ (np.sign(B).T * g[None, :])
        # (the one free scale a least squares fit gives the form, so its error is not a scaling accident)
        a = float((wp * w).sum() / (wp * wp).sum())
        out.append((r, e_svd, float(np.linalg.norm(w - a * wp) / nw)))
    return out

BPW = [0.1, 0.3, 0.5, 1.0]
rng = np.random.default_rng(1)
rows = []
layers = sorted({int(k.split(".layers.")[1].split(".")[0]) for k in index})
pick_layers = [layers[len(layers) * i // 5] for i in range(5)]
for L in pick_layers:
    for E in (3, 77):
        for part in ("gate_proj", "down_proj"):
            p = "model.language_model.layers.%d.mlp.experts.%d.%s" % (L, E, part)
            if p + ".weight" not in index:
                continue
            w, bits = tensor(p)
            e = errs(w, BPW)
            q2 = float(np.linalg.norm(w - affine(w, 2)) / np.linalg.norm(w))
            q1 = float(np.linalg.norm(w - affine(w, 1)) / np.linalg.norm(w))
            rows.append((part, e, q2, q1))
            print("layer %2d expert %3d %-9s %dx%d (%d bit): " % (L, E, part, w.shape[0], w.shape[1], bits)
                  + "  ".join("%.1f bpw r=%d svd %.3f bin %.3f" % (b, r, es, eb) for b, (r, es, eb) in zip(BPW, e))
                  + "  | q2 %.3f q1 %.3f" % (q2, q1), flush=True)
for part in ("gate_proj", "down_proj"):
    rs = [x for x in rows if x[0] == part]
    if not rs:
        continue
    print("MEAN %-9s (%d matrices): " % (part, len(rs))
          + "  ".join("%.1f bpw svd %.3f bin %.3f" % (b, np.mean([x[1][i][1] for x in rs]), np.mean([x[1][i][2] for x in rs])) for i, b in enumerate(BPW))
          + "  | q2 %.3f q1 %.3f" % (np.mean([x[2] for x in rs]), np.mean([x[3] for x in rs])))
g = rng.standard_normal((2048, 4096), dtype=np.float32)
e = errs(g, BPW)
print("RANDOM Gaussian 2048x4096: " + "  ".join("%.1f bpw r=%d svd %.3f bin %.3f" % (b, r, es, eb) for b, (r, es, eb) in zip(BPW, e))
      + "  | q2 %.3f q1 %.3f" % (np.linalg.norm(g - affine(g, 2)) / np.linalg.norm(g), np.linalg.norm(g - affine(g, 1)) / np.linalg.norm(g)))
