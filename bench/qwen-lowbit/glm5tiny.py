# glm5tiny.py OUT_DIR [SEED]
# A tiny random-weight GLM-5.3-Flash (glm5_next) written under the REAL MLX build's tensor names, types and mixed
# widths (experts gate/up 4 bit, down 5 bit, shared expert 6 bit, dense MLP 4/5 bit, sparse attention's q_a, q_b,
# kv_a and o 4 bit, the rest bf16 or float32), then run through mlx-vlm's glm5_next LanguageModel (its sanitize
# does the renaming, as for the real files): the greedy tokens after a prompt, and the last position's hidden
# state after every layer, for examples/llm/metal's port to be checked against (task #969).
# Run with ~/xo-ai/deps/venv-vlm/bin/python -I.
import json, os, sys
import mlx.core as mx
import mlx.nn as nn
from mlx_vlm.models.glm5_next.config import TextConfig
from mlx_vlm.models.glm5_next.language import LanguageModel

out = sys.argv[1]
seed = int(sys.argv[2]) if len(sys.argv) > 2 else 7
os.makedirs(out, exist_ok=True)
mx.random.seed(seed)

H, HEADS_L, HD_L = 256, 2, 128
N = 8
layer_types = ["linear_attention"] * 3 + ["deepseek_sparse_attention"] + ["linear_attention"] * 3 + ["deepseek_sparse_attention"]
mlp_types = ["dense"] + ["sparse"] * 7
text = {
    "model_type": "glm5_next_text", "hidden_size": H, "num_hidden_layers": N, "vocab_size": 512,
    "intermediate_size": 512, "moe_intermediate_size": 128, "n_routed_experts": 16, "n_shared_experts": 1,
    "num_experts_per_tok": 8, "first_k_dense_replace": 1, "norm_topk_prob": True, "routed_scaling_factor": 2.5,
    "scoring_func": "sigmoid", "topk_method": "noaux_tc", "n_group": 1, "topk_group": 1, "swiglu_limit": 10.0,
    "num_attention_heads": 4, "num_key_value_heads": 4, "q_lora_rank": 128, "kv_lora_rank": 64,
    "qk_head_dim": 64, "qk_nope_head_dim": 64, "qk_rope_head_dim": 0, "v_head_dim": 64, "head_dim": 0,
    "mla_use_nope": True, "attention_bias": False,
    "index_n_heads": 4, "index_head_dim": 64, "index_topk": 16, "index_kpool": 4,
    "index_kpool_always_select_tail": True, "index_kpool_compress": True, "indexer_rope_interleave": True,
    "indexer_types": ["full"] * N, "layer_types": layer_types, "mlp_layer_types": mlp_types,
    "linear_attn_config": {"num_heads": HEADS_L, "head_dim": HD_L, "gate_lower_bound": -5.0, "short_conv_kernel_size": 4,
                           "kda_layers": [i for i, t in enumerate(layer_types) if t == "linear_attention"],
                           "full_attn_layers": [i for i, t in enumerate(layer_types) if t != "linear_attention"]},
    "mhc": True, "hc_mult": 4, "hc_eps": 1e-6, "hc_sinkhorn_iters": 20, "rms_norm_eps": 1e-5,
    "max_position_embeddings": 4096, "tie_word_embeddings": False, "hidden_act": "silu",
    "num_nextn_predict_layers": 0, "eos_token_id": [1], "pad_token_id": 0, "dtype": "bfloat16",
}
cfg = TextConfig.from_dict(text)
t = cfg
PL = HEADS_L * HD_L
W = {}

def rnd(shape, scale):
    return mx.random.normal(shape) * scale

def bf(name, shape, scale):
    W[name] = rnd(shape, scale).astype(mx.bfloat16)

def f32(name, shape, scale, shift=0.0):
    W[name] = (rnd(shape, scale) + shift).astype(mx.float32)

def quant(name, shape, bits):
    w = rnd(shape, shape[1] ** -0.5).astype(mx.float16)
    q, s, b = mx.quantize(w, group_size=64, bits=bits)
    W[name + ".weight"], W[name + ".scales"], W[name + ".biases"] = q, s, b

P = "model.language_model."
bf(P + "embed_tokens.weight", (t.vocab_size, H), 1.0)
bf("lm_head.weight", (t.vocab_size, H), H ** -0.5)
W[P + "norm.weight"] = (1 + rnd((H,), 0.1)).astype(mx.bfloat16)
I, MI, E = t.intermediate_size, t.moe_intermediate_size, t.n_routed_experts
for li in range(N):
    L = P + "layers.%d." % li
    for site in ("attn", "ffn"):
        bf(L + "hc_%s_fn" % site, (24, 4 * H), (4 * H) ** -0.5)
        f32(L + "hc_%s_base" % site, (24,), 0.5)
        f32(L + "hc_%s_scale" % site, (3,), 0.2, 1.0)
    W[L + "input_layernorm.weight"] = (1 + rnd((H,), 0.1)).astype(mx.bfloat16)
    W[L + "post_attention_layernorm.weight"] = (1 + rnd((H,), 0.1)).astype(mx.bfloat16)
    A = L + "self_attn."
    if layer_types[li] == "linear_attention":
        for n in ("q", "k", "v"):
            bf(A + n + "_proj.weight", (PL, H), H ** -0.5)
            bf(A + n + "_conv1d.weight", (PL, 1, 4), 0.5)
        bf(A + "f_a_proj.weight", (HD_L, H), H ** -0.5)
        bf(A + "f_b_proj.weight", (PL, HD_L), HD_L ** -0.5)
        bf(A + "b_proj.weight", (HEADS_L, H), H ** -0.5)
        bf(A + "g_a_proj.weight", (HD_L, H), H ** -0.5)
        bf(A + "g_b_proj.weight", (PL, HD_L), HD_L ** -0.5)
        f32(A + "A_log", (HEADS_L,), 0.5)
        f32(A + "dt_bias", (PL,), 0.5)
        W[A + "o_norm.weight"] = (1 + rnd((HD_L,), 0.1)).astype(mx.bfloat16)
        bf(A + "o_proj.weight", (H, PL), PL ** -0.5)
    else:
        heads, qk, vd, qr, kr = t.num_attention_heads, t.qk_nope_head_dim, t.v_head_dim, t.q_lora_rank, t.kv_lora_rank
        quant(A + "q_a_proj", (qr, H), 4)
        W[A + "q_a_layernorm.weight"] = (1 + rnd((qr,), 0.1)).astype(mx.bfloat16)
        quant(A + "q_b_proj", (heads * qk, qr), 4)
        quant(A + "kv_a_proj_with_mqa", (kr, H), 4)
        W[A + "kv_a_layernorm.weight"] = (1 + rnd((kr,), 0.1)).astype(mx.bfloat16)
        bf(A + "kv_b_proj.weight", (heads * (qk + vd), kr), kr ** -0.5)
        quant(A + "o_proj", (H, heads * vd), 4)
        X = A + "indexer."
        ih, id_ = t.index_n_heads, t.index_head_dim
        bf(X + "wq_b.weight", (ih * id_, qr), qr ** -0.5)
        bf(X + "wk.weight", (id_, H), H ** -0.5)
        bf(X + "weights_proj.weight", (ih, H), H ** -0.5)
        W[X + "k_norm.weight"] = (1 + rnd((id_,), 0.1)).astype(mx.bfloat16)
        bf(X + "k_norm.bias", (id_,), 0.1)
        bf(X + "index_kpool_compress_ape", (t.index_kpool, id_), 0.5)
        bf(X + "index_kpool_compress_gate", (id_, H), H ** -0.5)
    M = L + "mlp."
    if mlp_types[li] == "dense":
        quant(M + "gate_proj", (I, H), 4)
        quant(M + "up_proj", (I, H), 4)
        quant(M + "down_proj", (H, I), 5)
    else:
        bf(M + "gate.weight", (E, H), H ** -0.5 * 4)
        f32(M + "gate.e_score_correction_bias", (E,), 0.1)
        for e in range(E):
            quant(M + "experts.%d.gate_proj" % e, (MI, H), 4)
            quant(M + "experts.%d.up_proj" % e, (MI, H), 4)
            quant(M + "experts.%d.down_proj" % e, (H, MI), 5)
        for n in ("gate_proj", "up_proj", "down_proj"):
            quant(M + "shared_experts." + n, (MI, H) if n != "down_proj" else (H, MI), 6)
mx.eval(W)
mx.save_safetensors(os.path.join(out, "model.safetensors"), W)
qcfg = {"group_size": 64, "bits": 4}
for li in range(N):
    if mlp_types[li] == "dense":
        qcfg["model.layers.%d.mlp.down_proj" % li] = {"group_size": 64, "bits": 5}
    else:
        qcfg["model.layers.%d.mlp.switch_mlp.down_proj" % li] = {"group_size": 64, "bits": 5}
        for n in ("gate_proj", "up_proj", "down_proj"):
            qcfg["model.layers.%d.mlp.shared_experts.%s" % (li, n)] = {"group_size": 64, "bits": 6}
json.dump({"model_type": "glm5_next", "architectures": ["Glm5NextForConditionalGeneration"], "tie_word_embeddings": False,
           "text_config": text, "quantization": qcfg}, open(os.path.join(out, "config.json"), "w"), indent=1)

# the reference: the same file through the reference's own renaming and its modules
weights = dict(mx.load(os.path.join(out, "model.safetensors")))
ren = {}
for k, v in weights.items():
    if k.startswith("model.language_model."):
        k = "language_model.model." + k[len("model.language_model."):]
    elif k.startswith("lm_head."):
        k = "language_model." + k
    ren[k] = v
lm = LanguageModel(cfg)
san = lm.sanitize(ren)
san = {k[len("language_model."):]: v for k, v in san.items()}

def pred(path, module):
    if not hasattr(module, "to_quantized") or (path + ".scales") not in san:
        return False
    w, s = san[path + ".weight"], san[path + ".scales"]
    return {"group_size": 64, "bits": (w.shape[-1] * 32) // (s.shape[-1] * 64)}

nn.quantize(lm, class_predicate=pred)
lm.load_weights(list(san.items()), strict=True)
lm.eval()
widths = {}
for path, module in lm.named_modules():
    if hasattr(module, "bits"):
        widths[module.bits] = widths.get(module.bits, 0) + 1
print("quantised modules by bits:", dict(sorted(widths.items())))

mx.random.seed(seed + 1)
prompt = [int(x) for x in mx.random.randint(2, t.vocab_size, (41,)).tolist()]
# (a third argument: only that many of the prompt's tokens, and the reference in reference-N.json: under
# index_topk positions the sparse attention sees every earlier position, the engine's first stage)
PLEN = int(sys.argv[3]) if len(sys.argv) > 3 else 0
if PLEN:
    prompt = prompt[:PLEN]
REF = "reference-%d.json" % PLEN if PLEN else "reference.json"
GEN = 24 if not PLEN else max(1, 15 - PLEN)

def greedy(batch_first):
    cache = lm.make_cache()
    toks = []
    if batch_first:
        logits = lm(mx.array([prompt]), cache=cache).logits
    else:
        for p in prompt:
            logits = lm(mx.array([[p]]), cache=cache).logits
    nxt = int(mx.argmax(logits[0, -1]).item())
    margins = []
    for _ in range(GEN):
        toks.append(nxt)
        logits = lm(mx.array([[nxt]]), cache=cache).logits
        row = logits[0, -1].astype(mx.float32)
        top2 = mx.sort(row)[-2:]
        margins.append(float((top2[1] - top2[0]).item()))
        nxt = int(mx.argmax(row).item())
    return toks, margins

a, ma = greedy(True)
b, mb = greedy(False)
nocache = int(mx.argmax(lm(mx.array([prompt])).logits[0, -1]).item())
print("prompt as a batch :", a)
print("a token at a time :", b)
print("no cache, first pick:", nocache, "| the two agree:", a == b, "| smallest margin %.4f" % min(ma))

# the last position's hidden state after every layer (one pass, no cache), and the logits
# in the weights' own types (bf16), then with every float weight as float32 (what a float32 port should match
# closely: the bf16 run differs from it by bf16's rounding in every product)
def trace_all():
    h = lm.model.embed_tokens(mx.array([prompt]))
    h = mx.repeat(h[:, :, None], t.hc_mult, axis=2)
    tr = []
    topk = None
    for layer in lm.model.layers:
        h, topk = layer(h, None, None, topk)
        v = h[0, -1].astype(mx.float32)
        tr.append({"stream0_first8": [float(x) for x in v[0, :8].tolist()],
                   "rms_of_streams": [float(x) for x in mx.sqrt((v * v).mean(axis=-1)).tolist()]})
    hf = lm.model.norm(h.mean(axis=2))
    lg = lm.lm_head(hf)[0, -1].astype(mx.float32)
    return {"layers": tr, "final_hidden_first8": [float(x) for x in hf[0, -1].astype(mx.float32)[:8].tolist()],
            "logits_first8": [float(x) for x in lg[:8].tolist()], "argmax": int(mx.argmax(lg).item()),
            "top5": [int(x) for x in mx.argsort(-lg)[:5].tolist()], "top5_logits": [float(x) for x in mx.sort(lg)[::-1][:5].tolist()]}

ref16 = trace_all()
def to32(x):
    return x.astype(mx.float32) if x.dtype in (mx.bfloat16, mx.float16) else x
from mlx.utils import tree_map
lm.update(tree_map(to32, lm.parameters()))
ref32 = trace_all()
c32 = lm.make_cache()
lg = lm(mx.array([prompt]), cache=c32).logits
nxt = int(mx.argmax(lg[0, -1]).item())
out32 = []
for _ in range(GEN):
    out32.append(nxt)
    nxt = int(mx.argmax(lm(mx.array([[nxt]]), cache=c32).logits[0, -1]).item())
print("float32 weights, prompt as a batch:", out32)
print("logits first 4, bf16 vs float32:", [round(x, 4) for x in ref16["logits_first8"][:4]], [round(x, 4) for x in ref32["logits_first8"][:4]])
json.dump({"seed": seed, "prompt": prompt, "out_batch": a, "out_steps": b, "margins": ma, "out_batch_float32": out32,
           "bf16": ref16, "float32": ref32}, open(os.path.join(out, REF), "w"), indent=1)
print("wrote", out, "| tensors", len(W), "| bytes", os.path.getsize(os.path.join(out, "model.safetensors")))
