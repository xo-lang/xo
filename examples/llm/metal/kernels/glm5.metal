// GLM-5.3-Flash (glm5_next) on the GPU (glm5.xo, task #969): the kernels
// of a token's step, float32 throughout. After mlx-vlm's
// models/glm5_next/language.py, deepseek_v4/hyper_connection.py and
// gated_delta.py. The residual is four streams of H (a hyper
// connection mixes them before and after each of a layer's two
// branches); 34 of the 45 layers are linear attention (a delta rule on
// a state that decays a key dimension at a time), 11 are attention over
// one 512 wide latent a position (MLA); the MLP is a mixture of experts
// with a sigmoid router. The MLX build keeps most matrices as bf16 and
// the rest at 4, 5 or 6 bits with float16 scales and biases.

// One row of a matrix packed at B bits a code (MLX's affine form: the
// codes an LSB-first bit stream along the row's uint32 words, a group of
// 64 codes 2 B words; a value is code * scale + bias, scale and bias a
// group, float16) times x: the lane's share (groups lane, lane + 32, ...).
static inline float g5qdot(const device uint *w, const device half *s, const device half *b,
                           const device float *x, uint K, uint bits, uint lane) {
  // A lane takes units of 8 codes (unit, unit + 32, ...): at 4 bits a unit is a word (qwen.metal's nibbles);
  // at 5 and 6 bits its 40 or 48 bits are taken from two or three words of its group as one 64 bit value.
  uint units = K / 8;
  float acc = 0;
  if (bits == 4) {
    for (uint i = lane; i < units; i += 32) {
      uint v = w[i];
      float4 y0 = ld4(x + i * 8), y1 = ld4(x + i * 8 + 4);
      float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
      acc += float(s[i / 8]) * d + float(b[i / 8]) * (sum4(y0) + sum4(y1));
    }
    return acc;
  }
  uint gw = 2 * bits, mask = (1u << bits) - 1u;
  for (uint u = lane; u < units; u += 32) {
    uint g = u / 8, at = (u % 8) * 8 * bits, wi = at >> 5, sh = at & 31;
    const device uint *q = w + g * gw + wi;
    ulong v = (ulong(q[0]) | (ulong(q[1]) << 32)) >> sh;
    if (sh + 8 * bits > 64) v |= ulong(q[2]) << (64 - sh);
    float4 c0 = float4(float(uint(v) & mask), float(uint(v >> bits) & mask),
                       float(uint(v >> (2 * bits)) & mask), float(uint(v >> (3 * bits)) & mask));
    float4 c1 = float4(float(uint(v >> (4 * bits)) & mask), float(uint(v >> (5 * bits)) & mask),
                       float(uint(v >> (6 * bits)) & mask), float(uint(v >> (7 * bits)) & mask));
    float4 y0 = ld4(x + u * 8), y1 = ld4(x + u * 8 + 4);
    acc += float(s[g]) * (dot(c0, y0) + dot(c1, y1)) + float(b[g]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}

// out[row] = (packed row) . x. A SIMD group a row. Nothing in a halted run (glm5.xo's step: the layers behind
// a halt are run again). p: K, bits
kernel void g5qlin(device const uint *w [[buffer(0)]], device const half *s [[buffer(1)]],
                   device const half *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0], bits = p[1], words = K / 64 * 2 * bits, groups = K / 64;
  float a = simd_sum(g5qdot(w + t.y * words, s + t.y * groups, b + t.y * groups, x, K, bits, t.x));
  if (t.x == 0) out[t.y] = a;
}

// out[row] = (bf16 row) . x. A SIMD group a row. p: K
kernel void g5bflin(device const ushort *w [[buffer(0)]], device const float *x [[buffer(1)]],
                    device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0];
  const device ushort *r = w + t.y * K;
  float a = 0;
  for (uint i = t.x * 4; i < K; i += 128) a += dot(qwbf4(r + i), ld4(x + i));
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = a;
}

// The embedding of token p[1] into the four streams. p: H, id, streams
kernel void g5emb(device const ushort *emb [[buffer(0)]], device float *x [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  x[i] = bf(emb[p[1] * p[0] + i % p[0]]);
}

// A hyper connection's 24 mixes: fn's rows times the streams' values
// (all 4 H of them) after an RMS norm without weights. A SIMD group a
// row. p: 4 H, eps
kernel void g5hcmix(device const ushort *fn [[buffer(0)]], device const float *x [[buffer(1)]],
                    device float *mix [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  const device ushort *r = fn + t.y * K;
  float a = 0, ss = 0;
  for (uint i = t.x; i < K; i += 32) { float v = x[i]; a += bf(r[i]) * v; ss += v * v; }
  a = simd_sum(a);
  ss = simd_sum(ss);
  if (t.x == 0) mix[t.y] = a * rsqrt(ss / float(K) + as_type<float>(p[1]));
}

// pre (4), post (4) and comb (4 by 4) from the mixes: pre = sigmoid + eps,
// post = 2 sigmoid, comb = the rows' softmax + eps, its columns then
// divided by their sums, then rows and columns again iters - 1 times
// (mlx-vlm's kernel: lanes 0 to 3 a row each, a column's sum a simd_sum).
// One SIMD group. p: iters, eps
kernel void g5hcsink(device const float *mix [[buffer(0)]], device const float *scale [[buffer(1)]],
                     device const float *base [[buffer(2)]], device float *pre [[buffer(3)]],
                     device float *post [[buffer(4)]], device float *comb [[buffer(5)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  const float EPS = as_type<float>(p[1]);
  uint lane = t.x;
  float active = lane < 4 ? 1.0f : 0.0f;
  uint ll = min(lane, 3u);
  float pre_v = 1.0f / (1.0f + exp(-(mix[ll] * scale[0] + base[ll]))) + EPS;
  float post_v = 2.0f / (1.0f + exp(-(mix[4 + ll] * scale[1] + base[4 + ll])));
  if (lane < 4) { pre[lane] = pre_v; post[lane] = post_v; }
  float4 v = float4(mix[8 + ll * 4], mix[9 + ll * 4], mix[10 + ll * 4], mix[11 + ll * 4]) * scale[2]
           + float4(base[8 + ll * 4], base[9 + ll * 4], base[10 + ll * 4], base[11 + ll * 4]);
  float mx = max(max(v.x, v.y), max(v.z, v.w));
  float4 e = exp(v - mx);
  float4 r = (e / (e.x + e.y + e.z + e.w) + EPS) * active;
  float4 col = float4(simd_sum(r.x), simd_sum(r.y), simd_sum(r.z), simd_sum(r.w)) + EPS;
  r /= col;
  for (uint it = 1; it < p[0]; it++) {
    r = r / (r.x + r.y + r.z + r.w + EPS) * active;
    col = float4(simd_sum(r.x), simd_sum(r.y), simd_sum(r.z), simd_sum(r.w)) + EPS;
    r /= col;
  }
  if (lane < 4) { comb[lane * 4] = r.x; comb[lane * 4 + 1] = r.y; comb[lane * 4 + 2] = r.z; comb[lane * 4 + 3] = r.w; }
}

// The branch's input: the streams collapsed by pre, then the layer's
// RMS norm with its weights. One SIMD group. p: H, eps
kernel void g5hccollapse(device const float *x [[buffer(0)]], device const float *pre [[buffer(1)]],
                         device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                         constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  float ss = 0;
  for (uint i = t.x; i < H; i += 32) {
    float c = pre[0] * x[i] + pre[1] * x[H + i] + pre[2] * x[2 * H + i] + pre[3] * x[3 * H + i];
    out[i] = c;
    ss += c * c;
  }
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(H) + as_type<float>(p[1]));
  for (uint i = t.x; i < H; i += 32) out[i] = out[i] * r * bf(w[i]);
}

// The streams after a branch: xo[s] = post[s] * o + sum over t of
// comb[t][s] * x[t]. p: H
kernel void g5hcexpand(device const float *x [[buffer(0)]], device const float *o [[buffer(1)]],
                       device const float *post [[buffer(2)]], device const float *comb [[buffer(3)]],
                       device float *xo [[buffer(4)]], device const uint *halt [[buffer(5)]],
                       constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  // (a step halted for an expert leaves the streams as they were: the
  // layer's MLP is run again from them; halt[1] not 0, a scout: the run goes on to learn the later layers'
  // picks, and glm5.xo gives every layer its own buffer for the streams its attention leaves)
  if (halt[0] != 0 && halt[1] == 0) return;
  uint H = p[0], s = i / H, d = i % H;
  xo[i] = post[s] * o[d] + comb[s] * x[d] + comb[4 + s] * x[H + d] + comb[8 + s] * x[2 * H + d] + comb[12 + s] * x[3 * H + d];
}

// out = x's RMS norm times bf16 weights (p[2] 0: no weights). One SIMD
// group. p: n, eps, weights
kernel void g5rms(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint n = p[0];
  float ss = 0;
  for (uint i = t.x; i < n; i += 32) ss += x[i] * x[i];
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(n) + as_type<float>(p[1]));
  for (uint i = t.x; i < n; i += 32) out[i] = x[i] * r * (p[2] != 0 ? bf(w[i]) : 1.0f);
}

// The mean of the four streams. p: H
kernel void g5mean(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  out[i] = 0.25f * (x[i] + x[H + i] + x[2 * H + i] + x[3 * H + i]);
}

// Linear attention's delta rule for one position (mlx-vlm's
// gated_delta.py with a lower bound): a SIMD group a row (head, dv) of
// the state [heads, Dv, Dk]. The row decays a key dimension at a time by
// g[i] = exp(lb * sigmoid(exp(A_log[head]) * (a[i] + dt_bias[i]))); then
// mem = row . k, delta = (v - mem) * sigmoid(b[head]), row += k * delta,
// y = row . q. p: Dk, heads, Dv, lb
kernel void g5delta(device const float *qn [[buffer(0)]], device const float *kn [[buffer(1)]],
                    device const float *v [[buffer(2)]], device const float *a [[buffer(3)]],
                    device const float *b [[buffer(4)]], device const float *alog [[buffer(5)]],
                    device const float *dtb [[buffer(6)]], device float *state [[buffer(7)]],
                    device float *y [[buffer(8)]], device const uint *halt [[buffer(9)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  // (a scout, halt[1] not 0 in a halted run: the output from the state as it is, nothing written to it)
  bool sc = halt[0] != 0;
  if (sc && halt[1] == 0) return;
  uint Dk = p[0], Dv = p[2], hd = t.y / Dv;
  float lb = as_type<float>(p[3]), ea = exp(alog[hd]);
  float beta = 1.0f / (1.0f + exp(-b[hd]));
  device float *S = state + t.y * Dk;
  const device float *k = kn + hd * Dk, *q = qn + hd * Dk, *aa = a + hd * Dk, *dd = dtb + hd * Dk;
  float mem = 0;
  for (uint i = t.x; i < Dk; i += 32) {
    float g = exp(lb / (1.0f + exp(-ea * (aa[i] + dd[i]))));
    float s = S[i] * g;
    if (!sc) S[i] = s;
    mem += s * k[i];
  }
  mem = simd_sum(mem);
  float delta = (v[t.y] - mem) * beta;
  float o = 0;
  for (uint i = t.x; i < Dk; i += 32) {
    float s = (sc ? S[i] * exp(lb / (1.0f + exp(-ea * (aa[i] + dd[i])))) : S[i]) + k[i] * delta;
    if (!sc) S[i] = s;
    o += s * q[i];
  }
  o = simd_sum(o);
  if (t.x == 0) y[t.y] = o;
}

// A head's output: its RMS norm with o_norm's weights times the sigmoid
// of its gate. A SIMD group a head. p: Dv, eps
kernel void g5onorm(device const float *y [[buffer(0)]], device const float *gate [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint Dv = p[0];
  const device float *v = y + t.y * Dv;
  float ss = 0;
  for (uint i = t.x; i < Dv; i += 32) ss += v[i] * v[i];
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(Dv) + as_type<float>(p[1]));
  for (uint i = t.x; i < Dv; i += 32) out[t.y * Dv + i] = v[i] * r * bf(w[i]) / (1.0f + exp(-gate[t.y * Dv + i]));
}

// MLA's query a head in the latent's space: qe[h][j] = sum over r of
// q[h][r] * W[h][r][j], W the first qk rows of the head's block of
// kv_b_proj ([heads, qk + vd, rank]). A SIMD group a (head, j). p: heads, qk, vd, rank
kernel void g5mlaq(device const float *q [[buffer(0)]], device const ushort *kvb [[buffer(1)]],
                   device float *qe [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint qk = p[1], vd = p[2], R = p[3], h = t.y / R, j = t.y % R;
  const device ushort *W = kvb + h * (qk + vd) * R;
  float a = 0;
  for (uint r = t.x; r < qk; r += 32) a += q[h * qk + r] * bf(W[r * R + j]);
  a = simd_sum(a);
  if (t.x == 0) qe[t.y] = a;
}
// A head's scores over the latents of positions 0 to held - 1: a SIMD
// group a (head, position). p: held, rank, scale, the scores a head
kernel void g5mlasc(device const float *qe [[buffer(0)]], device const float *lat [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint held = p[0], R = p[1], h = t.y / held, pos = t.y % held;
  float a = 0;
  for (uint j = t.x; j < R; j += 32) a += qe[h * R + j] * lat[pos * R + j];
  a = simd_sum(a);
  if (t.x == 0) sc[h * p[3] + pos] = a * as_type<float>(p[2]);
}
// A head's softmax over its scores, in place. A SIMD group a head. p: held, the scores a head
kernel void g5mlasm(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint held = p[0];
  device float *row = sc + t.y * p[1];
  float m = -INFINITY;
  for (uint i = t.x; i < held; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  for (uint i = t.x; i < held; i += 32) { float e = exp(row[i] - m); row[i] = e; sum += e; }
  sum = simd_sum(sum);
  for (uint i = t.x; i < held; i += 32) row[i] /= sum;
}
// A head's weighted latent: ol[h][j] = sum over positions of w * lat[pos][j].
// A SIMD group a (head, j). p: held, rank, the scores a head
kernel void g5mlaatt(device const float *sc [[buffer(0)]], device const float *lat [[buffer(1)]],
                     device float *ol [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint held = p[0], R = p[1], h = t.y / R, j = t.y % R;
  float a = 0;
  for (uint i = t.x; i < held; i += 32) a += sc[h * p[2] + i] * lat[i * R + j];
  a = simd_sum(a);
  if (t.x == 0) ol[t.y] = a;
}
// A head's values: out[h][d] = W_v[h][d] . ol[h], W_v the rows after the
// first qk of the head's block. A SIMD group a (head, d). p: heads, qk, vd, rank
kernel void g5mlav(device const float *ol [[buffer(0)]], device const ushort *kvb [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint qk = p[1], vd = p[2], R = p[3], h = t.y / vd, d = t.y % vd;
  const device ushort *W = kvb + (h * (qk + vd) + qk + d) * R;
  float a = 0;
  for (uint j = t.x; j < R; j += 32) a += bf(W[j]) * ol[h * R + j];
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = a;
}

// The MLP's activation: silu(min(gate, limit)) * clip(up, -limit, limit). p: limit
kernel void g5act(device const float *g [[buffer(0)]], device const float *up [[buffer(1)]],
                  device float *ff [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  float lim = as_type<float>(p[0]);
  float a = min(g[i], lim);
  ff[i] = a / (1.0f + exp(-a)) * clamp(up[i], -lim, lim);
}
kernel void g5add(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  out[i] = a[i] + b[i];
}

// The router: score = sigmoid(logit); the K experts with the largest
// score + bias are picked (idx from p[2], their scores to sc), and
// g5rnorm makes the weights sc / sum * p[1]. A SIMD group an expert.
// p: E, K, the picks' place
kernel void g5rank(device const float *logit [[buffer(0)]], device const float *bias [[buffer(1)]],
                   device uint *idx [[buffer(2)]], device float *sc [[buffer(3)]],
                   device const uint *halt [[buffer(4)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  // (after a halt the halted layer's scores stay in sc for glm5.xo to read; not in a scout, exact picks only)
  if (halt[0] != 0 && halt[1] == 0) return;
  uint E = p[0], e = t.y;
  float mine = 1.0f / (1.0f + exp(-logit[e])) + bias[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) {
    float v = 1.0f / (1.0f + exp(-logit[o])) + bias[o];
    above += (v > mine || (v == mine && o < e)) ? 1 : 0;
  }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[p[2] + above] = e; sc[above] = 1.0f / (1.0f + exp(-logit[e])); }
}
// p: K, the scale
kernel void g5rnorm(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[0];
  float v = in ? sc[t.x] : 0.0f;
  float sum = simd_sum(v);
  if (in) sc[t.x] = v / (sum + 1e-20f) * as_type<float>(p[1]);
}

// The picked experts' gate and up rows and their activation: a SIMD
// group a (pick, row). An expert is a slot of the pool: its gate words,
// up words, down words, then the scales and biases of each (float16).
// p: I, H, the picks' place, the layer's first place in tab, slots a
// pool buffer, a slot's words, the bits of gate and up, of down, limit
kernel void g5xmlp(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                   device const float *x [[buffer(24)]], device float *ff [[buffer(25)]],
                   device uint *halt [[buffer(26)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  bool sc = halt[0] != 0;
  if (sc && halt[1] == 0) return;
  uint I = p[0], H = p[1], bg = p[6], bd = p[7], j = t.y / I, row = t.y % I;
  uint slot = tab[p[3] + idx[p[2] + j]];
  if (slot == 0xffffffffu) {
    // (p[10]: the layer; the pool lacks this pick: glm5.xo reads it in
    // and runs the layer's MLP again. p[11] not 0, soft picks: the pick
    // was given weight 0 by g5rskip, its rows are 0)
    // (a scout behind a halt: a lacked pick's rows are 0 as well, and the halt stays the first layer's)
    if (p[11] != 0 || sc) { if (t.x == 0) ff[t.y] = 0; return; }
    if (t.x == 0 && row == 0) halt[0] = p[10] + 1;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uint *base = cs[slot / p[4]] + (slot % p[4]) * p[5];
  uint wg = I * (H / 64) * 2 * bg, wd = H * (I / 64) * 2 * bd, gh = I * (H / 64), dh = H * (I / 64);
  const device half *sb = (const device half *)(base + 2 * wg + wd);
  float lim = as_type<float>(p[8]);
  uint rw = (H / 64) * 2 * bg, rg = H / 64;
  float a = simd_sum(g5qdot(base + row * rw, sb + row * rg, sb + gh + row * rg, x, H, bg, t.x));
  float c = simd_sum(g5qdot(base + wg + row * rw, sb + 2 * gh + row * rg, sb + 3 * gh + row * rg, x, H, bg, t.x));
  a = min(a, lim);
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * clamp(c, -lim, lim);
  (void)dh;
}
// out[row] = sum over the picks of weight * (the pick's down row . its ff). p as g5xmlp's, then K
kernel void g5xdown(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                    device float *out [[buffer(26)]], device const uint *halt [[buffer(27)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint I = p[0], H = p[1], bg = p[6], bd = p[7], K = p[9];
  const device uint *cs[22] = QW_POOLS;
  uint wg = I * (H / 64) * 2 * bg, wd = H * (I / 64) * 2 * bd, gh = I * (H / 64), dh = H * (I / 64);
  uint rw = (I / 64) * 2 * bd, rg = I / 64;
  float acc = 0;
  for (uint j = 0; j < K; j++) {
    float w = wt[j];
    uint slot = tab[p[3] + idx[p[2] + j]];
    if (w == 0.0f || slot == 0xffffffffu) continue;
    const device uint *base = cs[slot / p[4]] + (slot % p[4]) * p[5];
    const device half *sb = (const device half *)(base + 2 * wg + wd) + 4 * gh;
    acc += w * g5qdot(base + 2 * wg + t.y * rw, sb + t.y * rg, sb + dh + t.y * rg, ff + j * I, I, bd, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// The indexer (which positions a query attends when the conversation is
// longer than index_topk): a position has an index key (a LayerNorm of
// wk x) and a gate (index_kpool_compress_gate x); four positions in a
// row are a pool, whose key is the keys' sum weighted by the softmax,
// across the four and a dimension at a time, of gate + ape. A query
// takes the index_topk / 4 pools that score highest among those that
// end at or before it, and always the positions after its last
// complete pool.

// out = LayerNorm(x) with bf16 weight and bias. One SIMD group. p: n, eps
kernel void g5ln(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                 device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint n = p[0];
  float s = 0;
  for (uint i = t.x; i < n; i += 32) s += x[i];
  float mean = simd_sum(s) / float(n);
  float v = 0;
  for (uint i = t.x; i < n; i += 32) { float d = x[i] - mean; v += d * d; }
  float r = rsqrt(simd_sum(v) / float(n) + as_type<float>(p[1]));
  for (uint i = t.x; i < n; i += 32) out[i] = (x[i] - mean) * r * bf(w[i]) + bf(b[i]);
}
// Pool p[1]'s key from its four positions' keys and gates. p: the key's width, the pool
kernel void g5pool(device const float *keys [[buffer(0)]], device const float *gates [[buffer(1)]],
                   device const ushort *ape [[buffer(2)]], device float *pk [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint d [[thread_position_in_grid]]) {
  uint D = p[0], at = p[1] * 4;
  float l[4], m = -INFINITY;
  for (uint j = 0; j < 4; j++) { l[j] = gates[(at + j) * D + d] + bf(ape[j * D + d]); m = max(m, l[j]); }
  float sum = 0, acc = 0;
  for (uint j = 0; j < 4; j++) { float e = exp(l[j] - m); sum += e; acc += e * keys[(at + j) * D + d]; }
  pk[p[1] * D + d] = acc / sum;
}
// A pool's score for the query: sum over the index heads of
// relu(iq[h] . key) * w[h] * p[2]. A SIMD group a pool. p: index heads, the key's width, scale
kernel void g5psc(device const float *iq [[buffer(0)]], device const float *pk [[buffer(1)]],
                  device const float *w [[buffer(2)]], device float *psc [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint IH = p[0], D = p[1];
  const device float *key = pk + t.y * D;
  float acc = 0;
  for (uint h = 0; h < IH; h++) {
    float a = 0;
    for (uint i = t.x; i < D; i += 32) a += iq[h * D + i] * key[i];
    a = simd_sum(a);
    acc += max(a, 0.0f) * w[h];
  }
  if (t.x == 0) psc[t.y] = acc * as_type<float>(p[2]);
}
// The p[1] best of p[0] pools: a pool that ranks under p[1] puts its
// four positions at 4 * its rank in sel. A SIMD group a pool. p: pools, the pools taken
kernel void g5prank(device const float *psc [[buffer(0)]], device uint *sel [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  float mine = psc[t.y];
  uint above = 0;
  for (uint o = t.x; o < p[0]; o += 32) { float v = psc[o]; above += (v > mine || (v == mine && o < t.y)) ? 1 : 0; }
  above = simd_sum(above);
  if (above < p[1] && t.x < 4) sel[above * 4 + t.x] = t.y * 4 + t.x;
}
// sel[p[0] + i] = p[1] + i (the positions after the last complete pool, or every position in order)
kernel void g5seq(device uint *sel [[buffer(0)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  sel[p[0] + i] = p[1] + i;
}

// g5mlasc and g5mlaatt over the positions sel names (held of them).
kernel void g5mlasci(device const float *qe [[buffer(0)]], device const float *lat [[buffer(1)]],
                     device float *sc [[buffer(2)]], device const uint *sel [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint held = p[0], R = p[1], h = t.y / held, i = t.y % held;
  const device float *l = lat + sel[i] * R;
  float a = 0;
  for (uint j = t.x; j < R; j += 32) a += qe[h * R + j] * l[j];
  a = simd_sum(a);
  if (t.x == 0) sc[h * p[3] + i] = a * as_type<float>(p[2]);
}
kernel void g5mlaatti(device const float *sc [[buffer(0)]], device const float *lat [[buffer(1)]],
                      device float *ol [[buffer(2)]], device const uint *sel [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint held = p[0], R = p[1], h = t.y / R, j = t.y % R;
  float a = 0;
  for (uint i = t.x; i < held; i += 32) a += sc[h * p[2] + i] * lat[sel[i] * R + j];
  a = simd_sum(a);
  if (t.x == 0) ol[t.y] = a;
}

// Soft picks that skip (qwen35.metal's q35softskip for this router,
// task #969): sc holds the picks' scores (sigmoids, g5rank). A pick the
// pool lacks (its place in tab has no slot) gets weight 0; the others
// keep score / the sum of all the picks' scores * p[1]. The lacked
// share goes to shr[layer]; one lacked pick alone over p[4] of the sum
// halts the step at this layer (glm5.xo reads it in), as does a layer
// none of whose picks the pool holds. One SIMD group.
// p: K, the scale, the picks' place in idx, the layer's place in tab, the heavy share, the layer
kernel void g5rskip(device float *sc [[buffer(0)]], device const uint *idx [[buffer(1)]],
                    device const uint *tab [[buffer(2)]], device uint *halt [[buffer(3)]],
                    device float *shr [[buffer(4)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  bool in = t.x < p[0];
  float v = in ? sc[t.x] : 0.0f;
  bool held = in && tab[p[3] + idx[p[2] + min(t.x, p[0] - 1)]] != 0xffffffffu;
  float sum = simd_sum(v) + 1e-20f;
  float lack = simd_sum((in && !held) ? v : 0.0f) / sum;
  float big = simd_max((in && !held) ? v : 0.0f) / sum;
  uint any = simd_sum(held ? 1u : 0u);
  if (t.x == 0) shr[p[5]] = lack;
  if (big > as_type<float>(p[4]) || any == 0) {
    if (t.x == 0) halt[0] = p[5] + 1;
    return;
  }
  if (in) sc[t.x] = held ? v / sum * as_type<float>(p[1]) : 0.0f;
}

// q35conv (qwen35.metal) with the scout's rule: in a halted run with halt[1] not 0 the output is made and the
// positions before stay as they are.
kernel void g5conv(device const float *qkv [[buffer(0)]], device float *st [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                   device const uint *halt [[buffer(4)]],
                   constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  bool sc = halt[0] != 0;
  if (sc && halt[1] == 0) return;
  uint C = p[0];
  float x0 = st[c], x1 = st[C + c], x2 = st[2 * C + c], x3 = qkv[c];
  float v = bf(w[c * 4]) * x0 + bf(w[c * 4 + 1]) * x1 + bf(w[c * 4 + 2]) * x2 + bf(w[c * 4 + 3]) * x3;
  out[c] = v / (1.0f + exp(-v));
  if (sc) return;
  st[c] = x1;
  st[C + c] = x2;
  st[2 * C + c] = x3;
}
