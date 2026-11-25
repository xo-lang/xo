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
// a thread 4 values; a lane's sum is made of its turns in qwrms's order
// through threadgroup memory, so the scale is qwrms's. H at most 4,096.
// p: H, eps
kernel void qwrms1(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]]) {
  if (halt[0] != 0) return;
  threadgroup float d[1024];
  threadgroup float rr[1];
  uint H = p[0];
  bool in = lid * 4 < H;
  float4 v = in ? ld4(x + lid * 4) : float4(0);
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
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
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
    } else {
      device float *o = keys + (hi * p[6] + p[3]) * hd;
      o[i] = x0;
      o[i + hf] = x1;
    }
  }
}
// The values into the cache as they are. p: hd, pos, MP
kernel void qwvals(device const float *vraw [[buffer(0)]], device float *values [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0];
  values[((i / hd) * p[2] + p[1]) * hd + i % hd] = vraw[i];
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
  uint slot = tab[p[3] + idx[p[2] + j]];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uint *wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
  const device uint *wu = wg + I * words;
  const device ushort *sg = (const device ushort *)(wu + I * words + H * (I / 8));
  const device ushort *bg = sg + I * grp, *su = bg + I * grp, *bu = su + I * grp;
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
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    uint slot = tab[p[3] + idx[p[2] + j]];
    const device uint *w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
    const device ushort *s = (const device ushort *)(w + H * words) + 4 * I * gg;
    const device ushort *b = s + H * grp;
    acc += wt[j] * qdot(w + t.y * words, s + t.y * grp, b + t.y * grp, ff + j * I, words, t.x);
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
// qwqk for P positions. p: hd, heads, eps, pos0, theta, kvh, MP, scale
kernel void qwqkb(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                  device const ushort *wq [[buffer(2)]], device const ushort *wk [[buffer(3)]],
                  device float *q [[buffer(4)]], device float *keys [[buffer(5)]],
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
      device float *o = keys + (hi * p[6] + p[3] + pp) * hd;
      o[i] = x0;
      o[i + hf] = x1;
    }
  }
}
// qwvals for P positions. p: hd, pos0, MP, kw (kvh * hd)
kernel void qwvalsb(device const float *vraw [[buffer(0)]], device float *values [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0], pp = i / p[3], j = i % p[3];
  values[((j / hd) * p[2] + p[1] + pp) * hd + j % hd] = vraw[i];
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
                    uint2 t [[thread_position_in_grid]]) {
  uint E = p[0], pp = t.y / E, e = t.y % E;
  const device float *row = sc + pp * E;
  float mine = row[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) { float v = row[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[pp * p[1] + above] = e; wt[pp * p[1] + above] = mine; }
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
  uint slot = tab[p[3] + idx[pp * 8 + j]];
  if (slot == 0xffffffffu) {
    if (t.x == 0) ff[t.y] = 0;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uint *wg = cs[slot / p[4]] + (slot % p[4]) * p[5];
  const device uint *wu = wg + I * words;
  const device ushort *sg = (const device ushort *)(wu + I * words + H * (I / 8));
  const device ushort *bg = sg + I * grp, *su = bg + I * grp, *bu = su + I * grp;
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
    uint slot = tab[p[3] + idx[pp * 8 + j]];
    if (slot == 0xffffffffu) continue;
    const device uint *w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
    const device ushort *s = (const device ushort *)(w + H * words) + 4 * I * gg;
    const device ushort *b = s + H * grp;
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
  uint e = g / (3 * gw), r = g % (3 * gw);
  if (tabl[p[5] + e] == 0) return;
  uint slot = tab[p[2] + e];
  if (slot == 0xffffffffu) return;
  const device uint *cs[22] = QW_POOLS;
  const device uint *base = cs[slot / p[3]] + (slot % p[3]) * p[4];
  const device ushort *sb = (const device ushort *)(base + 3 * gw);
  uint mtx = r / gw, lw = r % gw;
  float sc = bf(sb[(2 * mtx) * gg + lw / 8]), bi = bf(sb[(2 * mtx + 1) * gg + lw / 8]);
  uint v = base[r];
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
  uint e = tg.y / p[5], pt = tg.y % p[5], cnt = tabl[p[2] + e];
  if (pt * 32 >= cnt) return;
  uint st = tabl[e];
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + st * p[0], dextents<int32_t, 2>(p[0], cnt));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + e * p[3] + p[4], dextents<int32_t, 2>(p[0], p[1]));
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
