// Qwen3 MoE (qwen.xo, task #916): a token at a time, float32, the
// plain forms first. Built after gemma.metal, whose helpers (bf, ld4,
// nib4, sq, qdot) these use. The weights are MLX's 4 bit groups of 64
// (a row's words, a scale and a bias a group), as Gemma's.
static inline float4 qwbf4(const device ushort *p) { return float4(bf(p[0]), bf(p[1]), bf(p[2]), bf(p[3])); }
// out[t][i] = the embedding row of id p[1 + t], unpacked. p: H, ids
kernel void qwemb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0], row = p[1 + i / H], e = i % H;
  uint v = w[row * (H / 8) + e / 8];
  uint g = row * (H / 64) + e / 64;
  out[i] = float((v >> (4 * (e % 8))) & 15) * bf(s[g]) + bf(b[g]);
}
// RMSNorm: out = x * rsqrt(mean(x^2) + eps) * w, a SIMD group a
// position. p: H, eps
kernel void qwrms(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint H = p[0];
  const device float *v = x + t.y * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < H; i += 128) *(device packed_float4 *)(out + t.y * H + i) = packed_float4(ld4(v + i) * r * qwbf4(w + i));
}
// qwrms for one position as a threadgroup of 1,024 (qwrms is one SIMD
// group walking H / 128 turns a lane: 15 us a run, a fifth of a token):
// a thread 4 values per 4,096 stride; a lane's sum is made of its turns in
// qwrms's order through threadgroup memory, so the scale is qwrms's.
// Supports any H % 4 == 0 (bit-identical for H <= 4,096, plus 5,120+ dense).
// p: H, eps
kernel void qwrms1(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]]) {
  if (halt[0] != 0) return;
  threadgroup float d[1024];
  threadgroup float rr[1];
  uint H = p[0];
  float acc = 0;
  for (uint j = lid * 4; j < H; j += 4096) {
    float4 v = ld4(x + j);
    acc += dot(v, v);
  }
  d[lid] = acc;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 32) {
    float s = 0;
    for (uint i = lid; i < 1024 && i * 4 < H; i += 32) s += d[i];
    s = simd_sum(s);
    if (lid == 0) rr[0] = rsqrt(s / float(H) + as_type<float>(p[1]));
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float r = rr[0];
  for (uint j = lid * 4; j < H; j += 4096) {
    *(device packed_float4 *)(out + j) = packed_float4(ld4(x + j) * r * qwbf4(w + j));
  }
}
// halt: a token's batch is every layer, and a layer whose pick has no
// slot in the pool (qwxdown8 finds it) writes its number plus one to
// halt[0]; every kernel that writes what the layer's experts or a later
// layer read (the sums, the norms, the picks, the dense products) then
// returns at once, so the rest of the batch costs its dispatches alone
// and qwen.xo runs the token on from that layer's experts once they are
// read in.
// out[row] = W[row] . x, a SIMD group a row. p: k (x's width)
kernel void qwlin(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                  device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float a = simd_sum(qdot(w + row * words, s + row * grp, b + row * grp, x, words, t.x));
  if (t.x == 0) out[row] = a;
}
// The queries' and keys' heads: RMSNorm over the head with its weights,
// then RoPE (halves paired, theta^(-i / (hd / 2))) at position p[3];
// the queries times p[7] (head_dim^-0.5) into q, the keys into the
// cache at (key head * MP + position). A SIMD group a head, the
// queries' heads first. p: hd, heads, eps, pos, theta, kvh, MP, scale
kernel void qwqk(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                 device const ushort *wq [[buffer(2)]], device const ushort *wk [[buffer(3)]],
                 device float *q [[buffer(4)]], device float *keys [[buffer(5)]],
                 device half *keys16 [[buffer(6)]], device half *q16 [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  // (keys16 and q16: the same as half, the fused attention's)
  uint hd = p[0], hf = hd / 2, heads = p[1];
  bool isq = t.y < heads;
  uint hi = isq ? t.y : t.y - heads;
  const device float *v = (isq ? qraw : kraw) + hi * hd;
  const device ushort *w = isq ? wq : wk;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  float pos = float(p[3]), scale = as_type<float>(p[7]);
  for (uint i = t.x; i < hf; i += 32) {
    float a = v[i] * r * bf(w[i]), b = v[i + hf] * r * bf(w[i + hf]);
    float ang = pos * pow(as_type<float>(p[4]), -float(i) / float(hf));
    float c = cos(ang), sn = sin(ang);
    float x0 = a * c - b * sn, x1 = a * sn + b * c;
    if (isq) {
      q[hi * hd + i] = x0 * scale;
      q[hi * hd + i + hf] = x1 * scale;
      q16[hi * hd + i] = half(x0 * scale);
      q16[hi * hd + i + hf] = half(x1 * scale);
    } else {
      device float *o = keys + (hi * p[6] + p[3]) * hd;
      o[i] = x0;
      o[i + hf] = x1;
      device half *o16 = keys16 + (hi * p[6] + p[3]) * hd;
      o16[i] = half(x0);
      o16[i + hf] = half(x1);
    }
  }
}
// The values into the cache as they are. p: hd, pos, MP
kernel void qwvals(device const float *vraw [[buffer(0)]], device float *values [[buffer(1)]],
                   device half *v16 [[buffer(2)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0];
  values[((i / hd) * p[2] + p[1]) * hd + i % hd] = vraw[i];
  v16[((i / hd) * p[2] + p[1]) * hd + i % hd] = half(vraw[i]);
}
// sc[head * S + s] = q[head] . K[its key head][s], a SIMD group a key.
// p: S (keys held), heads, hd, kvh, MP
kernel void qwscores(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                     device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hq = t.y / S, s = t.y % S, hd = p[2], kh = hq / (p[1] / p[3]);
  const device float *qh = q + hq * hd;
  const device float *kr = k + (kh * p[4] + s) * hd;
  float d = 0;
  for (uint i = t.x * 4; i < hd; i += 128) d += dot(ld4(qh + i), ld4(kr + i));
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
// out[head][d] = sum over keys of softmax(sc[head])[s] * V[key head][s][d],
// a SIMD group 8 of a head's values (as moe.metal's xattend8). p as
// qwscores
kernel void qwattend(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, kh = hq / (p[1] / p[3]);
  const device float *row = sc + hq * S;
  const device float *vh = v + kh * p[4] * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; i < S; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; i < S; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    a0 += e * ld4(vh + i * hd);
    a1 += e * ld4(vh + i * hd + 4);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    *(device packed_float4 *)(out + hq * hd + d) = packed_float4(a0 / sum);
    *(device packed_float4 *)(out + hq * hd + d + 4) = packed_float4(a1 / sum);
  }
}
kernel void qwadd(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                  device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  out[i] = a[i] + b[i];
}
// The router, in two runs. qwrank: the top K of E scores in rank order
// (ties to the lower expert), a SIMD group an expert, its lanes over
// the others (a thread alone walking all E for each of the K took 0.55
// ms a layer: 78% of a token); the picks go to idx from p[2] (a
// layer's own place, so a step's picks can all be read after it) and
// their scores to wt. qwsoft: the softmax over those K alone (the
// softmax over all E divided by the K's sum, norm_topk_prob).
// p: E, K, the picks' place; qwsoft's: K
// want gets the true top K too (the layer's own place). p[3] not 0
// (soft picks): idx and wt are the top K of the experts that have a
// slot in the pool (tab from p[4] on is the layer's), so a batch never
// lacks an expert; qwen.xo reads in what want names and the pool lacks
// after the token. p: E, K, the picks' place, soft, the layer's first
// place in tab
kernel void qwrank(device const float *sc [[buffer(0)]], device uint *idx [[buffer(1)]],
                   device float *wt [[buffer(2)]], device const uint *halt [[buffer(3)]],
                   device const uint *tab [[buffer(4)]], device uint *want [[buffer(5)]],
                   device float *wsc [[buffer(6)]], device uint *whas [[buffer(7)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint e = t.y;
  float mine = sc[e];
  bool soft = p[3] != 0;
  uint above = 0, held = 0;
  for (uint o = t.x; o < p[0]; o += 32) {
    float v = sc[o];
    bool hi = v > mine || (v == mine && o < e);
    above += hi ? 1 : 0;
    held += (hi && soft && tab[p[4] + o] != 0xffffffffu) ? 1 : 0;
  }
  above = simd_sum(above);
  held = simd_sum(held);
  if (t.x != 0) return;
  if (above < p[1]) { want[p[2] + above] = e; wsc[above] = mine; whas[above] = tab[p[4] + e] != 0xffffffffu ? 1 : 0; }
  if (!soft) {
    if (above < p[1]) { idx[p[2] + above] = e; wt[above] = mine; }
  } else if (held < p[1] && tab[p[4] + e] != 0xffffffffu) {
    idx[p[2] + held] = e;
    wt[held] = mine;
  }
}
// Soft picks (p[1] not 0): the share of the true picks' weight (the
// softmax over wsc, qwrank's true top K) that the pool lacks (whas 0)
// goes to shr[layer], and a share over p[2] halts the batch at this
// layer: qwen.xo reads its picks in and runs on from qwrank, so soft
// picks stand in only where they weigh little. p: K, soft, the share
// (a float's bits), the layer
kernel void qwsoft(device float *wt [[buffer(0)]], device uint *halt [[buffer(1)]],
                   device const float *wsc [[buffer(2)]], device const uint *whas [[buffer(3)]],
                   device float *shr [[buffer(4)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  bool in = t.x < p[0];
  if (p[1] != 0) {
    float v2 = in ? wsc[t.x] : -INFINITY;
    float m2 = simd_max(v2);
    float e2 = in ? exp(v2 - m2) : 0.0f;
    float lack = simd_sum((in && whas[t.x] == 0) ? e2 : 0.0f) / simd_sum(e2);
    if (t.x == 0) shr[p[3]] = lack;
    if (lack > as_type<float>(p[2])) {
      if (t.x == 0) halt[0] = p[3] + 1;
      return;
    }
  }
  float v = in ? wt[t.x] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  if (in) wt[t.x] = ex / sum;
}
// The 8 picked experts' gate and up rows on x: ff[j * I + r] =
// silu(gate) * up, a SIMD group a row. An expert's weights are a slot of
// qwen.xo's pool: its gate's words, up's, down's, then gate's scales and
// biases, up's, down's. The kernel finds the slot itself: tab holds
// every expert place's slot (0xffffffff for none), the pool is up to 22
// buffers (the shim binds 29 a kernel) of `per` slots each. A pick with
// no slot gives 0 (qwxdown8 halts the batch for it). p: I, H, the
// picks' place, the layer's first place in tab, per, a slot's words
#define QW_POOL(n0) \
  device const uint *c0 [[buffer(n0)]], device const uint *c1 [[buffer(n0 + 1)]], device const uint *c2 [[buffer(n0 + 2)]], \
  device const uint *c3 [[buffer(n0 + 3)]], device const uint *c4 [[buffer(n0 + 4)]], device const uint *c5 [[buffer(n0 + 5)]], \
  device const uint *c6 [[buffer(n0 + 6)]], device const uint *c7 [[buffer(n0 + 7)]], device const uint *c8 [[buffer(n0 + 8)]], \
  device const uint *c9 [[buffer(n0 + 9)]], device const uint *c10 [[buffer(n0 + 10)]], device const uint *c11 [[buffer(n0 + 11)]], \
  device const uint *c12 [[buffer(n0 + 12)]], device const uint *c13 [[buffer(n0 + 13)]], device const uint *c14 [[buffer(n0 + 14)]], \
  device const uint *c15 [[buffer(n0 + 15)]], device const uint *c16 [[buffer(n0 + 16)]], device const uint *c17 [[buffer(n0 + 17)]], \
  device const uint *c18 [[buffer(n0 + 18)]], device const uint *c19 [[buffer(n0 + 19)]], device const uint *c20 [[buffer(n0 + 20)]], \
  device const uint *c21 [[buffer(n0 + 21)]]
#define QW_POOLS {c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, c10, c11, c12, c13, c14, c15, c16, c17, c18, c19, c20, c21}
kernel void qwxmlp8(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *x [[buffer(24)]], device float *ff [[buffer(25)]], device const uint *halt [[buffer(26)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint I = p[0], H = p[1], words = H / 8, grp = H / 64, j = t.y / I, row = t.y % I;
  uint ex = idx[p[2] + j];
  uint slot = tab[p[3] + ex];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[4] 0: no pool, the layer's nine tensors as the model's files
  // hold them are c0 to c8, an expert's rows at its index, Qw.mapx)
  const device uint *wg, *wu;
  const device ushort *sg, *bg, *su, *bu;
  if (p[4] == 0) {
    wg = c0 + ex * I * words;
    wu = c1 + ex * I * words;
    sg = (const device ushort *)c3 + ex * I * grp;
    bg = (const device ushort *)c4 + ex * I * grp;
    su = (const device ushort *)c5 + ex * I * grp;
    bu = (const device ushort *)c6 + ex * I * grp;
  } else {
    wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
    wu = wg + I * words;
    sg = (const device ushort *)(wu + I * words + H * (I / 8));
    bg = sg + I * grp;
    su = bg + I * grp;
    bu = su + I * grp;
  }
  float a = simd_sum(qdot(wg + row * words, sg + row * grp, bg + row * grp, x, words, t.x));
  float c = simd_sum(qdot(wu + row * words, su + row * grp, bu + row * grp, x, words, t.x));
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}
// out[g] = h[g] + sum over the 8 picked experts of wt[j] * (their down
// row g . ff[j]), a SIMD group a row. A pick with no slot: nothing is
// written and halt[0] becomes the layer plus one. p: H, I, the picks'
// place, the layer's first place in tab, per, a slot's words, the layer
kernel void qwxdown8(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device const float *h [[buffer(26)]], device float *out [[buffer(27)]],
                     device uint *halt [[buffer(28)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint H = p[0], I = p[1], words = I / 8, grp = I / 64, gw = H / 8, gg = H / 64;
  for (uint j = 0; j < 8; j++) {
    if (tab[p[3] + idx[p[2] + j]] == 0xffffffffu) {
      if (t.x == 0 && t.y == 0) halt[0] = p[6] + 1;
      return;
    }
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[7] not 0: wt holds the picks' scores as qwrank left them, and
  // their softmax is taken here as qwsoft takes it: a run the fewer)
  float w8[8];
  if (p[7] != 0) {
    bool in = t.x < 8;
    float v = in ? wt[t.x] : -INFINITY;
    float m = simd_max(v);
    float ex = in ? exp(v - m) : 0.0f;
    float sum = simd_sum(ex);
    for (uint j = 0; j < 8; j++) w8[j] = exp(wt[j] - m) / sum;
  } else {
    for (uint j = 0; j < 8; j++) w8[j] = wt[j];
  }
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    uint ex = idx[p[2] + j];
    uint slot = tab[p[3] + ex];
    const device uint *w;
    const device ushort *s, *b;
    if (p[4] == 0) {
      w = c2 + ex * H * words;
      s = (const device ushort *)c7 + ex * H * grp;
      b = (const device ushort *)c8 + ex * H * grp;
    } else {
      w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
      s = (const device ushort *)(w + H * words) + 4 * I * gg;
      b = s + H * grp;
    }
    acc += w8[j] * qdot(w + t.y * words, s + t.y * grp, b + t.y * grp, ff + j * I, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}

// A prompt's positions together (qwen.xo's run_many): the kernels above
// with a position count P ahead of their rows, a position's part of each
// buffer after the one before. Position pp of the batch is the
// conversation's pos0 + pp; it attends to the keys up to its own.
// out[pp][row] = W[row] . x[pp]. p: k, the rows
kernel void qwlinb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint words = p[0] / 8, grp = p[0] / 64, pp = t.y / p[1], row = t.y % p[1];
  float a = simd_sum(qdot(w + row * words, s + row * grp, b + row * grp, x + pp * p[0], words, t.x));
  if (t.x == 0) out[t.y] = a;
}
// Shared-weight 4-bit projection for nb <= 8 positions (task #1054): 4 SIMD groups/TG (128 threads),
// 1 output row per SIMD group, reading each 4-bit weight word + scale + bias ONCE across all nb rows
// into register-only scalar accumulators a0..a7 (zero stack spills, 0-ULP identical to qwlinb).
// Grid: 128 by (rows + 3) / 4, threadgroup 128. p: k, rows, nb (<= 8), r0 (row offset into x and out)
kernel void qwlinv(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint lane [[thread_index_in_simdgroup]]) {
  uint k = p[0], rows = p[1], nb = p[2], r0 = p[3];
  uint row = gt.y * 4u + sg;
  if (row >= rows) return;
  uint words = k >> 3, grp = k >> 6;
  const device uint *wr = w + ulong(row) * words;
  const device ushort *sr = s + ulong(row) * grp;
  const device ushort *br = b + ulong(row) * grp;
  const device float *x0 = x + ulong(r0) * k;
  const device float *x1 = x + ulong(r0 + (nb > 1u ? 1u : 0u)) * k;
  const device float *x2 = x + ulong(r0 + (nb > 2u ? 2u : 0u)) * k;
  const device float *x3 = x + ulong(r0 + (nb > 3u ? 3u : 0u)) * k;
  const device float *x4 = x + ulong(r0 + (nb > 4u ? 4u : 0u)) * k;
  const device float *x5 = x + ulong(r0 + (nb > 5u ? 5u : 0u)) * k;
  const device float *x6 = x + ulong(r0 + (nb > 6u ? 6u : 0u)) * k;
  const device float *x7 = x + ulong(r0 + (nb > 7u ? 7u : 0u)) * k;
  float a0 = 0.0f, a1 = 0.0f, a2 = 0.0f, a3 = 0.0f;
  float a4 = 0.0f, a5 = 0.0f, a6 = 0.0f, a7 = 0.0f;
  if (nb == 8u) {
    for (uint i = lane; i < words; i += 32u) {
      uint v = wr[i];
      float sc = bf(sr[i >> 3]);
      float bi = bf(br[i >> 3]);
      float4 n0 = nib4(v);
      float4 n1 = nib4(v >> 16);
      uint o = i << 3;
      { float4 y0 = ld4(x0 + o), y1 = ld4(x0 + o + 4); a0 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x1 + o), y1 = ld4(x1 + o + 4); a1 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x2 + o), y1 = ld4(x2 + o + 4); a2 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x3 + o), y1 = ld4(x3 + o + 4); a3 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x4 + o), y1 = ld4(x4 + o + 4); a4 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x5 + o), y1 = ld4(x5 + o + 4); a5 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x6 + o), y1 = ld4(x6 + o + 4); a6 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      { float4 y0 = ld4(x7 + o), y1 = ld4(x7 + o + 4); a7 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
    }
  } else {
    for (uint i = lane; i < words; i += 32u) {
      uint v = wr[i];
      float sc = bf(sr[i >> 3]);
      float bi = bf(br[i >> 3]);
      float4 n0 = nib4(v);
      float4 n1 = nib4(v >> 16);
      uint o = i << 3;
      { float4 y0 = ld4(x0 + o), y1 = ld4(x0 + o + 4); a0 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 1u) { float4 y0 = ld4(x1 + o), y1 = ld4(x1 + o + 4); a1 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 2u) { float4 y0 = ld4(x2 + o), y1 = ld4(x2 + o + 4); a2 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 3u) { float4 y0 = ld4(x3 + o), y1 = ld4(x3 + o + 4); a3 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 4u) { float4 y0 = ld4(x4 + o), y1 = ld4(x4 + o + 4); a4 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 5u) { float4 y0 = ld4(x5 + o), y1 = ld4(x5 + o + 4); a5 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 6u) { float4 y0 = ld4(x6 + o), y1 = ld4(x6 + o + 4); a6 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
      if (nb > 7u) { float4 y0 = ld4(x7 + o), y1 = ld4(x7 + o + 4); a7 += sc * (dot4(n0, y0) + dot4(n1, y1)) + bi * (sum4(y0) + sum4(y1)); }
    }
  }
  a0 = simd_sum(a0); if (lane == 0u) out[ulong(r0) * rows + row] = a0;
  if (nb > 1u) { a1 = simd_sum(a1); if (lane == 0u) out[ulong(r0 + 1u) * rows + row] = a1; }
  if (nb > 2u) { a2 = simd_sum(a2); if (lane == 0u) out[ulong(r0 + 2u) * rows + row] = a2; }
  if (nb > 3u) { a3 = simd_sum(a3); if (lane == 0u) out[ulong(r0 + 3u) * rows + row] = a3; }
  if (nb > 4u) { a4 = simd_sum(a4); if (lane == 0u) out[ulong(r0 + 4u) * rows + row] = a4; }
  if (nb > 5u) { a5 = simd_sum(a5); if (lane == 0u) out[ulong(r0 + 5u) * rows + row] = a5; }
  if (nb > 6u) { a6 = simd_sum(a6); if (lane == 0u) out[ulong(r0 + 6u) * rows + row] = a6; }
  if (nb > 7u) { a7 = simd_sum(a7); if (lane == 0u) out[ulong(r0 + 7u) * rows + row] = a7; }
}
// Parallel 64-chunk GPU argmax for batched verify logits (replaces CPU scan over n * vocab floats).
// Stage 1: Grid 256 by n * chunks, threadgroup 256. p: vocab, chunks
kernel void qwargp(device const float *lg [[buffer(0)]], device uint *part [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[8];
  threadgroup uint pi[8];
  uint V = p[0], chunks = p[1];
  uint g = gt.y;
  uint row = g / chunks, chunk = g % chunks;
  uint cl = (V + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(V, lo + cl);
  const device float *lp = lg + ulong(row) * V;
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float v = lp[j];
    if (v > best) { best = v; bi = j; }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0u) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0u) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1u; q < 8u; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[g * 2u] = as_type<uint>(bv);
    part[g * 2u + 1u] = bj;
  }
}
// Stage 2: Grid 32 by n, threadgroup 32. p: chunks
kernel void qwargr(device const uint *part [[buffer(0)]], device uint *picks [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                   uint li [[thread_index_in_simdgroup]]) {
  uint chunks = p[0];
  uint row = gt.y;
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint c = li; c < chunks; c += 32u) {
    uint g = row * chunks + c;
    float v = as_type<float>(part[g * 2u]);
    uint idx = part[g * 2u + 1u];
    if (v > best || (v == best && idx < bi)) { best = v; bi = idx; }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0u) picks[row] = mi;
}
// qwqk for P positions. p: hd, heads, eps, pos0, theta, kvh, MP, scale
kernel void qwqkb(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                  device const ushort *wq [[buffer(2)]], device const ushort *wk [[buffer(3)]],
                  device float *q [[buffer(4)]], device float *keys [[buffer(5)]],
                  device half *keys16 [[buffer(6)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, heads = p[1], kvh = p[5], per = heads + kvh;
  uint pp = t.y / per, g = t.y % per;
  bool isq = g < heads;
  uint hi = isq ? g : g - heads;
  const device float *v = (isq ? qraw + pp * heads * hd : kraw + pp * kvh * hd) + hi * hd;
  const device ushort *w = isq ? wq : wk;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  float pos = float(p[3] + pp), scale = as_type<float>(p[7]);
  for (uint i = t.x; i < hf; i += 32) {
    float a = v[i] * r * bf(w[i]), b = v[i + hf] * r * bf(w[i + hf]);
    float ang = pos * pow(as_type<float>(p[4]), -float(i) / float(hf));
    float c = cos(ang), sn = sin(ang);
    float x0 = a * c - b * sn, x1 = a * sn + b * c;
    if (isq) {
      q[(pp * heads + hi) * hd + i] = x0 * scale;
      q[(pp * heads + hi) * hd + i + hf] = x1 * scale;
    } else {
      if (p[8] == 0) {
        device float *o = keys + (hi * p[6] + p[3] + pp) * hd;
        o[i] = x0;
        o[i + hf] = x1;
      }
      device half *o16 = keys16 + (hi * p[6] + p[3] + pp) * hd;
      o16[i] = half(x0);
      o16[i + hf] = half(x1);
    }
  }
}
// qwvals for P positions. p: hd, pos0, MP, kw (kvh * hd)
kernel void qwvalsb(device const float *vraw [[buffer(0)]], device float *values [[buffer(1)]],
                    device half *v16 [[buffer(2)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0], pp = i / p[3], j = i % p[3];
  if (p[4] == 0) values[((j / hd) * p[2] + p[1] + pp) * hd + j % hd] = vraw[i];
  v16[((j / hd) * p[2] + p[1] + pp) * hd + j % hd] = half(vraw[i]);
}
// sc[(pp * heads + head) * S + s] for the keys s up to pos0 + pp, minus
// infinity after: a thread a key (grid S by P * heads). qwscores's SIMD
// group a key is 32 threads for one dot of hd floats: at 10,000 keys a
// layer's scores were 10 million groups a batch and most of a long
// prompt's time (q57). (A thread a (key, key head) scoring the 8 query
// heads that share the key's row was slower: 438 ms for 327 over 320
// positions at 12,000 keys, and the step's tokens 17 a second for 50,
// q69.) The sum's order is not qwscores's (the last bits differ).
// p: S (pos0 + P), heads, hd, kvh, MP, pos0
kernel void qwscoresb(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                      device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], heads = p[1], hd = p[2];
  uint pp = t.y / heads, hq = t.y % heads, s = t.x, kh = hq / (heads / p[3]);
  if (s > p[5] + pp) {
    sc[t.y * S + s] = -INFINITY;
    return;
  }
  const device float *qh = q + t.y * hd;
  const device float *kr = k + (kh * p[4] + s) * hd;
  float4 acc = 0;
  for (uint i = 0; i < hd; i += 4) acc += ld4(qh + i) * ld4(kr + i);
  sc[t.y * S + s] = (acc.x + acc.y) + (acc.z + acc.w);
}
// The scores of a (position, head) made its softmax's terms in place:
// sc[s] = exp(sc[s] - max), and their sum to sums. qwattendb read the
// scores themselves and took the max and every exp again in each of a
// head's 16 groups: at 12,000 keys that was 61% of a prompt's read
// (q67). The terms and the sum's order are qwattendb's of before, so
// the values are. A SIMD group a (position, head). p: S
kernel void qwexpb(device float *sc [[buffer(0)]], device float *sums [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0];
  device float *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint i = t.x; i < S; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  for (uint i = t.x; i < S; i += 32) {
    float e = exp(row[i] - m);
    row[i] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  if (t.x == 0) sums[t.y] = sum;
}
// qwattend for P positions, from qwexpb's terms and sums (a key after
// a position has the term 0): a SIMD group 8 of a (position, key
// head)'s values, which loads a key's 8 values once for the heads / kvh
// query heads that share them (at most 16; a group a query head read
// them again for each: 6 GB a layer's batch at 12,000 keys, q67). Each
// head's sum is in qwattend's order. p as qwscoresb
kernel void qwattendb(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                      device float *out [[buffer(2)]], device const float *sums [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], heads = p[1], hd = p[2], kvh = p[3], q8 = hd / 8, G = heads / kvh;
  uint pp = t.y / (kvh * q8), r = t.y % (kvh * q8), kh = r / q8, d = (r % q8) * 8, base = pp * heads + kh * G;
  const device float *rows = sc + base * S;
  const device float *vh = v + kh * p[4] * hd + d;
  float4 a0[16], a1[16];
  for (uint j = 0; j < G; j++) { a0[j] = 0; a1[j] = 0; }
  for (uint i = t.x; i < S; i += 32) {
    float4 v0 = ld4(vh + i * hd), v1 = ld4(vh + i * hd + 4);
    for (uint j = 0; j < G; j++) {
      float e = rows[j * S + i];
      a0[j] += e * v0;
      a1[j] += e * v1;
    }
  }
  for (uint j = 0; j < G; j++) {
    float4 s0 = float4(simd_sum(a0[j].x), simd_sum(a0[j].y), simd_sum(a0[j].z), simd_sum(a0[j].w));
    float4 s1 = float4(simd_sum(a1[j].x), simd_sum(a1[j].y), simd_sum(a1[j].z), simd_sum(a1[j].w));
    if (t.x == 0) {
      float sum = sums[base + j];
      device float *o = out + (base + j) * hd + d;
      *(device packed_float4 *)o = packed_float4(s0 / sum);
      *(device packed_float4 *)(o + 4) = packed_float4(s1 / sum);
    }
  }
}
// qwattendb a SIMD group 8 of a (position, query head)'s values: the
// step's past 256 keys. One position is 64 groups in qwattendb's form
// and the GPU is left idle: the step's tokens at 12,000 keys were 17 a
// second for this form's 50 (q70). p as qwscoresb
kernel void qwattendh(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                      device float *out [[buffer(2)]], device const float *sums [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], heads = p[1], hd = p[2], q8 = hd / 8;
  uint pp = t.y / (heads * q8), r = t.y % (heads * q8), hq = r / q8, d = (r % q8) * 8, kh = hq / (heads / p[3]);
  const device float *row = sc + (pp * heads + hq) * S;
  const device float *vh = v + kh * p[4] * hd + d;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; i < S; i += 32) {
    float e = row[i];
    a0 += e * ld4(vh + i * hd);
    a1 += e * ld4(vh + i * hd + 4);
  }
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    float sum = sums[pp * heads + hq];
    device float *o = out + (pp * heads + hq) * hd + d;
    *(device packed_float4 *)o = packed_float4(a0 / sum);
    *(device packed_float4 *)(o + 4) = packed_float4(a1 / sum);
  }
}
// The router for P positions: idx[pp * K ..] and wt[pp * K ..]. p: E, K
kernel void qwrankb(device const float *sc [[buffer(0)]], device uint *idx [[buffer(1)]],
                    device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  // (a thread a (position, expert) walking the position's E scores: a
  // SIMD group each was 12 million threads a layer's batch of 2,944)
  uint E = p[0], pp = i / E, e = i % E;
  const device float *row = sc + pp * E;
  float mine = row[e];
  uint above = 0;
  for (uint o = 0; o < E; o++) { float v = row[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; }
  if (above < p[1]) { idx[pp * p[1] + above] = e; wt[pp * p[1] + above] = mine; }
}
// p: K
kernel void qwsoftb(device float *wt [[buffer(0)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[0];
  device float *w = wt + t.y * p[0];
  float v = in ? w[t.x] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  if (in) w[t.x] = ex / sum;
}
// qwxmlp8 for P positions (every pick has its slot: qwen.xo reads a
// layer's picks in before this runs). p: I, H, -, the layer's first
// place in tab, per, a slot's words
kernel void qwxmlpb(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *x [[buffer(24)]], device float *ff [[buffer(25)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], words = H / 8, grp = H / 64;
  uint pp = t.y / (8 * I), r = t.y % (8 * I), j = r / I, row = r % I;
  uint ex = idx[pp * 8 + j];
  uint slot = tab[p[3] + ex];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uint *wg, *wu;
  const device ushort *sg, *bg, *su, *bu;
  if (p[4] == 0) {
    wg = c0 + ex * I * words;
    wu = c1 + ex * I * words;
    sg = (const device ushort *)c3 + ex * I * grp;
    bg = (const device ushort *)c4 + ex * I * grp;
    su = (const device ushort *)c5 + ex * I * grp;
    bu = (const device ushort *)c6 + ex * I * grp;
  } else {
    wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
    wu = wg + I * words;
    sg = (const device ushort *)(wu + I * words + H * (I / 8));
    bg = sg + I * grp;
    su = bg + I * grp;
    bu = su + I * grp;
  }
  const device float *xp = x + pp * H;
  float a = simd_sum(qdot(wg + row * words, sg + row * grp, bg + row * grp, xp, words, t.x));
  float c = simd_sum(qdot(wu + row * words, su + row * grp, bu + row * grp, xp, words, t.x));
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}
// qwxdown8 for P positions. p: H, I, -, the layer's first place in tab,
// per, a slot's words
kernel void qwxdownb(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device const float *h [[buffer(26)]], device float *out [[buffer(27)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], words = I / 8, grp = I / 64, gw = H / 8, gg = H / 64;
  uint pp = t.y / H, g = t.y % H;
  const device uint *cs[22] = QW_POOLS;
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    uint ex = idx[pp * 8 + j];
    uint slot = tab[p[3] + ex];
    if (slot == 0xffffffffu) continue;
    const device uint *w;
    const device ushort *s, *b;
    if (p[4] == 0) {
      w = c2 + ex * H * words;
      s = (const device ushort *)c7 + ex * H * grp;
      b = (const device ushort *)c8 + ex * H * grp;
    } else {
      w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
      s = (const device ushort *)(w + H * words) + 4 * I * gg;
      b = s + H * grp;
    }
    acc += wt[pp * 8 + j] * qdot(w + g * words, s + g * grp, b + g * grp, ff + (pp * 8 + j) * I, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}
// out[i] = x[p[0] + i]: one position of a batch's
kernel void qwpick(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  out[i] = x[p[0] + i];
}

// A router quantised to 8 bits (Qwen3-Coder-30B-A3B's mlp.gate in
// mlx-community's 4 bit files: a word is 4 weights, a group of 64 is 16
// words). qwlin and qwlinb for such rows.
static inline float qdot8(const device uint *w, const device ushort *s, const device ushort *b,
                          const device float *y, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float4 y0 = ld4(y + i * 4);
    float4 wv = float4(float(v & 255), float((v >> 8) & 255), float((v >> 16) & 255), float(v >> 24));
    acc += bf(s[i / 16]) * dot(wv, y0) + bf(b[i / 16]) * ((y0.x + y0.y) + (y0.z + y0.w));
  }
  return acc;
}
kernel void qwlin8(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 4, grp = p[0] / 64, row = t.y;
  float a = simd_sum(qdot8(w + row * words, s + row * grp, b + row * grp, x, words, t.x));
  if (t.x == 0) out[row] = a;
}
kernel void qwlin8b(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint words = p[0] / 4, grp = p[0] / 64, pp = t.y / p[1], row = t.y % p[1];
  float a = simd_sum(qdot8(w + row * words, s + row * grp, b + row * grp, x + pp * p[0], words, t.x));
  if (t.x == 0) out[t.y] = a;
}

// The experts for a batch by matmul2d (run_many where an expert's three
// matrices unpacked for every expert of a layer fit a scratch buffer):
// the batch's picks are put in expert order (qwxsort, qwxcount), each
// pick's input gathered so (qwxgather), the picked experts' matrices
// unpacked to float32 once (qwxdeq), and a product run for each
// expert's block of picks (qwxmm), as mlx-lm sorts a batch's picks by
// expert before its gathered product. qwxmlpb and qwxdownb, a dot a
// (pick, row), were three quarters of a prompt's read once the dense
// products and the attention went to matmul2d (q87).
// ord[r]: the pick at sorted place r; plc[i]: pick i's place. p: N (picks)
kernel void qwxsort(device const uint *sel [[buffer(0)]], device uint *ord [[buffer(1)]],
                    device uint *plc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  uint e = sel[i], r = 0;
  for (uint o = 0; o < p[0]; o++) { uint eo = sel[o]; r += (eo < e || (eo == e && o < i)) ? 1 : 0; }
  ord[r] = i;
  plc[i] = r;
}
// tabl[e]: the first sorted place of expert e's picks; tabl[E + e]: how many. p: N, E
kernel void qwxcount(device const uint *sel [[buffer(0)]], device uint *tabl [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint c = 0, st = 0;
  for (uint o = 0; o < p[0]; o++) { uint eo = sel[o]; c += eo == e ? 1 : 0; st += eo < e ? 1 : 0; }
  tabl[e] = st;
  tabl[p[1] + e] = c;
}
// xg[r] = x[the position of the pick at place r]. p: H
kernel void qwxgather(device const float *x [[buffer(0)]], device const uint *ord [[buffer(1)]],
                      device float *xg [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  xg[i] = x[(ord[i / H] / 8) * H + i % H];
}
// Every picked expert's gate, up and down unpacked to float32, an
// expert after another (gate I by H, up I by H, down H by I), a thread a
// word. p: I, H, the layer's first place in tab, per, a slot's words, E
kernel void qwxdeq(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *tabl [[buffer(23)]],
                   device float *out [[buffer(24)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], gw = I * H / 8, gg = I * H / 64;
  // (p[6]: the first of the experts unpacked, a group of a layer's at a time)
  // (p[7], p[8]: the first and the count of the matrices unpacked, gate
  // and up for their products, then down for its own: out holds them an
  // expert after another)
  uint nm = p[8], e = p[6] + g / (nm * gw), rr = g % (nm * gw);
  uint mtx = p[7] + rr / gw, lw = rr % gw, r = mtx * gw + lw;
  if (tabl[p[5] + e] == 0) return;
  uint slot = tab[p[2] + e];
  if (slot == 0xffffffffu) return;
  const device uint *cs[22] = QW_POOLS;
  float sc, bi;
  uint v;
  if (p[3] == 0) {
    // (no pool: the layer's tensors as the files hold them, Qw.mapx)
    sc = bf(((const device ushort *)cs[3 + 2 * mtx])[e * gg + lw / 8]);
    bi = bf(((const device ushort *)cs[4 + 2 * mtx])[e * gg + lw / 8]);
    v = cs[mtx][e * gw + lw];
  } else {
    const device uint *base = cs[slot / p[3]] + (slot % p[3]) * p[4];
    const device ushort *sb = (const device ushort *)(base + 3 * gw);
    sc = bf(sb[(2 * mtx) * gg + lw / 8]);
    bi = bf(sb[(2 * mtx + 1) * gg + lw / 8]);
    v = base[r];
  }
  device packed_float4 *o = (device packed_float4 *)(out + g * 8);
  o[0] = nib4(v) * sc + bi;
  o[1] = nib4(v >> 16) * sc + bi;
}
// c[r][row] = W_e[row] . a[r] for the picks r of each expert e, by
// matmul2d (gemma.metal's pmmf with an expert's block of a and c and its
// matrix in w): a threadgroup a (tile of 64 rows, expert, tile of 32 of
// its picks). Run 128 threads a group, rows / 64 by E * TP groups.
// p: K, R, E, an expert's floats in w, the matrix's first float there, TP
kernel void qwxmm(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                  device float *c [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]) {
  uint e = p[6] + tg.y / p[5], pt = tg.y % p[5], cnt = tabl[p[2] + e];
  if (pt * 32 >= cnt) return;
  uint st = tabl[e];
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + st * p[0], dextents<int32_t, 2>(p[0], cnt));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + (e - p[6]) * p[3] + p[4], dextents<int32_t, 2>(p[0], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + st * p[1], dextents<int32_t, 2>(p[1], cnt));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
#else
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
#endif
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, pt * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, pt * 32);
  op.run(mA, mB, mC);
}
// ff = silu(gate) * up
kernel void qwxact(device const float *gt [[buffer(0)]], device const float *up [[buffer(1)]],
                   device float *ff [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint i [[thread_position_in_grid]]) {
  float a = gt[i];
  ff[i] = a / (1.0f + exp(-a)) * up[i];
}
// out[pp] = h[pp] + sum over its 8 picks of wt * dd[the pick's place]. p: H
kernel void qwxscatter(device const float *dd [[buffer(0)]], device const uint *plc [[buffer(1)]],
                       device const float *wt [[buffer(2)]], device const float *h [[buffer(3)]],
                       device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                       uint i [[thread_position_in_grid]]) {
  uint H = p[0], pp = i / H, g = i % H;
  float acc = 0;
  for (uint j = 0; j < 8; j++) acc += wt[pp * 8 + j] * dd[plc[pp * 8 + j] * H + g];
  out[i] = h[i] + acc;
}

// qwemb with the ids in a buffer (a batch of 2,048 is over what the
// parameters hold). p: H
kernel void qwembb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                   device const uint *ids [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint i [[thread_position_in_grid]]) {
  uint H = p[0], row = ids[i / H], e = i % H;
  uint v = w[row * (H / 8) + e / 8];
  uint g = row * (H / 64) + e / 64;
  out[i] = float((v >> (4 * (e % 8))) & 15) * bf(s[g]) + bf(b[g]);
}

// gemma.metal's gsoftmax with one exp a score and no division: a row
// becomes its softmax's terms (0 for a key the position may not see) and
// their sum goes to sums; qwdivb divides the attention's output by it.
// gsoftmax took the exp twice and was as long as either of the
// attention's products at 16,000 keys (q91). A SIMD group a row.
// p: S (keys), query heads a key head, the first position, n
kernel void qwsmb(device float *sc [[buffer(0)]], device float *sums [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], tq = t.y / p[1], pos = p[2] + tq % p[3];
  device float *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = t.x; c <= pos; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < S; c += 32) {
    float e = c <= pos ? exp(row[c] - m) : 0.0f;
    row[c] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  if (t.x == 0) sums[t.y] = sum;
}
// x[row] /= sums[row], a thread a value. p: the row width
kernel void qwdivb(device float *x [[buffer(0)]], device const float *sums [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  x[i] = x[i] / sums[i / p[0]];
}

// The batch's products in matmul2d's relaxed precision (MLX's mode),
// whatever XO_FAST is: gemma.metal's pmmf and pmmn and qwxmm above,
// relaxed, so that the step's kernels stay exact. And the attention's
// with the keys and values as bfloat (qwtobf's copies): half the bytes
// for the product to read.
#define QW_MM(NAME, BT, TRANS, BSLICE) \
kernel void NAME(device float *a [[buffer(0)]], device BT *w [[buffer(1)]], \
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]], \
                 uint3 tg [[threadgroup_position_in_grid]]) { \
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0])); \
  tensor<device BT, dextents<int32_t, 2>, tensor_inline> B(w + p[5], TRANS ? dextents<int32_t, 2>(p[2], p[1]) : dextents<int32_t, 2>(p[1], p[2])); \
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0])); \
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, TRANS, true); \
  matmul2d<desc, execution_simdgroups<4>> op; \
  auto mA = A.slice(0, tg.y * 32); \
  auto mB = BSLICE; \
  auto mC = C.slice(tg.x * 64, tg.y * 32); \
  op.run(mA, mB, mC); \
}
QW_MM(qwmmfr, float, true, B.slice(0, tg.x * 64))
QW_MM(qwmmnr, float, false, B.slice(tg.x * 64, 0))
QW_MM(qwmmfb, bfloat, true, B.slice(0, tg.x * 64))
QW_MM(qwmmnb, bfloat, false, B.slice(tg.x * 64, 0))
kernel void qwxmmr(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                   device float *c [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]) {
  uint e = p[6] + tg.y / p[5], pt = tg.y % p[5], cnt = tabl[p[2] + e];
  if (pt * 32 >= cnt) return;
  uint st = tabl[e];
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + st * p[0], dextents<int32_t, 2>(p[0], cnt));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + (e - p[6]) * p[3] + p[4], dextents<int32_t, 2>(p[0], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + st * p[1], dextents<int32_t, 2>(p[1], cnt));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, pt * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, pt * 32);
  op.run(mA, mB, mC);
}
// out = in rounded to bfloat, a thread 4 values
kernel void qwtobf(device const float *in [[buffer(0)]], device ushort *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  float4 v = ld4(in + i * 4);
  *(device packed_ushort4 *)(out + i * 4) = ushort4((as_type<uint4>(v) + 0x8000u) >> 16);
}

// The attention's scores as half (XO_QWEN_HALF): qwsmb's two passes over
// a sub-batch's scores were a gigabyte each way at 16,000 keys, the
// largest part of a long prompt's read once the products took bfloat
// keys and values (q94). The products with half scores, and qwsmb on them.
#define QW_MM3(NAME, AT, BT, CT, TRANS, BSLICE) \
kernel void NAME(device AT *a [[buffer(0)]], device BT *w [[buffer(1)]], \
                 device CT *c [[buffer(2)]], constant uint *p [[buffer(30)]], \
                 uint3 tg [[threadgroup_position_in_grid]]) { \
  tensor<device AT, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0])); \
  tensor<device BT, dextents<int32_t, 2>, tensor_inline> B(w + p[5], TRANS ? dextents<int32_t, 2>(p[2], p[1]) : dextents<int32_t, 2>(p[1], p[2])); \
  tensor<device CT, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0])); \
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, TRANS, true); \
  matmul2d<desc, execution_simdgroups<4>> op; \
  auto mA = A.slice(0, tg.y * 32); \
  auto mB = BSLICE; \
  auto mC = C.slice(tg.x * 64, tg.y * 32); \
  op.run(mA, mB, mC); \
}
// (matmul2d takes half scores out only from half or bfloat queries)
QW_MM3(qwmmfh, half, bfloat, half, true, B.slice(0, tg.x * 64))
QW_MM3(qwmmnh, half, bfloat, float, false, B.slice(tg.x * 64, 0))
kernel void qwsmh(device half *sc [[buffer(0)]], device float *sums [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], tq = t.y / p[1], pos = p[2] + tq % p[3];
  device half *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = t.x; c <= pos; c += 32) m = max(m, float(row[c]));
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < S; c += 32) {
    half e = c <= pos ? half(exp(float(row[c]) - m)) : half(0);
    row[c] = e;
    sum += float(e);
  }
  sum = simd_sum(sum);
  if (t.x == 0) sums[t.y] = sum;
}

// gemma.metal's qperm into key head order, the values written as half
// (the queries of qwmmfh). p: n, heads, key heads, head width
kernel void qwqpermh(device const float *src [[buffer(0)]], device half *dst [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], H = p[1], G = p[2], hd = p[3], hpg = H / G, d = i % hd, r = i / hd;
  uint g = r / (n * hpg), rem = r % (n * hpg);
  dst[i] = half(src[((rem / hpg) * H + g * hpg + rem % hpg) * hd + d]);
}

// The attention's two products for every key head in one run: a
// matmul2d run costs about a quarter of a millisecond whatever its
// size (the step's attention by 8 small ones a layer gave 9.6 tokens a
// second for 40, q98), and a batch made 32 a layer for its attention.
// The scores: A the queries in key head order (blk rows a key head), B
// a key head's keys (keys held of hd, the heads p[5] floats apart), C
// its block of the scores. A threadgroup a (tile of 64 keys, key head,
// tile of 32 queries): run 128 threads a group, tiles of keys by kvh *
// TA groups. p: blk, keys held, hd, -, TA, a key head's floats in B
#define QW_MMK(NAME, AT, BT, CT) \
kernel void NAME(device AT *a [[buffer(0)]], device BT *w [[buffer(1)]], \
                 device CT *c [[buffer(2)]], constant uint *p [[buffer(30)]], \
                 uint3 tg [[threadgroup_position_in_grid]]) { \
  uint kh = tg.y / p[4], ta = tg.y % p[4]; \
  tensor<device AT, dextents<int32_t, 2>, tensor_inline> A(a + kh * p[0] * p[2], dextents<int32_t, 2>(p[2], p[0])); \
  tensor<device BT, dextents<int32_t, 2>, tensor_inline> B(w + kh * p[5], dextents<int32_t, 2>(p[2], p[1])); \
  tensor<device CT, dextents<int32_t, 2>, tensor_inline> C(c + kh * p[0] * p[1], dextents<int32_t, 2>(p[1], p[0])); \
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true); \
  matmul2d<desc, execution_simdgroups<4>> op; \
  auto mA = A.slice(0, ta * 32); \
  auto mB = B.slice(0, tg.x * 64); \
  auto mC = C.slice(tg.x * 64, ta * 32); \
  op.run(mA, mB, mC); \
}
QW_MMK(qwmmkh, half, half, half)
QW_MMK(qwmmkr, float, float, float)
// The values: A a key head's block of the softmax's terms (blk rows of
// the keys held), B its values, C its block of the output (blk rows of
// hd). p: blk, hd, keys held, -, TA, a key head's floats in B
#define QW_MMV(NAME, AT, BT, CT) \
kernel void NAME(device AT *a [[buffer(0)]], device BT *w [[buffer(1)]], \
                 device CT *c [[buffer(2)]], constant uint *p [[buffer(30)]], \
                 uint3 tg [[threadgroup_position_in_grid]]) { \
  uint kh = tg.y / p[4], ta = tg.y % p[4]; \
  tensor<device AT, dextents<int32_t, 2>, tensor_inline> A(a + kh * p[0] * p[2], dextents<int32_t, 2>(p[2], p[0])); \
  tensor<device BT, dextents<int32_t, 2>, tensor_inline> B(w + kh * p[5], dextents<int32_t, 2>(p[1], p[2])); \
  tensor<device CT, dextents<int32_t, 2>, tensor_inline> C(c + kh * p[0] * p[1], dextents<int32_t, 2>(p[1], p[0])); \
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true); \
  matmul2d<desc, execution_simdgroups<4>> op; \
  auto mA = A.slice(0, ta * 32); \
  auto mB = B.slice(tg.x * 64, 0); \
  auto mC = C.slice(tg.x * 64, ta * 32); \
  op.run(mA, mB, mC); \
}
QW_MMV(qwmmvh, half, half, float)
QW_MMV(qwmmvr, float, float, float)

// out = in as half, a thread 4 values (the keys and values of the
// batch's attention: matmul2d on half by half)
kernel void qwtoh(device const float *in [[buffer(0)]], device half *out [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  float4 v = ld4(in + i * 4);
  *(device packed_half4 *)(out + i * 4) = packed_half4(half4(v));
}

// The batch's attention fused, as MLX's attention kernels do it
// (mlx/backend/metal/kernels/steel/attn: a block of queries walks the
// keys a tile at a time with a running softmax): no scores are kept. A
// threadgroup of 128 threads owns 32 rows of the queries in key head
// order (a (position, query head) each) and walks its key head's keys
// 64 at a time: the tile's scores by matmul2d into threadgroup memory;
// a thread a row takes the running max, rescales what it has by
// exp(old max - new max) and turns the scores into terms; the output
// tile (32 rows of hd, in threadgroup memory) is scaled a row by that
// factor and the terms times the tile's values added by matmul2d; at the
// end a row is divided by its sum. A key after a row's position has the
// term 0. The scores kept whole were 2.1 GB a layer's batch at 16,000
// keys, and writing and reading them five times was the attention's
// time (q99, q100). hd is 128. Run 128 threads a group, 1 by kvh * TA
// groups. p: blk (rows a key head), hd, query heads a key head, the
// first position, TA, a key head's floats in k and v
kernel void qwflash(device half *q [[buffer(0)]], device half *k [[buffer(1)]],
                    device half *v [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  // (32 rows a group, 256 keys a round, the scores held as half in
  // threadgroup memory; a row's four threads take 64 scores each, 4 at
  // a time, and share their maxima and sums through pmx and psm. The
  // output tile is a cooperative tensor: the values' product adds into
  // the threads' registers, a row's factor is applied there, and it is
  // stored once at the end. The queries, keys and values are half.)
  threadgroup half st[32 * 256];
  threadgroup float pmx[128];
  threadgroup float psm[128];
  threadgroup float fac[32];
  uint blk = p[0], hd = p[1], hpg = p[2], kh = tg.y / p[4], r0 = (tg.y % p[4]) * 32, KS = p[5];
  uint rows = min(32u, blk - r0);
  uint plast = p[3] + (r0 + rows - 1) / hpg, rounds = plast / 256 + 1;
  uint row = lid % 32, c0 = (lid / 32) * 64;
  bool live = row < rows;
  uint pos = p[3] + (r0 + min(row, rows - 1)) / hpg;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> Q(q + (kh * blk + r0) * hd, dextents<int32_t, 2>(hd, rows));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> Out(out + (kh * blk + r0) * hd, dextents<int32_t, 2>(hd, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> S(st, dextents<int32_t, 2>(256, rows));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> V0(v + kh * KS, dextents<int32_t, 2>(hd, 256));
  // (a round's scores in one product, 32 rows by 256 keys, and its
  // values' in one, 32 by hd: with 64 by 64 tiles the products'
  // registers were a quarter full, q118)
  constexpr auto d1 = matmul2d_descriptor(32, 256, 128, false, true, true);
  constexpr auto d2 = matmul2d_descriptor(32, 128, 256, false, false, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<d1, execution_simdgroups<4>> op1;
  matmul2d<d2, execution_simdgroups<4>> op2;
  auto o0 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) o0[i] = 0;
  }
  float mx = -INFINITY, sm = 0;
  threadgroup half *mine = st + row * 256 + c0;
  const float4 lane = float4(0, 1, 2, 3);
  for (uint kt = 0; kt < rounds; kt++) {
    uint k0 = kt * 256;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    tensor<device half, dextents<int32_t, 2>, tensor_inline> K(k + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op1.run(Q, K, S);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float lm = -INFINITY;
    float lim = float(pos) - float(k0 + c0);
    if (live) {
      float4 m4 = float4(-INFINITY);
      for (uint c = 0; c < 64; c += 4) {
        float4 sv = float4(*(threadgroup packed_half4 *)(mine + c));
        m4 = max(m4, select(float4(-INFINITY), sv, (lane + float(c)) <= lim));
      }
      lm = max(max(m4.x, m4.y), max(m4.z, m4.w));
    }
    pmx[lid] = lm;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float nm = max(max(mx, pmx[row]), max(max(pmx[row + 32], pmx[row + 64]), pmx[row + 96]));
    float f = live ? exp(mx - nm) : 1.0f, add = 0;
    if (live) {
      float4 a4 = 0;
      for (uint c = 0; c < 64; c += 4) {
        threadgroup packed_half4 *sp = (threadgroup packed_half4 *)(mine + c);
        half4 e = half4(select(float4(0), exp(float4(*sp) - nm), (lane + float(c)) <= lim));
        *sp = packed_half4(e);
        a4 += float4(e);
      }
      add = (a4.x + a4.y) + (a4.z + a4.w);
    }
    psm[lid] = add;
    if (lid < 32) fac[lid] = f;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    sm = sm * f + ((psm[row] + psm[row + 32]) + (psm[row + 64] + psm[row + 96]));
    mx = nm;
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
      if (o0.is_valid_element(i)) {
        auto id = o0.get_multidimensional_index(i);
        o0[i] *= fac[id[1]];
      }
    }
    tensor<device half, dextents<int32_t, 2>, tensor_inline> V(v + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op2.run(S, V, o0);
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 32) fac[lid] = live ? sm : 1.0f;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) {
      auto id = o0.get_multidimensional_index(i);
      o0[i] /= fac[id[1]];
    }
  }
  o0.store(Out);
}
// qwxsort and qwxcount by a table of which position picked which expert:
// a pick's place is its expert's first place plus the positions before
// its own that picked the expert (n loads a pick, where qwxsort compared
// it with all 8 n picks: 0.75 s of a 16,000 token prompt's read, q99).
// has[pp * E + e]: 1 where position pp picked e. p: E
kernel void qwxhas(device const uint *sel [[buffer(0)]], device uchar *has [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint pp = i / p[0], e = i % p[0];
  uchar h = 0;
  for (uint j = 0; j < 8; j++) h |= sel[pp * 8 + j] == e ? 1 : 0;
  has[i] = h;
}
// tabl[E + e]: the positions that picked e. p: n, E
kernel void qwxcnt(device const uchar *has [[buffer(0)]], device uint *tabl [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint c = 0;
  for (uint pp = 0; pp < p[0]; pp++) c += has[pp * p[1] + e];
  tabl[p[1] + e] = c;
}
// tabl[e]: the picks of the experts before e. p: E
kernel void qwxfirst(device uint *tabl [[buffer(0)]], constant uint *p [[buffer(30)]],
                     uint e [[thread_position_in_grid]]) {
  uint st = 0;
  for (uint o = 0; o < e; o++) st += tabl[p[0] + o];
  tabl[e] = st;
}
// p: E
kernel void qwxplace(device const uint *sel [[buffer(0)]], device const uchar *has [[buffer(1)]],
                     device const uint *tabl [[buffer(2)]], device uint *ord [[buffer(3)]],
                     device uint *plc [[buffer(4)]], constant uint *p [[buffer(30)]],
                     uint i [[thread_position_in_grid]]) {
  uint e = sel[i], pp = i / 8, r = tabl[e];
  for (uint o = 0; o < pp; o++) r += has[o * p[0] + e];
  ord[r] = i;
  plc[i] = r;
}

// The batch's dense and expert products on half (XO_QWEN_HMLP): the
// inputs copied to half, the weights unpacked to half, matmul2d half by
// half to float32, as the attention's (q105: its products 1.5 times
// faster so). qwxdeq, qwxgather, qwxmm, qwxact and gemma.metal's deq so.
kernel void qwdeqh(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device half *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint words = p[0] / 8, grp = (g / words) * (p[0] / 64) + (g % words) / 8;
  float sc = bf(s[grp]), bi = bf(b[grp]);
  uint v = w[g];
  device packed_half4 *o = (device packed_half4 *)(out + g * 8);
  o[0] = packed_half4(half4(nib4(v) * sc + bi));
  o[1] = packed_half4(half4(nib4(v >> 16) * sc + bi));
}
QW_MM3(qwmmhh, half, half, float, true, B.slice(0, tg.x * 64))
kernel void qwxgatherh(device const float *x [[buffer(0)]], device const uint *ord [[buffer(1)]],
                       device half *xg [[buffer(2)]], constant uint *p [[buffer(30)]],
                       uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  xg[i] = half(x[(ord[i / H] / 8) * H + i % H]);
}
kernel void qwxdeqh(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *tabl [[buffer(23)]],
                    device half *out [[buffer(24)]], constant uint *p [[buffer(30)]],
                    uint g [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], gw = I * H / 8, gg = I * H / 64;
  // (p[6]: the first of the experts unpacked, a group of a layer's at a time)
  // (p[7], p[8]: the first and the count of the matrices unpacked, gate
  // and up for their products, then down for its own: out holds them an
  // expert after another)
  uint nm = p[8], e = p[6] + g / (nm * gw), rr = g % (nm * gw);
  uint mtx = p[7] + rr / gw, lw = rr % gw, r = mtx * gw + lw;
  if (tabl[p[5] + e] == 0) return;
  uint slot = tab[p[2] + e];
  if (slot == 0xffffffffu) return;
  const device uint *cs[22] = QW_POOLS;
  float sc, bi;
  uint v;
  if (p[3] == 0) {
    // (no pool: the layer's tensors as the files hold them, Qw.mapx)
    sc = bf(((const device ushort *)cs[3 + 2 * mtx])[e * gg + lw / 8]);
    bi = bf(((const device ushort *)cs[4 + 2 * mtx])[e * gg + lw / 8]);
    v = cs[mtx][e * gw + lw];
  } else {
    const device uint *base = cs[slot / p[3]] + (slot % p[3]) * p[4];
    const device ushort *sb = (const device ushort *)(base + 3 * gw);
    sc = bf(sb[(2 * mtx) * gg + lw / 8]);
    bi = bf(sb[(2 * mtx + 1) * gg + lw / 8]);
    v = base[r];
  }
  device packed_half4 *o = (device packed_half4 *)(out + g * 8);
  o[0] = packed_half4(half4(nib4(v) * sc + bi));
  o[1] = packed_half4(half4(nib4(v >> 16) * sc + bi));
}
// (a tile of 64 picks by 128 rows a threadgroup: 32 by 64 left the
// product's registers half empty, 75.7 ms for 39.9 on the dense
// products, q118)
kernel void qwxmmh(device half *a [[buffer(0)]], device half *w [[buffer(1)]],
                   device float *c [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]) {
  uint e = p[6] + tg.y / p[5], pt = tg.y % p[5], cnt = tabl[p[2] + e];
  if (pt * 64 >= cnt) return;
  uint st = tabl[e];
  tensor<device half, dextents<int32_t, 2>, tensor_inline> A(a + st * p[0], dextents<int32_t, 2>(p[0], cnt));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> B(w + (e - p[6]) * p[3] + p[4], dextents<int32_t, 2>(p[0], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + st * p[1], dextents<int32_t, 2>(p[1], cnt));
  constexpr auto desc = matmul2d_descriptor(64, 128, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, pt * 64);
  auto mB = B.slice(0, tg.x * 128);
  auto mC = C.slice(tg.x * 128, pt * 64);
  op.run(mA, mB, mC);
}
kernel void qwxacth(device const float *gt [[buffer(0)]], device const float *up [[buffer(1)]],
                    device half *ff [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  float a = gt[i];
  ff[i] = half(a / (1.0f + exp(-a)) * up[i]);
}

// A router quantised to 8 bits unpacked to half (kept a layer, as the
// dense matrices: its dot a (position, row) was 16 ms of a batch's 970,
// q113). A thread a word of 4 weights. p: the row width
kernel void qwdeq8h(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device half *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint words = p[0] / 4, grp = (g / words) * (p[0] / 64) + (g % words) / 16;
  float sc = bf(s[grp]), bi = bf(b[grp]);
  uint v = w[g];
  float4 f = float4(float(v & 255), float((v >> 8) & 255), float((v >> 16) & 255), float(v >> 24)) * sc + bi;
  *(device packed_half4 *)(out + g * 4) = packed_half4(half4(f));
}
// The positions before each block of 64 that picked each expert:
// blk[(pp / 64) * E + e], so that a pick's place is its expert's first
// place, its block's count and the positions of its own block before
// it (qwxplace walked every position before the pick's: 26 ms of a
// batch's 970, and qwxcnt's a thread an expert 27, q113).
// A thread a (block, expert). p: n, E
kernel void qwxblk(device const uchar *has [[buffer(0)]], device uint *blk [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint E = p[1], b = i / E, e = i % E, c = 0;
  for (uint pp = b * 64; pp < min(p[0], b * 64 + 64); pp++) c += has[pp * E + e];
  blk[i] = c;
}
// blk made running: blk[b * E + e] = the picks of e in the blocks before
// b; tabl[E + e] the count in all. A thread an expert. p: blocks, E
kernel void qwxrun(device uint *blk [[buffer(0)]], device uint *tabl [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint acc = 0;
  for (uint b = 0; b < p[0]; b++) { uint c = blk[b * p[1] + e]; blk[b * p[1] + e] = acc; acc += c; }
  tabl[p[1] + e] = acc;
}
// p: E
kernel void qwxplace2(device const uint *sel [[buffer(0)]], device const uchar *has [[buffer(1)]],
                      device const uint *tabl [[buffer(2)]], device uint *ord [[buffer(3)]],
                      device uint *plc [[buffer(4)]], device const uint *blk [[buffer(5)]],
                      constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint e = sel[i], pp = i / 8, r = tabl[e] + blk[(pp / 64) * p[0] + e];
  for (uint o = (pp / 64) * 64; o < pp; o++) r += has[o * p[0] + e];
  ord[r] = i;
  plc[i] = r;
}

// A half copy of the cache's rows of positions p[1] to p[1] + p[2] - 1
// (every key head's): the fused attention reads keys and values as
// half. A thread 4 values. p: hd, the first position, how many, MP, kvh
kernel void qwmir(device const float *src [[buffer(0)]], device half *dst [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0], per = p[2] * hd, e = i * 4, kh = e / per, r = e % per;
  uint at = (kh * p[3] + p[1] + r / hd) * hd + r % hd;
  *(device packed_half4 *)(dst + at) = packed_half4(half4(ld4(src + at)));
}
// The step's attention at a long context: qwflash for one position's
// query heads, a threadgroup a (segment of the keys, key head), so that
// 16,000 keys are 32 groups a key head side by side and not one group
// walking them all. A group leaves its rows' running max and sum and
// the output so far (unscaled) for qwflmerge. A thread a key and a
// group a head's 8 values gave 40 tokens a second at 16,000 keys where
// mlx-lm gives 130 (q80). Run 128 threads a group, segments by kvh
// groups. p: query heads a key head (at most 32), hd, the position,
// keys a segment (a multiple of 256), a key head's values in k and v,
// the segments
kernel void qwflseg(device half *q [[buffer(0)]], device half *k [[buffer(1)]],
                    device half *v [[buffer(2)]], device float *po [[buffer(3)]],
                    device float *pm [[buffer(4)]], device float *ps [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  threadgroup half st[32 * 256];
  threadgroup float pmx[128];
  threadgroup float psm[128];
  threadgroup float fac[32];
  uint rows = p[0], hd = p[1], pos = p[2], seg = tg.x, kh = tg.y, KS = p[4];
  uint kb = seg * p[3];
  uint rounds = kb > pos ? 0 : min(p[3] / 256, (pos - kb) / 256 + 1);
  uint row = lid % 32, c0 = (lid / 32) * 64;
  bool live = row < rows;
  uint slot = (kh * p[5] + seg) * rows;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> Q(q + kh * rows * hd, dextents<int32_t, 2>(hd, rows));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> Out(po + slot * hd, dextents<int32_t, 2>(hd, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> S(st, dextents<int32_t, 2>(256, rows));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> V0(v + kh * KS, dextents<int32_t, 2>(hd, 256));
  // (a round's scores in one product, 32 rows by 256 keys, and its
  // values' in one, 32 by hd: with 64 by 64 tiles the products'
  // registers were a quarter full, q118)
  constexpr auto d1 = matmul2d_descriptor(32, 256, 128, false, true, true);
  constexpr auto d2 = matmul2d_descriptor(32, 128, 256, false, false, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<d1, execution_simdgroups<4>> op1;
  matmul2d<d2, execution_simdgroups<4>> op2;
  auto o0 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) o0[i] = 0;
  }
  float mx = -INFINITY, sm = 0;
  threadgroup half *mine = st + row * 256 + c0;
  const float4 lane = float4(0, 1, 2, 3);
  for (uint kt = 0; kt < rounds; kt++) {
    uint k0 = kb + kt * 256;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    tensor<device half, dextents<int32_t, 2>, tensor_inline> K(k + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op1.run(Q, K, S);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float lm = -INFINITY;
    float lim = float(pos) - float(k0 + c0);
    if (live) {
      float4 m4 = float4(-INFINITY);
      for (uint c = 0; c < 64; c += 4) {
        float4 sv = float4(*(threadgroup packed_half4 *)(mine + c));
        m4 = max(m4, select(float4(-INFINITY), sv, (lane + float(c)) <= lim));
      }
      lm = max(max(m4.x, m4.y), max(m4.z, m4.w));
    }
    pmx[lid] = lm;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float nm = max(max(mx, pmx[row]), max(max(pmx[row + 32], pmx[row + 64]), pmx[row + 96]));
    float f = live ? exp(mx - nm) : 1.0f, add = 0;
    if (live) {
      float4 a4 = 0;
      for (uint c = 0; c < 64; c += 4) {
        threadgroup packed_half4 *sp = (threadgroup packed_half4 *)(mine + c);
        half4 e = half4(select(float4(0), exp(float4(*sp) - nm), (lane + float(c)) <= lim));
        *sp = packed_half4(e);
        a4 += float4(e);
      }
      add = (a4.x + a4.y) + (a4.z + a4.w);
    }
    psm[lid] = add;
    if (lid < 32) fac[lid] = f;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    sm = sm * f + ((psm[row] + psm[row + 32]) + (psm[row + 64] + psm[row + 96]));
    mx = nm;
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
      if (o0.is_valid_element(i)) {
        auto id = o0.get_multidimensional_index(i);
        o0[i] *= fac[id[1]];
      }
    }
    tensor<device half, dextents<int32_t, 2>, tensor_inline> V(v + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op2.run(S, V, o0);
  }
  if (lid < rows) { pm[slot + lid] = mx; ps[slot + lid] = sm; }
  o0.store(Out);
}
// out[head] = the segments' outputs joined: each scaled by exp(its max
// - the max of all), over the sums scaled so. A thread 4 values of a
// head. p: heads, hd, query heads a key head, the segments
kernel void qwflmerge(device const float *po [[buffer(0)]], device const float *pm [[buffer(1)]],
                      device const float *ps [[buffer(2)]], device float *out [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[1], hpg = p[2], segs = p[3], r = i / (hd / 4), d = (i % (hd / 4)) * 4;
  uint kh = r / hpg, j = r % hpg;
  float M = -INFINITY;
  for (uint s = 0; s < segs; s++) M = max(M, pm[(kh * segs + s) * hpg + j]);
  float4 num = 0;
  float den = 0;
  for (uint s = 0; s < segs; s++) {
    uint at = (kh * segs + s) * hpg + j;
    float w = exp(pm[at] - M);
    den += w * ps[at];
    num += w * ld4(po + at * hd + d);
  }
  *(device packed_float4 *)(out + r * hd + d) = packed_float4(num / den);
}

// qwmmhh with other tiles (a probe, XO_QWEN_TILE): M positions by N rows a threadgroup of G SIMD groups.
#define QW_MMT(NAME, M, N, G) \
kernel void NAME(device half *a [[buffer(0)]], device half *w [[buffer(1)]], \
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]], \
                 uint3 tg [[threadgroup_position_in_grid]]) { \
  tensor<device half, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0])); \
  tensor<device half, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1])); \
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0])); \
  constexpr auto desc = matmul2d_descriptor(M, N, static_cast<int>(dynamic_extent), false, true, true); \
  matmul2d<desc, execution_simdgroups<G>> op; \
  auto mA = A.slice(0, tg.y * M); \
  auto mB = B.slice(0, tg.x * N); \
  auto mC = C.slice(tg.x * N, tg.y * M); \
  op.run(mA, mB, mC); \
}
QW_MMT(qwmmt1, 64, 64, 4)
QW_MMT(qwmmt2, 32, 128, 4)
QW_MMT(qwmmt3, 64, 128, 4)
QW_MMT(qwmmt4, 64, 64, 8)
QW_MMT(qwmmt5, 16, 64, 4)
QW_MMT(qwmmt6, 32, 32, 4)
QW_MMT(qwmmt7, 32, 64, 2)
QW_MMT(qwmmt8, 64, 128, 8)

// The step's runs fused: a run costs about 10 us whatever it does
// (qwlin's 24,100 runs took 12.3 us each, the small ones too, q29), and
// a layer made 16.
// qwlin for q, k and v in one run: the rows q's, then k's, then v's.
// p: k (x's width), q's rows, k's (and v's) rows
kernel void qwlin3(device const uint *wq [[buffer(0)]], device const ushort *sq [[buffer(1)]], device const ushort *bq [[buffer(2)]],
                   device const uint *wk [[buffer(3)]], device const ushort *sk [[buffer(4)]], device const ushort *bk [[buffer(5)]],
                   device const uint *wv [[buffer(6)]], device const ushort *sv [[buffer(7)]], device const ushort *bv [[buffer(8)]],
                   device const float *x [[buffer(9)]], device float *qraw [[buffer(10)]],
                   device float *kraw [[buffer(11)]], device float *vraw [[buffer(12)]],
                   device const uint *halt [[buffer(13)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  if (row < p[1]) {
    float a = simd_sum(qdot(wq + row * words, sq + row * grp, bq + row * grp, x, words, t.x));
    if (t.x == 0) qraw[row] = a;
  } else if (row < p[1] + p[2]) {
    row -= p[1];
    float a = simd_sum(qdot(wk + row * words, sk + row * grp, bk + row * grp, x, words, t.x));
    if (t.x == 0) kraw[row] = a;
  } else {
    row -= p[1] + p[2];
    float a = simd_sum(qdot(wv + row * words, sv + row * grp, bv + row * grp, x, words, t.x));
    if (t.x == 0) vraw[row] = a;
  }
}
// qwqk and qwvals in one run: after the queries' and keys' heads, a SIMD
// group a value head copying it into the cache (and its half copy).
// p: qwqk's
kernel void qwqkv(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                  device const ushort *wq [[buffer(2)]], device const ushort *wk [[buffer(3)]],
                  device float *q [[buffer(4)]], device float *keys [[buffer(5)]],
                  device half *keys16 [[buffer(6)]], device half *q16 [[buffer(7)]],
                  device const float *vraw [[buffer(8)]], device float *values [[buffer(9)]],
                  device half *v16 [[buffer(10)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, heads = p[1];
  if (t.y >= heads + p[5]) {
    uint vh = t.y - heads - p[5];
    for (uint i = t.x; i < hd; i += 32) {
      float val = vraw[vh * hd + i];
      // (p[8] not 0: the cache is the half copies alone)
      if (p[8] == 0) values[(vh * p[6] + p[3]) * hd + i] = val;
      v16[(vh * p[6] + p[3]) * hd + i] = half(val);
    }
    return;
  }
  bool isq = t.y < heads;
  uint hi = isq ? t.y : t.y - heads;
  const device float *v = (isq ? qraw : kraw) + hi * hd;
  const device ushort *w = isq ? wq : wk;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  float pos = float(p[3]), scale = as_type<float>(p[7]);
  for (uint i = t.x; i < hf; i += 32) {
    float a = v[i] * r * bf(w[i]), b = v[i + hf] * r * bf(w[i + hf]);
    float ang = pos * pow(as_type<float>(p[4]), -float(i) / float(hf));
    float c = cos(ang), sn = sin(ang);
    float x0 = a * c - b * sn, x1 = a * sn + b * c;
    if (isq) {
      q[hi * hd + i] = x0 * scale;
      q[hi * hd + i + hf] = x1 * scale;
      q16[hi * hd + i] = half(x0 * scale);
      q16[hi * hd + i + hf] = half(x1 * scale);
    } else {
      if (p[8] == 0) {
        device float *o = keys + (hi * p[6] + p[3]) * hd;
        o[i] = x0;
        o[i + hf] = x1;
      }
      device half *o16 = keys16 + (hi * p[6] + p[3]) * hd;
      o16[i] = half(x0);
      o16[i + hf] = half(x1);
    }
  }
}
// qwadd and qwrms1 in one run: h = x + o, out = RMSNorm(h) with w.
// p: H (at most 4,096), eps
kernel void qwaddrms(device const float *x [[buffer(0)]], device const float *o [[buffer(1)]],
                     device const ushort *w [[buffer(2)]], device float *h [[buffer(3)]],
                     device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                     constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]]) {
  if (halt[0] != 0) return;
  threadgroup float d[1024];
  threadgroup float rr[1];
  uint H = p[0];
  bool in = lid * 4 < H;
  float4 v = in ? ld4(x + lid * 4) + ld4(o + lid * 4) : float4(0);
  if (in) *(device packed_float4 *)(h + lid * 4) = packed_float4(v);
  d[lid] = dot(v, v);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 32) {
    float s = 0;
    for (uint i = lid; i * 4 < H; i += 32) s += d[i];
    s = simd_sum(s);
    if (lid == 0) rr[0] = rsqrt(s / float(H) + as_type<float>(p[1]));
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (in) *(device packed_float4 *)(out + lid * 4) = packed_float4(v * rr[0] * qwbf4(w + lid * 4));
}

// A value written to each 16 KB page of a buffer (its own first value):
// a scratch buffer's pages are made on their first use, and a first
// prompt paid for gigabytes of them (q128, q129: 658 ms for 3,008
// tokens where the read itself is 393). A thread a page.
kernel void qwtouch(device float *b [[buffer(0)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  b[i * 4096] = b[i * 4096];
}

// The default mode's step with the norms inside their readers (a run
// costs about 10 us whatever it does; not qwrms1's sum to the last
// bit): a row's SIMD group takes the sum of squares of x as it reads
// it, x times the norm's weights its operand, the row's dot scaled by
// the root after. qwlin3n is qwlin3 on the residual, qwlinadd the
// output projection added to the residual in place of qwadd, qwgaten
// the router and qwxmlp8n the experts on the residual after attention.
static inline float qndots(const device uint *w, const device ushort *s, const device ushort *b,
                           const device float *y, const device ushort *nw, uint words, uint lane, thread float &ss) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float4 r0 = ld4(y + i * 8), r1 = ld4(y + i * 8 + 4);
    ss += dot(r0, r0) + dot(r1, r1);
    float4 y0 = r0 * qwbf4(nw + i * 8), y1 = r1 * qwbf4(nw + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[i / 8]) * d + bf(b[i / 8]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}
static inline float qndot4(const device uint *w, const device ushort *s, const device ushort *b,
                           const device float *y, const device ushort *nw, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float4 y0 = ld4(y + i * 8) * qwbf4(nw + i * 8), y1 = ld4(y + i * 8 + 4) * qwbf4(nw + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[i / 8]) * d + bf(b[i / 8]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}
kernel void qwlin3n(device const uint *wq [[buffer(0)]], device const ushort *sq [[buffer(1)]], device const ushort *bq [[buffer(2)]],
                    device const uint *wk [[buffer(3)]], device const ushort *sk [[buffer(4)]], device const ushort *bk [[buffer(5)]],
                    device const uint *wv [[buffer(6)]], device const ushort *sv [[buffer(7)]], device const ushort *bv [[buffer(8)]],
                    device const float *x [[buffer(9)]], device float *qraw [[buffer(10)]],
                    device float *kraw [[buffer(11)]], device float *vraw [[buffer(12)]],
                    device const uint *halt [[buffer(13)]], device const ushort *nw [[buffer(14)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float ss = 0, a;
  if (row < p[1]) {
    a = qndots(wq + row * words, sq + row * grp, bq + row * grp, x, nw, words, t.x, ss);
  } else if (row < p[1] + p[2]) {
    row -= p[1];
    a = qndots(wk + row * words, sk + row * grp, bk + row * grp, x, nw, words, t.x, ss);
  } else {
    row -= p[1] + p[2];
    a = qndots(wv + row * words, sv + row * grp, bv + row * grp, x, nw, words, t.x, ss);
  }
  a = simd_sum(a) * rsqrt(simd_sum(ss) / float(p[0]) + as_type<float>(p[3]));
  if (t.x == 0) {
    if (t.y < p[1]) qraw[row] = a;
    else if (t.y < p[1] + p[2]) kraw[row] = a;
    else vraw[row] = a;
  }
}
kernel void qwlinadd(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                     device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                     device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                     device const uint *halt [[buffer(6)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float a = simd_sum(qdot(w + row * words, s + row * grp, b + row * grp, x, words, t.x));
  if (t.x == 0) out[row] = res[row] + a;
}
kernel void qwgaten(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                    device const ushort *nw [[buffer(6)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint H = p[0], row = t.y;
  float ss = 0, acc = 0;
  if (p[2] != 0) {
    uint words = H / 4, grp = H / 64;
    const device uint *wr = w + row * words;
    const device ushort *sr = s + row * grp, *br = b + row * grp;
    for (uint i = t.x; i < words; i += 32) {
      uint v = wr[i];
      float4 r0 = ld4(x + i * 4);
      ss += dot(r0, r0);
      float4 y0 = r0 * qwbf4(nw + i * 4);
      float4 wv = float4(float(v & 255), float((v >> 8) & 255), float((v >> 16) & 255), float(v >> 24));
      acc += bf(sr[i / 16]) * dot(wv, y0) + bf(br[i / 16]) * ((y0.x + y0.y) + (y0.z + y0.w));
    }
  } else {
    uint words = H / 8, grp = H / 64;
    acc = qndots(w + row * words, s + row * grp, b + row * grp, x, nw, words, t.x, ss);
  }
  float a = simd_sum(acc) * rsqrt(simd_sum(ss) / float(H) + as_type<float>(p[1]));
  if (t.x == 0) out[row] = a;
}
kernel void qwxmlp8n(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *x [[buffer(24)]], device float *ff [[buffer(25)]], device const uint *halt [[buffer(26)]],
                     device const ushort *nw [[buffer(27)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint I = p[0], H = p[1], words = H / 8, grp = H / 64, j = t.y / I, row = t.y % I;
  uint ex = idx[p[2] + j];
  uint slot = tab[p[3] + ex];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[4] 0: no pool, the layer's nine tensors as the model's files
  // hold them are c0 to c8, an expert's rows at its index, Qw.mapx)
  const device uint *wg, *wu;
  const device ushort *sg, *bg, *su, *bu;
  if (p[4] == 0) {
    wg = c0 + ex * I * words;
    wu = c1 + ex * I * words;
    sg = (const device ushort *)c3 + ex * I * grp;
    bg = (const device ushort *)c4 + ex * I * grp;
    su = (const device ushort *)c5 + ex * I * grp;
    bu = (const device ushort *)c6 + ex * I * grp;
  } else {
    wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
    wu = wg + I * words;
    sg = (const device ushort *)(wu + I * words + H * (I / 8));
    bg = sg + I * grp;
    su = bg + I * grp;
    bu = su + I * grp;
  }
  float ss = 0;
  float a = simd_sum(qndots(wg + row * words, sg + row * grp, bg + row * grp, x, nw, words, t.x, ss));
  float c = simd_sum(qndot4(wu + row * words, su + row * grp, bu + row * grp, x, nw, words, t.x));
  float r = rsqrt(simd_sum(ss) / float(H) + as_type<float>(p[6]));
  a *= r;
  c *= r;
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}

// qwscores and qwattend on the half copies of the keys and values (the
// cache kept as half alone, Qw.h16: up to Q_KEYS keys the fused kernel's
// segment and merge were 0.65 ms a token more than these two, q163).
static inline float4 ldh4(const device half *p) { return float4(*(const device packed_half4 *)p); }
kernel void qwscores16(device const float *q [[buffer(0)]], device const half *k [[buffer(1)]],
                       device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                       uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hq = t.y / S, s = t.y % S, hd = p[2], kh = hq / (p[1] / p[3]);
  const device float *qh = q + hq * hd;
  const device half *kr = k + (kh * p[4] + s) * hd;
  float d = 0;
  for (uint i = t.x * 4; i < hd; i += 128) d += dot(ld4(qh + i), ldh4(kr + i));
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
kernel void qwattend16(device const float *sc [[buffer(0)]], device const half *v [[buffer(1)]],
                       device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                       uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, kh = hq / (p[1] / p[3]);
  const device float *row = sc + hq * S;
  const device half *vh = v + kh * p[4] * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; i < S; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; i < S; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    a0 += e * ldh4(vh + i * hd);
    a1 += e * ldh4(vh + i * hd + 4);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    *(device packed_float4 *)(out + hq * hd + d) = packed_float4(a0 / sum);
    *(device packed_float4 *)(out + hq * hd + d + 4) = packed_float4(a1 / sum);
  }
}

// qwxacth for the picks of experts p[1] to p[2] alone (a layer's experts
// are unpacked a group at a time, and each group's gate and up rows are
// new: every pick's rows each time was 0.24 s of a 15,986 token prompt
// with 4 groups, q197). tabl holds the experts' first rows and counts.
kernel void qwxacthg(device const float *gt [[buffer(0)]], device const float *up [[buffer(1)]],
                     device half *ff [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint r = i / p[0];
  if (r < tabl[p[1]] || r >= tabl[p[2]] + tabl[p[3] + p[2]]) return;
  float a = gt[i];
  ff[i] = half(a / (1.0f + exp(-a)) * up[i]);
}

// The experts' products, activation and weighted sum with the picks'
// gate, up and down rows kept as half (Qw.xhalf: they were float32, 114
// KB a position of a batch's 253; XO_QWEN_XHALF=0). qwxmmh2 is qwxmmh
// with a half output, qwxacthg2 and qwxscatterh read half rows.
kernel void qwxmmh2(device half *a [[buffer(0)]], device half *w [[buffer(1)]],
                   device half *c [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]) {
  uint e = p[6] + tg.y / p[5], pt = tg.y % p[5], cnt = tabl[p[2] + e];
  if (pt * 64 >= cnt) return;
  uint st = tabl[e];
  tensor<device half, dextents<int32_t, 2>, tensor_inline> A(a + st * p[0], dextents<int32_t, 2>(p[0], cnt));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> B(w + (e - p[6]) * p[3] + p[4], dextents<int32_t, 2>(p[0], p[1]));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> C(c + st * p[1], dextents<int32_t, 2>(p[1], cnt));
  constexpr auto desc = matmul2d_descriptor(64, 128, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, pt * 64);
  auto mB = B.slice(0, tg.x * 128);
  auto mC = C.slice(tg.x * 128, pt * 64);
  op.run(mA, mB, mC);
}

kernel void qwxacthg2(device const half *gt [[buffer(0)]], device const half *up [[buffer(1)]],
                      device half *ff [[buffer(2)]], device const uint *tabl [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint r = i / p[0];
  if (r < tabl[p[1]] || r >= tabl[p[2]] + tabl[p[3] + p[2]]) return;
  float a = float(gt[i]);
  ff[i] = half(a / (1.0f + exp(-a)) * float(up[i]));
}
kernel void qwxscatterh(device const half *dd [[buffer(0)]], device const uint *plc [[buffer(1)]],
                        device const float *wt [[buffer(2)]], device const float *h [[buffer(3)]],
                        device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                        uint i [[thread_position_in_grid]]) {
  uint H = p[0], pp = i / H, g = i % H;
  float acc = 0;
  for (uint j = 0; j < 8; j++) acc += wt[pp * 8 + j] * float(dd[plc[pp * 8 + j] * H + g]);
  out[i] = h[i] + acc;
}

// The experts as 2 bit codes (task #934: a model whose experts are packed
// 16 codes a word, as MLX packs 2 bit weights, the scales and biases a
// group of 64 as before; mapped tensors only). q2dot and its forms are
// qdot's on such rows; qwxmlp8n2, qwxdown82 and qwxdeqh2 are qwxmlp8n,
// qwxdown8 and qwxdeqh reading them.
static inline float4 two4(uint v) { return float4((uint4(v) >> uint4(0, 2, 4, 6)) & 3); }
static inline float q2dot(const device uint *w, const device ushort *s, const device ushort *b,
                          const device float *y, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float d = 0, t = 0;
    for (uint q = 0; q < 4; q++) {
      float4 yy = ld4(y + i * 16 + q * 4);
      d += dot4(two4(v >> (8 * q)), yy);
      t += sum4(yy);
    }
    acc += bf(s[i / 4]) * d + bf(b[i / 4]) * t;
  }
  return acc;
}
static inline float q2ndots(const device uint *w, const device ushort *s, const device ushort *b,
                            const device float *y, const device ushort *nw, uint words, uint lane, thread float &ss) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float d = 0, t = 0;
    for (uint q = 0; q < 4; q++) {
      float4 r = ld4(y + i * 16 + q * 4);
      ss += dot(r, r);
      float4 yy = r * qwbf4(nw + i * 16 + q * 4);
      d += dot4(two4(v >> (8 * q)), yy);
      t += sum4(yy);
    }
    acc += bf(s[i / 4]) * d + bf(b[i / 4]) * t;
  }
  return acc;
}
static inline float q2ndot4(const device uint *w, const device ushort *s, const device ushort *b,
                            const device float *y, const device ushort *nw, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float d = 0, t = 0;
    for (uint q = 0; q < 4; q++) {
      float4 yy = ld4(y + i * 16 + q * 4) * qwbf4(nw + i * 16 + q * 4);
      d += dot4(two4(v >> (8 * q)), yy);
      t += sum4(yy);
    }
    acc += bf(s[i / 4]) * d + bf(b[i / 4]) * t;
  }
  return acc;
}
kernel void qwxmlp8n2(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *x [[buffer(24)]], device float *ff [[buffer(25)]], device const uint *halt [[buffer(26)]],
                     device const ushort *nw [[buffer(27)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint I = p[0], H = p[1], words = H / 16, grp = H / 64, j = t.y / I, row = t.y % I;
  uint ex = idx[p[2] + j];
  uint slot = tab[p[3] + ex];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[4] 0: no pool, the layer's nine tensors as the model's files
  // hold them are c0 to c8, an expert's rows at its index, Qw.mapx)
  const device uint *wg, *wu;
  const device ushort *sg, *bg, *su, *bu;
  if (p[4] == 0) {
    wg = c0 + ex * I * words;
    wu = c1 + ex * I * words;
    sg = (const device ushort *)c3 + ex * I * grp;
    bg = (const device ushort *)c4 + ex * I * grp;
    su = (const device ushort *)c5 + ex * I * grp;
    bu = (const device ushort *)c6 + ex * I * grp;
  } else {
    wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
    wu = wg + I * words;
    sg = (const device ushort *)(wu + I * words + H * (I / 16));
    bg = sg + I * grp;
    su = bg + I * grp;
    bu = su + I * grp;
  }
  float ss = 0;
  float a = simd_sum(q2ndots(wg + row * words, sg + row * grp, bg + row * grp, x, nw, words, t.x, ss));
  float c = simd_sum(q2ndot4(wu + row * words, su + row * grp, bu + row * grp, x, nw, words, t.x));
  float r = rsqrt(simd_sum(ss) / float(H) + as_type<float>(p[6]));
  a *= r;
  c *= r;
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}
kernel void qwxdown82(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device const float *h [[buffer(26)]], device float *out [[buffer(27)]],
                     device uint *halt [[buffer(28)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint H = p[0], I = p[1], words = I / 16, grp = I / 64, gw = H / 16, gg = H / 64;
  for (uint j = 0; j < 8; j++) {
    if (tab[p[3] + idx[p[2] + j]] == 0xffffffffu) {
      if (t.x == 0 && t.y == 0) halt[0] = p[6] + 1;
      return;
    }
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[7] not 0: wt holds the picks' scores as qwrank left them, and
  // their softmax is taken here as qwsoft takes it: a run the fewer)
  float w8[8];
  if (p[7] != 0) {
    bool in = t.x < 8;
    float v = in ? wt[t.x] : -INFINITY;
    float m = simd_max(v);
    float ex = in ? exp(v - m) : 0.0f;
    float sum = simd_sum(ex);
    for (uint j = 0; j < 8; j++) w8[j] = exp(wt[j] - m) / sum;
  } else {
    for (uint j = 0; j < 8; j++) w8[j] = wt[j];
  }
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    uint ex = idx[p[2] + j];
    uint slot = tab[p[3] + ex];
    const device uint *w;
    const device ushort *s, *b;
    if (p[4] == 0) {
      w = c2 + ex * H * words;
      s = (const device ushort *)c7 + ex * H * grp;
      b = (const device ushort *)c8 + ex * H * grp;
    } else {
      w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
      s = (const device ushort *)(w + H * words) + 4 * I * gg;
      b = s + H * grp;
    }
    acc += w8[j] * q2dot(w + t.y * words, s + t.y * grp, b + t.y * grp, ff + j * I, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}

kernel void qwxdeqh2(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *tabl [[buffer(23)]],
                     device half *out [[buffer(24)]], constant uint *p [[buffer(30)]],
                     uint g [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], gw = I * H / 16, gg = I * H / 64;
  uint nm = p[8], e = p[6] + g / (nm * gw), rr = g % (nm * gw);
  uint mtx = p[7] + rr / gw, lw = rr % gw;
  if (tabl[p[5] + e] == 0) return;
  uint slot = tab[p[2] + e];
  if (slot == 0xffffffffu) return;
  const device uint *cs[22] = QW_POOLS;
  float sc, bi;
  uint v;
  if (p[3] == 0) {
    sc = bf(((const device ushort *)cs[3 + 2 * mtx])[e * gg + lw / 4]);
    bi = bf(((const device ushort *)cs[4 + 2 * mtx])[e * gg + lw / 4]);
    v = cs[mtx][e * gw + lw];
  } else {
    // (a pool's slot: the three matrices, then their scales and biases)
    const device uint *base = cs[slot / p[3]] + (slot % p[3]) * p[4];
    const device ushort *sb = (const device ushort *)(base + 3 * gw);
    sc = bf(sb[(2 * mtx) * gg + lw / 4]);
    bi = bf(sb[(2 * mtx + 1) * gg + lw / 4]);
    v = base[mtx * gw + lw];
  }
  device packed_half4 *o = (device packed_half4 *)(out + g * 16);
  o[0] = packed_half4(half4(two4(v) * sc + bi));
  o[1] = packed_half4(half4(two4(v >> 8) * sc + bi));
  o[2] = packed_half4(half4(two4(v >> 16) * sc + bi));
  o[3] = packed_half4(half4(two4(v >> 24) * sc + bi));
}

// The experts in llama.cpp's K-quant blocks (task #936: Unsloth's
// UD-Q2_K_XL of Qwen3-235B-A22B, read from its GGUF files: every
// layer's gate and up matrices are Q2_K, its down matrix Q3_K or Q4_K).
// A block is 256 weights of a row: Q2_K 84 bytes (16 scales of 4 bits
// and minima of 4, 64 bytes of 2 bit codes, d, dmin), Q3_K 110 (32 bytes
// of high bits, 64 of 2 bit codes, 12 of 6 bit scales, d), Q4_K 144 (d,
// dmin, 12 bytes of 6 bit scales and minima, 128 of 4 bit codes). A
// SIMD group's lane takes 8 weights of every block, lane * 8 on: they
// share a scale and lie in 8 bytes one after another. kq2, kq3 and kq4
// give a lane's 8 values of a block, unscaled, and its scale and minimum.
static inline float kqh(const device uchar *p) { return float(as_type<half>(ushort(ushort(p[0]) | (ushort(p[1]) << 8)))); }
static inline void kq2(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  uint j = l / 16, jj = (l % 16) / 4, l32 = (l % 4) * 8;
  const device uchar *q = blk + 16 + 32 * j + l32;
  uint4 a = uint4(q[0], q[1], q[2], q[3]), b = uint4(q[4], q[5], q[6], q[7]);
  v0 = float4((a >> (2 * jj)) & 3);
  v1 = float4((b >> (2 * jj)) & 3);
  uint s = blk[j * 8 + jj * 2 + ((l % 4) >= 2 ? 1 : 0)];
  sc = kqh(blk + 80) * float(s & 15);
  mn = kqh(blk + 82) * float(s >> 4);
}
static inline void kq3(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  uint j = l / 16, jj = (l % 16) / 4, l32 = (l % 4) * 8;
  const device uchar *q = blk + 32 + 32 * j + l32;
  const device uchar *hm = blk + l32;
  uint4 a = uint4(q[0], q[1], q[2], q[3]), b = uint4(q[4], q[5], q[6], q[7]);
  uint4 ha = uint4(hm[0], hm[1], hm[2], hm[3]), hb = uint4(hm[4], hm[5], hm[6], hm[7]);
  uint bit = j * 4 + jj;
  v0 = float4((a >> (2 * jj)) & 3) - 4.0f * float4(1 - ((ha >> bit) & 1));
  v1 = float4((b >> (2 * jj)) & 3) - 4.0f * float4(1 - ((hb >> bit) & 1));
  uint is = j * 8 + jj * 2 + ((l % 4) >= 2 ? 1 : 0);
  const device uchar *s = blk + 96;
  uint low = is < 8 ? (s[is] & 15) : (s[is - 8] >> 4);
  uint high = (s[8 + is % 4] >> (2 * (is / 4))) & 3;
  sc = kqh(blk + 108) * (float(low | (high << 4)) - 32.0f);
  mn = 0;
}
static inline void kq4(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  uint c = l / 8, hf = (l % 8) / 4, l32 = (l % 4) * 8;
  const device uchar *q = blk + 16 + 32 * c + l32;
  uint4 a = uint4(q[0], q[1], q[2], q[3]), b = uint4(q[4], q[5], q[6], q[7]);
  v0 = float4((a >> (4 * hf)) & 15);
  v1 = float4((b >> (4 * hf)) & 15);
  uint sb = 2 * c + hf;
  const device uchar *s = blk + 4;
  uint s6, m6;
  if (sb < 4) {
    s6 = s[sb] & 63;
    m6 = s[sb + 4] & 63;
  } else {
    s6 = (s[sb + 4] & 15) | ((s[sb - 4] >> 6) << 4);
    m6 = (s[sb + 4] >> 4) | ((s[sb] >> 6) << 4);
  }
  sc = kqh(blk) * float(s6);
  mn = kqh(blk + 2) * float(m6);
}
// qwxmlp8n on Q2_K rows. A pool's slot is an expert's gate rows, its
// up rows p[7] bytes on, its down rows p[7] bytes after those.
kernel void qwxmlpk(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *x [[buffer(24)]], device float *ff [[buffer(25)]], device const uint *halt [[buffer(26)]],
                    device const ushort *nw [[buffer(27)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint I = p[0], H = p[1], j = t.y / I, row = t.y % I, nb = H / 256;
  uint slot = tab[p[3] + idx[p[2] + j]];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uchar *g = (const device uchar *)(cs[slot / p[4]] + (slot % p[4]) * p[5]) + row * nb * 84;
  const device uchar *u = g + p[7];
  float ss = 0, a = 0, c = 0;
  for (uint b = 0; b < nb; b++) {
    uint at = b * 256 + t.x * 8;
    float4 r0 = ld4(x + at), r1 = ld4(x + at + 4);
    ss += dot(r0, r0) + dot(r1, r1);
    float4 y0 = r0 * qwbf4(nw + at), y1 = r1 * qwbf4(nw + at + 4);
    float sy = sum4(y0) + sum4(y1);
    float4 v0, v1;
    float sc, mn;
    kq2(g + b * 84, t.x, v0, v1, sc, mn);
    a += sc * (dot(v0, y0) + dot(v1, y1)) - mn * sy;
    kq2(u + b * 84, t.x, v0, v1, sc, mn);
    c += sc * (dot(v0, y0) + dot(v1, y1)) - mn * sy;
  }
  a = simd_sum(a);
  c = simd_sum(c);
  float r = rsqrt(simd_sum(ss) / float(H) + as_type<float>(p[6]));
  a *= r;
  c *= r;
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}
// qwxdown8 on Q3_K (p[9] 0) or Q4_K (p[9] 1) rows, the down rows p[8]
// bytes into a slot.
kernel void qwxdownk(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device const float *h [[buffer(26)]], device float *out [[buffer(27)]],
                     device uint *halt [[buffer(28)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint I = p[1], nb = I / 256, bs = p[9] != 0 ? 144 : 110;
  for (uint j = 0; j < 8; j++) {
    if (tab[p[3] + idx[p[2] + j]] == 0xffffffffu) {
      if (t.x == 0 && t.y == 0) halt[0] = p[6] + 1;
      return;
    }
  }
  const device uint *cs[22] = QW_POOLS;
  float w8[8];
  if (p[7] != 0) {
    bool in = t.x < 8;
    float v = in ? wt[t.x] : -INFINITY;
    float m = simd_max(v);
    float ex = in ? exp(v - m) : 0.0f;
    float sum = simd_sum(ex);
    for (uint j = 0; j < 8; j++) w8[j] = exp(wt[j] - m) / sum;
  } else {
    for (uint j = 0; j < 8; j++) w8[j] = wt[j];
  }
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    uint slot = tab[p[3] + idx[p[2] + j]];
    const device uchar *d = (const device uchar *)(cs[slot / p[4]] + (slot % p[4]) * p[5]) + p[8] + t.y * nb * bs;
    const device float *y = ff + j * I;
    float part = 0;
    for (uint b = 0; b < nb; b++) {
      uint at = b * 256 + t.x * 8;
      float4 y0 = ld4(y + at), y1 = ld4(y + at + 4);
      float4 v0, v1;
      float sc, mn;
      if (p[9] != 0) kq4(d + b * bs, t.x, v0, v1, sc, mn);
      else kq3(d + b * bs, t.x, v0, v1, sc, mn);
      part += sc * (dot(v0, y0) + dot(v1, y1)) - mn * (sum4(y0) + sum4(y1));
    }
    acc += w8[j] * part;
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}
// qwxdeqh on these rows: a thread 8 weights, to half. p as qwxdeqh's
// (p[6] the group's first expert, p[7] the first matrix, p[8] their
// count), p[9] the down rows' kind, p[10] the bytes of a gate matrix.
kernel void qwxdeqk(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *tabl [[buffer(23)]],
                    device half *out [[buffer(24)]], constant uint *p [[buffer(30)]],
                    uint g [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], gw = I * H / 8;
  uint nm = p[8], e = p[6] + g / (nm * gw), rr = g % (nm * gw);
  uint mtx = p[7] + rr / gw, lw = rr % gw;
  if (tabl[p[5] + e] == 0) return;
  uint slot = tab[p[2] + e];
  if (slot == 0xffffffffu) return;
  const device uint *cs[22] = QW_POOLS;
  const device uchar *base = (const device uchar *)(cs[slot / p[3]] + (slot % p[3]) * p[4]);
  uint K = mtx == 2 ? I : H;
  uint row = lw / (K / 8), un = lw % (K / 8), b = un / 32, l = un % 32;
  float4 v0, v1;
  float sc, mn;
  if (mtx < 2) {
    kq2(base + mtx * p[10] + (row * (K / 256) + b) * 84, l, v0, v1, sc, mn);
  } else if (p[9] != 0) {
    kq4(base + 2 * p[10] + (row * (K / 256) + b) * 144, l, v0, v1, sc, mn);
  } else {
    kq3(base + 2 * p[10] + (row * (K / 256) + b) * 110, l, v0, v1, sc, mn);
  }
  device packed_half4 *o = (device packed_half4 *)(out + g * 8);
  o[0] = packed_half4(half4(v0 * sc - mn));
  o[1] = packed_half4(half4(v1 * sc - mn));
}

// Soft picks that skip (task #948, qwen35.metal's q35softskip for this
// engine's kernels): wt holds the true picks' scores (qwrank with soft
// 0) and has[j] whether the pool holds pick j. The softmax over the
// picks; the weight of those the pool lacks goes to shr[layer]. The
// step halts at this layer when that share is over p[1], when one
// lacked pick alone is over p[4] (the heavy band: qwen.xo reads it in
// and runs on), or when the pool holds none of the picks. Else a lacked
// pick gets weight 0 and the index of a pick the pool holds, so that
// the experts' kernels read only experts that are there; the others
// keep their weights. p: K, the share, the layer, the picks' place in
// idx, the heavy share
kernel void qwsoftskip(device float *wt [[buffer(0)]], device uint *halt [[buffer(1)]],
                       device const uint *has [[buffer(2)]], device float *shr [[buffer(3)]],
                       device uint *idx [[buffer(4)]],
                       constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  bool in = t.x < p[0];
  float v = in ? wt[t.x] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  bool held = in && has[t.x] != 0;
  float lack = simd_sum((in && !held) ? ex : 0.0f) / sum;
  float big = simd_max((in && !held) ? ex : 0.0f) / sum;
  uint first = simd_min(held ? t.x : 99u);
  if (t.x == 0) shr[p[2]] = lack;
  if (lack > as_type<float>(p[1]) || big > as_type<float>(p[4]) || first == 99u) {
    if (t.x == 0) halt[0] = p[2] + 1;
    return;
  }
  uint stand = idx[p[3] + first];
  if (in) {
    wt[t.x] = held ? ex / sum : 0.0f;
    if (!held) idx[p[3] + t.x] = stand;
  }
}
