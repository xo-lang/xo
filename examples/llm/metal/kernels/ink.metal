// Inkling 2 Mini (inkling2_loop) on the GPU (ink.xo, task #1001): the kernels of one token's step, float32
// throughout. The math is examples/llm/inkref's (task #1008), which follows mlx-vlm's models/inkling and
// llama.cpp's src/models/inkling2-loop.cpp: 24 layers of which 6..17 run three times (48 layer steps a token,
// each with its own attention cache and convolution states), 20 layers attend over a window of 1,024 positions
// and 4 over every position, relative position logits, a sink logit, a mix over depth before attention and
// before the experts, 128 experts a layer with 8 picked. The oQ4e build: dense matrices at 8 bits (MLX affine,
// groups of 64, bf16 scale and bias), the experts of layers 0..19 as 4 bit floating point codes with a one byte
// scale a block of 16 and a float a expert, the experts of layers 20..23 at 4 bits affine.

static inline float ikbf(ushort h) { return as_type<float>(uint(h) << 16); }

// The 16 values of a 4 bit floating point code (E2M1: a sign and 0, .5, 1, 1.5, 2, 3, 4, 6).
static inline float ikfp4(uint c) {
  uint m = c & 7u;
  float v = m < 4u ? float(m) * 0.5f : (m == 4u ? 2.0f : (m == 5u ? 3.0f : (m == 6u ? 4.0f : 6.0f)));
  return (c & 8u) != 0u ? -v : v;
}

// An unsigned E4M3 byte: exponent bits 3..6 (bias 7), mantissa bits 0..2; exponent 0 is mantissa * 2^-9.
static inline float ike4m3(uint x) {
  uint e = (x >> 3) & 15u;
  float m = float(x & 7u);
  return e == 0u ? m / 512.0f : (1.0f + m / 8.0f) * exp2(float(int(e) - 7));
}

// One token's embedding row: 8 bit codes (byte i of the row is value i), code * scale + bias a group of 64.
// A thread a value. p: row, K
kernel void ikemb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint row = p[0], K = p[1];
  ulong at = ulong(row) * (K / 4) + i / 4;
  float c = float((w[at] >> (8u * (i & 3u))) & 255u);
  ulong g = ulong(row) * (K / 64) + i / 64;
  out[i] = c * ikbf(s[g]) + ikbf(b[g]);
}

// The kernels that reduce a whole vector (a norm, a product of two vectors) run as one threadgroup of IKW
// threads: a thread takes the elements tid, tid + IKW, ...; a SIMD group's sum goes to threadgroup memory and
// after a barrier every thread adds the groups' sums. (One SIMD group of 32 threads walked 72 elements a thread
// one after the other; a token ran several hundred such kernels and its time followed them.)
#define IKW 256u
#define IKG 8u

// out[ooff + i] = x[xoff + i] / rms(x) * (bf16 weight, when p[2] is set). One threadgroup of IKW.
// p: n, eps, weights, xoff, ooff
kernel void ikrms(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                  uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[IKG];
  uint n = p[0], xo = p[3], oo = p[4];
  float ss = 0;
  for (uint i = tid; i < n; i += IKW) ss += x[xo + i] * x[xo + i];
  ss = simd_sum(ss);
  if (li == 0) part[sg] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < IKG; g++) tot += part[g];
  float r = rsqrt(tot / float(n) + as_type<float>(p[1]));
  for (uint i = tid; i < n; i += IKW) out[oo + i] = x[xo + i] * r * (p[2] != 0 ? ikbf(w[i]) : 1.0f);
}

// out[ooff + r] = (row row0 + r of an 8 bit affine matrix) . x[xoff..]. A SIMD group a row; a lane takes the
// words lane, lane + 32, ... (4 codes a word). p: K, row0, xoff, ooff
kernel void iklin8(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64;
  ulong row = ulong(p[1]) + t.y;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  const device float *xr = x + p[2];
  float acc = 0;
  for (uint i = t.x; i < words; i += 32) {
    uint v = wr[i];
    float4 c = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
    float4 y = float4(xr[i * 4], xr[i * 4 + 1], xr[i * 4 + 2], xr[i * 4 + 3]);
    acc += ikbf(sr[i / 16]) * dot(c, y) + ikbf(br[i / 16]) * (y.x + y.y + y.z + y.w);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[p[3] + t.y] = acc;
}

// The router's scores: out[e] = sigmoid(w[e] . x[xoff..]), float32 rows. A SIMD group a row. p: K, xoff
kernel void ikrouter(device const float *w [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint K = p[0];
  float a = 0;
  for (uint i = t.x; i < K; i += 32) a += w[t.y * K + i] * x[p[1] + i];
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = 1.0f / (1.0f + exp(-a));
}

// The picks: the K experts with the largest score + bias (idx, in that order), their scores to sc. A SIMD
// group an expert. p: E, K
kernel void ikrank(device const float *score [[buffer(0)]], device const float *bias [[buffer(1)]],
                   device uint *idx [[buffer(2)]], device float *sc [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint E = p[0], e = t.y;
  float mine = score[e] + bias[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) {
    float v = score[o] + bias[o];
    above += (o != e && (v > mine || (v == mine && o < e))) ? 1 : 0;
  }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[above] = e; sc[above] = score[e]; }
}

// A short causal convolution of one position with its residual: out = (x + sum over lag 0..3 of k(c, lag) *
// x[t - lag]) / div (+ res), st the 3 inputs before (st[0] the oldest), moved on by one afterwards. Plain taps
// are w[c * 4 + 3 - lag] (bf16); by lag (p[1] set: the full attention layers) w[lag * C + c] plus the position's
// own taps dyn[doff + head * 4 + lag], and div is 3 instead of sqrt(5). A thread a channel.
// p: C, by lag, residual, xoff, doff, channels a head, ooff
kernel void ikconv(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device const float *dyn [[buffer(3)]],
                   device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  uint C = p[0];
  bool lag = p[1] != 0;
  float cur = x[p[3] + c];
  float h0 = st[c], h1 = st[C + c], h2 = st[2 * C + c];
  float k0, k1, k2, k3;
  if (lag) {
    uint d = p[4] + (c / p[5]) * 4;
    k0 = ikbf(w[c]) + dyn[d];
    k1 = ikbf(w[C + c]) + dyn[d + 1];
    k2 = ikbf(w[2 * C + c]) + dyn[d + 2];
    k3 = ikbf(w[3 * C + c]) + dyn[d + 3];
  } else {
    k0 = ikbf(w[c * 4 + 3]);
    k1 = ikbf(w[c * 4 + 2]);
    k2 = ikbf(w[c * 4 + 1]);
    k3 = ikbf(w[c * 4]);
  }
  float s = cur + k0 * cur + k1 * h2 + k2 * h1 + k3 * h0;
  s = s * (lag ? (1.0f / 3.0f) : rsqrt(5.0f));
  out[p[6] + c] = p[2] != 0 ? s + res[c] : s;
  st[c] = h1;
  st[C + c] = h2;
  st[2 * C + c] = cur;
}

// Attention's logits for one query position: sc[h * S + jj] for key first + jj: q[h] . k[key][h / 3] / sqrt(D)
// plus, nearer than the extent, r[h] . rel[:, distance]. A SIMD group a (head, key). p: D, kv width, keys,
// first, pos, S, d_rel, extent, heads a kv head, ring (the cache holds position j at j % ring)
kernel void ikattsc(device const float *q [[buffer(0)]], device const float *r [[buffer(1)]],
                    device const float *kc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device float *sc [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], keys = p[2], h = t.y / keys, jj = t.y % keys, j = p[3] + jj;
  const device float *kk = kc + ulong(j % p[9]) * p[1] + (h / p[8]) * D;
  float a = 0;
  for (uint d = t.x; d < D; d += 32) a += q[h * D + d] * kk[d];
  a = simd_sum(a) * rsqrt(float(D));
  uint dist = p[4] - j;
  if (t.x == 0) {
    if (dist < p[7]) {
      for (uint d = 0; d < p[6]; d++) a += r[h * p[6] + d] * ikbf(rel[d * p[7] + dist]);
    }
    sc[h * p[5] + jj] = a;
  }
}

// A head's logits to probabilities in place, the sink's logit (sink[h]) one more entry of the softmax (its
// value is zero, so it only takes probability away). A SIMD group a head. p: keys, S, the sinks' place
kernel void ikattsm(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint keys = p[0], h = t.y;
  float sk = sink[p[2] + h];
  float top = sk;
  for (uint j = t.x; j < keys; j += 32) top = max(top, sc[h * p[1] + j]);
  top = simd_max(top);
  float sum = t.x == 0 ? exp(sk - top) : 0.0f;
  for (uint j = t.x; j < keys; j += 32) {
    float e = exp(sc[h * p[1] + j] - top);
    sc[h * p[1] + j] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  for (uint j = t.x; j < keys; j += 32) sc[h * p[1] + j] /= sum;
}

// The heads' outputs times the gate: out[h * D + d] = sigmoid(gate[h * D + d]) * sum over the keys of
// sc[h][jj] * v[first + jj][h / 3][d]. A SIMD group a (head, d). p: D, kv width, keys, first, S, heads a kv head,
// the gates' place, ring
kernel void ikattv(device const float *sc [[buffer(0)]], device const float *vc [[buffer(1)]],
                   device const float *gate [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], keys = p[2], h = t.y / D, d = t.y % D;
  uint col = (h / p[5]) * D + d;
  float a = 0;
  for (uint jj = t.x; jj < keys; jj += 32) a += sc[h * p[4] + jj] * vc[ulong((p[3] + jj) % p[7]) * p[1] + col];
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = a / (1.0f + exp(-gate[p[6] + t.y]));
}

// out[ooff + i] = src[soff + i]. p: soff, ooff
kernel void ikcopy(device const float *src [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  out[p[1] + i] = src[p[0] + i];
}

static inline float iksitu(float gate, float up) {
  return 4.0f * tanh(gate * 0.25f) / (1.0f + exp(-gate)) * 25.0f * tanh(up * 0.04f);
}

// One row of 4 bit floating point codes (low nibble first in the words, a one byte scale a block of 16) times
// x: the lane's share (blocks lane, lane + 32, ...). K values a row.
static inline float ikfpdot(const device uint *w, const device uchar *s, const device float *x, uint K, uint lane) {
  float acc = 0;
  for (uint bl = lane; bl < K / 16; bl += 32) {
    uint v0 = w[bl * 2], v1 = w[bl * 2 + 1];
    const device float *y = x + bl * 16;
    float d = 0;
    for (uint n = 0; n < 8; n++) {
      d += ikfp4((v0 >> (4u * n)) & 15u) * y[n] + ikfp4((v1 >> (4u * n)) & 15u) * y[8 + n];
    }
    acc += ike4m3(uint(s[bl])) * d;
  }
  return acc;
}

// The picked experts' gate and up rows and their activation, floating point codes (layers 0..19): row 2i of an
// expert is gate i, row 2i + 1 up i. h[pick * I + i]. A SIMD group a (pick, i). p: H, I, xoff
kernel void ikx13f(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                   device const uint *idx [[buffer(4)]], device float *h [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], pick = t.y / I, i = t.y % I, e = idx[pick];
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device float *xr = x + p[2];
  float g = simd_sum(ikfpdot(w + row * (H / 8), s + row * (H / 16), xr, H, t.x));
  float u = simd_sum(ikfpdot(w + (row + 1) * (H / 8), s + (row + 1) * (H / 16), xr, H, t.x));
  float k = gs[e] / 2688.0f;
  if (t.x == 0) h[t.y] = iksitu(g * k, u * k);
}

// The picked experts' down rows and the weighted sum, floating point codes: out[r] = sum over the picks of
// wt[pick] * (row r of the expert's w2) . h[pick]. A SIMD group a row. p: H, I, picks, the weights' scale
// (wt holds the picks' scores: a pick's weight is its score / (their sum + 1e-20) * the scale)
kernel void ikx2f(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                  device const float *gs [[buffer(2)]], device const float *h [[buffer(3)]],
                  device const uint *idx [[buffer(4)]], device const float *wt [[buffer(5)]],
                  device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1];
  float tot = 0;
  for (uint pick = 0; pick < p[2]; pick++) tot += wt[pick];
  float sc = as_type<float>(p[3]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < p[2]; pick++) {
    uint e = idx[pick];
    ulong row = ulong(e) * H + t.y;
    acc += wt[pick] * sc * gs[e] / 2688.0f * ikfpdot(w + row * (I / 8), s + row * (I / 16), h + pick * I, I, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// One row of 4 bit affine codes (low nibble first, a bf16 scale and bias a group of 64) times x: the lane's
// share (words lane, lane + 32, ...: 8 codes a word).
static inline float ika4dot(const device uint *w, const device ushort *s, const device ushort *b,
                            const device float *x, uint K, uint lane) {
  float acc = 0;
  for (uint i = lane; i < K / 8; i += 32) {
    uint v = w[i];
    const device float *y = x + i * 8;
    float d = 0, sum = 0;
    for (uint n = 0; n < 8; n++) {
      d += float((v >> (4u * n)) & 15u) * y[n];
      sum += y[n];
    }
    acc += ikbf(s[i / 8]) * d + ikbf(b[i / 8]) * sum;
  }
  return acc;
}

// ikx13f for the affine experts (layers 20..23). p: H, I, xoff
kernel void ikx13a(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device const uint *idx [[buffer(4)]], device float *h [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], pick = t.y / I, i = t.y % I, e = idx[pick];
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device float *xr = x + p[2];
  float g = simd_sum(ika4dot(w + row * (H / 8), s + row * (H / 64), b + row * (H / 64), xr, H, t.x));
  float u = simd_sum(ika4dot(w + (row + 1) * (H / 8), s + (row + 1) * (H / 64), b + (row + 1) * (H / 64), xr, H, t.x));
  if (t.x == 0) h[t.y] = iksitu(g, u);
}

// ikx2f for the affine experts. p: H, I, picks, the weights' scale
kernel void ikx2a(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *h [[buffer(3)]],
                  device const uint *idx [[buffer(4)]], device const float *wt [[buffer(5)]],
                  device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1];
  float tot = 0;
  for (uint pick = 0; pick < p[2]; pick++) tot += wt[pick];
  float sc = as_type<float>(p[3]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < p[2]; pick++) {
    ulong row = ulong(idx[pick]) * H + t.y;
    acc += wt[pick] * sc * ika4dot(w + row * (I / 8), s + row * (I / 64), b + row * (I / 64), h + pick * I, I, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// The mix over depth for one query a threadgroup of IKW, whole: the scores states[i] . query / sqrt(H), their
// softmax, the weighted sum of the states, and (unless raw) its RMS norm times the bf16 weights w. Group y takes
// query qoff + y and writes at ooff + y * H. At most 8 states. p: H, n, soff, qoff, ooff, eps, weights, raw
kernel void ikmixq(device const float *st [[buffer(0)]], device const float *q [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[8 * IKG];
  threadgroup float part2[IKG];
  uint H = p[0], n = p[1], y = t.y;
  const device float *qq = q + p[3] + y * H;
  const device float *s0 = st + p[2];
  device float *o = out + p[4] + y * H;
  for (uint i = 0; i < n; i++) {
    float a = 0;
    for (uint d = tid; d < H; d += IKW) a += s0[i * H + d] * qq[d];
    a = simd_sum(a);
    if (li == 0) part[i * IKG + sg] = a;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float sc[8];
  float top = -1e30f;
  for (uint i = 0; i < n; i++) {
    float a = 0;
    for (uint g = 0; g < IKG; g++) a += part[i * IKG + g];
    sc[i] = a * rsqrt(float(H));
    top = max(top, sc[i]);
  }
  float sum = 0;
  for (uint i = 0; i < n; i++) { sc[i] = exp(sc[i] - top); sum += sc[i]; }
  float ss = 0;
  for (uint d = tid; d < H; d += IKW) {
    float v = 0;
    for (uint i = 0; i < n; i++) v += sc[i] * s0[i * H + d];
    v /= sum;
    o[d] = v;
    ss += v * v;
  }
  if (p[7] != 0) return;
  ss = simd_sum(ss);
  if (li == 0) part2[sg] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < IKG; g++) tot += part2[g];
  float r = rsqrt(tot / float(H) + as_type<float>(p[5]));
  for (uint d = tid; d < H; d += IKW) o[d] = o[d] * r * (p[6] != 0 ? ikbf(w[d]) : 1.0f);
}

// A core layer's message gate, the 64 numbers, from the input and the message as they are (each is normalised
// here): hid[r] = sum over i of x[i] / rms(x) * down[c][0][i][r] + msg[i] / rms(msg) * down[c][1][i][r]. A
// threadgroup of IKW a number. p: H, R, c, xoff, moff, eps
kernel void ikctlh2(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const float *down [[buffer(2)]], device float *hid [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                    uint li [[thread_index_in_simdgroup]]) {
  threadgroup float px[IKG];
  threadgroup float pm[IKG];
  threadgroup float pa[IKG];
  uint H = p[0], R = p[1], c = p[2], y = t.y;
  float sx = 0, sm = 0;
  for (uint i = tid; i < H; i += IKW) {
    float a = x[p[3] + i], b = msg[p[4] + i];
    sx += a * a;
    sm += b * b;
  }
  sx = simd_sum(sx);
  sm = simd_sum(sm);
  if (li == 0) { px[sg] = sx; pm[sg] = sm; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tx = 0, tm = 0;
  for (uint g = 0; g < IKG; g++) { tx += px[g]; tm += pm[g]; }
  float rx = rsqrt(tx / float(H) + as_type<float>(p[5]));
  float rm = rsqrt(tm / float(H) + as_type<float>(p[5]));
  float a = 0;
  for (uint i = tid; i < H; i += IKW) {
    a += x[p[3] + i] * rx * down[((c * 2) * H + i) * R + y] + msg[p[4] + i] * rm * down[((c * 2 + 1) * H + i) * R + y];
  }
  a = simd_sum(a);
  if (li == 0) pa[sg] = a;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float tot = 0;
    for (uint g = 0; g < IKG; g++) tot += pa[g];
    hid[y] = tot;
  }
}

// The message gate's result (a thread a value: the 128 terms a value over one SIMD group took 6 times a whole
// token's time, measured; the norm after it is ikrms's): out = x - tanh(forget) * x + tanh(gain) * msg, gain[i] = sum over r of hid[r] *
// gf[c][r][i], forget from the columns H... A thread a value. p: H, R, c, xoff, moff, ooff
kernel void ikctlo(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                   device const float *hid [[buffer(2)]], device const float *gf [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint i [[thread_position_in_grid]]) {
  uint H = p[0], R = p[1], c = p[2];
  float gain = 0, forget = 0;
  for (uint r = 0; r < R; r++) {
    uint row = (c * R + r) * 2 * H;
    gain += hid[r] * gf[row + i];
    forget += hid[r] * gf[row + H + i];
  }
  float v = x[p[3] + i];
  out[p[5] + i] = v - tanh(forget) * v + tanh(gain) * msg[p[4] + i];
}

// iklin8 for the whole matrix from row 0 with the input chosen by the row: rows under b1 take x[x0..], under b2
// x[x1..], under b3 x[x2..], the others x[x3..] (the attention's fused projection: q, k, v and the rest each from
// its own input). out[row]. p: K, b1, b2, b3, x0, x1, x2, x3
kernel void iklin8m(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64;
  ulong row = t.y;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  const device float *xr = x + (t.y < p[1] ? p[4] : (t.y < p[2] ? p[5] : (t.y < p[3] ? p[6] : p[7])));
  float acc = 0;
  for (uint i = t.x; i < words; i += 32) {
    uint v = wr[i];
    float4 c = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
    float4 y = float4(xr[i * 4], xr[i * 4 + 1], xr[i * 4 + 2], xr[i * 4 + 3]);
    acc += ikbf(sr[i / 16]) * dot(c, y) + ikbf(br[i / 16]) * (y.x + y.y + y.z + y.w);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// ikclip for q, r and k and ikvnorm for v in one grid: groups 0..heads-1 clip q (proj[0..], times q_scale and
// tau, to qc), the next heads clip r (proj[roff..], times r_scale and tau, to rc), the next kv heads clip k (kcv
// to the cache at koff) and the last kv heads normalise v (vcv to the cache at koff). A SIMD group a head.
// p: head dim, d_rel, heads, kv heads, roff, tau, koff, eps, q/k threshold, r threshold
kernel void ikqkv(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device float *kc [[buffer(7)]], device float *vc [[buffer(8)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3];
  float tau = as_type<float>(p[5]);
  if (t.y < NH) {
    uint at = t.y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = proj[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32) qc[at + i] = proj[at + i] * ikbf(qs[at + i]) * k;
  } else if (t.y < 2 * NH) {
    uint at = (t.y - NH) * DR;
    float ss = 0;
    for (uint i = t.x; i < DR; i += 32) { float v = proj[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32) rc[at + i] = proj[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (t.y < 2 * NH + KH) {
    uint at = (t.y - 2 * NH) * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += kcv[at + i] * kcv[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32) kc[p[6] + at + i] = kcv[at + i] * k;
  } else {
    uint at = (t.y - 2 * NH - KH) * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += vcv[at + i] * vcv[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32) vc[p[6] + at + i] = vcv[at + i] * r;
  }
}

// Snapshot formats (task #1002): a cache's float32 values to and from float16, and blocks of 32 values with a
// float16 scale and 8 bit codes (34 bytes a block: the scale, then 32 codes -127..127; scale = max |v| / 127)
// or 4 bit codes (18 bytes a block: the scale, then 16 bytes of two codes -8..7, low nibble first; scale =
// max |v| / 7). The scale used for the codes is the float16 that is stored.
static inline float iksnmax(const device float *v) {
  float m = 0;
  for (uint k = 0; k < 32; k++) m = max(m, fabs(v[k]));
  return m;
}

// dst[i] = float16(src[soff + i]). A thread a value. p: soff
kernel void iksn16e(device const float *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  dst[i] = as_type<ushort>(half(src[p[0] + i]));
}

// dst[doff + i] = src[i] as float32. p: doff
kernel void iksn16d(device const ushort *src [[buffer(0)]], device float *dst [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  dst[p[0] + i] = float(as_type<half>(src[i]));
}

// The 8 bit blocks of src[soff..]. A thread a value. p: soff
kernel void iksn8e(device const float *src [[buffer(0)]], device uchar *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint b = i / 32, k = i % 32;
  const device float *v = src + p[0] + b * 32;
  half sh = half(iksnmax(v) / 127.0f);
  float s = float(sh);
  device uchar *o = dst + b * 34;
  if (k == 0) {
    ushort bits = as_type<ushort>(sh);
    o[0] = uchar(bits & 255);
    o[1] = uchar(bits >> 8);
  }
  int c = s > 0.0f ? clamp(int(round(v[k] / s)), -127, 127) : 0;
  o[2 + k] = uchar(c & 255);
}

// dst[doff + i] from the 8 bit blocks of src. p: doff
kernel void iksn8d(device const uchar *src [[buffer(0)]], device float *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  const device uchar *o = src + (i / 32) * 34;
  float s = float(as_type<half>(ushort(uint(o[0]) | (uint(o[1]) << 8))));
  int c = int(o[2 + i % 32]);
  dst[p[0] + i] = float(c >= 128 ? c - 256 : c) * s;
}

// The 4 bit blocks of src[soff..]. A thread a byte of codes (two values). p: soff
kernel void iksn4e(device const float *src [[buffer(0)]], device uchar *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint b = t / 16, j = t % 16;
  const device float *v = src + p[0] + b * 32;
  half sh = half(iksnmax(v) / 7.0f);
  float s = float(sh);
  device uchar *o = dst + b * 18;
  if (j == 0) {
    ushort bits = as_type<ushort>(sh);
    o[0] = uchar(bits & 255);
    o[1] = uchar(bits >> 8);
  }
  int c0 = s > 0.0f ? clamp(int(round(v[2 * j] / s)), -8, 7) : 0;
  int c1 = s > 0.0f ? clamp(int(round(v[2 * j + 1] / s)), -8, 7) : 0;
  o[2 + j] = uchar((c0 & 15) | ((c1 & 15) << 4));
}

// dst[doff + i] from the 4 bit blocks of src. p: doff
kernel void iksn4d(device const uchar *src [[buffer(0)]], device float *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint k = i % 32;
  const device uchar *o = src + (i / 32) * 18;
  float s = float(as_type<half>(ushort(uint(o[0]) | (uint(o[1]) << 8))));
  int n = int((uint(o[2 + k / 2]) >> (4u * (k & 1u))) & 15u);
  dst[p[0] + i] = float(n >= 8 ? n - 16 : n) * s;
}
