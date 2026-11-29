// The DSpark draft of Inkling 2 Mini on the GPU (spec.xo, task #1049): the kernels of its three layers, its Markov
// head and the pieces a verify pass needs. float32 activations, bfloat16 weights.
//
// The algorithm is vllm-project/vllm's (Apache License 2.0, https://www.apache.org/licenses/LICENSE-2.0;
// pinned at abb8194dc35e4d72e0b81a41ed7d786a96b97e7c): vllm/models/inkling2/nvidia/dspark.py (the draft layers,
// the mix of the four tapped hiddens, the Markov head) and vllm/models/inkling2/nvidia/ops/dspark.py, checked
// against mlx-vlm 0.8.1's speculative/drafters/inkling2_dspark (MIT). Each kernel names the part it ports.
// These kernels are written for this engine, not copied: no source text of either project is in this file.

#define SPW 256u
#define SPG 8u

static inline float spbf(ushort v) { return as_type<float>(uint(v) << 16); }
static inline ushort spbfr(float f) { uint b = as_type<uint>(f); b += 0x7FFFu + ((b >> 16) & 1u); return ushort(b >> 16); }
static inline float4 spbf4(const device ushort *p) { return float4(spbf(p[0]), spbf(p[1]), spbf(p[2]), spbf(p[3])); }

// out[ooff + q * os + row] = (bf16 row of w from column woff, K long) . x[xoff + q * xs ..] (+ a bf16 bias[row]
// when p[8] is set) for q under P (at most 16). A SIMD group a row, the row read once for every position.
// Grid: 32 by the rows. p: K, P, ldw, woff, xoff, xs, ooff, os, hasbias
kernel void splin(device const ushort *w [[buffer(0)]], device const float *x [[buffer(1)]],
                  device float *out [[buffer(2)]], device const ushort *bias [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], P = p[1];
  const device ushort *r = w + ulong(t.y) * p[2] + p[3];
  float a[16];
  for (uint q = 0; q < P; q++) a[q] = 0;
  for (uint i = t.x * 4; i < K; i += 128) {
    float4 v = spbf4(r + i);
    for (uint q = 0; q < P; q++) a[q] += dot(v, ld4(x + p[4] + q * p[5] + i));
  }
  for (uint q = 0; q < P; q++) {
    float s = simd_sum(a[q]);
    if (t.x == 0) out[p[6] + q * p[7] + t.y] = s + (p[8] != 0 ? spbf(bias[t.y]) : 0.0f);
  }
}

// The mix of the four tapped hiddens and the draft layer's dflare norm (vllm dspark.py, the context mix; mlx-vlm
// Model.mix): out = rmsnorm(sum over the taps j of softmax(fuse[frow])_j * tap_j) * weight, in float32. Tap j's
// row b is at taps[j * ts + (xrow0 + b) * H]. A threadgroup a row. Grid: SPW by the rows.
// p: H, eps, frow, ts, xrow0, ooff
kernel void spmix(device const float *taps [[buffer(0)]], device const ushort *fuse [[buffer(1)]],
                  device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                  uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                  uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[SPG];
  uint H = p[0];
  float f0 = spbf(fuse[p[2] * 4]), f1 = spbf(fuse[p[2] * 4 + 1]), f2 = spbf(fuse[p[2] * 4 + 2]), f3 = spbf(fuse[p[2] * 4 + 3]);
  float mx = max(max(f0, f1), max(f2, f3));
  float e0 = exp(f0 - mx), e1 = exp(f1 - mx), e2 = exp(f2 - mx), e3 = exp(f3 - mx);
  float z = e0 + e1 + e2 + e3;
  float a0 = e0 / z, a1 = e1 / z, a2 = e2 / z, a3 = e3 / z;
  ulong base = ulong(p[4] + t.y) * H;
  float ss = 0;
  for (uint i = tid; i < H; i += SPW) {
    float v = a0 * taps[base + i] + a1 * taps[p[3] + base + i] + a2 * taps[2 * p[3] + base + i] + a3 * taps[3 * p[3] + base + i];
    ss += v * v;
  }
  ss = simd_sum(ss);
  if (li == 0) part[sg] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < SPG; g++) tot += part[g];
  float r = rsqrt(tot / float(H) + as_type<float>(p[1]));
  for (uint i = tid; i < H; i += SPW) {
    float v = a0 * taps[base + i] + a1 * taps[p[3] + base + i] + a2 * taps[2 * p[3] + base + i] + a3 * taps[3 * p[3] + base + i];
    out[p[5] + t.y * H + i] = v * r * spbf(w[i]);
  }
}

// A head's rows normalised (a bf16 weight over head_dim, when p[3]) and rotated (p[4]): vllm dspark.py's q_norm,
// k_norm and k_norm_ctx with the half-split rotary embedding (mlx nn.RoPE traditional=False: the pair (i,
// i + hd / 2), frequency base^(-2i / hd)), position pos0 + row. A threadgroup of 128 a (row, head).
// Grid: 128 by rows * heads. p: heads, hd, eps, hasnorm, hasrope, pos0, xoff, xs, ooff, os, base
kernel void spqkn(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                  uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[4];
  threadgroup float nv[128];
  uint heads = p[0], hd = p[1];
  uint row = t.y / heads, head = t.y % heads;
  float v = tid < hd ? x[p[6] + row * p[7] + head * hd + tid] : 0.0f;
  if (p[3] != 0) {
    float ss = simd_sum(v * v);
    if (li == 0) part[sg] = ss;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float tot = part[0] + part[1] + part[2] + part[3];
    v = v * rsqrt(tot / float(hd) + as_type<float>(p[2])) * (tid < hd ? spbf(w[tid]) : 0.0f);
  }
  nv[tid] = v;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  uint o = p[8] + row * p[9] + head * hd;
  if (p[4] == 0) {
    if (tid < hd) out[o + tid] = nv[tid];
    return;
  }
  uint half_hd = hd / 2;
  if (tid < half_hd) {
    float fr = pow(as_type<float>(p[10]), -2.0f * float(tid) / float(hd));
    float ang = float(p[5] + row) * fr;
    float c = cos(ang), s = sin(ang);
    out[o + tid] = nv[tid] * c - nv[tid + half_hd] * s;
    out[o + tid + half_hd] = nv[tid + half_hd] * c + nv[tid] * s;
  }
}

// The block's attention (vllm dspark.py's DSparkAttention; mlx-vlm DraftAttention): every query row sees the
// held context keys from lo up (the window before the block, or all) and the whole block, both ways (no mask).
// Context keys in kc and vc (position a kvw), the block's in bk and bv (row a kvw); the queries q (row a
// heads * hd), the result in out the same way. A threadgroup a (row, head); each of the 8 SIMD groups takes
// keys in turn with its own running softmax (a lane 4 of the 128 values), joined at the end.
// Grid: SPW by rows * heads. p: nctx, lo, kvw, heads, kvh, nblk, scale
kernel void spattn(device const float *q [[buffer(0)]], device const float *kc [[buffer(1)]],
                   device const float *vc [[buffer(2)]], device const float *bk [[buffer(3)]],
                   device const float *bv [[buffer(4)]], device float *out [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[SPG], pl[SPG];
  threadgroup float pa[SPG * 128];
  uint nctx = p[0], lo = p[1], kvw = p[2], heads = p[3], kvh = p[4], nblk = p[5];
  float scale = as_type<float>(p[6]);
  uint row = t.y / heads, head = t.y % heads;
  uint kh = head / (heads / kvh);
  float4 qv = ld4(q + row * heads * 128 + head * 128 + li * 4);
  uint nctxk = nctx - lo;
  uint total = nctxk + nblk;
  float m = -INFINITY, l = 0;
  float4 acc = float4(0);
  for (uint u = sg; u < total; u += SPG) {
    const device float *kp, *vp;
    if (u < nctxk) {
      kp = kc + ulong(lo + u) * kvw + kh * 128;
      vp = vc + ulong(lo + u) * kvw + kh * 128;
    } else {
      kp = bk + (u - nctxk) * kvw + kh * 128;
      vp = bv + (u - nctxk) * kvw + kh * 128;
    }
    float s = simd_sum(dot(qv, ld4(kp + li * 4))) * scale;
    float mn = max(m, s);
    float corr = exp(m - mn), e = exp(s - mn);
    l = l * corr + e;
    acc = acc * corr + e * ld4(vp + li * 4);
    m = mn;
  }
  if (li == 0) { pm[sg] = m; pl[sg] = l; }
  pa[sg * 128 + li * 4] = acc.x; pa[sg * 128 + li * 4 + 1] = acc.y;
  pa[sg * 128 + li * 4 + 2] = acc.z; pa[sg * 128 + li * 4 + 3] = acc.w;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid < 128) {
    float M = pm[0];
    for (uint g = 1; g < SPG; g++) M = max(M, pm[g]);
    float L = 0, A = 0;
    for (uint g = 0; g < SPG; g++) {
      float c = pm[g] == -INFINITY ? 0.0f : exp(pm[g] - M);
      L += pl[g] * c;
      A += pa[g * 128 + tid] * c;
    }
    out[row * heads * 128 + head * 128 + tid] = A / L;
  }
}

// Two-pass split-K GQA + multi-row shared-KV draft attention (task #1054):
// One threadgroup per (kv_head, split); all 8 SIMD groups cooperatively stage 4 KV positions into threadgroup memory,
// then each SIMD group sg (owning row sg, up to 8 rows) updates all gqa = heads / kvh (<= 4) query heads from those
// shared KV loads (24x less KV DRAM bandwidth on Inkling's 8 rows x 3 GQA heads).
// Grid: 256 by kvh * splits, threadgroup 256. p: nctx, lo, kvw, heads, kvh, nblk, scale_bits, splits
kernel void spattnp1(device const float *q [[buffer(0)]], device const float *kc [[buffer(1)]],
                     device const float *vc [[buffer(2)]], device const float *bk [[buffer(3)]],
                     device const float *bv [[buffer(4)]], device float *ao_p [[buffer(5)]],
                     device float *ml_p [[buffer(6)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float sk[4 * 128];
  threadgroup float sv[4 * 128];
  uint nctx = p[0], lo = p[1], kvw = p[2], heads = p[3], kvh = p[4], nblk = p[5];
  float scale = as_type<float>(p[6]);
  uint splits = p[7];
  uint gqa = heads / kvh;
  uint kh = gt.y / splits;
  uint sp = gt.y % splits;
  uint nctxk = nctx - lo;
  uint total = nctxk + nblk;
  uint chunk = (total + splits - 1u) / splits;
  uint u0 = sp * chunk;
  uint u1 = min(total, u0 + chunk);
  uint row = sg;
  float4 qv[4];
  float4 acc[4];
  float m[4];
  float l[4];
  if (row < nblk) {
    for (uint g = 0; g < gqa; g++) {
      qv[g] = ld4(q + (row * heads + kh * gqa + g) * 128u + li * 4u);
      acc[g] = float4(0.0f);
      m[g] = -INFINITY;
      l[g] = 0.0f;
    }
  }
  uint kt = tid >> 6;
  uint kd = (tid & 63u) << 1;
  for (uint ub = u0; ub < u1; ub += 4u) {
    uint cnt = min(4u, u1 - ub);
    if (kt < cnt) {
      uint u = ub + kt;
      const device float *kp, *vp;
      if (u < nctxk) {
        kp = kc + ulong(lo + u) * kvw + kh * 128u;
        vp = vc + ulong(lo + u) * kvw + kh * 128u;
      } else {
        kp = bk + (u - nctxk) * kvw + kh * 128u;
        vp = bv + (u - nctxk) * kvw + kh * 128u;
      }
      sk[kt * 128u + kd] = kp[kd];
      sk[kt * 128u + kd + 1u] = kp[kd + 1u];
      sv[kt * 128u + kd] = vp[kd];
      sv[kt * 128u + kd + 1u] = vp[kd + 1u];
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    if (row < nblk) {
      for (uint t = 0; t < cnt; t++) {
        uint off = t * 128u + li * 4u;
        float4 kv = float4(sk[off], sk[off + 1u], sk[off + 2u], sk[off + 3u]);
        float4 vv = float4(sv[off], sv[off + 1u], sv[off + 2u], sv[off + 3u]);
        for (uint g = 0; g < gqa; g++) {
          float s = simd_sum(dot(qv[g], kv)) * scale;
          float mn = max(m[g], s);
          float corr = exp(m[g] - mn);
          float e = exp(s - mn);
          l[g] = l[g] * corr + e;
          acc[g] = acc[g] * corr + e * vv;
          m[g] = mn;
        }
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  if (row < nblk) {
    for (uint g = 0; g < gqa; g++) {
      uint h_idx = kh * gqa + g;
      uint slot = (row * heads + h_idx) * splits + sp;
      device float *op = ao_p + ulong(slot) * 128u + li * 4u;
      op[0] = acc[g].x;
      op[1] = acc[g].y;
      op[2] = acc[g].z;
      op[3] = acc[g].w;
      if (li == 0) {
        ml_p[slot * 2u] = m[g];
        ml_p[slot * 2u + 1u] = l[g];
      }
    }
  }
}

// Pass 2 of split-K draft attention: merge splits partial (acc, m, l) per (row, head).
// Grid: 128 by nblk * heads, threadgroup 128. p: splits
kernel void spattnp2(device const float *ao_p [[buffer(0)]], device const float *ml_p [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]]) {
  uint splits = p[0];
  uint rh = gt.y;
  uint base = rh * splits;
  float M = -INFINITY;
  for (uint s = 0; s < splits; s++) {
    M = max(M, ml_p[(base + s) * 2u]);
  }
  float L = 0.0f;
  float A = 0.0f;
  for (uint s = 0; s < splits; s++) {
    float ms = ml_p[(base + s) * 2u];
    if (ms > -INFINITY) {
      float c = exp(ms - M);
      L += ml_p[(base + s) * 2u + 1u] * c;
      A += ao_p[ulong(base + s) * 128u + tid] * c;
    }
  }
  out[ulong(rh) * 128u + tid] = L > 0.0f ? (A / L) : 0.0f;
}

// out = rmsnorm(a + b) * w and the sum: the draft layer's fused add and norm, in float32 (vllm's fused add
// RMSNorm: the sum is what the next residual holds). b is absent when p[2] is 0 (the first layer). A threadgroup
// a row. Grid: SPW by the rows. p: H, eps, hasb
kernel void spaddrms(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                     device const ushort *w [[buffer(2)]], device float *sum [[buffer(3)]],
                     device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[SPG];
  uint H = p[0];
  float ss = 0;
  for (uint i = tid; i < H; i += SPW) {
    float v = a[t.y * H + i] + (p[2] != 0 ? b[t.y * H + i] : 0.0f);
    ss += v * v;
  }
  ss = simd_sum(ss);
  if (li == 0) part[sg] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < SPG; g++) tot += part[g];
  float r = rsqrt(tot / float(H) + as_type<float>(p[1]));
  for (uint i = tid; i < H; i += SPW) {
    float v = a[t.y * H + i] + (p[2] != 0 ? b[t.y * H + i] : 0.0f);
    sum[t.y * H + i] = v;
    out[t.y * H + i] = v * r * spbf(w[i]);
  }
}

// out[i] = silu(g[i]) * u[i] over n values (the draft's MLP; float32). A thread a value. p: n
kernel void spsilu(device const float *g [[buffer(0)]], device const float *u [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint i [[thread_position_in_grid]]) {
  float x = g[i];
  out[i] = x / (1.0f + exp(-x)) * u[i];
}

// out[row * n + i] = (bf16 src[i]) for the rows (the mask embedding into the block's rows). A thread a value.
// p: n, row0, rows
kernel void spmask(device const ushort *src [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint r = t / p[0], i = t % p[0];
  out[(p[1] + r) * p[0] + i] = spbf(src[i]);
}

// The Markov head's input row for a step (vllm dspark.py's Markov head; mlx-vlm MarkovHead.step): [state (rank);
// markov_w1[previous token] (rank)] into vec. The previous token is toks[p[1]]. A thread a value, 2 * rank.
// p: rank, ti
kernel void spmkin(device const float *state [[buffer(0)]], device const ushort *w1 [[buffer(1)]],
                   device const int *toks [[buffer(2)]], device float *vec [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint R = p[0];
  vec[i] = i < R ? state[i] : spbf(w1[ulong(toks[p[1]]) * R + (i - R)]);
}

// The Markov step's gates (mlx-vlm MarkovHead.step): the recurrent product raw + the row's context (768 values:
// gate, candidate, output; the row's part in ctx at p[1] and the f_rnn part, the same for every row, in ctx2);
// g = sigmoid(gate); state = g * state + (1 - g) * tanh(candidate); latent = tanh(output). A thread a value of
// rank. p: rank, coff
kernel void spmkgate(device const float *raw [[buffer(0)]], device const float *ctx [[buffer(1)]],
                     device float *state [[buffer(2)]], device float *latent [[buffer(3)]],
                     device const float *ctx2 [[buffer(4)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint R = p[0], c = p[1];
  float g = 1.0f / (1.0f + exp(-(raw[i] + ctx[c + i] + ctx2[i])));
  float cd = tanh(raw[R + i] + ctx[c + R + i] + ctx2[R + i]);
  state[i] = g * state[i] + (1.0f - g) * cd;
  latent[i] = tanh(raw[2 * R + i] + ctx[c + 2 * R + i] + ctx2[2 * R + i]);
}

// A vector set to zero. A thread a value. p: n
kernel void spzero(device float *x [[buffer(0)]], constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  x[i] = 0.0f;
}

// The greedy token of rows of base[boff + row * stride + j] + bias[j], in two stages so the 200k wide vocabulary is
// scanned by many threadgroups, not one (task #1049: one group took 267 us a call, 15 calls a round). The model's soft
// cap is increasing, so it changes no argmax and is left out. The lowest j wins a tie.
// Stage 1: a threadgroup a (row, chunk) of p[3] chunks a row; its best (value bits, index) goes to part.
// p: V, boff, stride, chunks
kernel void spargmaxp(device const float *base [[buffer(0)]], device const float *bias [[buffer(1)]],
                      device uint *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                      uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[SPG];
  threadgroup uint pi[SPG];
  uint g = gt.y;
  uint row = g / p[3];
  uint chunk = g % p[3];
  uint cl = (p[0] + p[3] - 1) / p[3];
  uint lo = chunk * cl;
  uint hi = min(p[0], lo + cl);
  uint off = p[1] + row * p[2];
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += SPW) {
    float v = base[off + j] + bias[j];
    if (v > best) { best = v; bi = j; }
  }
  float mv = simd_max(best);
  uint cand = best == mv ? bi : 0xFFFFFFFFu;
  uint mi = simd_min(cand);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < SPG; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[g * 2] = as_type<uint>(bv);
    part[g * 2 + 1] = bj;
  }
}

// Stage 2: toks[p[1] + row] = the best of the row's p[0] chunk results (32 threads a row, any chunks). p: chunks, ti0
kernel void spargmaxr(device const uint *part [[buffer(0)]], device int *toks [[buffer(1)]],
                      constant uint *p [[buffer(30)]], uint2 rt [[thread_position_in_grid]],
                      uint t [[thread_index_in_threadgroup]]) {
  uint row = rt.y;
  float v = -INFINITY;
  uint j = 0xFFFFFFFFu;
  for (uint c = t; c < p[0]; c += 32u) {
    float cv = as_type<float>(part[(row * p[0] + c) * 2]);
    uint cj = part[(row * p[0] + c) * 2 + 1];
    if (cv > v || (cv == v && cj < j)) { v = cv; j = cj; }
  }
  float mv = simd_max(v);
  uint cand = v == mv ? j : 0xFFFFFFFFu;
  uint mi = simd_min(cand);
  if (t == 0) { toks[p[1] + row] = int(mi); }
}

// The folded head (vllm dspark.py folds the draft's hidden_out into the target's head once), stored directly as
// 8-bit affine (groups of 64, uint8 codes in fw, bf16 scale/bias in fws/fwb) to halve Markov step memory traffic
// and footprint (task #1054): fw[v * R + r] = sum_k (head row v)[k] * hidden_out.weight[k * R + r], fb[v] = sum_k
// (head row v)[k] * hidden_out.bias[k]. A threadgroup a vocabulary row. Grid: SPW by vocab. p: K, R, vocab
kernel void spfold(device const uint *hw [[buffer(0)]], device const ushort *hs [[buffer(1)]],
                   device const ushort *hb [[buffer(2)]], device const ushort *ho [[buffer(3)]],
                   device const ushort *hbias [[buffer(4)]], device uchar *fw [[buffer(5)]],
                   device ushort *fws [[buffer(6)]], device ushort *fwb [[buffer(7)]],
                   device ushort *fb [[buffer(8)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float row[2304];
  threadgroup float part[SPG], pmin[SPG], pmax[SPG];
  uint K = p[0], R = p[1], v = t.y;
  for (uint wi = tid; wi < K / 4; wi += SPW) {
    uint word = hw[ulong(v) * (K / 4) + wi];
    uint g = (wi * 4) / 64;
    float sc = spbf(hs[ulong(v) * (K / 64) + g]), bs = spbf(hb[ulong(v) * (K / 64) + g]);
    for (uint c = 0; c < 4; c++) row[wi * 4 + c] = float((word >> (8 * c)) & 255u) * sc + bs;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float a = 0;
  if (tid < R) {
    for (uint k = 0; k < K; k++) a += row[k] * spbf(ho[k * R + tid]);
  }
  float smn = simd_min(a), smx = simd_max(a);
  if (li == 0) { pmin[sg] = smn; pmax[sg] = smx; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid < R) {
    uint g = tid >> 6u;
    float mn = min(pmin[g * 2u], pmin[g * 2u + 1u]);
    float mx = max(pmax[g * 2u], pmax[g * 2u + 1u]);
    ushort sc_bf = spbfr((mx - mn) / 255.0f), mn_bf = spbfr(mn);
    float sc_r = spbf(sc_bf), mn_r = spbf(mn_bf);
    float q = sc_r > 0.0f ? clamp(rint((a - mn_r) / sc_r), 0.0f, 255.0f) : 0.0f;
    fw[ulong(v) * R + tid] = uchar(uint(q));
    if ((tid & 63u) == 0u) {
      fws[ulong(v) * (R / 64u) + g] = sc_bf;
      fwb[ulong(v) * (R / 64u) + g] = mn_bf;
    }
  }
  float b = 0;
  for (uint k = tid; k < K; k += SPW) b += row[k] * spbf(hbias[k]);
  b = simd_sum(b);
  if (li == 0) part[sg] = b;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float tot = 0;
    for (uint g = 0; g < SPG; g++) tot += part[g];
    fb[v] = spbfr(tot);
  }
}

// 8-bit affine matvec (groups of 64, K a multiple of 128) for the folded Markov head sp.fw (task #1054).
// A SIMD group a row, each lane loads 4 uint8 codes (uchar4) and its group's bf16 scale/bias.
// Grid: 32 by rows, threadgroup 32. p: K, P, xoff, xs, ooff, os, hasbias
kernel void splin8(device const uchar *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], device const ushort *bias [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], P = p[1];
  const device uchar *wr = w + ulong(t.y) * K;
  const device ushort *sr = s + ulong(t.y) * (K / 64u);
  const device ushort *br = b + ulong(t.y) * (K / 64u);
  float a[16];
  for (uint q = 0; q < P; q++) a[q] = 0.0f;
  for (uint i = t.x * 4u; i < K; i += 128u) {
    uint g = i >> 6u;
    float sc = spbf(sr[g]), bs = spbf(br[g]);
    uchar4 c = *(const device uchar4 *)(wr + i);
    float4 v = float4(c) * sc + bs;
    for (uint q = 0; q < P; q++) a[q] += dot(v, ld4(x + p[2] + q * p[3] + i));
  }
  for (uint q = 0; q < P; q++) {
    float sv = simd_sum(a[q]);
    if (t.x == 0) out[p[4] + q * p[5] + t.y] = sv + (p[6] != 0 ? spbf(bias[t.y]) : 0.0f);
  }
}

// A convolution state after keeping k positions of the batch whose history is hist: st = rows k to k + 2.
// A thread a channel. p: C, k
kernel void spconvset(device const float *hist [[buffer(0)]], device float *st [[buffer(1)]],
                      constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  uint C = p[0];
  for (uint j = 0; j < 3; j++) st[j * C + c] = hist[(p[1] + j) * C + c];
}

// Convert n float32 values to bfloat16 for spmm (task #1054). p: n
kernel void spcopybf(device const float *in [[buffer(0)]], device bfloat *out [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  if (i < p[0]) out[i] = bfloat(in[i]);
}

// Batched bf16 matmul for spec_append context projections: C[coff..] = A[cnt, K] @ W[N, K]^T (task #1054).
// cnt a multiple of 64, N and K multiples of 64. Grid: (N / 64) * 128 by cnt / 64, threadgroup 128. p: cnt, N, K, coff
kernel void spmm(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(p[2], p[0]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w, dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 64);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 64);
  op.run(mA, mB, mC);
}

// ---- Exact Leviathan/Chen sampled speculative decoding (task #1054) ----
static inline uint spfmix(uint x) {
  x ^= x >> 16; x *= 0x85EBCA6Bu; x ^= x >> 13; x *= 0xC2B2AE35u; x ^= x >> 16;
  return x;
}

static inline float spunif(uint seed, uint step) {
  uint h = spfmix(step * 0x517CC1B7u + seed * 0xC2B2AE35u + 0x9E3779B9u);
  h = spfmix(h + 0x27D4EB2Fu);
  return (float(h >> 8) + 0.5f) * (1.0f / 16777216.0f);
}

static inline float spgumbel(uint seed, uint step, uint j) {
  uint h = spfmix(j * 0x9E3779B1u + step * 0x85EBCA6Bu + seed * 0xC2B2AE35u);
  h = spfmix(h + 0x165667B1u);
  float u = (float(h >> 8) + 0.5f) * (1.0f / 16777216.0f);
  return -metal::precise::log(-metal::precise::log(u));
}

// Parallel 32-chunk probability normalization + optional fused Gumbel-max draft sampling (task #1054).
// Replaces single-threadgroup top_p bisection (~3.5 ms/row) with 32 threadgroups/row + 256-bin histogram (~0.18 ms/row).

// Stage 1: apply softcap(30) to base[boff + row * V + j] (+ bias[j] when hb) in place and record chunk max.
// Grid: SPW by rows * chunks, threadgroup SPW. p: V, boff, chunks, has_bias
kernel void spprob1(device float *base [[buffer(0)]], device const float *bias [[buffer(1)]],
                    device float *pmeta [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                    uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float red[SPG];
  uint V = p[0], boff = p[1], chunks = p[2];
  bool hb = p[3] != 0u;
  uint g = gt.y;
  uint row = g / chunks, chunk = g % chunks;
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  ulong off = ulong(boff) + ulong(row) * V;
  float mx = -INFINITY;
  for (uint j = lo + tid; j < hi; j += SPW) {
    float raw = base[off + j] + (hb ? bias[j] : 0.0f);
    float v = 30.0f * tanh(raw * (1.0f / 30.0f));
    base[off + j] = v;
    mx = max(mx, v);
  }
  mx = simd_max(mx);
  if (li == 0) red[sg] = mx;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float m = red[0];
    for (uint q = 1; q < SPG; q++) m = max(m, red[q]);
    pmeta[g] = m;
  }
}

// Stage 2: when top_p < 1.0, build dual 256-bin histograms over [mx - 16, mx] per chunk into phist (0..255: top_p
// mass exp(v - mx); 256..511: temperature-scaled normalizer mass exp((v - mx) * it) for v >= mp_cut), so spprob2b
// computes both pcut and z_t without re-reading the 201k vocabulary. When top_p >= 1.0, compute chunk z_t directly.
// Grid: SPW by rows * chunks, threadgroup SPW. p: V, boff, chunks, zt_off, top_p_bits, min_p_bits, inv_temp_bits
kernel void spprob2(device const float *base [[buffer(0)]], device float *pmeta [[buffer(1)]],
                    device float *phist [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                    uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float red[SPG];
  threadgroup atomic_uint h[256];
  threadgroup atomic_uint ht[256];
  uint V = p[0], boff = p[1], chunks = p[2], zt_off = p[3];
  float top_p = as_type<float>(p[4]);
  float min_p = as_type<float>(p[5]);
  float it = as_type<float>(p[6]);
  uint g = gt.y;
  uint row = g / chunks, chunk = g % chunks;
  float mx = -INFINITY;
  for (uint c = 0; c < chunks; c++) mx = max(mx, pmeta[row * chunks + c]);
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  ulong off = ulong(boff) + ulong(row) * V;
  float mp_cut = min_p > 0.0f ? mx + log(min_p) : -INFINITY;
  if (top_p < 1.0f) {
    atomic_store_explicit(&h[tid], 0u, memory_order_relaxed);
    atomic_store_explicit(&ht[tid], 0u, memory_order_relaxed);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float lo_edge = mx - 16.0f;
    for (uint j = lo + tid; j < hi; j += SPW) {
      float v = base[off + j];
      float dv = v - mx;
      uint bin = v < lo_edge ? 0u : min(255u, 1u + uint((v - lo_edge) * (254.0f / 16.0f)));
      float w = exp(dv);
      uint q = uint(w * 65536.0f + 0.5f);
      if (q > 0u) atomic_fetch_add_explicit(&h[bin], q, memory_order_relaxed);
      if (v >= mp_cut) {
        float wt = exp(dv * it);
        uint qt = uint(wt * 65536.0f + 0.5f);
        if (qt > 0u) atomic_fetch_add_explicit(&ht[bin], qt, memory_order_relaxed);
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    phist[ulong(g) * 512u + tid] = float(atomic_load_explicit(&h[tid], memory_order_relaxed));
    phist[ulong(g) * 512u + 256u + tid] = float(atomic_load_explicit(&ht[tid], memory_order_relaxed));
  } else {
    float zt = 0.0f;
    for (uint j = lo + tid; j < hi; j += SPW) {
      float v = base[off + j];
      if (v >= mp_cut) zt += exp((v - mx) * it);
    }
    zt = simd_sum(zt);
    if (li == 0) red[sg] = zt;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    if (tid == 0) {
      float s = 0.0f;
      for (uint q = 0; q < SPG; q++) s += red[q];
      pmeta[zt_off + g] = s;
    }
  }
}

// Stage 2b (dispatched only when top_p < 1.0, 1 threadgroup per row, ZERO vocab read): reduce the chunk dual
// histograms to find top_p cut and exact temperature normalizer z_t into pcut[row * 2] = cut, pcut[row * 2 + 1] = z_t.
// Grid: SPW by rows, threadgroup SPW. p: chunks, top_p_bits, min_p_bits
kernel void spprob2b(device const float *pmeta [[buffer(0)]], device const float *phist [[buffer(1)]],
                     device float *pcut [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]]) {
  threadgroup float H[256], Ht[256];
  uint chunks = p[0];
  float top_p = as_type<float>(p[1]);
  float min_p = as_type<float>(p[2]);
  uint row = gt.y;
  float mx = -INFINITY;
  for (uint c = 0; c < chunks; c++) mx = max(mx, pmeta[row * chunks + c]);
  float hb = 0.0f, htb = 0.0f;
  for (uint c = 0; c < chunks; c++) {
    ulong base = ulong(row * chunks + c) * 512u;
    hb += phist[base + tid];
    htb += phist[base + 256u + tid];
  }
  H[tid] = hb;
  Ht[tid] = htb;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float tot = 0.0f;
    for (uint b = 0; b < 256u; b++) tot += H[b];
    float target = top_p * tot;
    float cum = 0.0f;
    int hit = 0;
    for (int b = 255; b >= 0; b--) {
      cum += H[b];
      if (cum >= target) { hit = b; break; }
    }
    float cut = min_p > 0.0f ? mx + log(min_p) : -INFINITY;
    float tp_cut = hit > 0 ? (mx - 16.0f + float(hit - 1) * (16.0f / 254.0f)) : -INFINITY;
    cut = max(cut, tp_cut);
    float zt = 0.0f;
    for (int b = 255; b >= hit; b--) zt += Ht[b];
    pcut[row * 2u] = cut;
    pcut[row * 2u + 1u] = zt * (1.0f / 65536.0f);
  }
}

// Stage 3 (draft step): write normalized probabilities in place into base[boff + row * V + j]; when do_sample != 0,
// fuse Stage 1 Gumbel-max sampling into part (using (v - mx) * it + gumbel directly, no log()).
// Grid: SPW by rows * chunks, threadgroup SPW. p: V, boff, chunks, zt_off, top_p_bits, min_p_bits, inv_temp_bits, do_sample, seed, step
kernel void spprob3(device float *base [[buffer(0)]], device const float *pmeta [[buffer(1)]],
                    device const float *pcut [[buffer(2)]], device uint *part [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                    uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[SPG];
  threadgroup uint pi[SPG];
  uint V = p[0], boff = p[1], chunks = p[2], zt_off = p[3];
  float top_p = as_type<float>(p[4]);
  float min_p = as_type<float>(p[5]);
  float it = as_type<float>(p[6]);
  bool do_samp = p[7] != 0u;
  uint seed = p[8], step = p[9];
  uint g = gt.y;
  uint row = g / chunks, chunk = g % chunks;
  float mx = -INFINITY, zt = 0.0f;
  for (uint c = 0; c < chunks; c++) mx = max(mx, pmeta[row * chunks + c]);
  if (top_p < 1.0f) {
    zt = pcut[row * 2u + 1u];
  } else {
    for (uint c = 0; c < chunks; c++) zt += pmeta[zt_off + row * chunks + c];
  }
  float cut = top_p < 1.0f ? pcut[row * 2u] : (min_p > 0.0f ? mx + log(min_p) : -INFINITY);
  float inv_z = zt > 0.0f ? (1.0f / zt) : 0.0f;
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  ulong off = ulong(boff) + ulong(row) * V;
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += SPW) {
    float v = base[off + j];
    float sc_v = (v - mx) * it;
    float pr = v >= cut ? exp(sc_v) * inv_z : 0.0f;
    base[off + j] = pr;
    if (do_samp && v >= cut) {
      float sc = sc_v + spgumbel(seed, step, j);
      if (sc > best) { best = sc; bi = j; }
    }
  }
  if (do_samp) {
    float mv = simd_max(best);
    uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
    if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    if (tid == 0) {
      float bv = pv[0];
      uint bj = pi[0];
      for (uint q = 1; q < SPG; q++) {
        if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
      }
      part[g * 2u] = as_type<uint>(bv);
      part[g * 2u + 1u] = bj;
    }
  }
}

// Fused Stage 3 + Leviathan/Chen rejection check + residual/bonus Gumbel-max sampling for verify (task #1054):
// reads softcapped target logits directly from pt without writing normalized p back to DRAM (eliminating 1.6M
// float writes + 1.6M float reads per verify step). When d1_split (p[10]) > 0 (2-branch tree), row d1_split is
// also treated as Branch A's bonus row, and row 0 accumulates Z_0 = sum_j max(0, p_0 - q_0) into pmeta[z0_off + chunk].
// Grid: SPW by (d + 1) * chunks, threadgroup SPW.
// p: V, d, chunks, zt_off, top_p_bits, min_p_bits, inv_temp_bits, seed, step_base, is_copy, d1_split
kernel void spprob3r(device const float *pt [[buffer(0)]], device const float *qd [[buffer(1)]],
                     device float *pmeta [[buffer(2)]], device const float *pcut [[buffer(3)]],
                     device const int *dt [[buffer(4)]], device uint *part [[buffer(5)]],
                     device int *acc [[buffer(6)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[SPG];
  threadgroup uint pi[SPG];
  threadgroup float rsum[SPG];
  uint V = p[0], d = p[1], chunks = p[2], zt_off = p[3];
  float top_p = as_type<float>(p[4]);
  float min_p = as_type<float>(p[5]);
  float it = as_type<float>(p[6]);
  uint seed = p[7], step_base = p[8];
  bool is_copy = p[9] != 0u;
  uint d1_split = p[10];
  uint g = gt.y;
  uint row = g / chunks, chunk = g % chunks;
  float mx = -INFINITY, zt = 0.0f;
  for (uint c = 0; c < chunks; c++) mx = max(mx, pmeta[row * chunks + c]);
  if (top_p < 1.0f) {
    zt = pcut[row * 2u + 1u];
  } else {
    for (uint c = 0; c < chunks; c++) zt += pmeta[zt_off + row * chunks + c];
  }
  float cut = top_p < 1.0f ? pcut[row * 2u] : (min_p > 0.0f ? mx + log(min_p) : -INFINITY);
  float inv_z = zt > 0.0f ? (1.0f / zt) : 0.0f;
  ulong roff = ulong(row) * V;
  bool is_bonus = (row == d) || (d1_split > 0u && row == d1_split);
  if (!is_bonus && chunk == 0u && tid == 0u) {
    uint tok = uint(dt[row + 1u]);
    float p_tok = 0.0f;
    if (tok < V) {
      float vt = pt[roff + tok];
      if (vt >= cut) p_tok = exp((vt - mx) * it) * inv_z;
    }
    float q_tok = is_copy ? 1.0f : (tok < V ? qd[roff + tok] : 0.0f);
    float u = spunif(seed, step_base + row);
    acc[row] = (q_tok > 0.0f && u * q_tok <= p_tok) ? 1 : 0;
  }
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  float z0c = 0.0f;
  if (is_bonus) {
    uint st = step_base + row;
    for (uint j = lo + tid; j < hi; j += SPW) {
      float v = pt[roff + j];
      if (v >= cut) {
        float sc = (v - mx) * it + spgumbel(seed, st, j);
        if (sc > best) { best = sc; bi = j; }
      }
    }
  } else {
    uint tok = uint(dt[row + 1u]);
    uint st = (step_base + row) ^ 0x40000000u;
    bool track_z0 = (d1_split > 0u && row == 0u);
    for (uint j = lo + tid; j < hi; j += SPW) {
      float v = pt[roff + j];
      if (is_copy) {
        if (v >= cut && j != tok) {
          float sc = (v - mx) * it + spgumbel(seed, st, j);
          if (sc > best) { best = sc; bi = j; }
        }
      } else {
        float pr = v >= cut ? exp((v - mx) * it) * inv_z : 0.0f;
        float w = pr - qd[roff + j];
        if (w > 0.0f) {
          if (track_z0) z0c += w;
          float sc = log(w) + spgumbel(seed, st, j);
          if (sc > best) { best = sc; bi = j; }
        }
      }
    }
    if (track_z0) {
      z0c = simd_sum(z0c);
      if (li == 0) rsum[sg] = z0c;
      threadgroup_barrier(mem_flags::mem_threadgroup);
      if (tid == 0) {
        float zs = 0.0f;
        for (uint q = 0; q < SPG; q++) zs += rsum[q];
        pmeta[2u * zt_off + chunk] = zs;
      }
    }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < SPG; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[g * 2u] = as_type<uint>(bv);
    part[g * 2u + 1u] = bj;
  }
}

// Copy count * V floats inside a buffer from src_off to dst_off (saves raw draft base logits for Branch B).
// Grid: count * V threads. p: src_off, dst_off, total
kernel void spcopyrows(device float *buf [[buffer(0)]], constant uint *p [[buffer(30)]],
                       uint i [[thread_position_in_grid]]) {
  if (i < p[2]) buf[ulong(p[1]) + i] = buf[ulong(p[0]) + i];
}

// Compute Branch B root distribution q'_0(j) = (j == a1 ? 0 : q_0(j) / (1 - q_0(a1))) into base[dst_off + j]
// and fuse Gumbel-max sampling of b1 into part (paired with spargmaxr into dt[d1 + 1]).
// Grid: SPW by chunks, threadgroup SPW. p: V, dst_off, chunks, seed, step
kernel void spprob_excl(device float *base [[buffer(0)]], device const int *dt [[buffer(1)]],
                        device uint *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                        uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                        uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[SPG];
  threadgroup uint pi[SPG];
  uint V = p[0], dst_off = p[1], chunks = p[2], seed = p[3], step = p[4];
  uint chunk = gt.y;
  uint a1 = uint(dt[1]);
  float qa = a1 < V ? base[a1] : 0.0f;
  float denom = 1.0f - qa;
  bool valid = denom > 1e-6f;
  float inv_d = valid ? (1.0f / denom) : 0.0f;
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += SPW) {
    float q = (valid && j != a1) ? base[j] * inv_d : 0.0f;
    base[ulong(dst_off) + j] = q;
    if (q > 0.0f) {
      float sc = log(q) + spgumbel(seed, step, j);
      if (sc > best) { best = sc; bi = j; }
    }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < SPG; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    if (!valid && chunk == 0u) { bv = 0.0f; bj = a1 < V ? a1 : 0u; }
    part[chunk * 2u] = as_type<uint>(bv);
    part[chunk * 2u + 1u] = bj;
  }
}

// Exact SpecInfer Theorem 1 root second-branch verification (row 0 only, 64 chunks, ~0.04 ms):
// Tests b1 = dt[d1_split + 1] against residual target p'_0 = max(0, p_0 - q_0) / Z_0 vs q'_0 = qd[d1_split * V],
// writing acc_b0 into acc[acc_slot], and samples final residual max(0, p_rem - Z_0 * q'_0) into part (for spargmaxr).
// Grid: SPW by chunks, threadgroup SPW.
// p: V, d1_split, chunks, zt_off, top_p_bits, min_p_bits, inv_temp_bits, seed, step_base, acc_slot
kernel void spprob3t(device const float *pt [[buffer(0)]], device const float *qd [[buffer(1)]],
                     device const float *pmeta [[buffer(2)]], device const float *pcut [[buffer(3)]],
                     device const int *dt [[buffer(4)]], device uint *part [[buffer(5)]],
                     device int *acc [[buffer(6)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[SPG];
  threadgroup uint pi[SPG];
  uint V = p[0], d1_split = p[1], chunks = p[2], zt_off = p[3];
  float top_p = as_type<float>(p[4]);
  float min_p = as_type<float>(p[5]);
  float it = as_type<float>(p[6]);
  uint seed = p[7], step_base = p[8], acc_slot = p[9];
  uint chunk = gt.y;
  float mx = -INFINITY, zt = 0.0f, z0 = 0.0f;
  for (uint c = 0; c < chunks; c++) {
    mx = max(mx, pmeta[c]);
    z0 += pmeta[2u * zt_off + c];
  }
  if (top_p < 1.0f) {
    zt = pcut[1];
  } else {
    for (uint c = 0; c < chunks; c++) zt += pmeta[zt_off + c];
  }
  float cut = top_p < 1.0f ? pcut[0] : (min_p > 0.0f ? mx + log(min_p) : -INFINITY);
  float inv_z = zt > 0.0f ? (1.0f / zt) : 0.0f;
  ulong q1_off = ulong(d1_split) * V;
  if (chunk == 0u && tid == 0u) {
    uint b1 = uint(dt[d1_split + 1u]);
    float p_rem = 0.0f;
    float qp_b1 = 0.0f;
    if (b1 < V && z0 > 0.0f) {
      float vt = pt[b1];
      float pr = vt >= cut ? exp((vt - mx) * it) * inv_z : 0.0f;
      p_rem = max(0.0f, pr - qd[b1]);
      qp_b1 = qd[q1_off + b1];
    }
    float u = spunif(seed, step_base ^ 0x50000000u);
    acc[acc_slot] = (z0 > 0.0f && qp_b1 > 0.0f && u * z0 * qp_b1 <= p_rem) ? 1 : 0;
  }
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  uint st = step_base ^ 0x60000000u;
  for (uint j = lo + tid; j < hi; j += SPW) {
    float v = pt[j];
    float pr = v >= cut ? exp((v - mx) * it) * inv_z : 0.0f;
    float p_rem = max(0.0f, pr - qd[j]);
    float w2 = p_rem - z0 * qd[q1_off + j];
    if (w2 > 0.0f) {
      float sc = log(w2) + spgumbel(seed, st, j);
      if (sc > best) { best = sc; bi = j; }
    }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < SPG; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[chunk * 2u] = as_type<uint>(bv);
    part[chunk * 2u + 1u] = bj;
  }
}

// Rollback convolution state for winning Branch B (kept >= 2: row 0 followed by split .. split + kept - 2).
// Sequence of history indices is [0, 1, 2, 3, 3 + split, 3 + split + 1, ...]; final 4 slots populate st[3,0,1,2].
// Grid: C threads. p: C, kept, split
kernel void spconvset_tree(device const float *hist [[buffer(0)]], device float *st [[buffer(1)]],
                           constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  uint C = p[0], kept = p[1], split = p[2];
  if (c >= C) return;
  uint total = 3u + kept;
  uint p0 = total - 3u, p1 = total - 2u, p2 = total - 1u;
  uint i0 = p0 < 4u ? p0 : (3u + split + (p0 - 4u));
  uint i1 = p1 < 4u ? p1 : (3u + split + (p1 - 4u));
  uint i2 = p2 < 4u ? p2 : (3u + split + (p2 - 4u));
  st[c] = hist[i0 * C + c];
  st[C + c] = hist[i1 * C + c];
  st[2u * C + c] = hist[i2 * C + c];
  if (total >= 4u) {
    uint p3 = total - 4u;
    uint i3 = p3 < 4u ? p3 : (3u + split + (p3 - 4u));
    st[3u * C + c] = hist[i3 * C + c];
  } else {
    st[3u * C + c] = hist[c];
  }
}

// Compact winning Branch B tap rows in m.tapb (4 tap slots x bx x H floats) from row split + j down to 1 + j.
// Grid: 4 * count * H threads. p: bx, H, split, count
kernel void sptapcopy(device float *tapb [[buffer(0)]], constant uint *p [[buffer(30)]],
                      uint g [[thread_position_in_grid]]) {
  uint bx = p[0], H = p[1], split = p[2], count = p[3];
  uint per = count * H;
  uint ts = g / per, rem = g % per;
  uint j = rem / H, c = rem % H;
  if (ts >= 4u || j >= count) return;
  ulong base = ulong(ts) * bx * H;
  tapb[base + ulong(1u + j) * H + c] = tapb[base + ulong(split + j) * H + c];
}
