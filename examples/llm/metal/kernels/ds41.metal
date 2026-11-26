// DeepSeek-V4.1-Flash on the GPU (ds41.xo, task #970): the kernels of a
// token's step, float32 throughout. After mlx-vlm's
// models/deepseek_v41 (language.py, engram.py, fakequant.py) and
// deepseek_v4 (the rotation, the joint softmax). The residual is four
// streams with hyper connections as GLM-5.3-Flash's (glm5.metal's
// g5hcsink, g5hccollapse and g5hcexpand are used as they are), a
// sublayer's mixes feeding the next sublayer. Attention keeps ONE vector
// a position (key and value at once): a window of the last positions,
// and from layer 2 on a pool of compressed positions of which an indexer
// selects some. The model was trained with several activations rounded
// through FP8 or FP4 and written back; dsfq8, dsfq4 and dsfq4c do the
// same rounding.

// One row of a matrix packed at B bits a code (MLX's affine form: an
// LSB-first bit stream, a group of 64 codes 2 B words; a value is
// code * scale + bias, scale and bias a group, bf16) times x: the lane's
// units of 8 codes (unit lane, lane + 32, ...).
static inline float dsqdot(const device uint *w, const device ushort *s, const device ushort *b,
                           const device float *x, uint K, uint bits, uint lane) {
  float acc = 0;
  if (bits == 8) {
    // (a word is 4 codes, 16 words a group: a lane takes words lane, lane + 32, ...)
    uint words = K / 4;
    for (uint i = lane; i < words; i += 32) {
      uint v = w[i];
      float4 c = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
      float4 y = ld4(x + i * 4);
      acc += bf(s[i / 16]) * dot(c, y) + bf(b[i / 16]) * sum4(y);
    }
    return acc;
  }
  if (bits == 2) {
    // (a word is 16 codes, 4 words a group)
    uint words = K / 16;
    for (uint i = lane; i < words; i += 32) {
      uint v = w[i];
      float d = 0, sm = 0;
      for (uint q = 0; q < 4; q++) {
        float4 c = float4((uint4(v >> (8 * q)) >> uint4(0, 2, 4, 6)) & 3u);
        float4 y = ld4(x + i * 16 + q * 4);
        d += dot(c, y);
        sm += sum4(y);
      }
      acc += bf(s[i / 4]) * d + bf(b[i / 4]) * sm;
    }
    return acc;
  }
  uint units = K / 8, gw = 2 * bits, mask = (1u << bits) - 1u;
  for (uint u = lane; u < units; u += 32) {
    uint g = u / 8, at = (u % 8) * 8 * bits, wi = at >> 5, sh = at & 31;
    const device uint *q = w + g * gw + wi;
    ulong v = ulong(q[0]) >> sh;
    if (sh + 8 * bits > 32) v |= ulong(q[1]) << (32 - sh);
    if (sh + 8 * bits > 64) v |= ulong(q[2]) << (64 - sh);
    float4 c0 = float4(float(uint(v) & mask), float(uint(v >> bits) & mask),
                       float(uint(v >> (2 * bits)) & mask), float(uint(v >> (3 * bits)) & mask));
    float4 c1 = float4(float(uint(v >> (4 * bits)) & mask), float(uint(v >> (5 * bits)) & mask),
                       float(uint(v >> (6 * bits)) & mask), float(uint(v >> (7 * bits)) & mask));
    float4 y0 = ld4(x + u * 8), y1 = ld4(x + u * 8 + 4);
    acc += bf(s[g]) * (dot(c0, y0) + dot(c1, y1)) + bf(b[g]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}

// out[row] = (packed row) . x. A SIMD group a row. p: K, bits
kernel void dsqlin(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bits = p[1], words = K / 64 * 2 * bits, groups = K / 64;
  float a = simd_sum(dsqdot(w + t.y * words, s + t.y * groups, b + t.y * groups, x, K, bits, t.x));
  if (t.x == 0) out[t.y] = a;
}

// dsqlin for P inputs at once (task #974): out[q * R + row] = (packed row) . x[q * K ...]. A row's codes are
// read P times by the same lanes (from the cache after the first), each time by dsqdot itself: a kernel that
// unpacked a row once for every input summed to other last bits than dsqdot (the compiler contracts the two
// differently), and the rounding steps after it made other tokens of them (the real model's 30 tokens differed
// from the 10th on). p: K, bits, P, R
kernel void dsqlinp(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bits = p[1], P = p[2], R = p[3], rw = K / 64 * 2 * bits, groups = K / 64;
  for (uint q = 0; q < P; q++) {
    float a = simd_sum(dsqdot(w + t.y * rw, s + t.y * groups, b + t.y * groups, x + q * K, K, bits, t.x));
    if (t.x == 0) out[q * R + t.y] = a;
  }
}

// 2^ceil(log2(x)) for a positive normal float, by its bits (fakequant.py's _ue8m0_scale).
static inline float ds_pow2ceil(float x) {
  uint bits = as_type<uint>(x);
  uint e = (bits >> 23) + ((bits & 0x7fffffu) != 0 ? 1u : 0u);
  return as_type<float>(e << 23);
}
// A value rounded to FP8 e4m3's grid (spacing 2^(exponent - 3), no finer than 2^-9; ties to even), |v| <= 448.
static inline float ds_e4m3(float v) {
  uint vb = as_type<uint>(fabs(v));
  int qe = max(int(vb >> 23) - 3, 118);
  float step = as_type<float>(uint(qe) << 23);
  return rint(v / step) * step;
}
// A value rounded to FP4 e2m1's grid {0, .5, 1, 1.5, 2, 3, 4, 6}, ties to even, |v| <= 6.
static inline float ds_e2m1(float v) {
  float m = fabs(v);
  uint idx = (m > 0.25f ? 1u : 0u) + (m > 1.25f ? 1u : 0u) + (m > 2.5f ? 1u : 0u) + (m > 5.0f ? 1u : 0u)
           + (m >= 0.75f ? 1u : 0u) + (m >= 1.75f ? 1u : 0u) + (m >= 3.5f ? 1u : 0u);
  float r = idx == 0 ? 0.0f : idx == 1 ? 0.5f : idx == 2 ? 1.0f : idx == 3 ? 1.5f : idx == 4 ? 2.0f : idx == 5 ? 3.0f : idx == 6 ? 4.0f : 6.0f;
  return v > 0 ? r : (v < 0 ? -r : 0.0f);
}

// fake_quant_fp8_ue8m0: blocks of 32 (a SIMD group), a power of two scale
// from the block's largest magnitude (no less than 1e-4). p[0] 0: a copy.
kernel void dsfq8(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint i = t.y * 32 + t.x;
  float v = x[i];
  float amax = max(simd_max(fabs(v)), 1e-4f);
  if (p[0] == 0) { out[i] = v; return; }
  float scale = ds_pow2ceil(amax * (1.0f / 448.0f));
  out[i] = ds_e4m3(clamp(v / scale, -448.0f, 448.0f)) * scale;
}
// fake_quant_fp4_ue8m0 (the indexer's queries and keys): blocks of 32, a
// power of two scale (the magnitude no less than 6 * 2^-126).
kernel void dsfq4(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint i = t.y * 32 + t.x;
  float v = x[i];
  float amax = max(simd_max(fabs(v)), 6.0f * 0x1p-126f);
  if (p[0] == 0) { out[i] = v; return; }
  float scale = ds_pow2ceil(amax * (1.0f / 6.0f));
  out[i] = ds_e2m1(clamp(v / scale, -6.0f, 6.0f)) * scale;
}
// fake_quant_fp4_e4m3 (the compressed positions): blocks of 16 (a SIMD
// group holds two), the scale the block's largest magnitude (no less
// than 6 * 2^-9) / 6 rounded to e4m3.
kernel void dsfq4c(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint i = t.y * 32 + t.x;
  float v = x[i];
  float lo = simd_max(t.x < 16 ? fabs(v) : 0.0f), hi = simd_max(t.x < 16 ? 0.0f : fabs(v));
  if (p[0] == 0) { out[i] = v; return; }
  float amax = max(t.x < 16 ? lo : hi, 6.0f * 0x1p-9f);
  float scale = ds_e4m3(amax / 6.0f);
  out[i] = ds_e2m1(clamp(v / scale, -6.0f, 6.0f)) * scale;
}

// A hyper connection's 24 mixes with float32 rows (glm5.metal's g5hcmix
// has bf16 rows). A SIMD group a row. p: 4 H, eps
kernel void dshcmix(device const float *fn [[buffer(0)]], device const float *x [[buffer(1)]],
                    device float *mix [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  const device float *r = fn + t.y * K;
  float a = 0, ss = 0;
  for (uint i = t.x; i < K; i += 32) { float v = x[i]; a += r[i] * v; ss += v * v; }
  a = simd_sum(a);
  ss = simd_sum(ss);
  if (t.x == 0) mix[t.y] = a * rsqrt(ss / float(K) + as_type<float>(p[1]));
}

// dshcmix in two steps, for the real model's 20,480 values a row (24 SIMD groups walking them were the
// slowest part of a layer): a SIMD group a (row, one of 32 chunks of the row) leaves the chunk's share of the
// row's dot and of the sum of squares in part; then a SIMD group a row adds its 32 shares. p: 4 H, eps
kernel void dshcmixp(device const float *fn [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], r = t.y / 32, c = t.y % 32, n = K / 32;
  const device float *row = fn + r * K + c * n;
  const device float *y = x + c * n;
  float a = 0, ss = 0;
  for (uint i = t.x; i < n; i += 32) { float v = y[i]; a += row[i] * v; ss += v * v; }
  a = simd_sum(a);
  ss = simd_sum(ss);
  if (t.x == 0) { part[t.y * 2] = a; part[t.y * 2 + 1] = ss; }
}
kernel void dshcmixf(device const float *part [[buffer(0)]], device float *mix [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  float a = simd_sum(part[(t.y * 32 + t.x) * 2]);
  float ss = simd_sum(part[t.x * 2 + 1]);
  if (t.x == 0) mix[t.y] = a * rsqrt(ss / float(p[0]) + as_type<float>(p[1]));
}

// dst[p[0] + i] = src[i]. A thread a value.
kernel void dsput(device const float *src [[buffer(0)]], device float *dst [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  dst[p[0] + i] = src[i];
}

// The rotation of the last R dims of each vector of D (adjacent pairs:
// x0' = x0 cos - x1 sin, x1' = x0 sin + x1 cos, the angle position * the
// pair's frequency, from tables a position a row). out may be a block of
// a buffer (from element p[4]). p: D, R, position, inverse, out's offset
kernel void dsrot(device const float *x [[buffer(0)]], device const float *ct [[buffer(1)]],
                  device const float *st [[buffer(2)]], device float *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint D = p[0], R = p[1], d = i % D, base = i - d;
  if (d < D - R) { out[p[4] + i] = x[i]; return; }
  uint k = d - (D - R), j = k / 2;
  float c = ct[p[2] * (R / 2) + j], s = st[p[2] * (R / 2) + j];
  if (p[3] != 0) s = -s;
  float x0 = x[base + D - R + 2 * j], x1 = x[base + D - R + 2 * j + 1];
  out[p[4] + i] = (k & 1) == 0 ? x0 * c - x1 * s : x0 * s + x1 * c;
}

// Attention's scores against the window: a SIMD group a (head, slot of
// the ring). Slot w holds the last position p <= pos with p % win == w;
// none yet when that is under 0. sc is [heads][S]. p: D, win, pos, scale, S
kernel void dsattw(device const float *q [[buffer(0)]], device const float *ring [[buffer(1)]],
                   device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], win = p[1], pos = p[2], h = t.y / win, w = t.y % win;
  uint back = (pos + win - w % win) % win;
  bool held = back <= pos;
  float a = 0;
  for (uint i = t.x * 4; i < D; i += 128) a += dot(ld4(q + h * D + i), ld4(ring + w * D + i));
  a = simd_sum(a);
  if (t.x == 0) sc[h * p[4] + w] = held ? a * as_type<float>(p[3]) : -INFINITY;
}
// The scores against the compressed positions the indexer selected (a
// mask): a SIMD group a (head, compressed position). p: D, win, n, scale, S
kernel void dsattp(device const float *q [[buffer(0)]], device const float *pool [[buffer(1)]],
                   device const uint *sel [[buffer(2)]], device float *sc [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], n = p[2], h = t.y / n, c = t.y % n;
  float a = 0;
  for (uint i = t.x * 4; i < D; i += 128) a += dot(ld4(q + h * D + i), ld4(pool + c * D + i));
  a = simd_sum(a);
  if (t.x == 0) sc[h * p[4] + p[1] + c] = sel[c] != 0 ? a * as_type<float>(p[3]) : -INFINITY;
}
// A head's softmax over its n scores and its sink (a logit with no
// value). A SIMD group a head. p: n, S
kernel void dsattsm(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint n = p[0];
  device float *r = sc + t.y * p[1];
  float m = -INFINITY;
  for (uint i = t.x; i < n; i += 32) m = max(m, r[i]);
  m = max(simd_max(m), sink[t.y]);
  float sum = 0;
  for (uint i = t.x; i < n; i += 32) sum += exp(r[i] - m);
  sum = simd_sum(sum) + exp(sink[t.y] - m);
  for (uint i = t.x; i < n; i += 32) r[i] = exp(r[i] - m) / sum;
}
// A head's output: the window's and the pool's vectors by their weights.
// A thread a (head, dim). p: D, win, n, S
kernel void dsatto(device const float *sc [[buffer(0)]], device const float *ring [[buffer(1)]],
                   device const float *pool [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint D = p[0], win = p[1], n = p[2], h = i / D, d = i % D;
  const device float *r = sc + h * p[3];
  float a = 0;
  for (uint w = 0; w < win; w++) a += r[w] * ring[w * D + d];
  for (uint c = 0; c < n; c++) a += r[win + c] * pool[c * D + d];
  out[i] = a;
}
// The grouped output projection: row r of group r / OR times that
// group's heads' outputs (bf16 rows of gin). A SIMD group a row. p: gin, OR
kernel void dswoa(device const ushort *w [[buffer(0)]], device const float *x [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  const device ushort *r = w + t.y * K;
  const device float *y = x + (t.y / p[1]) * K;
  float a = 0;
  for (uint i = t.x * 4; i < K; i += 128) a += dot(qwbf4(r + i), ld4(y + i));
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = a;
}

// The compressor at ratio 2: a dimension's two positions weighted by the
// softmax of their gate scores. A thread a dimension. p: D
kernel void dscomp2(device const float *kv [[buffer(0)]], device const float *gs [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  uint D = p[0];
  float a = gs[i], b = gs[D + i], m = max(a, b);
  float ea = exp(a - m), eb = exp(b - m);
  out[i] = (kv[i] * ea + kv[D + i] * eb) / (ea + eb);
}

// The indexer's score of a compressed position: the sum over the heads
// of relu(query head . key) * the head's weight. A SIMD group a
// position. With p[4] not 0 a position outside the candidates scores
// -inf. p: ID, IH, n, scale, use the candidates
kernel void dsidx(device const float *q [[buffer(0)]], device const float *keys [[buffer(1)]],
                  device const float *w [[buffer(2)]], device const uint *cand [[buffer(3)]],
                  device float *sc [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint ID = p[0], IH = p[1];
  const device float *k = keys + t.y * ID;
  float acc = 0;
  for (uint h = t.x; h < IH; h += 32) {
    float d = 0;
    for (uint i = 0; i < ID; i += 4) d += dot(ld4(q + h * ID + i), ld4(k + i));
    acc += max(d, 0.0f) * w[h];
  }
  acc = simd_sum(acc) * as_type<float>(p[3]);
  if (t.x == 0) sc[t.y] = (p[4] != 0 && cand[t.y] == 0) ? -INFINITY : acc;
}
// A block's score: the largest of its positions' scores (blk), and the
// same with +inf for the block p[2], the newest (pin). A thread a block.
// p: n, block size, the pinned block
kernel void dsblk(device const float *sc [[buffer(0)]], device float *blk [[buffer(1)]],
                  device float *pin [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  float m = -INFINITY;
  for (uint j = i * p[1]; j < min((i + 1) * p[1], p[0]); j++) m = max(m, sc[j]);
  blk[i] = m;
  pin[i] = i == p[2] ? INFINITY : m;
}
// out[i] = 1 when v[i / p[2]] is among the p[1] largest of the n values
// (a tie goes to the lower index), and with p[3] not 0 only when it is
// over -inf. A thread an output. p: n, k, positions a value, need a score
kernel void dstop(device const float *v [[buffer(0)]], device const float *raw [[buffer(1)]],
                  device uint *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint i [[thread_position_in_grid]]) {
  uint n = p[0], e = i / p[2];
  float mine = v[e];
  uint above = 0;
  for (uint o = 0; o < n; o++) above += (o != e && (v[o] > mine || (v[o] == mine && o < e))) ? 1 : 0;
  out[i] = (above < p[1] && (p[3] == 0 || raw[e] > -INFINITY)) ? 1 : 0;
}

// The router: score = sqrt(softplus(logit)); the K experts with the
// largest score + bias are picked (idx from p[2], their scores without
// the bias to sc); glm5.metal's g5rnorm makes the weights. The scores are
// made once (dsscore) and compared as stored: an expert's own score made
// twice in one kernel can round two ways, and an expert that counts
// itself above itself leaves a pick unwritten.
static inline float ds_score(float x) { return sqrt(x > 20.0f ? x : log(1.0f + exp(x))); }
// A thread an expert: raw[e] the score, val[e] the score + bias.
kernel void dsscore(device const float *logit [[buffer(0)]], device const float *bias [[buffer(1)]],
                    device float *raw [[buffer(2)]], device float *val [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  float v = ds_score(logit[i]);
  raw[i] = v;
  val[i] = v + bias[i];
}
// A SIMD group an expert. p: E, K, the picks' place
kernel void dsrank(device const float *val [[buffer(0)]], device const float *raw [[buffer(1)]],
                   device uint *idx [[buffer(2)]], device float *sc [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint E = p[0], e = t.y;
  float mine = val[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) above += (o != e && (val[o] > mine || (val[o] == mine && o < e))) ? 1 : 0;
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[p[2] + above] = e; sc[above] = raw[e]; }
}
// Behind a halt (a scout): the weights of the picks the pool holds are scaled up to the whole of the picks'
// weight, so a layer's output keeps its size where a lacked pick is left out (the scout's streams stay
// nearer the exact ones, and its picks of the later layers with them). Nothing in an exact run. One SIMD
// group. p: K, the picks' place, the layer's first place in tab
kernel void dsrenorm(device float *wt [[buffer(0)]], device const uint *tab [[buffer(1)]],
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
kernel void dsflag(device const uint *halt [[buffer(0)]], device uint *flag [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  flag[i] = i == 0 ? halt[0] : 0;
}

// The picked experts' gate and up rows, the activation and the pick's
// weight: a SIMD group a (pick, row). An expert is a slot of the pool:
// its gate words (w1), up words (w3), down words (w2), then the bf16
// scales and biases of each in that order. A pick the pool lacks halts
// the step at this layer (ds41.xo reads it in and runs the layer's MLP
// again); behind a halt the run goes on as a scout (halt[1] not 0) and a
// lacked pick's rows are 0. p: I, H, the picks' place, the layer's first
// place in tab, slots a pool buffer, a slot's words, bits, limit, layer
kernel void dsxmlp(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                   device const float *wt [[buffer(24)]], device const float *x [[buffer(25)]],
                   device float *ff [[buffer(26)]], device uint *halt [[buffer(27)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  bool sc = halt[0] != 0;
  if (sc && halt[1] == 0) return;
  uint I = p[0], H = p[1], bits = p[6], j = t.y / I, row = t.y % I;
  uint slot = tab[p[3] + idx[p[2] + j]];
  if (slot == 0xffffffffu) {
    if (sc) { if (t.x == 0) ff[t.y] = 0; return; }
    if (t.x == 0 && row == 0) halt[0] = p[8] + 1;
    return;
  }
  const device uint *cs[22] = QW_POOLS;
  const device uint *base = cs[slot / p[4]] + (slot % p[4]) * p[5];
  uint rw = H / 64 * 2 * bits, g = H / 64, wg = I * rw, wd = H * (I / 64 * 2 * bits), gh = I * g;
  const device ushort *sb = (const device ushort *)(base + 2 * wg + wd);
  float a = simd_sum(dsqdot(base + row * rw, sb + row * g, sb + gh + row * g, x, H, bits, t.x));
  float c = simd_sum(dsqdot(base + wg + row * rw, sb + 2 * gh + row * g, sb + 3 * gh + row * g, x, H, bits, t.x));
  float lim = as_type<float>(p[7]);
  a = min(a, lim);
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * clamp(c, -lim, lim) * wt[j];
}
// out[row] = the sum over the picks of (the pick's down row . its
// values); a lacked pick (a scout's) is left out. A SIMD group a row.
// p: H, I, the picks' place, the layer's first place in tab, slots a
// pool buffer, a slot's words, bits, K
kernel void dsxdown(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                    device const float *ff [[buffer(24)]], device float *out [[buffer(25)]],
                    device const uint *halt [[buffer(26)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0 && halt[1] == 0) return;
  uint H = p[0], I = p[1], bits = p[6];
  const device uint *cs[22] = QW_POOLS;
  uint rwg = H / 64 * 2 * bits, wg = I * rwg, rw = I / 64 * 2 * bits, wd = H * rw, gh = I * (H / 64), g = I / 64, dh = H * g;
  float acc = 0;
  for (uint j = 0; j < p[7]; j++) {
    uint slot = tab[p[3] + idx[p[2] + j]];
    if (slot == 0xffffffffu) continue;
    const device uint *base = cs[slot / p[4]] + (slot % p[4]) * p[5];
    const device ushort *sb = (const device ushort *)(base + 2 * wg + wd) + 4 * gh;
    acc += dsqdot(base + 2 * wg + t.y * rw, sb + t.y * g, sb + dh + t.y * g, ff + j * I, I, bits, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// The engram's rows as values: a row is its 4 bit codes (D / 8 words),
// then D / 32 bf16 scales and as many biases (a group of 32), rows one
// after another as ds41.xo read them; a value is rounded to bf16 as the
// reference's lookup gives it. A thread a value. p: D, a row's bytes
static inline float ds_tobf(float v) {
  uint u = as_type<uint>(v);
  u += 0x7fffu + ((u >> 16) & 1u);
  return as_type<float>(u & 0xffff0000u);
}
kernel void dsengrow(device const uint *rows [[buffer(0)]], device float *out [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint D = p[0], c = i / D, d = i % D;
  const device uint *r = rows + c * (p[1] / 4);
  const device ushort *s = (const device ushort *)(r + D / 8);
  uint code = (r[d / 8] >> (4 * (d % 8))) & 15u;
  out[i] = ds_tobf(float(code) * bf(s[d / 32]) + bf(s[D / 32 + d / 32]));
}
// out[row] = (a row packed as mxfp8: a byte a value in FP8 e4m3, a scale
// byte a group of 32, the value times 2^(scale - 127)) . x. A SIMD group
// a row. p: K
static inline float ds_fp8(uint b) {
  uint e = (b >> 3) & 15u, m = b & 7u;
  float v = e == 0 ? float(m) * 0x1p-9f : (1.0f + float(m) * 0.125f) * exp2(float(e) - 7.0f);
  return (b & 128u) != 0 ? -v : v;
}
kernel void dsmxlin(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *x [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  const device uint *r = w + t.y * (K / 4);
  const device uchar *sc = s + t.y * (K / 32);
  float acc = 0;
  for (uint g = t.x; g < K / 32; g += 32) {
    float a = 0;
    for (uint i = 0; i < 32; i++) a += ds_fp8((r[g * 8 + i / 4] >> (8 * (i % 4))) & 255u) * x[g * 32 + i];
    acc += a * exp2(float(sc[g]) - 127.0f);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}
// A stream's gate: sigmoid(sign(d) sqrt(max(|d|, clamp))), d the stream .
// (its key * q_weight * k_weight) * rsqrt(mean stream^2 + eps) *
// rsqrt(mean key^2 + eps) * scale. kv is the 4 keys then the value. A
// SIMD group a stream. p: H, eps, clamp, scale
kernel void dsenggate(device const float *x [[buffer(0)]], device const float *kv [[buffer(1)]],
                      device const ushort *qw [[buffer(2)]], device const ushort *kw [[buffer(3)]],
                      device float *gate [[buffer(4)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  const device float *h = x + t.y * H, *k = kv + t.y * H;
  float hh = 0, kk = 0, d = 0;
  for (uint i = t.x; i < H; i += 32) {
    hh += h[i] * h[i];
    kk += k[i] * k[i];
    d += h[i] * (bf(qw[t.y * H + i]) * bf(kw[t.y * H + i])) * k[i];
  }
  hh = simd_sum(hh); kk = simd_sum(kk); d = simd_sum(d);
  float eps = as_type<float>(p[1]);
  d = d * rsqrt(hh / float(H) + eps) * rsqrt(kk / float(H) + eps) * as_type<float>(p[3]);
  float m = sqrt(max(fabs(d), as_type<float>(p[2])));
  if (t.x == 0) gate[t.y] = 1.0f / (1.0f + exp(d >= 0 ? -m : m));
}
// The streams plus gate * the value. A thread a value. p: H
kernel void dsengadd(device float *x [[buffer(0)]], device const float *kv [[buffer(1)]],
                     device const float *gate [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  x[i] = x[i] + gate[i / H] * kv[4 * H + i % H];
}
// out = x * p[0]. A thread a value.
kernel void dsscale(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  out[i] = x[i] * as_type<float>(p[0]);
}

// Fused steps (fewer GPU runs a layer: a small run costs about 15 us whatever it does).

// The collapse, the layer's RMS norm and fake_quant_fp8_ue8m0 in two wide steps (one SIMD group walking all
// 5,120 values took 117 us, a quarter of a layer): dscolp, a SIMD group a block of 32 values: xn = the streams
// collapsed by pre, and the block's sum of squares into part. dscolf, a SIMD group a block: the sum of the
// parts, xn normed with the layer's weights in place, and xq = xn through the round trip (the block is the
// SIMD group). p: H; then H, eps, the rounding on
kernel void dscolp(device const float *x [[buffer(0)]], device const float *pre [[buffer(1)]],
                   device float *xn [[buffer(2)]], device float *part [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], i = t.y * 32 + t.x;
  float c = pre[0] * x[i] + pre[1] * x[H + i] + pre[2] * x[2 * H + i] + pre[3] * x[3 * H + i];
  xn[i] = c;
  float ss = simd_sum(c * c);
  if (t.x == 0) part[t.y] = ss;
}
kernel void dscolf(device float *xn [[buffer(0)]], device const float *part [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *xq [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], blocks = H / 32, i = t.y * 32 + t.x;
  float ss = 0;
  for (uint j = t.x; j < blocks; j += 32) ss += part[j];
  ss = simd_sum(ss);
  float v = xn[i] * rsqrt(ss / float(H) + as_type<float>(p[1])) * bf(w[i]);
  xn[i] = v;
  float amax = max(simd_max(fabs(v)), 1e-4f);
  float scale = ds_pow2ceil(amax * (1.0f / 448.0f));
  xq[i] = p[2] != 0 ? ds_e4m3(clamp(v / scale, -448.0f, 448.0f)) * scale : v;
}
// x's RMS norm times w, through fake_quant_fp8_ue8m0: a SIMD group a block of 32 values (each group adds up
// the squares of all n values for itself: n is 1,280). p: n, eps, the rounding on
kernel void dsnormfq(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint n = p[0], i = t.y * 32 + t.x;
  float ss = 0;
  for (uint j = t.x; j < n; j += 32) ss += x[j] * x[j];
  ss = simd_sum(ss);
  float v = x[i] * rsqrt(ss / float(n) + as_type<float>(p[1])) * bf(w[i]);
  float amax = max(simd_max(fabs(v)), 1e-4f);
  float scale = ds_pow2ceil(amax * (1.0f / 448.0f));
  out[i] = p[2] != 0 ? ds_e4m3(clamp(v / scale, -448.0f, 448.0f)) * scale : v;
}
// The shared expert's gate and up rows and the activation in one. A SIMD group a row. p: H, bits, limit
kernel void dsshmlp(device const uint *w1 [[buffer(0)]], device const ushort *s1 [[buffer(1)]], device const ushort *b1 [[buffer(2)]],
                    device const uint *w3 [[buffer(3)]], device const ushort *s3 [[buffer(4)]], device const ushort *b3 [[buffer(5)]],
                    device const float *x [[buffer(6)]], device float *ff [[buffer(7)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bits = p[1], words = K / 64 * 2 * bits, g = K / 64;
  float a = simd_sum(dsqdot(w1 + t.y * words, s1 + t.y * g, b1 + t.y * g, x, K, bits, t.x));
  float c = simd_sum(dsqdot(w3 + t.y * words, s3 + t.y * g, b3 + t.y * g, x, K, bits, t.x));
  float lim = as_type<float>(p[2]);
  a = min(a, lim);
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * clamp(c, -lim, lim);
}
// dsshmlp for P inputs at once (task #974): ff[q * R + row], each input's two sums by dsqdot itself, as dsqlinp's
// (the same values as dsshmlp a position). p: H, bits, limit, P, R
kernel void dsshmlpp(device const uint *w1 [[buffer(0)]], device const ushort *s1 [[buffer(1)]], device const ushort *b1 [[buffer(2)]],
                     device const uint *w3 [[buffer(3)]], device const ushort *s3 [[buffer(4)]], device const ushort *b3 [[buffer(5)]],
                     device const float *x [[buffer(6)]], device float *ff [[buffer(7)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bits = p[1], P = p[3], R = p[4], words = K / 64 * 2 * bits, g = K / 64;
  float lim = as_type<float>(p[2]);
  for (uint q = 0; q < P; q++) {
    float a = simd_sum(dsqdot(w1 + t.y * words, s1 + t.y * g, b1 + t.y * g, x + q * K, K, bits, t.x));
    float c = simd_sum(dsqdot(w3 + t.y * words, s3 + t.y * g, b3 + t.y * g, x + q * K, K, bits, t.x));
    a = min(a, lim);
    if (t.x == 0) ff[q * R + t.y] = a / (1.0f + exp(-a)) * clamp(c, -lim, lim);
  }
}
// g5rnorm and dsrenorm in one: the picks' weights score / (the sum + 1e-20) * the scale, and behind a halt the
// held picks' scaled up to the whole. One SIMD group. p: K, the scale, the picks' place, the layer's place in tab
kernel void dsrn2(device float *wt [[buffer(0)]], device const uint *tab [[buffer(1)]],
                  device const uint *idx [[buffer(2)]], device const uint *halt [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[0];
  float v = in ? wt[t.x] : 0.0f;
  float sum = simd_sum(v);
  v = v / (sum + 1e-20f) * as_type<float>(p[1]);
  bool held = in && tab[p[3] + idx[p[2] + (in ? t.x : 0)]] != 0xffffffffu;
  float tot = simd_sum(v), hs = simd_sum(held ? v : 0.0f);
  if (halt[0] != 0 && held && hs > 0) v = v * tot / hs;
  if (in) wt[t.x] = v;
}
// g5add and g5hcexpand in one: xo[s] = post[s] * (a + b) + the sum over t of comb[t][s] * x[t]. p: H
kernel void dsaddexp(device const float *x [[buffer(0)]], device const float *a [[buffer(1)]],
                     device const float *b [[buffer(2)]], device const float *post [[buffer(3)]],
                     device const float *comb [[buffer(4)]], device float *xo [[buffer(5)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0], s = i / H, d = i % H;
  xo[i] = post[s] * (a[d] + b[d]) + comb[s] * x[d] + comb[4 + s] * x[H + d] + comb[8 + s] * x[2 * H + d] + comb[12 + s] * x[3 * H + d];
}
