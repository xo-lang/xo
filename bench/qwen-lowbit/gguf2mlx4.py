# gguf2mlx4.py GGUF_DIR MLX_DIR [check]
# The experts of a llama.cpp GGUF (Q3_K and Q4_K tensors blk.N.ffn_{gate,up,down}_exps.weight)
# written into an MLX 4 bit Qwen3 MoE model directory in place (a clone): each expert's matrix is
# decoded to float32 and fitted again as 4 bit codes a group of 64 (the engine's kernels read it
# as any MLX 4 bit model; the second fit adds its own error, so what a run of it scores is a floor
# for the GGUF's own values). "check": nothing written; for layer 0's first two experts the
# decoded values beside the MLX model's own (their correlation says the layout and decoding are right).
# GGUF2MLX_PART=I/N: the layers whose number is I modulo N.
import glob, json, os, re, struct, sys
import numpy as np

gdir, mdir = sys.argv[1], sys.argv[2]
check = len(sys.argv) > 3 and sys.argv[3] == "check"
part = None
if os.environ.get("GGUF2MLX_PART"):
    part = tuple(int(x) for x in os.environ["GGUF2MLX_PART"].split("/"))
TYPES = {10: "Q2_K", 11: "Q3_K", 12: "Q4_K"}
BLOCK = {"Q2_K": 84, "Q3_K": 110, "Q4_K": 144}

def rd(b, o, f):
    n = struct.calcsize(f)
    return struct.unpack_from("<" + f, b, o) + (o + n,)

def rstr(b, o):
    n, o = rd(b, o, "Q")
    return bytes(b[o : o + n]).decode("utf8", "replace"), o + n

def rval(b, o, t):
    fm = {0: "B", 1: "b", 2: "H", 3: "h", 4: "I", 5: "i", 6: "f", 7: "?", 10: "Q", 11: "q", 12: "d"}
    if t in fm:
        v, o = rd(b, o, fm[t])
        return v, o
    if t == 8:
        return rstr(b, o)
    if t == 9:
        et, o = rd(b, o, "I")
        n, o = rd(b, o, "Q")
        for _ in range(n):
            _v, o = rval(b, o, et)
        return None, o
    raise ValueError(t)

# name -> (memmap, absolute offset, dims, type)
gg = {}
for path in sorted(glob.glob(os.path.join(gdir, "*.gguf"))):
    mm = np.memmap(path, mode="r")
    magic, ver, nt, nk, o = rd(mm, 0, "4sIQQ")
    assert magic == b"GGUF", path
    align = 32
    for _ in range(nk):
        k, o = rstr(mm, o)
        t, o = rd(mm, o, "I")
        v, o = rval(mm, o, t)
        if k == "general.alignment":
            align = v
    infos = []
    for _ in range(nt):
        name, o = rstr(mm, o)
        nd, o = rd(mm, o, "I")
        dims = []
        for _ in range(nd):
            d, o = rd(mm, o, "Q")
            dims.append(d)
        ty, o = rd(mm, o, "I")
        off, o = rd(mm, o, "Q")
        infos.append((name, dims, ty, off))
    base = (o + align - 1) // align * align
    for name, dims, ty, off in infos:
        gg[name] = (mm, base + off, dims, ty)

def dec_q3(blk):
    nb = blk.shape[0]
    hmask = blk[:, 0:32]
    qs = blk[:, 32:96]
    aux = np.ascontiguousarray(blk[:, 96:108]).view("<u4")
    d = np.ascontiguousarray(blk[:, 108:110]).view("<f2").astype(np.float32)
    k1, k2 = np.uint32(0x03030303), np.uint32(0x0F0F0F0F)
    tmp = aux[:, 2]
    a = np.empty((nb, 4), dtype="<u4")
    a[:, 0] = (aux[:, 0] & k2) | (((tmp >> np.uint32(0)) & k1) << np.uint32(4))
    a[:, 1] = (aux[:, 1] & k2) | (((tmp >> np.uint32(2)) & k1) << np.uint32(4))
    a[:, 2] = ((aux[:, 0] >> np.uint32(4)) & k2) | (((tmp >> np.uint32(4)) & k1) << np.uint32(4))
    a[:, 3] = ((aux[:, 1] >> np.uint32(4)) & k2) | (((tmp >> np.uint32(6)) & k1) << np.uint32(4))
    sc = a.view(np.uint8).astype(np.int8).astype(np.float32) - 32.0
    y = np.empty((nb, 256), dtype=np.float32)
    for j in range(2):
        qj = qs[:, 32 * j : 32 * j + 32]
        for jj in range(4):
            v = ((qj >> np.uint8(2 * jj)) & np.uint8(3)).astype(np.float32)
            h = (hmask & np.uint8(1 << (j * 4 + jj))) != 0
            w = v - np.where(h, 0.0, 4.0).astype(np.float32)
            at = j * 128 + jj * 32
            isc = j * 8 + jj * 2
            y[:, at : at + 16] = d * sc[:, isc : isc + 1] * w[:, 0:16]
            y[:, at + 16 : at + 32] = d * sc[:, isc + 1 : isc + 2] * w[:, 16:32]
    return y

def dec_q2(blk):
    nb = blk.shape[0]
    sc = blk[:, 0:16]
    qs = blk[:, 16:80]
    d = np.ascontiguousarray(blk[:, 80:82]).view("<f2").astype(np.float32)
    dmin = np.ascontiguousarray(blk[:, 82:84]).view("<f2").astype(np.float32)
    y = np.empty((nb, 256), dtype=np.float32)
    for j in range(2):
        qj = qs[:, 32 * j : 32 * j + 32]
        for jj in range(4):
            v = ((qj >> np.uint8(2 * jj)) & np.uint8(3)).astype(np.float32)
            at = j * 128 + jj * 32
            isc = j * 8 + jj * 2
            for h in range(2):
                s1 = sc[:, isc + h : isc + h + 1]
                y[:, at + 16 * h : at + 16 * h + 16] = d * (s1 & np.uint8(15)).astype(np.float32) * v[:, 16 * h : 16 * h + 16] - dmin * (s1 >> np.uint8(4)).astype(np.float32)
    return y

def dec_q4(blk):
    nb = blk.shape[0]
    d = np.ascontiguousarray(blk[:, 0:2]).view("<f2").astype(np.float32)
    dmin = np.ascontiguousarray(blk[:, 2:4]).view("<f2").astype(np.float32)
    q = blk[:, 4:16].astype(np.uint16)
    qs = blk[:, 16:144]
    y = np.empty((nb, 256), dtype=np.float32)
    for j in range(8):
        if j < 4:
            sc = q[:, j] & 63
            mn = q[:, j + 4] & 63
        else:
            sc = (q[:, j + 4] & 0xF) | ((q[:, j - 4] >> 6) << 4)
            mn = (q[:, j + 4] >> 4) | ((q[:, j] >> 6) << 4)
        chunk = qs[:, (j // 2) * 32 : (j // 2) * 32 + 32]
        v = (chunk & np.uint8(15)) if j % 2 == 0 else (chunk >> np.uint8(4))
        y[:, j * 32 : j * 32 + 32] = d * sc[:, None].astype(np.float32) * v.astype(np.float32) - dmin * mn[:, None].astype(np.float32)
    return y

def bf_dec(u):
    return (u.astype(np.uint32) << 16).view(np.float32)

def bf_enc(f):
    b = f.astype(np.float32).view(np.uint32)
    return ((b + 0x8000) >> 16).astype(np.uint16)

# the MLX model's tensors
maps = {}
where = {}
for path in sorted(glob.glob(os.path.join(mdir, "*.safetensors"))):
    with open(path, "rb") as fh:
        n = struct.unpack("<Q", fh.read(8))[0]
        head = json.loads(fh.read(n))
    maps[path] = np.memmap(path, mode="r" if check else "r+")
    for name, t in head.items():
        if name != "__metadata__":
            where[name] = (path, 8 + n, t)

def view(name, dtype):
    path, base, t = where[name]
    return maps[path][base + t["data_offsets"][0] : base + t["data_offsets"][1]].view(dtype), t

def mlx_values(w, s, b):
    R, W = w.shape
    q = np.empty((R, W, 8), dtype=np.float32)
    for j in range(8):
        q[:, :, j] = (w >> np.uint32(4 * j)) & np.uint32(15)
    return q.reshape(R, W // 8, 64) * bf_dec(s)[:, :, None] + bf_dec(b)[:, :, None]

GNAME = {"gate_proj": "ffn_gate_exps", "up_proj": "ffn_up_exps", "down_proj": "ffn_down_exps"}
err_n = err_d = 0.0
done = 0
types = {}
for name in sorted(where):
    m = re.match(r"model\.layers\.(\d+)\.mlp\.switch_mlp\.(gate_proj|up_proj|down_proj)\.weight$", name)
    if not m:
        continue
    li = int(m.group(1))
    if part is not None and li % part[1] != part[0]:
        continue
    if check and li != 0:
        continue
    stem = name[: -len("weight")]
    wv, tw = view(name, np.uint32)
    sv, ts = view(stem + "scales", np.uint16)
    bv, tb = view(stem + "biases", np.uint16)
    E, R, W = tw["shape"]
    G = ts["shape"][2]
    K = W * 8
    gmm, goff, gdims, gty = gg["blk.%d.%s.weight" % (li, GNAME[m.group(2)])]
    ty = TYPES[gty]
    types[ty] = types.get(ty, 0) + 1
    assert gdims == [K, R, E], (name, gdims, [K, R, E])
    bs = BLOCK[ty]
    per = R * K // 256 * bs
    w = wv.reshape(E, R, W)
    s = sv.reshape(E, R, G)
    b = bv.reshape(E, R, G)
    for e in range(2 if check else E):
        blk = np.array(gmm[goff + e * per : goff + (e + 1) * per]).reshape(-1, bs)
        x = (dec_q2(blk) if ty == "Q2_K" else (dec_q3(blk) if ty == "Q3_K" else dec_q4(blk))).reshape(R, G, 64)
        if check:
            x0 = mlx_values(np.array(w[e]), np.array(s[e]), np.array(b[e]))
            c = float(np.corrcoef(x.ravel(), x0.ravel())[0, 1])
            print("%s expert %d (%s): correlation with the MLX 4 bit values %.4f; mean |gguf| %.5f, mean |mlx| %.5f, mean |difference| %.5f" % (name[13:], e, ty, c, float(np.abs(x).mean()), float(np.abs(x0).mean()), float(np.abs(x - x0).mean())))
            continue
        lo0 = x.min(axis=2)
        hi0 = x.max(axis=2)
        mid = (lo0 + hi0) * 0.5
        half = (hi0 - lo0) * 0.5
        best = None
        for c in (1.0, 0.92, 0.84):
            lo = mid - c * half
            step = (2.0 * c * half) / 15.0
            step = np.where(step > 0, step, 1.0).astype(np.float32)
            s2c = bf_enc(step)
            b2c = bf_enc(lo)
            sd = bf_dec(s2c)[:, :, None]
            bd = bf_dec(b2c)[:, :, None]
            qc = np.clip(np.rint((x - bd) / sd), 0, 15)
            yc = qc * sd + bd
            ec = ((yc - x) ** 2).sum(axis=2)
            if best is None:
                best, q2, y, s2, b2 = ec, qc, yc, s2c, b2c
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
if not check:
    for mm in maps.values():
        mm.flush()
    print("written: %d expert matrices (%s), the second fit's mean relative error %.4f" % (done, types, err_n / max(err_d, 1e-9)))
