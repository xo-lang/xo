# g5densemap.py GGUF_DIR MLX_DIR (task #971, decisions #411/#412): are the GGUF's dense tensors the MLX build's
# under the name map below (two quantisations of one model)? For a matrix: the correlation of its first row
# with the MLX build's first row, and with the MLX build's second row for scale. For a vector: the largest
# difference. CPU only (numpy; no mlx). Prints one line a tensor kind for a linear-attention layer, an MLA layer
# and an expert layer, and the top-level tensors.
import sys, os, json, glob, struct
import numpy as np
from gguf import GGUFReader
from gguf.quants import dequantize
gdir, mdir = sys.argv[1], sys.argv[2]
cfg = json.load(open(os.path.join(mdir, "config.json")))
cfg = cfg.get("text_config", cfg)
ltypes, mtypes = cfg["layer_types"], cfg["mlp_layer_types"]
G = {}
for p in sorted(glob.glob(os.path.join(gdir, "*.gguf"))):
    for t in GGUFReader(p).tensors:
        G[t.name] = t
M = {}
for p in sorted(glob.glob(os.path.join(mdir, "*.safetensors"))):
    with open(p, "rb") as fh:
        n = struct.unpack("<Q", fh.read(8))[0]
        h = json.loads(fh.read(n))
    for k, v in h.items():
        if k != "__metadata__":
            M[k] = (p, 8 + n + v["data_offsets"][0], v["dtype"], v["shape"])
P = "model.language_model."

def mraw(name, count, dt, skip=0):
    p, off, dtype, shape = M[P + name]
    return np.fromfile(p, dtype=dt, count=count, offset=off + skip * np.dtype(dt).itemsize)

def mvals(name, count, skip=0):
    dtype = M[P + name][2]
    if dtype == "BF16":
        return (mraw(name, count, np.uint16, skip).astype(np.uint32) << 16).view(np.float32)
    if dtype == "F32":
        return mraw(name, count, np.float32, skip)
    if dtype == "F16":
        return mraw(name, count, np.float16, skip).astype(np.float32)
    raise SystemExit("dtype " + dtype)

def mrow(name, row):
    # (row `row` of a matrix: BF16, or MLX's packed form name.weight + .scales + .biases, groups of 64)
    key = name + ".weight" if P + name + ".weight" in M else name
    p, off, dtype, shape = M[P + key]
    if dtype != "U32":
        k = int(np.prod(shape[1:]))
        return mvals(key, k, row * k)
    groups = M[P + name + ".scales"][3][1]
    k = groups * 64
    bits = shape[1] * 32 // k
    w = mraw(key, shape[1], np.uint32, row * shape[1])
    b = np.unpackbits(w.view(np.uint8), bitorder="little").reshape(k, bits)
    q = (b * (1 << np.arange(bits))).sum(1).astype(np.float32)
    sc = mraw(name + ".scales", groups, np.float16, row * groups).astype(np.float32)
    bi = mraw(name + ".biases", groups, np.float16, row * groups).astype(np.float32)
    return q * np.repeat(sc, 64) + np.repeat(bi, 64)

def gall(name):
    t = G[name]
    return dequantize(np.asarray(t.data), t.tensor_type).astype(np.float32) if t.tensor_type.name not in ("F32",) else np.asarray(t.data, dtype=np.float32)

def grow(name, row):
    t = G[name]
    d = np.asarray(t.data)
    return (dequantize(d[row:row + 1], t.tensor_type) if t.tensor_type.name != "F32" else d[row:row + 1]).reshape(-1).astype(np.float32)

def corr(a, b):
    return float(np.corrcoef(a, b)[0, 1])

def mat(mname, gname):
    a = grow(gname, 0)
    r0, r1 = mrow(mname, 0), mrow(mname, 1)
    if len(a) != len(r0):
        print("  %-44s %-34s LENGTHS %d %d" % (mname, gname, len(r0), len(a))); return
    print("  %-44s %-34s %-5s row 0: %.4f, wrong row: %.4f" % (mname, gname, G[gname].tensor_type.name, corr(a, r0), corr(a, r1)))

def vec(mname, gname):
    a = gall(gname).reshape(-1)
    b = mvals(mname, len(a))
    print("  %-44s %-34s %-5s %d values, largest difference %.3g (largest value %.3g)" % (mname, gname, G[gname].tensor_type.name, len(a), float(np.abs(a - b).max()), float(np.abs(b).max())))

lin = ltypes.index("linear_attention")
mla = next(i for i, t in enumerate(ltypes) if t != "linear_attention")
moe = next(i for i, t in enumerate(mtypes) if t != "dense")
den = mtypes.index("dense")
print("layers: linear", lin, "mla", mla, "experts", moe, "dense mlp", den)
for i in sorted(set([lin, mla, moe, den])):
    L, B = "layers.%d." % i, "blk.%d." % i
    print("layer", i, ltypes[i], mtypes[i])
    for m, g in [("hc_attn_fn", "hc_attn_fn.weight"), ("hc_ffn_fn", "hc_ffn_fn.weight")]:
        mat(L + m, B + g)
    for m, g in [("hc_attn_base", "hc_attn_base.weight"), ("hc_attn_scale", "hc_attn_scale.weight"), ("hc_ffn_base", "hc_ffn_base.weight"), ("hc_ffn_scale", "hc_ffn_scale.weight"), ("input_layernorm.weight", "attn_norm.weight"), ("post_attention_layernorm.weight", "ffn_norm.weight")]:
        vec(L + m, B + g)
    A = L + "self_attn."
    if ltypes[i] == "linear_attention":
        for m, g in [("q_proj", "attn_q"), ("k_proj", "attn_k"), ("v_proj", "attn_v"), ("o_proj", "attn_output"), ("f_a_proj", "ssm_f_a"), ("f_b_proj", "ssm_f_b"), ("g_a_proj", "ssm_g_a"), ("g_b_proj", "ssm_g_b"), ("b_proj", "ssm_beta")]:
            mat(A + m, B + g + ".weight")
        for m, g in [("q_conv1d.weight", "ssm_conv1d_q.weight"), ("k_conv1d.weight", "ssm_conv1d_k.weight"), ("v_conv1d.weight", "ssm_conv1d_v.weight"), ("dt_bias", "ssm_dt.bias"), ("o_norm.weight", "ssm_norm.weight"), ("A_log", "ssm_a")]:
            vec(A + m, B + g)
        print("    A_log", mvals(A + "A_log", 4), "ssm_a", gall(B + "ssm_a").reshape(-1)[:4])
    else:
        for m, g in [("q_a_proj", "attn_q_a"), ("q_b_proj", "attn_q_b"), ("kv_a_proj_with_mqa", "attn_kv_a_mqa"), ("o_proj", "attn_output"), ("indexer.wq_b", "indexer.attn_q_b"), ("indexer.wk", "indexer.attn_k"), ("indexer.weights_proj", "indexer.proj"), ("indexer.index_kpool_compress_gate", "indexer_compressor_gate")]:
            mat(A + m, B + g + ".weight")
        for m, g in [("q_a_layernorm.weight", "attn_q_a_norm.weight"), ("kv_a_layernorm.weight", "attn_kv_a_norm.weight"), ("indexer.k_norm.weight", "indexer.k_norm.weight"), ("indexer.k_norm.bias", "indexer.k_norm.bias"), ("indexer.index_kpool_compress_ape", "indexer_compressor_ape.weight")]:
            vec(A + m, B + g)
        # kv_b_proj: MLX rows a head (qk + vd of them), each kv rank long; the GGUF has k_b and v_b apart
        kb, vb = gall(B + "attn_k_b.weight"), gall(B + "attn_v_b.weight")
        print("    k_b", kb.shape, "v_b", vb.shape, "kv_b_proj", M[P + A + "kv_b_proj.weight"][3])
        hd = 3
        per = M[P + A + "kv_b_proj.weight"][3][0] // kb.shape[0]
        qk = per - vb.shape[1]
        r = mrow(A + "kv_b_proj", hd * per + 5)
        rv = mrow(A + "kv_b_proj", hd * per + qk + 5)
        print("    k_b: head %d row 5 as [hd, :, 5]: %.4f; as [hd, 5, :]: %s" % (hd, corr(kb[hd, :, 5], r) if kb.shape[1] == len(r) else -9, "%.4f" % corr(kb[hd, 5, :], r) if kb.shape[2] == len(r) else "n/a"))
        print("    v_b: head %d row qk+5 as [hd, 5, :]: %s; as [hd, :, 5]: %s" % (hd, "%.4f" % corr(vb[hd, 5, :], rv) if vb.shape[2] == len(rv) else "n/a", "%.4f" % corr(vb[hd, :, 5], rv) if vb.shape[1] == len(rv) else "n/a"))
    F = L + "mlp."
    if mtypes[i] == "dense":
        for m, g in [("gate_proj", "ffn_gate"), ("up_proj", "ffn_up"), ("down_proj", "ffn_down")]:
            mat(F + m, B + g + ".weight")
    else:
        for m, g in [("shared_experts.gate_proj", "ffn_gate_shexp"), ("shared_experts.up_proj", "ffn_up_shexp"), ("shared_experts.down_proj", "ffn_down_shexp"), ("gate", "ffn_gate_inp")]:
            mat(F + m, B + g + ".weight")
        vec(F + "gate.e_score_correction_bias", B + "exp_probs_b.bias")
print("top")
mat("embed_tokens", "token_embd.weight")
mat("lm_head", "output.weight")
vec("norm.weight", "output_norm.weight")
