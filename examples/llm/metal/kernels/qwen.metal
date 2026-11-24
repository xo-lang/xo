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
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  const device float *v = x + t.y * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < H; i += 128) *(device packed_float4 *)(out + t.y * H + i) = packed_float4(ld4(v + i) * r * qwbf4(w + i));
}
// out[row] = W[row] . x, a SIMD group a row. p: k (x's width)
kernel void qwlin(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                  device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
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
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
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
kernel void qwrank(device const float *sc [[buffer(0)]], device uint *idx [[buffer(1)]],
                   device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint e = t.y;
  float mine = sc[e];
  uint above = 0;
  for (uint o = t.x; o < p[0]; o += 32) { float v = sc[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[p[2] + above] = e; wt[above] = mine; }
}
kernel void qwsoft(device float *wt [[buffer(0)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[0];
  float v = in ? wt[t.x] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  if (in) wt[t.x] = ex / sum;
}
// The 8 picked experts' gate and up rows on x: ff[j * I + r] =
// silu(gate) * up, a SIMD group a row. An expert's weights are a slot of
// qwen.xo's pool (the pool's part e_j, from word p[2 + j]): its gate's
// words, up's, down's, then gate's scales and biases, up's, down's.
// p: I, H, the 8 slots' first words
kernel void qwxmlp8(device const uint *e0 [[buffer(0)]], device const uint *e1 [[buffer(1)]], device const uint *e2 [[buffer(2)]],
                    device const uint *e3 [[buffer(3)]], device const uint *e4 [[buffer(4)]], device const uint *e5 [[buffer(5)]],
                    device const uint *e6 [[buffer(6)]], device const uint *e7 [[buffer(7)]],
                    device const float *x [[buffer(8)]], device float *ff [[buffer(9)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint I = p[0], H = p[1], words = H / 8, grp = H / 64, j = t.y / I, row = t.y % I;
  const device uint *es[8] = {e0, e1, e2, e3, e4, e5, e6, e7};
  const device uint *wg = es[j] + p[2 + j];
  const device uint *wu = wg + I * words;
  const device ushort *sg = (const device ushort *)(wu + I * words + H * (I / 8));
  const device ushort *bg = sg + I * grp, *su = bg + I * grp, *bu = su + I * grp;
  float a = simd_sum(qdot(wg + row * words, sg + row * grp, bg + row * grp, x, words, t.x));
  float c = simd_sum(qdot(wu + row * words, su + row * grp, bu + row * grp, x, words, t.x));
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * c;
}
// out[g] = h[g] + sum over the 8 picked experts of wt[j] * (their down
// row g . ff[j]), a SIMD group a row. p: H, I, the 8 slots' first words
kernel void qwxdown8(device const uint *e0 [[buffer(0)]], device const uint *e1 [[buffer(1)]], device const uint *e2 [[buffer(2)]],
                     device const uint *e3 [[buffer(3)]], device const uint *e4 [[buffer(4)]], device const uint *e5 [[buffer(5)]],
                     device const uint *e6 [[buffer(6)]], device const uint *e7 [[buffer(7)]],
                     device const float *ff [[buffer(8)]], device const float *wt [[buffer(9)]],
                     device const float *h [[buffer(10)]], device float *out [[buffer(11)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], words = I / 8, grp = I / 64, gw = H / 8, gg = H / 64;
  const device uint *es[8] = {e0, e1, e2, e3, e4, e5, e6, e7};
  float acc = 0;
  for (uint j = 0; j < 8; j++) {
    const device uint *w = es[j] + p[2 + j] + 2 * I * gw;
    const device ushort *s = (const device ushort *)(w + H * words) + 4 * I * gg;
    const device ushort *b = s + H * grp;
    acc += wt[j] * qdot(w + t.y * words, s + t.y * grp, b + t.y * grp, ff + j * I, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}
