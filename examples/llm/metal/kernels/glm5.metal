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

// out[i] = src[i] (a pair pass's kept copy of a linear layer's carried state, glm5.xo keep_state).
kernel void g5copy(device const float *src [[buffer(0)]], device float *out [[buffer(1)]],
                   uint t [[thread_position_in_grid]]) {
  out[t] = src[t];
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
  // (logit holds the scores, made once by g5score: a score made here twice, as "mine" and in the loop, can
  // round two ways, and an expert that counts itself above itself leaves a pick's slot unwritten; ds41.xo met it)
  uint E = p[0], e = t.y;
  float mine = logit[e] + bias[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) {
    float v = logit[o] + bias[o];
    above += (o != e && (v > mine || (v == mine && o < e))) ? 1 : 0;
  }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[p[2] + above] = e; sc[above] = logit[e]; }
}
// The router's logits to scores in place: sigmoid. A thread an expert.
kernel void g5score(device float *logit [[buffer(0)]], device const uint *halt [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  logit[i] = 1.0f / (1.0f + exp(-logit[i]));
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

// The wide forms (task #970's finding on DeepSeek: a kernel that is one SIMD group walking thousands of values
// is slow by its length; g5hcmix's 24 groups over 16,384 values and g5hccollapse's one group over 4,096 were
// that). g5hcmixp: a SIMD group a (row, one of 32 chunks of the row) leaves the chunk's share of the row's dot
// and of the sum of squares in part; g5hcmixf: a SIMD group a row adds its 32 shares. p: 4 H, eps
kernel void g5hcmixp(device const ushort *fn [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], r = t.y / 32, c = t.y % 32, n = K / 32;
  const device ushort *row = fn + r * K + c * n;
  const device float *y = x + c * n;
  float a = 0, ss = 0;
  for (uint i = t.x; i < n; i += 32) { float v = y[i]; a += bf(row[i]) * v; ss += v * v; }
  a = simd_sum(a);
  ss = simd_sum(ss);
  if (t.x == 0) { part[t.y * 2] = a; part[t.y * 2 + 1] = ss; }
}
kernel void g5hcmixf(device const float *part [[buffer(0)]], device float *mix [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  float a = simd_sum(part[(t.y * 32 + t.x) * 2]);
  float ss = simd_sum(part[t.x * 2 + 1]);
  if (t.x == 0) mix[t.y] = a * rsqrt(ss / float(p[0]) + as_type<float>(p[1]));
}
// g5hccollapse in two wide steps: g5colp, a SIMD group a block of 32 values: out = the streams collapsed by
// pre, the block's sum of squares into part; g5colf, a SIMD group a block: out normed with the layer's weights
// in place. p: H; then H, eps
kernel void g5colp(device const float *x [[buffer(0)]], device const float *pre [[buffer(1)]],
                   device float *out [[buffer(2)]], device float *part [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], i = t.y * 32 + t.x;
  float c = pre[0] * x[i] + pre[1] * x[H + i] + pre[2] * x[2 * H + i] + pre[3] * x[3 * H + i];
  out[i] = c;
  float ss = simd_sum(c * c);
  if (t.x == 0) part[t.y] = ss;
}
kernel void g5colf(device float *out [[buffer(0)]], device const float *part [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], blocks = H / 32, i = t.y * 32 + t.x;
  float ss = 0;
  for (uint j = t.x; j < blocks; j += 32) ss += part[j];
  ss = simd_sum(ss);
  out[i] = out[i] * rsqrt(ss / float(H) + as_type<float>(p[1])) * bf(w[i]);
}
// Behind a halt (a scout): the weights of the picks the pool holds are scaled up to the whole of the picks'
// weight (ds41.metal's dsrenorm). One SIMD group. p: K, the picks' place, the layer's first place in tab
kernel void g5renorm(device float *wt [[buffer(0)]], device const uint *tab [[buffer(1)]],
                     device const uint *idx [[buffer(2)]], device const uint *halt [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[0];
  float v = in ? wt[t.x] : 0.0f;
  bool held = in && tab[p[2] + idx[p[1] + (in ? t.x : 0)]] != 0xffffffffu;
  float tot = simd_sum(v), hs = simd_sum(held ? v : 0.0f);
  if (halt[0] == 0) return;
  if (held && hs > 0) wt[t.x] = v * tot / hs;
}
// flag[0] = halt[0], flag[1] = 0: a halt buffer for work a scout does not need (the head).
kernel void g5flag(device const uint *halt [[buffer(0)]], device uint *flag [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  flag[i] = i == 0 ? halt[0] : 0;
}

// A GGUF quant's experts (task #971): rows packed in ggml's i-quant blocks of 256 values. The decoders follow
// ggml's dequantize_row_iq2_xs, dequantize_row_iq3_xxs and dequantize_row_iq4_xs (ggml/src/ggml-quants.c, MIT;
// the tables and the notice are in ggml_iq.metal). g5iq8: the 8 values of group g (0..31) of a block, as two
// float4. The types are GGUF's numbers: 17: IQ2_XS (74 bytes a block: a half scale, 32 uint16 of a 9 bit grid index and a 7 bit sign
// index, 8 scale bytes); 18: IQ3_XXS (98 bytes: the scale, 64 grid bytes, 8 uint32 of 4 sign indexes and a
// scale); 23: IQ4_XS (136 bytes: the scale, 16 bits and 4 bytes of sub-block scales, 128 bytes of nibbles).
static inline float g5iq_d(const device uchar *blk) {
  ushort hb = ushort(uint(blk[0]) | (uint(blk[1]) << 8));
  return float(as_type<half>(hb));
}
static inline void g5iq8(const device uchar *blk, uint type, uint g, thread float4 &v0, thread float4 &v1) {
  float d = g5iq_d(blk);
  uint ib = g / 4, l = g % 4;
  if (type == 17) {
    uint q = uint(blk[2 + 2 * g]) | (uint(blk[3 + 2 * g]) << 8);
    uint sc = blk[66 + ib];
    float db = d * (0.5f + float(l < 2 ? (sc & 15u) : (sc >> 4))) * 0.25f;
    ulong grid = gq_iq2xs_grid[q & 511u];
    uint sg = gq_ksigns_iq2xs[q >> 9];
    uint lo = uint(grid), hi = uint(grid >> 32);
    float4 a = float4(float(lo & 255u), float((lo >> 8) & 255u), float((lo >> 16) & 255u), float(lo >> 24));
    float4 b = float4(float(hi & 255u), float((hi >> 8) & 255u), float((hi >> 16) & 255u), float(hi >> 24));
    v0 = db * a * float4((sg & 1u) ? -1.0f : 1.0f, (sg & 2u) ? -1.0f : 1.0f, (sg & 4u) ? -1.0f : 1.0f, (sg & 8u) ? -1.0f : 1.0f);
    v1 = db * b * float4((sg & 16u) ? -1.0f : 1.0f, (sg & 32u) ? -1.0f : 1.0f, (sg & 64u) ? -1.0f : 1.0f, (sg & 128u) ? -1.0f : 1.0f);
    return;
  }
  if (type == 18) {
    const device uchar *qs = blk + 2;
    uint aux = uint(qs[64 + 4 * ib]) | (uint(qs[65 + 4 * ib]) << 8) | (uint(qs[66 + 4 * ib]) << 16) | (uint(qs[67 + 4 * ib]) << 24);
    float db = d * (0.5f + float(aux >> 28)) * 0.5f;
    uint sg = gq_ksigns_iq2xs[(aux >> (7 * l)) & 127u];
    uint lo = gq_iq3xxs_grid[qs[8 * ib + 2 * l]], hi = gq_iq3xxs_grid[qs[8 * ib + 2 * l + 1]];
    float4 a = float4(float(lo & 255u), float((lo >> 8) & 255u), float((lo >> 16) & 255u), float(lo >> 24));
    float4 b = float4(float(hi & 255u), float((hi >> 8) & 255u), float((hi >> 16) & 255u), float(hi >> 24));
    v0 = db * a * float4((sg & 1u) ? -1.0f : 1.0f, (sg & 2u) ? -1.0f : 1.0f, (sg & 4u) ? -1.0f : 1.0f, (sg & 8u) ? -1.0f : 1.0f);
    v1 = db * b * float4((sg & 16u) ? -1.0f : 1.0f, (sg & 32u) ? -1.0f : 1.0f, (sg & 64u) ? -1.0f : 1.0f, (sg & 128u) ? -1.0f : 1.0f);
    return;
  }
  if (type == 16) {
    // IQ2_XXS (66 bytes: the scale, 32 uint16; a sub-block is 4 grid bytes and a uint32 of 4 sign indexes and a scale)
    const device uchar *qs = blk + 2 + 8 * ib;
    uint aux = uint(qs[4]) | (uint(qs[5]) << 8) | (uint(qs[6]) << 16) | (uint(qs[7]) << 24);
    float db = d * (0.5f + float(aux >> 28)) * 0.25f;
    ulong grid = gq_iq2xxs_grid[qs[l]];
    uint sg = gq_ksigns_iq2xs[(aux >> (7 * l)) & 127u];
    uint lo = uint(grid), hi = uint(grid >> 32);
    float4 a = float4(float(lo & 255u), float((lo >> 8) & 255u), float((lo >> 16) & 255u), float(lo >> 24));
    float4 b = float4(float(hi & 255u), float((hi >> 8) & 255u), float((hi >> 16) & 255u), float(hi >> 24));
    v0 = db * a * float4((sg & 1u) ? -1.0f : 1.0f, (sg & 2u) ? -1.0f : 1.0f, (sg & 4u) ? -1.0f : 1.0f, (sg & 8u) ? -1.0f : 1.0f);
    v1 = db * b * float4((sg & 16u) ? -1.0f : 1.0f, (sg & 32u) ? -1.0f : 1.0f, (sg & 64u) ? -1.0f : 1.0f, (sg & 128u) ? -1.0f : 1.0f);
    return;
  }
  if (type == 22) {
    // IQ2_S (82 bytes: the scale, 32 grid bytes, 32 sign bytes, 8 bytes of grid high bits, 8 scale bytes)
    uint sc = blk[74 + ib];
    float db = d * (0.5f + float(l < 2 ? (sc & 15u) : (sc >> 4))) * 0.25f;
    uint gi = uint(blk[2 + 4 * ib + l]) | ((uint(blk[66 + ib]) << (8 - 2 * l)) & 0x300u);
    ulong grid = gq_iq2s_grid[gi];
    uint sg = blk[34 + 4 * ib + l];
    uint lo = uint(grid), hi = uint(grid >> 32);
    float4 a = float4(float(lo & 255u), float((lo >> 8) & 255u), float((lo >> 16) & 255u), float(lo >> 24));
    float4 b = float4(float(hi & 255u), float((hi >> 8) & 255u), float((hi >> 16) & 255u), float(hi >> 24));
    v0 = db * a * float4((sg & 1u) ? -1.0f : 1.0f, (sg & 2u) ? -1.0f : 1.0f, (sg & 4u) ? -1.0f : 1.0f, (sg & 8u) ? -1.0f : 1.0f);
    v1 = db * b * float4((sg & 16u) ? -1.0f : 1.0f, (sg & 32u) ? -1.0f : 1.0f, (sg & 64u) ? -1.0f : 1.0f, (sg & 128u) ? -1.0f : 1.0f);
    return;
  }
  if (type == 19) {
    // IQ1_S (50 bytes: the scale, 32 grid bytes, 8 uint16 of 3 high bits a group, a 3 bit scale and a sign of
    // the shift): a value is dl * (the grid's signed byte + or - 0.125)
    uint qh = uint(blk[34 + 2 * ib]) | (uint(blk[35 + 2 * ib]) << 8);
    float dl = d * float(2 * ((qh >> 12) & 7u) + 1);
    float delta = (qh & 0x8000u) != 0 ? -0.125f : 0.125f;
    ulong grid = gq_iq1s_grid[uint(blk[2 + 4 * ib + l]) | (((qh >> (3 * l)) & 7u) << 8)];
    uint lo = uint(grid), hi = uint(grid >> 32);
    float4 a = float4(float(char(lo & 255u)), float(char((lo >> 8) & 255u)), float(char((lo >> 16) & 255u)), float(char(lo >> 24)));
    float4 b = float4(float(char(hi & 255u)), float(char((hi >> 8) & 255u)), float(char((hi >> 16) & 255u)), float(char(hi >> 24)));
    v0 = dl * (a + delta);
    v1 = dl * (b + delta);
    return;
  }
  // IQ4_XS: sub-block ib of 32 values, the group's 8 values from value l * 8 of it
  uint sh = uint(blk[2]) | (uint(blk[3]) << 8);
  uint ls = ((uint(blk[4 + ib / 2]) >> (4 * (ib % 2))) & 15u) | (((sh >> (2 * ib)) & 3u) << 4);
  float dl = d * (float(ls) - 32.0f);
  const device uchar *qs = blk + 8 + 16 * ib;
  float v[8];
  for (uint j = 0; j < 8; j++) {
    uint at = l * 8 + j;
    uint byte = qs[at & 15u];
    v[j] = dl * float(gq_kvalues_iq4nl[at < 16 ? (byte & 15u) : (byte >> 4)]);
  }
  v0 = float4(v[0], v[1], v[2], v[3]);
  v1 = float4(v[4], v[5], v[6], v[7]);
}
// A block's bytes by type.
static inline uint g5iq_bs(uint type) {
  if (type == 19) return 50u;
  if (type == 16) return 66u;
  if (type == 22) return 82u;
  if (type == 14) return 210u;
  if (type == 13) return 176u;
  if (type == 8) return 272u;
  return type == 17 ? 74u : (type == 18 ? 98u : (type == 23 ? 136u : (type == 10 ? 84u : (type == 11 ? 110u : 144u))));
}
// One row of K values in i-quant blocks times x: the lane's group of 8 in every block.
static inline float g5iqdot(const device uchar *row, uint type, const device float *x, uint K, uint lane) {
  uint bs = g5iq_bs(type);
  if (type == 19) {
    // (IQ1_S: value = dl * (the grid's signed byte + delta), so the row's part is dl * (grid . x + delta * sum x))
    uint ib = lane / 4, l = lane % 4;
    float acc = 0;
    for (uint b = 0; b < K / 256; b++) {
      const device uchar *blk = row + b * 50;
      uint qh = uint(blk[34 + 2 * ib]) | (uint(blk[35 + 2 * ib]) << 8);
      float dl = g5iq_d(blk) * float(2 * ((qh >> 12) & 7u) + 1);
      float delta = (qh & 0x8000u) != 0 ? -0.125f : 0.125f;
      ulong grid = gq_iq1s_grid[uint(blk[2 + 4 * ib + l]) | (((qh >> (3 * l)) & 7u) << 8)];
      float4 a = float4((int4(int(uint(grid))) << int4(24, 16, 8, 0)) >> 24);
      float4 c = float4((int4(int(uint(grid >> 32))) << int4(24, 16, 8, 0)) >> 24);
      float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
      acc += dl * (dot(a, y0) + dot(c, y1) + delta * (sum4(y0) + sum4(y1)));
    }
    return acc;
  }
  if (type == 17) {
    // (IQ2_XS: a group is a uint16, 9 bits of grid index and 7 of sign index; a scale nibble a 16 values)
    uint ib = lane / 4, l = lane % 4;
    float acc = 0;
    for (uint b = 0; b < K / 256; b++) {
      const device uchar *blk = row + b * 74;
      uint q = uint(blk[2 + 2 * lane]) | (uint(blk[3 + 2 * lane]) << 8);
      uint sc = blk[66 + ib];
      float db = g5iq_d(blk) * (0.5f + float(l < 2 ? (sc & 15u) : (sc >> 4))) * 0.25f;
      ulong grid = gq_iq2xs_grid[q & 511u];
      uint sg = gq_ksigns_iq2xs[q >> 9];
      float4 a = float4((uint4(uint(grid)) >> uint4(0, 8, 16, 24)) & 255u);
      float4 c = float4((uint4(uint(grid >> 32)) >> uint4(0, 8, 16, 24)) & 255u);
      float4 s0 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(0, 1, 2, 3)) & 1u);
      float4 s1 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(4, 5, 6, 7)) & 1u);
      float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
      acc += db * (dot(a * s0, y0) + dot(c * s1, y1));
    }
    return acc;
  }
  if (type == 18) {
    // (IQ3_XXS: two grid bytes a group, each 4 values; a uint32 a 32 values of 4 sign indexes and a scale)
    uint ib = lane / 4, l = lane % 4;
    float acc = 0;
    for (uint b = 0; b < K / 256; b++) {
      const device uchar *qs = row + b * 98 + 2;
      uint aux = uint(qs[64 + 4 * ib]) | (uint(qs[65 + 4 * ib]) << 8) | (uint(qs[66 + 4 * ib]) << 16) | (uint(qs[67 + 4 * ib]) << 24);
      float db = g5iq_d(qs - 2) * (0.5f + float(aux >> 28)) * 0.5f;
      uint sg = gq_ksigns_iq2xs[(aux >> (7 * l)) & 127u];
      float4 a = float4((uint4(gq_iq3xxs_grid[qs[8 * ib + 2 * l]]) >> uint4(0, 8, 16, 24)) & 255u);
      float4 c = float4((uint4(gq_iq3xxs_grid[qs[8 * ib + 2 * l + 1]]) >> uint4(0, 8, 16, 24)) & 255u);
      float4 s0 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(0, 1, 2, 3)) & 1u);
      float4 s1 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(4, 5, 6, 7)) & 1u);
      float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
      acc += db * (dot(a * s0, y0) + dot(c * s1, y1));
    }
    return acc;
  }
  if (type == 16) {
    // (IQ2_XXS: value = db * the grid's byte * its sign)
    uint ib = lane / 4, l = lane % 4;
    float acc = 0;
    for (uint b = 0; b < K / 256; b++) {
      const device uchar *blk = row + b * 66;
      const device uchar *qs = blk + 2 + 8 * ib;
      uint aux = uint(qs[4]) | (uint(qs[5]) << 8) | (uint(qs[6]) << 16) | (uint(qs[7]) << 24);
      float db = g5iq_d(blk) * (0.5f + float(aux >> 28)) * 0.25f;
      ulong grid = gq_iq2xxs_grid[qs[l]];
      uint sg = gq_ksigns_iq2xs[(aux >> (7 * l)) & 127u];
      float4 a = float4((uint4(uint(grid)) >> uint4(0, 8, 16, 24)) & 255u);
      float4 c = float4((uint4(uint(grid >> 32)) >> uint4(0, 8, 16, 24)) & 255u);
      float4 s0 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(0, 1, 2, 3)) & 1u);
      float4 s1 = 1.0f - 2.0f * float4((uint4(sg) >> uint4(4, 5, 6, 7)) & 1u);
      float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
      acc += db * (dot(a * s0, y0) + dot(c * s1, y1));
    }
    return acc;
  }
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    float4 v0, v1;
    g5iq8(row + b * bs, type, lane, v0, v1);
    acc += dot(v0, ld4(x + b * 256 + lane * 8)) + dot(v1, ld4(x + b * 256 + lane * 8 + 4));
  }
  return acc;
}
// The values of n i-quant blocks (the unit tests' check against ggml's own). A thread a value. p: type
kernel void g5iqdeq(device const uchar *blk [[buffer(0)]], device float *out [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint b = i / 256, r = i % 256;
  float4 v0, v1;
  g5iq8(blk + b * g5iq_bs(p[0]), p[0], r / 8, v0, v1);
  uint j = r % 8;
  out[i] = j < 4 ? v0[j] : v1[j - 4];
}
// out[row] = (an i-quant row) . x. A SIMD group a row. p: K, type
kernel void g5iqlin(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  float a = simd_sum(g5iqdot(w + t.y * (K / 256) * g5iq_bs(p[1]), p[1], x, K, t.x));
  if (t.x == 0) out[t.y] = a;
}

// Q6_K (type 14): a block of 256 values is 210 bytes: 128 of low 4 bits, 64 of high 2 bits, 16 scales (int8,
// one a 16 values) and d (float16). The values lie in two halves of 128, each four quarters of 32: quarter k of
// half n has its low bits in byte n * 64 + l + (k & 1) * 32 (the high nibble for k >= 2) and its high bits in
// byte 128 + n * 32 + l, bits 2 k on; the value is the 6 bits - 32. A lane's 8 values unscaled and their scale.
static inline void kq6(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  uint n = l / 16, r = (l % 16) * 8, k = r / 32, l0 = r % 32;
  const device uchar *ql = blk + n * 64 + l0 + (k & 1) * 32;
  const device uchar *qh = blk + 128 + n * 32 + l0;
  uint4 a = uint4(ql[0], ql[1], ql[2], ql[3]), b = uint4(ql[4], ql[5], ql[6], ql[7]);
  uint4 ha = uint4(qh[0], qh[1], qh[2], qh[3]), hb = uint4(qh[4], qh[5], qh[6], qh[7]);
  uint sh = k >= 2 ? 4u : 0u;
  v0 = float4(((a >> sh) & 15) | (((ha >> (2 * k)) & 3) << 4)) - 32.0f;
  v1 = float4(((b >> sh) & 15) | (((hb >> (2 * k)) & 3) << 4)) - 32.0f;
  uint s = blk[192 + n * 8 + l0 / 16 + 2 * k];
  sc = kqh(blk + 208) * (float(s) - (s > 127 ? 256.0f : 0.0f));
  mn = 0;
}
// Q5_K (type 13): a block of 256 values is 176 bytes: d and dmin, the 12 scale bytes of Q4_K, 32 bytes of high
// bits (bit 2 c + hf of byte l for chunk c of 64 values and its half hf) and 128 of low 4 bits laid out as Q4_K's.
static inline void kq5(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  uint c = l / 8, hf = (l % 8) / 4, l32 = (l % 4) * 8, bit = 2 * c + hf;
  const device uchar *q = blk + 48 + 32 * c + l32;
  const device uchar *h = blk + 16 + l32;
  uint4 a = uint4(q[0], q[1], q[2], q[3]), b = uint4(q[4], q[5], q[6], q[7]);
  uint4 ha = uint4(h[0], h[1], h[2], h[3]), hb = uint4(h[4], h[5], h[6], h[7]);
  v0 = float4(((a >> (4 * hf)) & 15) + 16 * ((ha >> bit) & 1));
  v1 = float4(((b >> (4 * hf)) & 15) + 16 * ((hb >> bit) & 1));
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
// Q8_0 (type 8): 32 values are 34 bytes, d (float16) and 32 int8; 256 values are 8 of them, 272 bytes.
static inline void kq8(const device uchar *blk, uint l, thread float4 &v0, thread float4 &v1, thread float &sc, thread float &mn) {
  const device uchar *b = blk + (l / 4) * 34;
  const device uchar *q = b + 2 + (l % 4) * 8;
  uint4 a = uint4(q[0], q[1], q[2], q[3]), c = uint4(q[4], q[5], q[6], q[7]);
  v0 = float4(a) - 256.0f * float4(a >> 7);
  v1 = float4(c) - 256.0f * float4(c >> 7);
  sc = kqh(b);
  mn = 0;
}
// A lane's 8 values of a block of 256 of any type this engine decodes, scaled.
static inline void g5gq8(const device uchar *blk, uint type, uint lane, thread float4 &v0, thread float4 &v1) {
  if (type >= 16) {
    g5iq8(blk, type, lane, v0, v1);
    return;
  }
  float sc, mn;
  if (type == 10) kq2(blk, lane, v0, v1, sc, mn);
  else if (type == 11) kq3(blk, lane, v0, v1, sc, mn);
  else if (type == 14) kq6(blk, lane, v0, v1, sc, mn);
  else if (type == 13) kq5(blk, lane, v0, v1, sc, mn);
  else if (type == 8) kq8(blk, lane, v0, v1, sc, mn);
  else kq4(blk, lane, v0, v1, sc, mn);
  v0 = sc * v0 - mn;
  v1 = sc * v1 - mn;
}
// The values of n blocks of any type (the unit tests' check against ggml's own). A thread a value. p: type
kernel void g5gqdeq(device const uchar *blk [[buffer(0)]], device float *out [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint b = i / 256, r = i % 256;
  float4 v0, v1;
  g5gq8(blk + b * g5iq_bs(p[0]), p[0], r / 8, v0, v1);
  uint j = r % 8;
  out[i] = j < 4 ? v0[j] : v1[j - 4];
}

// One row of K values in a GGUF quant's blocks times x, the lane's group of 8 in every block: the i-quants
// above, or a K-quant (10: Q2_K, 84 bytes a block; 11: Q3_K, 110; 12: Q4_K, 144) through qwen.metal's kq2, kq3
// and kq4 (a lane's 8 values unscaled, with their scale and minimum).
static inline float q4dot_w(const device uchar *row, const device float *x, const device float *ys, bool use_ys, uint K, uint lane);
static inline uint4 ld4b(const device uchar *p) { return uint4(*(const device packed_uchar4 *)p); }
// A Q5_K row times x (kq5's layout), the lane's 8 codes and high bits four bytes at a time.
static inline float q5dot_w(const device uchar *row, const device float *x, uint K, uint lane) {
  uint c = lane / 8, hf = (lane % 8) / 4, l32 = (lane % 4) * 8, sb = 2 * c + hf;
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    const device uchar *blk = row + b * 176;
    const device uchar *q = blk + 48 + 32 * c + l32;
    const device uchar *h = blk + 16 + l32;
    float4 v0 = float4(((ld4b(q) >> (4 * hf)) & 15) + 16 * ((ld4b(h) >> sb) & 1));
    float4 v1 = float4(((ld4b(q + 4) >> (4 * hf)) & 15) + 16 * ((ld4b(h + 4) >> sb) & 1));
    const device uchar *s = blk + 4;
    uint s6, m6;
    if (sb < 4) {
      s6 = s[sb] & 63;
      m6 = s[sb + 4] & 63;
    } else {
      s6 = (s[sb + 4] & 15) | ((s[sb - 4] >> 6) << 4);
      m6 = (s[sb + 4] >> 4) | ((s[sb] >> 6) << 4);
    }
    float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
    acc += kqh(blk) * float(s6) * (dot(v0, y0) + dot(v1, y1)) - kqh(blk + 2) * float(m6) * (sum4(y0) + sum4(y1));
  }
  return acc;
}
// A Q6_K row times x (kq6's layout), the same way.
static inline float q6dot_w(const device uchar *row, const device float *x, uint K, uint lane) {
  uint n = lane / 16, r = (lane % 16) * 8, k = r / 32, l0 = r % 32;
  uint sh = k >= 2 ? 4u : 0u;
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    const device uchar *blk = row + b * 210;
    const device uchar *ql = blk + n * 64 + l0 + (k & 1) * 32;
    const device uchar *qh = blk + 128 + n * 32 + l0;
    float4 v0 = float4(((ld4b(ql) >> sh) & 15) | (((ld4b(qh) >> (2 * k)) & 3) << 4)) - 32.0f;
    float4 v1 = float4(((ld4b(ql + 4) >> sh) & 15) | (((ld4b(qh + 4) >> (2 * k)) & 3) << 4)) - 32.0f;
    uint sc = blk[192 + n * 8 + l0 / 16 + 2 * k];
    float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
    acc += kqh(blk + 208) * (float(sc) - (sc > 127 ? 256.0f : 0.0f)) * (dot(v0, y0) + dot(v1, y1));
  }
  return acc;
}
static inline float g5gqdot(const device uchar *row, uint type, const device float *x, uint K, uint lane) {
  if (type >= 16) return g5iqdot(row, type, x, K, lane);
  if (type == 13) return q5dot_w(row, x, K, lane);
  if (type == 14) return q6dot_w(row, x, K, lane);
  // (Q4_K, the dense matrices' type: its codes a word at a time, 28 us against 40 a matrix of 8,192 by 4,096)
  if (type == 12) return q4dot_w(row, x, x, false, K, lane);
  uint bs = g5iq_bs(type);
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
    float4 v0, v1;
    float sc, mn;
    if (type == 10) kq2(row + b * bs, lane, v0, v1, sc, mn);
    else if (type == 11) kq3(row + b * bs, lane, v0, v1, sc, mn);
    else if (type == 14) kq6(row + b * bs, lane, v0, v1, sc, mn);
    else if (type == 13) kq5(row + b * bs, lane, v0, v1, sc, mn);
    else if (type == 8) kq8(row + b * bs, lane, v0, v1, sc, mn);
    else kq4(row + b * bs, lane, v0, v1, sc, mn);
    acc += sc * (dot(v0, y0) + dot(v1, y1)) - mn * (sum4(y0) + sum4(y1));
  }
  return acc;
}
// out[row] = (a row of K values of any type) . x: a dense matrix of a GGUF, its rows one after another. A SIMD
// group a row. K is a multiple of 256, or of 32 under 256 for Q8_0 (whose row is then K / 32 blocks of 34
// bytes, a lane a block). p: K, type
kernel void g5gqlin(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                    device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0];
  float a;
  if (K < 256) {
    float acc = 0;
    if (t.x * 32 < K) {
      const device uchar *b = w + t.y * (K / 32) * 34 + t.x * 34;
      float d = kqh(b);
      for (uint j = 0; j < 32; j++) {
        uint q = b[2 + j];
        acc += (float(q) - (q > 127 ? 256.0f : 0.0f)) * x[t.x * 32 + j];
      }
      acc *= d;
    }
    a = simd_sum(acc);
  } else {
    a = simd_sum(g5gqdot(w + t.y * (K / 256) * g5iq_bs(p[1]), p[1], x, K, t.x));
  }
  if (t.x == 0) out[t.y] = a;
}
// (candidates, XO_G5_BENCH) A Q4_K row times x, a lane's 8 codes from two words; ys: with the sums of x's
// groups of 8 (g5ysum) the minimum's term is one product a block.
static inline float q4dot_w(const device uchar *row, const device float *x, const device float *ys, bool use_ys, uint K, uint lane) {
  uint c = lane / 8, hf = (lane % 8) / 4, l32 = (lane % 4) * 8, sb = 2 * c + hf;
  uint4 sh = uint4(0, 8, 16, 24) + 4 * hf;
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    const device uchar *blk = row + b * 144;
    const device uint *qw = (const device uint *)(blk + 16 + 32 * c + l32);
    float4 v0 = float4((uint4(qw[0]) >> sh) & 15), v1 = float4((uint4(qw[1]) >> sh) & 15);
    const device uchar *s = blk + 4;
    uint s6, m6;
    if (sb < 4) {
      s6 = s[sb] & 63;
      m6 = s[sb + 4] & 63;
    } else {
      s6 = (s[sb + 4] & 15) | ((s[sb - 4] >> 6) << 4);
      m6 = (s[sb + 4] >> 4) | ((s[sb] >> 6) << 4);
    }
    float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
    float ysum = use_ys ? ys[b * 32 + lane] : (sum4(y0) + sum4(y1));
    acc += kqh(blk) * float(s6) * (dot(v0, y0) + dot(v1, y1)) - kqh(blk + 2) * float(m6) * ysum;
  }
  return acc;
}
// (candidate, XO_G5_BENCH) q4dot_w with the products in half precision, the sum in float.
static inline float q4dot_h(const device uchar *row, const device float *x, uint K, uint lane) {
  uint c = lane / 8, hf = (lane % 8) / 4, l32 = (lane % 4) * 8, sb = 2 * c + hf;
  uint4 sh = uint4(0, 8, 16, 24) + 4 * hf;
  float acc = 0;
  for (uint b = 0; b < K / 256; b++) {
    const device uchar *blk = row + b * 144;
    const device uint *qw = (const device uint *)(blk + 16 + 32 * c + l32);
    half4 v0 = half4((uint4(qw[0]) >> sh) & 15), v1 = half4((uint4(qw[1]) >> sh) & 15);
    const device uchar *s = blk + 4;
    uint s6, m6;
    if (sb < 4) {
      s6 = s[sb] & 63;
      m6 = s[sb + 4] & 63;
    } else {
      s6 = (s[sb + 4] & 15) | ((s[sb - 4] >> 6) << 4);
      m6 = (s[sb + 4] >> 4) | ((s[sb] >> 6) << 4);
    }
    half4 y0 = half4(ld4(x + b * 256 + lane * 8)), y1 = half4(ld4(x + b * 256 + lane * 8 + 4));
    half4 one = half4(1.0h);
    acc += kqh(blk) * float(s6) * float(dot(v0, y0) + dot(v1, y1)) - kqh(blk + 2) * float(m6) * float(dot(one, y0) + dot(one, y1));
  }
  return acc;
}
kernel void g5q4lin_h(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                      device const float *ys [[buffer(4)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0];
  float a = simd_sum(q4dot_h(w + t.y * (K / 256) * 144, x, K, t.x));
  if (t.x == 0) out[t.y] = a;
}
// (candidate, XO_G5_BENCH, task #972) A Q4_K row times TWO inputs, its codes decoded once: what a second
// position in a pass would cost a dense matrix. The bench gives the same x twice.
kernel void g5q4lin_2(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                      device const float *ys [[buffer(4)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0], lane = t.x;
  const device uchar *row = w + t.y * (K / 256) * 144;
  uint c = lane / 8, hf = (lane % 8) / 4, l32 = (lane % 4) * 8, sb = 2 * c + hf;
  uint4 sh = uint4(0, 8, 16, 24) + 4 * hf;
  // (the second input: the same vector by a pointer the compiler cannot know is the same)
  const device float *x2 = x + halt[0];
  float a0 = 0, a1 = 0;
  for (uint b = 0; b < K / 256; b++) {
    const device uchar *blk = row + b * 144;
    const device uint *qw = (const device uint *)(blk + 16 + 32 * c + l32);
    float4 v0 = float4((uint4(qw[0]) >> sh) & 15), v1 = float4((uint4(qw[1]) >> sh) & 15);
    const device uchar *s = blk + 4;
    uint s6, m6;
    if (sb < 4) {
      s6 = s[sb] & 63;
      m6 = s[sb + 4] & 63;
    } else {
      s6 = (s[sb + 4] & 15) | ((s[sb - 4] >> 6) << 4);
      m6 = (s[sb + 4] >> 4) | ((s[sb] >> 6) << 4);
    }
    float sc = kqh(blk) * float(s6), mn = kqh(blk + 2) * float(m6);
    float4 y0 = ld4(x + b * 256 + lane * 8), y1 = ld4(x + b * 256 + lane * 8 + 4);
    float4 z0 = ld4(x2 + b * 256 + lane * 8), z1 = ld4(x2 + b * 256 + lane * 8 + 4);
    a0 += sc * (dot(v0, y0) + dot(v1, y1)) - mn * (sum4(y0) + sum4(y1));
    a1 += sc * (dot(v0, z0) + dot(v1, z1)) - mn * (sum4(z0) + sum4(z1));
  }
  a0 = simd_sum(a0);
  a1 = simd_sum(a1);
  if (t.x == 0) out[t.y] = a0 + 1e-30f * a1;
}
kernel void g5ysum(device const float *x [[buffer(0)]], device float *ys [[buffer(1)]],
                   uint i [[thread_position_in_grid]]) {
  ys[i] = sum4(ld4(x + i * 8)) + sum4(ld4(x + i * 8 + 4));
}
kernel void g5q4lin_a(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                      device const float *ys [[buffer(4)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0];
  float a = simd_sum(q4dot_w(w + t.y * (K / 256) * 144, x, ys, false, K, t.x));
  if (t.x == 0) out[t.y] = a;
}
kernel void g5q4lin_b(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                      device const float *ys [[buffer(4)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0];
  float a = simd_sum(q4dot_w(w + t.y * (K / 256) * 144, x, ys, true, K, t.x));
  if (t.x == 0) out[t.y] = a;
}
// Value `flat` of a GGUF tensor's blocks.
static inline float g5gqval(const device uchar *raw, uint type, uint flat) {
  float4 v0, v1;
  uint r = flat % 256;
  g5gq8(raw + (flat / 256) * g5iq_bs(type), type, r / 8, v0, v1);
  uint j = r % 8;
  return j < 4 ? v0[j] : v1[j - 4];
}
// out[i] = the sum of p[0] words from word i * p[0] on: how fast the GPU reads memory (XO_G5_FLOOR).
kernel void g5bsum(device const uint *w [[buffer(0)]], device uint *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], a = 0;
  const device uint *r = w + i * n;
  for (uint j = 0; j < n; j++) a += r[j];
  out[i] = a;
}
// A quantised GGUF tensor's values as bfloat16, rounded to nearest (a tensor the kernels take as values, as
// unsloth's Q8_0 hc_attn_fn). A thread a value. p: type
kernel void g5gq2bf(device const uchar *raw [[buffer(0)]], device ushort *dst [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint b = as_type<uint>(g5gqval(raw, p[0], i));
  b += 0x7FFFu + ((b >> 16) & 1u);
  dst[i] = ushort(b >> 16);
}
// The row kernels for a batch of P inputs (step_multi): out[q * R + row] = (row) . (x + q * K) for q < P, the
// row decoded once. A SIMD group a row; P up to 16. Each input's sum is made as its one-input kernel makes it.
// bfloat16 rows. p: K, P, R
kernel void g5bflinp(device const ushort *w [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0], P = p[1], R = p[2];
  const device ushort *r = w + t.y * K;
  float a[16];
  for (uint q = 0; q < P; q++) a[q] = 0;
  for (uint i = t.x * 4; i < K; i += 128) {
    float4 v = qwbf4(r + i);
    for (uint q = 0; q < P; q++) a[q] += dot(v, ld4(x + q * K + i));
  }
  for (uint q = 0; q < P; q++) {
    float s = simd_sum(a[q]);
    if (t.x == 0) out[q * R + t.y] = s;
  }
}
// MLX packed rows (g5qdot's codes). p: K, bits, P, R
kernel void g5qlinp(device const uint *w [[buffer(0)]], device const half *s [[buffer(1)]],
                    device const half *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], device const uint *halt [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0], bits = p[1], P = p[2], R = p[3], groups = K / 64, units = K / 8;
  const device uint *wr = w + t.y * (groups * 2 * bits);
  const device half *sr = s + t.y * groups, *br = b + t.y * groups;
  float a[16];
  for (uint q = 0; q < P; q++) a[q] = 0;
  uint gw = 2 * bits, mask = (1u << bits) - 1u;
  for (uint u = t.x; u < units; u += 32) {
    float4 c0, c1;
    uint g = u / 8;
    if (bits == 4) {
      uint v = wr[u];
      c0 = nib4(v);
      c1 = nib4(v >> 16);
    } else {
      uint at = (u % 8) * 8 * bits, wi = at >> 5, sh = at & 31;
      const device uint *qw = wr + g * gw + wi;
      ulong v = (ulong(qw[0]) | (ulong(qw[1]) << 32)) >> sh;
      if (sh + 8 * bits > 64) v |= ulong(qw[2]) << (64 - sh);
      c0 = float4(float(uint(v) & mask), float(uint(v >> bits) & mask),
                  float(uint(v >> (2 * bits)) & mask), float(uint(v >> (3 * bits)) & mask));
      c1 = float4(float(uint(v >> (4 * bits)) & mask), float(uint(v >> (5 * bits)) & mask),
                  float(uint(v >> (6 * bits)) & mask), float(uint(v >> (7 * bits)) & mask));
    }
    float sc = float(sr[g]), bi = float(br[g]);
    for (uint q = 0; q < P; q++) {
      float4 y0 = ld4(x + q * K + u * 8), y1 = ld4(x + q * K + u * 8 + 4);
      if (bits == 4) a[q] += sc * (dot4(c0, y0) + dot4(c1, y1)) + bi * (sum4(y0) + sum4(y1));
      else a[q] += sc * (dot(c0, y0) + dot(c1, y1)) + bi * (sum4(y0) + sum4(y1));
    }
  }
  for (uint q = 0; q < P; q++) {
    float sm = simd_sum(a[q]);
    if (t.x == 0) out[q * R + t.y] = sm;
  }
}
// GGUF rows of the dense matrices' types (12 Q4_K, 13 Q5_K, 14 Q6_K, 8 Q8_0; K a multiple of 256): a lane's 8
// codes of a block unscaled with their scale and minimum, then every input. p: K, type, P, R
kernel void g5gqlinp(device const uchar *w [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *out [[buffer(2)]], device const uint *halt [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint K = p[0], type = p[1], P = p[2], R = p[3], bs = g5iq_bs(type);
  const device uchar *row = w + t.y * (K / 256) * bs;
  float a[16];
  for (uint q = 0; q < P; q++) a[q] = 0;
  for (uint b = 0; b < K / 256; b++) {
    float4 v0, v1;
    float sc, mn;
    if (type == 13) kq5(row + b * bs, t.x, v0, v1, sc, mn);
    else if (type == 14) kq6(row + b * bs, t.x, v0, v1, sc, mn);
    else if (type == 8) kq8(row + b * bs, t.x, v0, v1, sc, mn);
    else kq4(row + b * bs, t.x, v0, v1, sc, mn);
    for (uint q = 0; q < P; q++) {
      float4 y0 = ld4(x + q * K + b * 256 + t.x * 8), y1 = ld4(x + q * K + b * 256 + t.x * 8 + 4);
      a[q] += sc * (dot(v0, y0) + dot(v1, y1)) - mn * (sum4(y0) + sum4(y1));
    }
  }
  for (uint q = 0; q < P; q++) {
    float sm = simd_sum(a[q]);
    if (t.x == 0) out[q * R + t.y] = sm;
  }
}
// A GGUF's F32 values that are the model's bfloat16 values widened: their top 16 bits. A thread a value.
kernel void g5f2bf(device const uint *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                   uint i [[thread_position_in_grid]]) {
  dst[i] = ushort(src[i] >> 16);
}
// kv_b_proj as the kernels take it (a head's qk + vd rows of R values, bfloat16, rounded to nearest) from a
// GGUF's attn_k_b (head, R, qk) and attn_v_b (head, vd, R). A thread a value. p: qk, vd, R, k's type, v's type
kernel void g5kvb(device const uchar *k [[buffer(0)]], device const uchar *v [[buffer(1)]],
                  device ushort *dst [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  uint qk = p[0], vd = p[1], R = p[2], row = i / R, c = i % R, hd = row / (qk + vd), j = row % (qk + vd);
  float x = j < qk ? g5gqval(k, p[3], (hd * R + c) * qk + j) : g5gqval(v, p[4], (hd * vd + (j - qk)) * R + c);
  uint b = as_type<uint>(x);
  b += 0x7FFFu + ((b >> 16) & 1u);
  dst[i] = ushort(b >> 16);
}
// g5emb on a GGUF's blocks. p: H, the token, the type
kernel void g5gqemb(device const uchar *emb [[buffer(0)]], device float *x [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  x[i] = g5gqval(emb, p[2], p[1] * H + i % H);
}
// g5xmlp on a GGUF quant's blocks: a slot is the expert's gate blocks at byte 0, its up blocks at byte p[13]
// and its down blocks at byte p[14]. The same rules for a pick the pool lacks (a halt; soft picks or a scout:
// its rows are 0). p: I, H, the picks' place, the layer's first place in tab, slots a pool buffer, a slot's
// words, the gate's type, the up's type, limit, K, layer, soft, the down's type, the up's byte, the down's byte
// xo:params 38
kernel void g5xmlpq(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *x [[buffer(24)]], device float *ff [[buffer(25)]],
                    device uint *halt [[buffer(26)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  bool sc = halt[0] != 0;
  if (sc && halt[1] == 0) return;
  uint I = p[0], H = p[1], j = t.y / I, row = t.y % I;
  uint ent = tab[p[3] + idx[p[2] + j]];
  if (ent == 0xffffffffu) {
    if (p[11] != 0 || sc) { if (t.x == 0) ff[t.y] = 0; return; }
    if (t.x == 0 && row == 0) halt[0] = p[10] + 1;
    return;
  }
  // (an entry: the slot in its class, the class in the top two bits; the class table at p[16], four words a
  // class: its first buffer, slots a buffer, a slot's words, the up's byte; a source's three types at p[32])
  uint cl = ent >> 30, slot = ent & 0x3fffffffu, ty = 32 + (cl >> 1) * 3;
  uint kb0 = p[16 + cl * 4], cper = p[17 + cl * 4], cw = p[18 + cl * 4], cgz = p[19 + cl * 4];
  const device uint *cs[22] = QW_POOLS;
  const device uchar *base = (const device uchar *)(cs[kb0 + slot / cper] + (slot % cper) * cw);
  uint nb = H / 256;
  float a = simd_sum(g5gqdot(base + row * nb * g5iq_bs(p[ty]), p[ty], x, H, t.x));
  float c = simd_sum(g5gqdot(base + cgz + row * nb * g5iq_bs(p[ty + 1]), p[ty + 1], x, H, t.x));
  float lim = as_type<float>(p[8]);
  a = min(a, lim);
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * clamp(c, -lim, lim);
}
// g5xdown on a GGUF quant's blocks. p as g5xmlpq's.
// xo:params 38
kernel void g5xdownq(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device float *out [[buffer(26)]], device const uint *halt [[buffer(27)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint I = p[0], K = p[9], nb = I / 256;
  const device uint *cs[22] = QW_POOLS;
  float acc = 0;
  for (uint j = 0; j < K; j++) {
    float w = wt[j];
    uint ent = tab[p[3] + idx[p[2] + j]];
    if (w == 0.0f || ent == 0xffffffffu) continue;
    // (the entry's class and the class table: see g5xmlpq)
    uint cl = ent >> 30, slot = ent & 0x3fffffffu, ty = p[34 + (cl >> 1) * 3];
    uint kb0 = p[16 + cl * 4], cper = p[17 + cl * 4], cw = p[18 + cl * 4], cgz = p[19 + cl * 4];
    const device uchar *base = (const device uchar *)(cs[kb0 + slot / cper] + (slot % cper) * cw);
    acc += w * g5gqdot(base + 2 * cgz + t.y * nb * g5iq_bs(ty), ty, ff + j * I, I, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}
