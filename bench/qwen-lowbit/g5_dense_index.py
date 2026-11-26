# g5_dense_index.py GGUF_DIR MLX_DIR: writes GGUF_DIR/xo-dense.json for a GGUF of GLM-5.3-Flash (llama.cpp's
# tensor names): where each dense tensor that glm5.xo loads lies in the directory's .gguf files, under the name
# the MLX build gives it: {"files": [names], "tensors": {MLX name: [file, absolute byte offset, GGUF type, bytes,
# values]}}. MLX_DIR's config.json gives the layers' kinds. With it (and gguf_index.py's xo-experts.json),
# `metal glm5` with XO_QWEN_GGUF=GGUF_DIR reads every weight from the GGUF (task #971, decisions #411/#412).
# The names' map was checked value by value against the MLX build (a row of every matrix, every vector whole):
# the same rows in the same order, except
#   - self_attn.A_log: the GGUF's ssm_a is -exp(A_log) (glm5.xo takes the log back);
#   - self_attn.kv_b_proj.weight (a head's qk + vd rows of kv rank values): the GGUF has attn_k_b (head, rank,
#     qk: transposed) and attn_v_b (head, vd, rank) apart, here as NAME#k and NAME#v.
# Types: 0 F32, 8 Q8_0 (34 bytes a 32 values), 12 Q4_K (144 a 256), 13 Q5_K (176), 14 Q6_K (210 a 256).
import glob, json, os, struct, sys
gdir, mdir = sys.argv[1], sys.argv[2]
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
PER = {0: (1, 4), 8: (32, 34), 12: (256, 144), 13: (256, 176), 14: (256, 210)}
files = sorted(os.path.basename(p) for p in glob.glob(os.path.join(gdir, "*.gguf")))
G = {}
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
        n = 1
        for d in dims:
            n *= d
        G[tn] = (fi, base + off, ty, n)
cfg = json.load(open(os.path.join(mdir, "config.json")))
cfg = cfg.get("text_config", cfg)
ltypes, mtypes = cfg["layer_types"], cfg["mlp_layer_types"]
out = {}
def put(mname, gname):
    if gname not in G:
        raise SystemExit("the GGUF has no tensor " + gname)
    fi, off, ty, n = G[gname]
    if ty not in PER:
        raise SystemExit("%s: GGUF type %d is not one glm5.xo's dense kernels decode" % (gname, ty))
    per, bs = PER[ty]
    if n % per != 0:
        raise SystemExit("%s: %d values are not whole blocks" % (gname, n))
    out[mname] = [fi, off, ty, n // per * bs, n]
P = "model.language_model."
# (the next-token-prediction block, when the GGUF has it: one more layer, sparse attention with experts, no hyper
# connection, and its eh_proj and three norms; glm5.xo's XO_G5_MTP=1 reads them)
NL = cfg["num_hidden_layers"]
nextn = 1 if "blk.%d.nextn.eh_proj.weight" % NL in G else 0
for i in range(NL + nextn):
    L, B = P + "layers.%d." % i, "blk.%d." % i
    hc = [("hc_attn_fn", "hc_attn_fn.weight"), ("hc_attn_base", "hc_attn_base.weight"), ("hc_attn_scale", "hc_attn_scale.weight"), ("hc_ffn_fn", "hc_ffn_fn.weight"), ("hc_ffn_base", "hc_ffn_base.weight"), ("hc_ffn_scale", "hc_ffn_scale.weight")] if i < NL else []
    for m, g in hc + [("input_layernorm.weight", "attn_norm.weight"), ("post_attention_layernorm.weight", "ffn_norm.weight")]:
        put(L + m, B + g)
    if i >= NL:
        for m, g in [("eh_proj.weight", "nextn.eh_proj.weight"), ("enorm.weight", "nextn.enorm.weight"), ("hnorm.weight", "nextn.hnorm.weight"), ("shared_head.norm.weight", "nextn.shared_head_norm.weight")]:
            put(L + m, B + g)
    A = L + "self_attn."
    if i < NL and ltypes[i] == "linear_attention":
        for m, g in [("q_proj", "attn_q"), ("k_proj", "attn_k"), ("v_proj", "attn_v"), ("o_proj", "attn_output"), ("f_a_proj", "ssm_f_a"), ("f_b_proj", "ssm_f_b"), ("g_a_proj", "ssm_g_a"), ("g_b_proj", "ssm_g_b"), ("b_proj", "ssm_beta"), ("q_conv1d", "ssm_conv1d_q"), ("k_conv1d", "ssm_conv1d_k"), ("v_conv1d", "ssm_conv1d_v"), ("o_norm", "ssm_norm")]:
            put(A + m + ".weight", B + g + ".weight")
        put(A + "dt_bias", B + "ssm_dt.bias")
        put(A + "A_log", B + "ssm_a")
    else:
        for m, g in [("q_a_proj", "attn_q_a"), ("q_b_proj", "attn_q_b"), ("kv_a_proj_with_mqa", "attn_kv_a_mqa"), ("o_proj", "attn_output"), ("q_a_layernorm", "attn_q_a_norm"), ("kv_a_layernorm", "attn_kv_a_norm"), ("indexer.wq_b", "indexer.attn_q_b"), ("indexer.wk", "indexer.attn_k"), ("indexer.weights_proj", "indexer.proj"), ("indexer.k_norm", "indexer.k_norm")]:
            put(A + m + ".weight", B + g + ".weight")
        put(A + "indexer.k_norm.bias", B + "indexer.k_norm.bias")
        put(A + "indexer.index_kpool_compress_ape", B + "indexer_compressor_ape.weight")
        put(A + "indexer.index_kpool_compress_gate", B + "indexer_compressor_gate.weight")
        put(A + "kv_b_proj.weight#k", B + "attn_k_b.weight")
        put(A + "kv_b_proj.weight#v", B + "attn_v_b.weight")
    F = L + "mlp."
    if i < NL and mtypes[i] == "dense":
        for m, g in [("gate_proj", "ffn_gate"), ("up_proj", "ffn_up"), ("down_proj", "ffn_down")]:
            put(F + m + ".weight", B + g + ".weight")
    else:
        for m, g in [("shared_experts.gate_proj", "ffn_gate_shexp"), ("shared_experts.up_proj", "ffn_up_shexp"), ("shared_experts.down_proj", "ffn_down_shexp"), ("gate", "ffn_gate_inp")]:
            put(F + m + ".weight", B + g + ".weight")
        put(F + "gate.e_score_correction_bias", B + "exp_probs_b.bias")
put(P + "embed_tokens.weight", "token_embd.weight")
put(P + "norm.weight", "output_norm.weight")
put("lm_head.weight", "output.weight")
json.dump({"files": files, "tensors": out}, open(os.path.join(gdir, "xo-dense.json"), "w"))
by = {}
for v in out.values():
    by[v[2]] = by.get(v[2], 0) + v[3]
print(len(out), "tensors,", len(files), "files; bytes by type:", {k: v for k, v in sorted(by.items())}, "total MB", sum(by.values()) // 1048576)
