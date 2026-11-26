# dstiny.py OUT_DIR [SEED] [PLEN]
# A tiny random-weight DeepSeek-V4.1-Flash written under the tensor names, types and packings of the real MLX
# build (mlx-community/DeepSeek-V4.1-Flash-1017-oQ2e-mtp: experts stacked a layer and 2 bit, attention, shared
# experts, indexer and compressor 8 bit, engram tables 4 bit in groups of 32, engram wkv mxfp8, the rest bf16 or
# float32), then run through mlx-vlm's deepseek_v41 LanguageModel: the greedy tokens after a prompt and the mean
# of the four copies at the last position before every layer, for examples/llm/metal's port to be checked
# against. The MTP layers and the vision tower are left out.
# Run with a Python that has mlx-vlm (python -I).
import json, os, sys
import mlx.core as mx
import mlx.nn as nn
from mlx_vlm.models.deepseek_v41.config import ModelConfig
from mlx_vlm.models.deepseek_v41.language import LanguageModel
from mlx_vlm.models.deepseek_v41.engram import EngramLayout, NgramHashState, QuantizedEngramEmbedding

out = sys.argv[1]
seed = int(sys.argv[2]) if len(sys.argv) > 2 else 7
PLEN = int(sys.argv[3]) if len(sys.argv) > 3 else 0
os.makedirs(out, exist_ok=True)
mx.random.seed(seed)

H, N, V = 256, 8, 512
HEADS, HD, ROPE = 4, 64, 16
QR, OR, OG = 64, 64, 2
E, MI, TOPK = 16, 128, 6
IH, ID = 4, 32
EH, ED = 2, 64
CV = 300
text = {
    "model_type": "deepseek_v41_text", "vocab_size": V, "hidden_size": H, "moe_intermediate_size": MI,
    "num_hidden_layers": N, "num_attention_heads": HEADS, "num_key_value_heads": 1, "head_dim": HD,
    "qk_rope_head_dim": ROPE, "q_lora_rank": QR, "o_lora_rank": OR, "o_groups": OG, "hidden_act": "silu",
    "swiglu_limit": 10.0, "rms_norm_eps": 1e-20, "attention_bias": False, "max_position_embeddings": 4096,
    "rope_theta": 10000,
    "rope_scaling": {"rope_type": "yarn", "factor": 16, "beta_fast": 32, "beta_slow": 1, "original_max_position_embeddings": 32},
    "n_routed_experts": E, "n_shared_experts": 1, "num_experts_per_tok": TOPK, "scoring_func": "sqrtsoftplus",
    "topk_method": "noaux_tc", "norm_topk_prob": True, "routed_scaling_factor": 1.5, "sliding_window": 8,
    "compress_ratios": [0, 0, 2, 2, 2, 1, 1, 1], "compress_rope_theta": 160000,
    "kv_source_layer_ids": [2, 5], "index_source_layer_ids": [2, 4, 5, 7],
    "index_n_heads": IH, "index_head_dim": ID, "index_topk": 4,
    "candidate_source_layer_id": 5, "candidate_topk_blocks": 2, "candidate_block_size": 2,
    "hc_mult": 4, "hc_sinkhorn_iters": 20, "hc_eps": 1e-6,
    "engram_layer_ids": [1, 4], "engram_num_embeddings": [1, 1], "engram_max_ngram_size": 4,
    "engram_vocab_size": 1000, "engram_n_heads": EH, "engram_head_dim": ED, "engram_pad_token_id": 2,
    "engram_compressed_vocab_size": CV, "num_nextn_predict_layers": 0, "tie_word_embeddings": False,
}
top = {"model_type": "deepseek_v41", "architectures": ["DeepseekV41ForCausalLM"], "dtype": "bfloat16",
       "bos_token_id": 0, "eos_token_id": 1, "pad_token_id": 2, "image_token_id": V - 1}
lay0 = EngramLayout.from_config(ModelConfig.from_dict({"text_config": text, **top}))
text["engram_num_embeddings"] = [sum(p for ng in layer for p in ng) for layer in lay0.primes]
cfg = ModelConfig.from_dict({"text_config": text, **top})
t = cfg
W = {}
QM = {}

def rnd(shape, scale):
    return mx.random.normal(shape) * scale

def bf(name, shape, scale, shift=0.0):
    W[name] = (rnd(shape, scale) + shift).astype(mx.bfloat16)

def f32(name, shape, scale, shift=0.0):
    W[name] = (rnd(shape, scale) + shift).astype(mx.float32)

def quant(name, shape, bits, gs=64, mode="affine", gain=1.0):
    # shape [out, in] or [experts, out, in]
    def one(sh):
        w = rnd(sh, sh[1] ** -0.5 * gain).astype(mx.bfloat16)
        return mx.quantize(w, group_size=gs, bits=bits, mode=mode)
    parts = [one(shape[-2:]) for _ in range(shape[0])] if len(shape) == 3 else None
    vals = [mx.stack(p) for p in zip(*parts)] if parts else list(one(shape))
    W[name + ".weight"], W[name + ".scales"] = vals[0], vals[1]
    if len(vals) > 2:
        W[name + ".biases"] = vals[2]
    QM[name] = {"bits": bits, "group_size": gs, "mode": mode}

P = "language_model."
bf(P + "embed.weight", (V, H), 1.0)
bf(P + "head.weight", (V, H), H ** -0.5)
bf(P + "norm.weight", (H,), 0.1, 1.0)
ratios, kvsrc, ixsrc = t.compress_ratios, t.kv_source_layer_ids, t.index_source_layer_ids
for li in range(N):
    L = P + "layers.%d." % li
    for site in ("attn", "ffn"):
        f32(L + "hc_%s_fn" % site, (24, 4 * H), (4 * H) ** -0.5)
        f32(L + "hc_%s_base" % site, (24,), 0.5)
        f32(L + "hc_%s_scale" % site, (3,), 0.2, 1.0)
    bf(L + "attn_norm.weight", (H,), 0.1, 1.0)
    bf(L + "ffn_norm.weight", (H,), 0.1, 1.0)
    A = L + "attn."
    f32(A + "attn_sink", (HEADS,), 0.5)
    quant(A + "wq_a", (QR, H), 8)
    bf(A + "q_norm.weight", (QR,), 0.1, 1.0)
    quant(A + "wq_b", (HEADS * HD, QR), 8, gain=3.0)
    quant(A + "wkv", (HD, H), 8)
    bf(A + "kv_norm.weight", (HD,), 0.1, 1.0)
    bf(A + "wo_a.weight", (OG * OR, HEADS * HD // OG), (HEADS * HD // OG) ** -0.5)
    quant(A + "wo_b", (H, OG * OR), 8)
    if li in kvsrc:
        C = A + "compressor."
        quant(C + "wkv", (HD, H), 8)
        if ratios[li] > 1:
            quant(C + "wgate", (HD, H), 8)
        bf(C + "norm.weight", (HD,), 0.1, 1.0)
    if li in ixsrc:
        X = A + "indexer."
        quant(X + "wq_b", (IH * ID, QR), 8)
        quant(X + "weights_proj", (IH, H), 8)
        if li in kvsrc:
            quant(X + "wk", (ID, HD), 8)
            bf(X + "k_norm.weight", (ID,), 0.1, 1.0)
    F = L + "ffn."
    bf(F + "gate.weight", (E, H), H ** -0.5 * 4)
    f32(F + "gate.bias", (E,), 0.1)
    f32(F + "gate.bias_vl", (E,), 0.1)
    quant(F + "experts.w1", (E, MI, H), 2)
    quant(F + "experts.w3", (E, MI, H), 2)
    quant(F + "experts.w2", (E, H, MI), 2)
    quant(F + "shared_experts.w1", (MI, H), 8)
    quant(F + "shared_experts.w3", (MI, H), 8)
    quant(F + "shared_experts.w2", (H, MI), 8)
    if li in t.engram_layer_ids:
        G = L + "engram."
        rows = text["engram_num_embeddings"][t.engram_layer_ids.index(li)]
        q, s, b = mx.quantize(rnd((rows, ED), 1.0).astype(mx.bfloat16), group_size=32, bits=4)
        W[G + "embed.weight"], W[G + "embed.scales"], W[G + "embed.biases"] = q, s, b
        cols = (t.engram_max_ngram_size - 1) * EH
        quant(G + "wkv", (H * 5, cols * ED), 8, gs=32, mode="mxfp8")
        bf(G + "q_weight", (4, H), 0.2, 1.0)
        bf(G + "k_weight", (4, H), 0.2, 1.0)
mx.eval(W)
mx.save_safetensors(os.path.join(out, "model.safetensors"), W)
json.dump({**top, "text_config": text, "omlx_deepseek_v41": {"version": 1, "quantized_modules": QM}},
          open(os.path.join(out, "config.json"), "w"), indent=1)
token_map = [i % CV for i in range(V)]
json.dump(token_map, open(os.path.join(out, "engram_token_map.json"), "w"))

# the reference: the same file through the reference's modules (the renaming the real build's loader does)
REN = {"w1": "gate_proj", "w2": "down_proj", "w3": "up_proj"}

def build(as_f32):
    src = dict(mx.load(os.path.join(out, "model.safetensors")))
    san = {}
    for k, v in src.items():
        k = k[len(P):]
        if k.startswith("embed."):
            k = "embed_tokens." + k[len("embed."):]
        for a, b in REN.items():
            k = k.replace(".ffn.experts.%s." % a, ".ffn.switch_mlp.%s." % b)
            k = k.replace(".ffn.shared_experts.%s." % a, ".ffn.shared_experts.%s." % b)
        if k.endswith("attn.wo_a.weight"):
            v = v.reshape(OG, OR, -1)
        if k.endswith("ffn.gate.weight") or k == "head.weight":
            v = v.astype(mx.float32)
        if as_f32 and v.dtype == mx.bfloat16:
            v = v.astype(mx.float32)
        san[k] = v
    lm = LanguageModel(cfg)
    lm.engram_hash = NgramHashState(cfg, lm.layout, token_map=token_map)

    def pred(path, module):
        if path.endswith("engram.embed") or not hasattr(module, "to_quantized") or (path + ".scales") not in san:
            return False
        w, s = san[path + ".weight"], san[path + ".scales"]
        if s.dtype == mx.uint8:
            return {"group_size": 32, "bits": 8, "mode": "mxfp8"}
        return {"group_size": 64, "bits": (w.shape[-1] * 32) // (s.shape[-1] * 64)}

    nn.quantize(lm, class_predicate=pred)
    for li in t.engram_layer_ids:
        rows = text["engram_num_embeddings"][t.engram_layer_ids.index(li)]
        lm.layers[li].engram.embed = QuantizedEngramEmbedding(
            rows, ED, 32, 4, scale_dtype=san["layers.%d.engram.embed.scales" % li].dtype)
    lm.load_weights(list(san.items()), strict=True)
    lm.eval()
    return lm

lm = build(False)
widths = {}
for path, module in lm.named_modules():
    if hasattr(module, "bits"):
        key = "%s%d" % (getattr(module, "mode", "affine")[:3], module.bits)
        widths[key] = widths.get(key, 0) + 1
print("quantised modules:", dict(sorted(widths.items())))
hs = lm.engram_hash
json.dump({"layer_ids": list(t.engram_layer_ids), "pad_id": int(hs.pad_id),
           "multipliers": [[str(int(x)) for x in row] for row in hs._multipliers.tolist()],
           "primes": [[[int(p) for p in ng] for ng in layer] for layer in lm.layout.primes],
           "offsets": [[int(x) for x in row] for row in hs._offsets.tolist()]},
          open(os.path.join(out, "engram_hash.json"), "w"), indent=1)

mx.random.seed(seed + 1)
prompt = [int(x) for x in mx.random.randint(3, V - 1, (41,)).tolist()]
if PLEN:
    prompt = prompt[:PLEN]
REF = "reference-%d.json" % PLEN if PLEN else "reference.json"
GEN = 24

def greedy(lm, batch_first):
    cache = lm.make_cache()
    toks, margins = [], []
    if batch_first:
        logits = lm(mx.array([prompt]), cache=cache).logits
    else:
        for p in prompt:
            logits = lm(mx.array([[p]]), cache=cache).logits
    for _ in range(GEN):
        row = logits[0, -1].astype(mx.float32)
        top2 = mx.sort(row)[-2:]
        margins.append(float((top2[1] - top2[0]).item()))
        nxt = int(mx.argmax(row).item())
        toks.append(nxt)
        logits = lm(mx.array([[nxt]]), cache=cache).logits
    return toks, margins

def trace(lm):
    # a token at a time (the port's first path), capturing the mean of the copies before every layer at the
    # prompt's last position, and that position's logits
    cache = lm.make_cache()
    for p in prompt[:-1]:
        lm(mx.array([[p]]), cache=cache)
    o = lm(mx.array([[prompt[-1]]]), cache=cache, capture_layer_ids=list(range(N)))
    hid = [h[0, -1].astype(mx.float32) for h in o.hidden_states]
    row = o.logits[0, -1].astype(mx.float32)
    order = mx.argsort(-row)[:5]
    return {"hidden_head": [[float(x) for x in h[:8].tolist()] for h in hid],
            "hidden_norm": [float(mx.sqrt(mx.sum(h * h)).item()) for h in hid],
            "top5": [int(x) for x in order.tolist()], "top5_logits": [float(x) for x in row[order].tolist()]}

if os.environ.get("DS_NOFQ"):
    # the activations' fake quantisation off (a diagnostic: its rounding turns a last-bit difference into a step)
    import mlx_vlm.models.deepseek_v41.fakequant as fq
    fq.DISABLE = True
    REF = "nofq-" + REF
if os.environ.get("DS_DIAG"):
    # where do the reference's two paths part: the whole prompt in one call against a token at a time
    full = list(prompt)
    for name, as_f32 in (("bf16", False), ("f32", True)):
        m = lm if not as_f32 else build(True)
        for L in (1, 2, 3, 4, 5, 8, 9, 10, 12, 16, 20, 41):
            ids = full[:L]
            c1 = m.make_cache()
            o1 = m(mx.array([ids]), cache=c1, capture_layer_ids=list(range(N)))
            c2 = m.make_cache()
            for p in ids[:-1]:
                m(mx.array([[p]]), cache=c2)
            o2 = m(mx.array([[ids[-1]]]), cache=c2, capture_layer_ids=list(range(N)))
            rel = []
            for a, b in zip(o1.hidden_states, o2.hidden_states):
                a, b = a[0, -1].astype(mx.float32), b[0, -1].astype(mx.float32)
                rel.append(float((mx.sqrt(mx.sum((a - b) ** 2)) / (mx.sqrt(mx.sum(a * a)) + 1e-30)).item()))
            la, lb = o1.logits[0, -1].astype(mx.float32), o2.logits[0, -1].astype(mx.float32)
            rel.append(float((mx.sqrt(mx.sum((la - lb) ** 2)) / mx.sqrt(mx.sum(la * la))).item()))
            print(name, "L=%2d" % L, "rel diff before layers 0..7 and of the logits:", " ".join("%.1e" % r for r in rel))
    sys.exit(0)

res = {"prompt": prompt}
for name, as_f32 in (("bf16", False), ("f32", True)):
    m = lm if not as_f32 else build(True)
    a, ma = greedy(m, True)
    b, mb = greedy(m, False)
    print(name, "prompt as a batch :", a)
    print(name, "a token at a time :", b, "| agree:", a == b, "| smallest margin %.4f" % min(mb))
    res[name] = {"tokens_batch": a, "tokens": b, "margins": mb, **trace(m)}
print("bf16 and f32 agree on", sum(1 for x, y in zip(res["bf16"]["tokens"], res["f32"]["tokens"]) if x == y), "of", GEN)
json.dump(res, open(os.path.join(out, REF), "w"), indent=1)
print("wrote", os.path.join(out, REF), "| tensors", len(W), "| file MB %.1f" % (os.path.getsize(os.path.join(out, "model.safetensors")) / 1e6))
