// The Gemma 4 kernels (E2B, E4B, and the 26B's dense parts; decision
// 0766, task #819). XO_FAST: the prompt path's 4 bit tiles staged in
// bfloat and matmul2d's relaxed precision (half4 for real4). XO_PM and
// XO_PS: the probe tile qmmp (positions, SIMD groups; metalgen's tile
// probes), 32 and 4 by default. Kernels that differ only by a constant
// are one int template with a host_name instantiation for each name.
// xo:metal -DXO_FAST=0
// xo:metal -DXO_FAST=1
#ifndef XO_FAST
#define XO_FAST 0
#endif
#ifndef XO_PM
#define XO_PM 32
#define XO_PS 4
#endif

#include <metal_stdlib>
#include <metal_tensor>
#include <MetalPerformancePrimitives/MetalPerformancePrimitives.h>
using namespace metal;
using namespace mpp::tensor_ops;
#if XO_FAST
typedef half4 real4;
#else
typedef float4 real4;
#endif
static inline float bf(ushort v) { return as_type<float>(uint(v) << 16); }
static inline float gelu(float x) { return 0.5f * x * (1.0f + tanh(clamp(0.7978845608028654f * (x + 0.044715f * x * x * x), -15.0f, 15.0f))); }
static inline float4 ld4(const device float *p) { return float4(*(const device packed_float4 *)p); }
static inline float4 bf4(const device ushort *p) { return as_type<float4>(uint4(ushort4(*(const device packed_ushort4 *)p)) << 16); }
static inline float4 nib4(uint v) { return float4((uint4(v) >> uint4(0, 4, 8, 12)) & 15); }
static inline float sum4(float4 v) { return (v.x + v.y) + (v.z + v.w); }
static inline float dot4(float4 a, float4 b) { return float(dot(real4(a), real4(b))); }
static inline float sq(const device float *x, uint n, uint lane) {
  float s = 0;
  for (uint i = lane * 4; i < n; i += 128) { float4 v = ld4(x + i); s += dot(v, v); }
  return s;
}
static inline float qdot(const device uint *w, const device ushort *s, const device ushort *b,
                         const device float *y, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float4 y0 = ld4(y + i * 8), y1 = ld4(y + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[i / 8]) * d + bf(b[i / 8]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}
static inline float qndot(const device uint *w, const device ushort *s, const device ushort *b,
                          const device float *y, const device ushort *nw, uint words, uint lane) {
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = w[i];
    float4 y0 = ld4(y + i * 8) * bf4(nw + i * 8), y1 = ld4(y + i * 8 + 4) * bf4(nw + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[i / 8]) * d + bf(b[i / 8]) * (sum4(y0) + sum4(y1));
  }
  return acc;
}
static inline float4 res4(const device float *x, const device float *raw, const device ushort *w, float r, uint j) {
  return ld4(x + j) + ld4(raw + j) * r * bf4(w + j);
}
static inline float res(const device float *x, const device float *raw, const device ushort *w, float r, uint j) {
  return x[j] + raw[j] * r * bf(w[j]);
}
// up to three 4-bit matrices of one input y[t] (normed: eps p[4],
// weights nw), their rows one after another in out[t]. p: rows of
// each (0 leaves one out), input width, eps
// qlin3 with 8 rows a SIMD group, as mlp8: y (times the norm's
// weights) is loaded once for the 8 rows, and the norm's sum comes
// from the same loads (qlin3 summed it again for every row). The
// three matrices' row counts are multiples of 8.
kernel void qlin3r(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint tot = p[0] + p[1] + p[2], k = p[3], per = tot / 8, tt = t.y / per, g0 = (t.y % per) * 8, lane = t.x;
  const device float *y = ys + tt * k;
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; uint e0 = g0;
  if (g0 >= p[0] + p[1]) { w = w2; s = s2; b = b2; e0 = g0 - p[0] - p[1]; }
  else if (g0 >= p[0]) { w = w1; s = s1; b = b1; e0 = g0 - p[0]; }
  float ra[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  float ss = 0;
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 raw = ld4(y + base + 4 * j);
      ss += dot(raw, raw);
      float4 v = raw * bf4(nw + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 8; r++) {
      uint gi = (e0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(w + (e0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(s[gi]) * da + bf(b[gi]) * sum;
    }
  }
  float rr = rsqrt(simd_sum(ss) / float(k) + as_type<float>(p[4]));
  for (uint r = 0; r < 8; r++) {
    float v = simd_sum(ra[r]);
    if (lane == 0) out[tt * tot + g0 + r] = v * rr;
  }
}
kernel void qlin3(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                  device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                  device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                  device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint per = p[0] + p[1] + p[2], k = p[3], words = k / 8, grp = k / 64;
  uint tt = t.y / per, g = t.y % per;
  const device float *y = ys + tt * k;
  float r = rsqrt(simd_sum(sq(y, k, t.x)) / float(k) + as_type<float>(p[4]));
  float d;
  if (g < p[0]) d = qndot(w0 + g * words, s0 + g * grp, b0 + g * grp, y, nw, words, t.x);
  else if (g < p[0] + p[1]) { uint e = g - p[0]; d = qndot(w1 + e * words, s1 + e * grp, b1 + e * grp, y, nw, words, t.x); }
  else { uint e = g - p[0] - p[1]; d = qndot(w2 + e * words, s2 + e * grp, b2 + e * grp, y, nw, words, t.x); }
  d = simd_sum(d);
  if (t.x == 0) out[t.y] = d * r;
}
// qlin3's rows normed a vector at a time: p[1] query heads (weights
// wq, rotary) to q[t]; then with p[3] a key vector (weights wk,
// rotary) and a value vector (plain) to the cache's row p[4] + t.
// p: head width, heads, eps, own, first position, rotated, base
kernel void qkvnorm(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                    device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                    device float *keys [[buffer(4)]], device float *values [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, qw = p[1] * hd, kw = p[7] * hd, per = qw + (p[3] ? 2 * kw : 0);
  uint tt = t.y / per, e = t.y % per, j = e % hd, i = j % hf;
  const device float *v = in + tt * per + (e - j);
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  if (t.x != 0) return;
  uint pos = p[4] + tt;
  if (e >= qw + kw) { values[pos * kw + (e - qw - kw)] = v[j] * r; return; }
  bool isq = e < qw;
  float a = v[i] * r, b = v[i + hf] * r;
  if (isq) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
  float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
  float c = cos(ang), sn = sin(ang);
  float val = j < hf ? a * c - b * sn : a * sn + b * c;
  if (isq) q[tt * qw + e] = val; else keys[pos * kw + (e - qw)] = val;
}
// the attention's residual and the MLP's input in one run: x1 = x +
// norm(raw) * wa, and h = norm(x1) * wf (a group redoes x1's sum of
// squares an element at a time). p: hidden, eps
// resnorm, postadd and plgf's residual with a SIMD group writing 32
// values (a lane each) where it wrote one: the norm's sums are
// made once for 32 values, H / 32 groups in place of H.
kernel void resnorm32(device const float *xs [[buffer(0)]], device const float *raws [[buffer(1)]],
                      device const ushort *wa [[buffer(2)]], device const ushort *wf [[buffer(3)]],
                      device float *x1 [[buffer(4)]], device float *h [[buffer(5)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], per = H / 32, tt = t.y / per, lane = t.x, g = (t.y % per) * 32 + lane;
  const device float *x = xs + tt * H;
  const device float *raw = raws + tt * H;
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(sq(raw, H, lane)) / float(H) + eps);
  float s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 v = res4(x, raw, wa, r1, i); s2 += dot(v, v); }
  float r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  float v = res(x, raw, wa, r1, g);
  x1[tt * H + g] = v;
  h[tt * H + g] = v * bf(wf[g]) * r2;
}
kernel void postadd32(device const float *raw [[buffer(0)]], device const ushort *w [[buffer(1)]],
                      device float *x [[buffer(2)]], device const ushort *scalar [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], per = H / 32, tt = t.y / per, g = (t.y % per) * 32 + t.x;
  const device float *v = raw + tt * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  float y = x[tt * H + g] + v[g] * r * bf(w[g]);
  if (p[2]) y *= bf(scalar[0]);
  x[tt * H + g] = y;
}
// rows 0 to pd - 1 of a position: the gate's rows; the H / 32 after
// them: the residual, 32 values a group
kernel void plgf32(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                   device const float *x1s [[buffer(3)]], device const float *raws [[buffer(4)]],
                   device const ushort *wn [[buffer(5)]], device const float *pl [[buffer(6)]],
                   device float *gated [[buffer(7)]], device float *x2 [[buffer(8)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], pd = p[1], words = H / 8, grp = H / 64, lane = t.x, per = pd + H / 32;
  uint tt = t.y / per, e = t.y % per;
  const device float *x = x1s + tt * H;
  const device float *raw = raws + tt * H;
  float r = rsqrt(simd_sum(sq(raw, H, lane)) / float(H) + as_type<float>(p[2]));
  if (e >= pd) {
    uint g = (e - pd) * 32 + lane;
    x2[tt * H + g] = res(x, raw, wn, r, g);
    return;
  }
  const device uint *row = w + e * words;
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = row[i];
    float4 y0 = res4(x, raw, wn, r, i * 8), y1 = res4(x, raw, wn, r, i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[e * grp + i / 8]) * d + bf(b[e * grp + i / 8]) * (sum4(y0) + sum4(y1));
  }
  acc = simd_sum(acc);
  if (lane == 0) gated[tt * pd + e] = gelu(acc) * pl[tt * p[4] + p[3] + e];
}
kernel void resnorm(device const float *xs [[buffer(0)]], device const float *raws [[buffer(1)]],
                    device const ushort *wa [[buffer(2)]], device const ushort *wf [[buffer(3)]],
                    device float *x1 [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], tt = t.y / H, g = t.y % H, lane = t.x;
  const device float *x = xs + tt * H;
  const device float *raw = raws + tt * H;
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(sq(raw, H, lane)) / float(H) + eps);
  float s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 v = res4(x, raw, wa, r1, i); s2 += dot(v, v); }
  float r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  if (lane != 0) return;
  float v = res(x, raw, wa, r1, g);
  x1[t.y] = v;
  h[t.y] = v * bf(wf[g]) * r2;
}
// ff = gelu(G h) * (U h), both rows in one pass over h. p: rows, hidden
kernel void mlp2(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                 device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                 device const float *hs [[buffer(6)]], device float *ff [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], H = p[1], words = H / 8, grp = H / 64;
  uint tt = t.y / rows, g = t.y % rows;
  const device float *h = hs + tt * H;
  const device uint *rg = wg + g * words;
  const device uint *ru = wu + g * words;
  float ag = 0, au = 0;
  for (uint i = t.x; i < words; i += 32) {
    uint vg = rg[i], vu = ru[i];
    const device float *hh = h + i * 8;
    float dg = 0, du = 0, sy = 0;
    for (uint j = 0; j < 8; j++) {
      float e = hh[j];
      dg += float((vg >> (4 * j)) & 15) * e;
      du += float((vu >> (4 * j)) & 15) * e;
      sy += e;
    }
    ag += bf(sg[g * grp + i / 8]) * dg + bf(bg[g * grp + i / 8]) * sy;
    au += bf(su[g * grp + i / 8]) * du + bf(bu[g * grp + i / 8]) * sy;
  }
  ag = simd_sum(ag);
  au = simd_sum(au);
  if (t.x == 0) ff[t.y] = gelu(ag) * au;
}
// the MLP's residual and the per-layer gate in one run: x2 = x1 +
// norm(raw) * wn (stored to x2), and for the first p[1] rows
// gated = gelu(G x2) * pl[t][p[3] + g]. p: hidden, gate rows, eps,
// the layer's offset in pl, pl's width a position
kernel void plgf(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                 device const float *x1s [[buffer(3)]], device const float *raws [[buffer(4)]],
                 device const ushort *wn [[buffer(5)]], device const float *pl [[buffer(6)]],
                 device float *gated [[buffer(7)]], device float *x2 [[buffer(8)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], pd = p[1], words = H / 8, grp = H / 64, lane = t.x;
  uint tt = t.y / H, g = t.y % H;
  const device float *x = x1s + tt * H;
  const device float *raw = raws + tt * H;
  float r = rsqrt(simd_sum(sq(raw, H, lane)) / float(H) + as_type<float>(p[2]));
  if (g < pd) {
    const device uint *row = w + g * words;
    float acc = 0;
    for (uint i = lane; i < words; i += 32) {
      uint v = row[i];
      float4 y0 = res4(x, raw, wn, r, i * 8), y1 = res4(x, raw, wn, r, i * 8 + 4);
      float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
      acc += bf(s[g * grp + i / 8]) * d + bf(b[g * grp + i / 8]) * (sum4(y0) + sum4(y1));
    }
    acc = simd_sum(acc);
    if (lane == 0) gated[tt * pd + g] = gelu(acc) * pl[tt * p[4] + p[3] + g];
  }
  if (lane == 0) x2[t.y] = res(x, raw, wn, r, g);
}
// out[t] = W y[t] for a 4-bit W, after MLX's qmv: a SIMD group owns
// 8 rows; each step of 512 inputs a lane loads its 16 once (scaled
// so a row's values need a mask and no shift) and uses them for all
// 8 rows. p: rows (a multiple of 8), input width
// qmv8 and qlin3r with 4 and 2 rows a SIMD group (MLX's qmv_fast has 4)
kernel void qmv4(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const float *ys [[buffer(3)]], device float *out [[buffer(4)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / 4, tt = t.y / per, g0 = (t.y % per) * 4, lane = t.x;
  const device float *y = ys + tt * k;
  float ra[4] = {0, 0, 0, 0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = ld4(y + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 4; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
    }
  }
  for (uint r = 0; r < 4; r++) {
    float va = simd_sum(ra[r]);
    if (lane == 0) out[tt * rows + g0 + r] = va;
  }
}
kernel void qmv2(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const float *ys [[buffer(3)]], device float *out [[buffer(4)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / 2, tt = t.y / per, g0 = (t.y % per) * 2, lane = t.x;
  const device float *y = ys + tt * k;
  float ra[2] = {0, 0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = ld4(y + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 2; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
    }
  }
  for (uint r = 0; r < 2; r++) {
    float va = simd_sum(ra[r]);
    if (lane == 0) out[tt * rows + g0 + r] = va;
  }
}
kernel void qlin3r4(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint tot = p[0] + p[1] + p[2], k = p[3], per = tot / 4, tt = t.y / per, g0 = (t.y % per) * 4, lane = t.x;
  const device float *y = ys + tt * k;
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; uint e0 = g0;
  if (g0 >= p[0] + p[1]) { w = w2; s = s2; b = b2; e0 = g0 - p[0] - p[1]; }
  else if (g0 >= p[0]) { w = w1; s = s1; b = b1; e0 = g0 - p[0]; }
  float ra[4] = {0, 0, 0, 0};
  float ss = 0;
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 raw = ld4(y + base + 4 * j);
      ss += dot(raw, raw);
      float4 v = raw * bf4(nw + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 4; r++) {
      uint gi = (e0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(w + (e0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(s[gi]) * da + bf(b[gi]) * sum;
    }
  }
  float rr = rsqrt(simd_sum(ss) / float(k) + as_type<float>(p[4]));
  for (uint r = 0; r < 4; r++) {
    float v = simd_sum(ra[r]);
    if (lane == 0) out[tt * tot + g0 + r] = v * rr;
  }
}
kernel void qlin3r2(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint tot = p[0] + p[1] + p[2], k = p[3], per = tot / 2, tt = t.y / per, g0 = (t.y % per) * 2, lane = t.x;
  const device float *y = ys + tt * k;
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; uint e0 = g0;
  if (g0 >= p[0] + p[1]) { w = w2; s = s2; b = b2; e0 = g0 - p[0] - p[1]; }
  else if (g0 >= p[0]) { w = w1; s = s1; b = b1; e0 = g0 - p[0]; }
  float ra[2] = {0, 0};
  float ss = 0;
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 raw = ld4(y + base + 4 * j);
      ss += dot(raw, raw);
      float4 v = raw * bf4(nw + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 2; r++) {
      uint gi = (e0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(w + (e0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(s[gi]) * da + bf(b[gi]) * sum;
    }
  }
  float rr = rsqrt(simd_sum(ss) / float(k) + as_type<float>(p[4]));
  for (uint r = 0; r < 2; r++) {
    float v = simd_sum(ra[r]);
    if (lane == 0) out[tt * tot + g0 + r] = v * rr;
  }
}
kernel void qmv8(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const float *ys [[buffer(3)]], device float *out [[buffer(4)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / 8, tt = t.y / per, g0 = (t.y % per) * 8, lane = t.x;
  const device float *y = ys + tt * k;
  float ra[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = ld4(y + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 8; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
    }
  }
  for (uint r = 0; r < 8; r++) {
    float va = simd_sum(ra[r]);
    if (lane == 0) out[tt * rows + g0 + r] = va;
  }
}
// the same for GeGLU: out[t] = gelu(A y[t]) * (B y[t])
// resnorm and mlp8 as one run: the MLP's input is made as it is
// loaded (x + norm(raw) * na, normed again with nf), each SIMD
// group making the two norms' sums itself, and the first H / 32
// groups write x1, 32 values each. p: rows, H, eps
// qlin3 at 4 rows a SIMD group with the layer before's postadd in
// it: its input is (x + norm(raw) * pw) * scalar, made as it is
// loaded, and the first H / 32 groups write that x to xb (not to x:
// other groups are still reading it).
kernel void qlin3q(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *xs [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   device const float *raws [[buffer(12)]], device const ushort *pw [[buffer(13)]],
                   device const ushort *scalar [[buffer(14)]], device float *xb [[buffer(15)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint tot = p[0] + p[1] + p[2], k = p[3], per = tot / 4, tt = t.y / per, gy = t.y % per, g0 = gy * 4, lane = t.x;
  const device float *x = xs + tt * k;
  const device float *raw = raws + tt * k;
  float rp = rsqrt(simd_sum(sq(raw, k, lane)) / float(k) + as_type<float>(p[4]));
  float sc = bf(scalar[0]);
  if (gy < k / 32) { uint g = gy * 32 + lane; xb[tt * k + g] = (x[g] + raw[g] * rp * bf(pw[g])) * sc; }
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; uint e0 = g0;
  if (g0 >= p[0] + p[1]) { w = w2; s = s2; b = b2; e0 = g0 - p[0] - p[1]; }
  else if (g0 >= p[0]) { w = w1; s = s1; b = b1; e0 = g0 - p[0]; }
  float ra[4] = {0, 0, 0, 0};
  float ss = 0;
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xv[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      uint at = base + 4 * j;
      float4 y = (ld4(x + at) + ld4(raw + at) * rp * bf4(pw + at)) * sc;
      ss += dot(y, y);
      float4 v = y * bf4(nw + at);
      sum += sum4(v);
      xv[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 4; r++) {
      uint gi = (e0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(w + (e0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xv[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(s[gi]) * da + bf(b[gi]) * sum;
    }
  }
  float rr = rsqrt(simd_sum(ss) / float(k) + as_type<float>(p[4]));
  for (uint r = 0; r < 4; r++) {
    float v = simd_sum(ra[r]);
    if (lane == 0) out[tt * tot + g0 + r] = v * rr;
  }
}
static inline float rawp(const device float *q) { return ((q[0] + q[1]) + q[2]) + q[3]; }
static inline float4 raw4p(const device float *parts, uint j) {
  const device float *q = parts + 4 * j;
  return float4(rawp(q), rawp(q + 4), rawp(q + 8), rawp(q + 12));
}
kernel void plgf32p(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                    device const float *x1s [[buffer(3)]], device const float *partss [[buffer(4)]],
                    device const ushort *wn [[buffer(5)]], device const float *pl [[buffer(6)]],
                    device float *gated [[buffer(7)]], device float *x2 [[buffer(8)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], pd = p[1], words = H / 8, grp = H / 64, lane = t.x, per = pd + H / 32;
  uint tt = t.y / per, e = t.y % per;
  const device float *x = x1s + tt * H;
  const device float *parts = partss + tt * H * 4;
  float ss = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 v = raw4p(parts, i); ss += dot(v, v); }
  float r = rsqrt(simd_sum(ss) / float(H) + as_type<float>(p[2]));
  if (e >= pd) {
    uint g = (e - pd) * 32 + lane;
    x2[tt * H + g] = x[g] + rawp(parts + 4 * g) * r * bf(wn[g]);
    return;
  }
  const device uint *row = w + e * words;
  float acc = 0;
  for (uint i = lane; i < words; i += 32) {
    uint v = row[i];
    float4 y0 = ld4(x + i * 8) + raw4p(parts, i * 8) * r * bf4(wn + i * 8);
    float4 y1 = ld4(x + i * 8 + 4) + raw4p(parts, i * 8 + 4) * r * bf4(wn + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[e * grp + i / 8]) * d + bf(b[e * grp + i / 8]) * (sum4(y0) + sum4(y1));
  }
  acc = simd_sum(acc);
  if (lane == 0) gated[tt * pd + e] = gelu(acc) * pl[tt * p[4] + p[3] + e];
}
// MLX's qmv_fast for 4 bits (mlx/backend/metal/kernels/quantized.h,
// MIT license, Copyright 2023-2024 Apple Inc.), written out for a
// float input: 2 SIMD groups a threadgroup, 4 rows a SIMD group, 16
// values a thread, scalar code. p: rows, k, the input's position
kernel void mqmv(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                 device const ushort *biases [[buffer(2)]], device const float *xs [[buffer(3)]],
                 device float *ys [[buffer(4)]], constant uint *p [[buffer(30)]],
                 uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                 uint simd_lid [[thread_index_in_simdgroup]]) {
  const int out_size = p[0], in_size = p[1];
  const int in_w = in_size / 2, in_g = in_size / 64;
  const int out_row = tid.y * 8 + simd_gid * 4;
  const device uchar *ws = (const device uchar *)w + out_row * in_w + simd_lid * 8;
  scales += out_row * in_g + simd_lid / 4;
  biases += out_row * in_g + simd_lid / 4;
  const device float *x = xs + p[2] * in_size + simd_lid * 16;
  float x_thread[16];
  float result[4] = {0, 0, 0, 0};
  for (int k = 0; k < in_size; k += 512) {
    float sum = 0;
    for (int i = 0; i < 16; i += 4) {
      sum += x[i] + x[i + 1] + x[i + 2] + x[i + 3];
      x_thread[i] = x[i];
      x_thread[i + 1] = x[i + 1] / 16.0f;
      x_thread[i + 2] = x[i + 2] / 256.0f;
      x_thread[i + 3] = x[i + 3] / 4096.0f;
    }
    for (int row = 0; row < 4; row++) {
      const device ushort *wl = (const device ushort *)(ws + row * in_w);
      float s = bf(scales[row * in_g]), b = bf(biases[row * in_g]);
      float accum = 0;
      for (int i = 0; i < 4; i++) {
        accum += (x_thread[4 * i] * (wl[i] & 0x000f) + x_thread[4 * i + 1] * (wl[i] & 0x00f0) +
                  x_thread[4 * i + 2] * (wl[i] & 0x0f00) + x_thread[4 * i + 3] * (wl[i] & 0xf000));
      }
      result[row] += s * accum + sum * b;
    }
    ws += 256;
    scales += 8;
    biases += 8;
    x += 512;
  }
  for (int row = 0; row < 4; row++) {
    result[row] = simd_sum(result[row]);
    if (simd_lid == 0) ys[out_row + row] = result[row];
  }
}
kernel void mlp8n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / 8, tt = t.y / per, gy = t.y % per, g0 = gy * 8, lane = t.x;
  const device float *x = xs + tt * k;
  const device float *raw = raws + tt * k;
  float eps = as_type<float>(p[2]);
  float r1 = rsqrt(simd_sum(sq(raw, k, lane)) / float(k) + eps);
  float s2 = 0;
  for (uint i = lane * 4; i < k; i += 128) { float4 v = res4(x, raw, na, r1, i); s2 += dot(v, v); }
  float r2 = rsqrt(simd_sum(s2) / float(k) + eps);
  if (gy < k / 32) { uint g = gy * 32 + lane; x1[tt * k + g] = res(x, raw, na, r1, g); }
  float ra[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  float rb[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xv[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = res4(x, raw, na, r1, base + 4 * j) * bf4(nf + base + 4 * j) * r2;
      sum += sum4(v);
      xv[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 8; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xv[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
      const device ushort *qb = (const device ushort *)(wb + (g0 + r) * (k / 8) + base / 8);
      float db = 0;
      for (uint q = 0; q < 4; q++) db += dot4(xv[q], float4(uint4(qb[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      rb[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < 8; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rb[r]);
    if (lane == 0) out[tt * rows + g0 + r] = gelu(va) * vb;
  }
}
kernel void mlp8(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device float *out [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / 8, tt = t.y / per, g0 = (t.y % per) * 8, lane = t.x;
  const device float *y = ys + tt * k;
  float ra[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  float rb[8] = {0, 0, 0, 0, 0, 0, 0, 0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = ld4(y + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < 8; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
      const device ushort *qb = (const device ushort *)(wb + (g0 + r) * (k / 8) + base / 8);
      float db = 0;
      for (uint q = 0; q < 4; q++) db += dot4(xs[q], float4(uint4(qb[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      rb[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < 8; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rb[r]);
    if (lane == 0) out[tt * rows + g0 + r] = gelu(va) * vb;
  }
}
// The norms' scales, one SIMD group a position (a run of 1,536
// groups each redoing the sum cost 20 to 36 us; this and a plain
// elementwise run cost about 10). r[t] = rsqrt(mean(raw[t]^2) + eps).
// p: hidden, eps
kernel void rms1(device const float *raw [[buffer(0)]], device float *r [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  float s = simd_sum(sq(raw + t.y * p[0], p[0], t.x));
  if (t.x == 0) r[t.y] = rsqrt(s / float(p[0]) + as_type<float>(p[1]));
}
// r[2t] for raw[t] as rms1, and r[2t + 1] for x1 = x + norm(raw) * wa
kernel void rr(device const float *xs [[buffer(0)]], device const float *raws [[buffer(1)]],
               device const ushort *wa [[buffer(2)]], device float *r [[buffer(3)]],
               constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  const device float *x = xs + t.y * H;
  const device float *raw = raws + t.y * H;
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(sq(raw, H, t.x)) / float(H) + eps);
  float s2 = 0;
  for (uint i = t.x * 4; i < H; i += 128) { float4 v = res4(x, raw, wa, r1, i); s2 += dot(v, v); }
  s2 = simd_sum(s2);
  if (t.x == 0) { r[2 * t.y] = r1; r[2 * t.y + 1] = rsqrt(s2 / float(H) + eps); }
}
// x1 = x + raw * r[2t] * wa and h = x1 * wf * r[2t + 1], a thread a value
kernel void resh(device const float *x [[buffer(0)]], device const float *raw [[buffer(1)]],
                 device const ushort *wa [[buffer(2)]], device const ushort *wf [[buffer(3)]],
                 device const float *r [[buffer(4)]], device float *x1 [[buffer(5)]],
                 device float *h [[buffer(6)]], constant uint *p [[buffer(30)]],
                 uint g [[thread_position_in_grid]]) {
  uint tt = g / p[0], j = g % p[0];
  float v = x[g] + raw[g] * r[2 * tt] * bf(wa[j]);
  x1[g] = v;
  h[g] = v * bf(wf[j]) * r[2 * tt + 1];
}
// out = (in + raw * r[t] * w), with p[1] times the layer's scalar
kernel void resadd(device const float *in [[buffer(0)]], device const float *raw [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device const float *r [[buffer(3)]],
                   device const ushort *scalar [[buffer(4)]], device float *out [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  float v = in[g] + raw[g] * r[g / p[0]] * bf(w[g % p[0]]);
  out[g] = p[1] ? v * bf(scalar[0]) : v;
}
// out's position t = the 4-bit table's row p[2 + t], times p[1];
// width p[0]
// qrow for one position whose token is read from ring[p[2]] (the
// token the batch before picked: steps handed over ahead), and
// idput, which leaves a batch's token in ring[p[0]]
kernel void qrowr(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                  device const uint *ring [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint g [[thread_position_in_grid]]) {
  uint width = p[0], j = g % width, id = ring[p[2]];
  float q = float((w[id * (width / 8) + j / 8] >> (4 * (j % 8))) & 15);
  uint grp = id * (width / 64) + j / 64;
  out[g] = (q * bf(s[grp]) + bf(b[grp])) * as_type<float>(p[1]);
}
kernel void idput(device const uint *src [[buffer(0)]], device uint *ring [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  ring[p[0]] = src[0];
}
// several conversations: pick t (src[t * p[1]]) to ring[p[0] + t]
kernel void idputb(device const uint *src [[buffer(0)]], device uint *ring [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  ring[p[0] + g] = src[g * p[1]];
}
// qrow with position t's id at ring[p[2] + t]
kernel void qrowb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                  device const uint *ring [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint g [[thread_position_in_grid]]) {
  uint width = p[0], j = g % width, id = ring[p[2] + g / width];
  float q = float((w[id * (width / 8) + j / 8] >> (4 * (j % 8))) & 15);
  uint grp = id * (width / 64) + j / 64;
  out[g] = (q * bf(s[grp]) + bf(b[grp])) * as_type<float>(p[1]);
}
// a low rank adapter (step 59). lora_a: t[pos][j] = A[.][j] .
// norm(x[pos]), the projection's own input (x's RMS scale and the
// norm's weights). lora_b: out[pos][off + row] += scale * B[.][row]
// . t[pos]. p (a): k, rank, eps; (b): rows, rank, scale, the
// width of a position's row of out, off
kernel void lora_a(device const float *xs [[buffer(0)]], device const ushort *nw [[buffer(1)]],
                   device const float *a [[buffer(2)]], device float *tv [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint k = p[0], r = p[1], tt = t.y / r, j = t.y % r;
  const device float *x = xs + tt * k;
  float rr = rsqrt(simd_sum(sq(x, k, t.x)) / float(k) + as_type<float>(p[2]));
  float acc = 0;
  for (uint i = t.x; i < k; i += 32) acc += x[i] * bf(nw[i]) * a[i * r + j];
  acc = simd_sum(acc);
  if (t.x == 0) tv[t.y] = acc * rr;
}
kernel void lora_b(device const float *tv [[buffer(0)]], device const float *b [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  uint rows = p[0], r = p[1], tt = g / rows, row = g % rows;
  float s = 0;
  for (uint j = 0; j < r; j++) s += tv[tt * r + j] * b[j * rows + row];
  out[tt * p[3] + p[4] + row] += as_type<float>(p[2]) * s;
}
// The transposed 4 bit product (step 60, the first kernel of a
// backward pass): out[j] = sum over rows of W[row][j] * g[row], the
// gradient at a frozen layer's input from the gradient at its
// output. A SIMD group takes a word of 8 columns; its lanes take
// every 32nd row and add up. p: rows, k
kernel void qvmt(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                 device const ushort *b [[buffer(2)]], device const float *g [[buffer(3)]],
                 device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                 uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], words = k / 8, grp = k / 64, wi = t.y;
  float4 a0 = 0, a1 = 0;
  for (uint row = t.x; row < rows; row += 32) {
    uint v = w[row * words + wi];
    float x = g[row], sc = bf(s[row * grp + wi / 8]) * x, bi = bf(b[row * grp + wi / 8]) * x;
    a0 += nib4(v) * sc + bi;
    a1 += nib4(v >> 16) * sc + bi;
  }
  float4 r0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  float4 r1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    device float *o = out + wi * 8;
    o[0] = r0.x; o[1] = r0.y; o[2] = r0.z; o[3] = r0.w; o[4] = r1.x; o[5] = r1.y; o[6] = r1.z; o[7] = r1.w;
  }
}
kernel void qrow(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                 device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint width = p[0], j = g % width, id = p[2 + g / width];
  float q = float((w[id * (width / 8) + j / 8] >> (4 * (j % 8))) & 15);
  uint grp = id * (width / 64) + j / 64;
  out[g] = (q * bf(s[grp]) + bf(b[grp])) * as_type<float>(p[1]);
}
// out[t][g] = row g of a 4-bit matrix (p[0] rows, p[1] wide) dot
// y[t], times p[4]. Mode bits (p[2]): 1 y is normed first (eps p[3],
// weights nw); 2 times gelu(mul[t][g]) (GeGLU's up half); 4
// gelu(result) times mul[t * p[6] + p[5] + g] (the per-layer gate);
// 8 y is position p[7] and out is one position (the logits)
kernel void qlin(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                 device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                 device const ushort *nw [[buffer(4)]], device float *out [[buffer(5)]],
                 device const float *mul [[buffer(6)]], constant uint *p [[buffer(30)]],
                 uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], mode = p[2], words = k / 8;
  uint tt = t.y / rows, g = t.y % rows;
  const device float *y = ys + ((mode & 8) ? p[7] : tt) * k;
  float d;
  if (mode & 1) {
    float r = rsqrt(simd_sum(sq(y, k, t.x)) / float(k) + as_type<float>(p[3]));
    d = simd_sum(qndot(w + g * words, s + g * (k / 64), b + g * (k / 64), y, nw, words, t.x)) * r;
  } else {
    d = simd_sum(qdot(w + g * words, s + g * (k / 64), b + g * (k / 64), y, words, t.x));
  }
  if (t.x != 0) return;
  d *= as_type<float>(p[4]);
  if (mode & 2) d = gelu(mul[t.y]) * d;
  if (mode & 4) d = gelu(d) * mul[tt * p[6] + p[5] + g];
  out[t.y] = d;
}
// each of p[1] vectors of p[0] values a position: rms norm (eps
// p[2]), flag 1 times w, flag 2 rotary positions (position p[4] + t,
// the first p[5] dimensions rotated, base p[6]), flag 4 written to
// the cache's row p[4] + t (one vector) instead of out[t]
kernel void vnorm(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, per = p[1] * hd;
  uint tt = t.y / per, e = t.y % per, j = e % hd, i = j % hf;
  const device float *v = in + tt * per + (e - j);
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  if (t.x != 0) return;
  uint pos = p[4] + tt;
  float val;
  if (flags & 2) {
    float a = v[i] * r, b = v[i + hf] * r;
    if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
    float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
    float c = cos(ang), sn = sin(ang);
    val = j < hf ? a * c - b * sn : a * sn + b * c;
  } else {
    val = v[j] * r;
    if (flags & 1) val *= bf(w[j]);
  }
  if (flags & 4) out[pos * per + e] = val; else out[t.y] = val;
}
// The three kernels that touch a conversation's keys and values,
// for a batch whose positions belong to different conversations
// (gemma_multi): position t's keys start at row p[8 + 2t] of the
// layer's buffer and it is that conversation's position p[9 + 2t].
kernel void qkvnormb(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                     device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                     device float *keys [[buffer(4)]], device float *values [[buffer(5)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, qw = p[1] * hd, kw = p[7] * hd, per = qw + (p[3] ? 2 * kw : 0);
  uint tt = t.y / per, e = t.y % per, j = e % hd, i = j % hf;
  const device float *v = in + tt * per + (e - j);
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  if (t.x != 0) return;
  uint row = p[8 + 2 * tt] + p[9 + 2 * tt], pos = p[9 + 2 * tt];
  if (e >= qw + kw) { values[row * kw + (e - qw - kw)] = v[j] * r; return; }
  bool isq = e < qw;
  float a = v[i] * r, b = v[i + hf] * r;
  if (isq) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
  float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
  float c = cos(ang), sn = sin(ang);
  float val = j < hf ? a * c - b * sn : a * sn + b * c;
  if (isq) q[tt * qw + e] = val; else keys[row * kw + (e - qw)] = val;
}
kernel void scoresb(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint sr = t.y % p[0], hq = t.y / p[0], tq = hq / p[1];
  uint base = p[8 + 2 * tq], pos = p[9 + 2 * tq];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * p[2];
  const device float *kr = k + (base + s) * p[5] * p[2] + ((hq % p[1]) / (p[1] / p[5])) * p[2];
  float d = 0;
  for (uint i = t.x * 4; i < p[2]; i += 128) d += dot(ld4(qh + i), ld4(kr + i));
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
kernel void attendb(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], hq = t.y / hd, d = t.y % hd, tq = hq / p[1];
  uint base = p[8 + 2 * tq], pos = p[9 + 2 * tq];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, col = ((hq % p[1]) / (p[1] / p[5])) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0, acc = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    acc += e * v[(base + lo + i) * kw + col];
  }
  sum = simd_sum(sum);
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc / sum;
}
// attendb8 (XO_GEMMA_AT=8, the default; task #895): attendb with a
// SIMD group 8 of a head's values, a key's exponential made once for
// the 8 (as attend8). Each value's terms are added in attendb's order:
// the same output. p as attendb.
kernel void attendb8(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, tq = hq / p[1];
  uint base = p[8 + 2 * tq], pos = p[9 + 2 * tq];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, col = ((hq % p[1]) / (p[1] / p[5])) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    const device float *vr = v + (base + lo + i) * kw + col;
    a0 += e * float4(vr[0], vr[1], vr[2], vr[3]);
    a1 += e * float4(vr[4], vr[5], vr[6], vr[7]);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    device float *o = out + hq * hd + d;
    a0 = a0 / sum; a1 = a1 / sum;
    o[0] = a0.x; o[1] = a0.y; o[2] = a0.z; o[3] = a0.w; o[4] = a1.x; o[5] = a1.y; o[6] = a1.z; o[7] = a1.w;
  }
}
// (S is the keys a position may see: a windowed layer's S is the
// window, and row s of a position's scores is its key lo + s, lo
// its window's first. Up to step 53 S was every key held, and a
// windowed layer ran a SIMD group for each key before the window
// only to return: 0.57 ms a token for every 1,000 positions held.)
// sc[(t * heads + h) * S + s] = q[t]_h . K[s] for the keys position
// p[3] + t may see (causal; within p[4] back when p[4] > 0). p: S,
// heads, head width, first position, window
kernel void scores(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                   device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint sr = t.y % p[0], hq = t.y / p[0], pos = p[3] + hq / p[1];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * p[2];
  const device float *kr = k + s * p[5] * p[2] + ((hq % p[1]) / (p[1] / p[5])) * p[2];
  float d = 0;
  for (uint i = t.x; i < p[2]; i += 32) d += qh[i] * kr[i];
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
// out[t][h * hd + d] = sum over s of softmax(sc[t][h])[s] * V[s][d]
// scores and attend for many keys (step 53). scores ran a SIMD
// group for every key of every head and attend made the softmax's
// exponentials again for each of a head's values, so a token cost
// more the longer the conversation (0.46 ms a 1,000 positions on
// E2B after the window fix). Here a thread makes one key's whole
// score (scores2), the softmax is made once a head in place
// (ssoft), and attend2 is a weighted sum. Same p and the same rows
// of sc (a position's key lo + s in column s).
kernel void scores2(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint i [[thread_position_in_grid]]) {
  uint sr = i % p[0], hq = i / p[0], pos = p[3] + hq / p[1], hd = p[2];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * hd;
  const device float *kr = k + s * p[5] * hd + ((hq % p[1]) / (p[1] / p[5])) * hd;
  float4 acc = 0;
  for (uint j = 0; j < hd; j += 4) acc += ld4(qh + j) * ld4(kr + j);
  sc[i] = (acc.x + acc.y) + (acc.z + acc.w);
}
kernel void ssoft(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint pos = p[3] + t.y / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  device float *row = sc + t.y * p[0];
  float m = -INFINITY;
  for (uint c = t.x; c < cnt; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < cnt; c += 32) sum += exp(row[c] - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < cnt; c += 32) row[c] = exp(row[c] - m) / sum;
}
kernel void attend2(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], hq = t.y / hd, d = t.y % hd, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, col = ((hq % p[1]) / (p[1] / p[5])) * hd + d;
  float acc = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) acc += row[i] * v[(lo + i) * kw + col];
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}
// attend2 with the values read a key's row at a time: a SIMD group
// takes 64 keys of a head, each lane hd / 32 of the head's values,
// and leaves that chunk's part of the sum (attend and attend2 read
// one value of every key, 2 KB apart, for each output). asum adds
// the chunks. p as scores2, p[6] the chunks a head.
kernel void attend3(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], C = p[6], hq = t.y / C, ch = t.y % C, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, nd = hd / 32, at = ((hq % p[1]) / (p[1] / p[5])) * hd + t.x * nd;
  float4 acc[4] = {float4(0), float4(0), float4(0), float4(0)};
  uint r1 = min(ch * 64 + 64, cnt);
  for (uint r = ch * 64; r < r1; r++) {
    float w = row[r];
    const device float *vr = v + (lo + r) * kw + at;
    for (uint j = 0; j < nd / 4; j++) acc[j] += w * ld4(vr + 4 * j);
  }
  device float *o = part + t.y * hd + t.x * nd;
  for (uint j = 0; j < nd / 4; j++) { o[4 * j] = acc[j].x; o[4 * j + 1] = acc[j].y; o[4 * j + 2] = acc[j].z; o[4 * j + 3] = acc[j].w; }
}
kernel void asum(device const float *part [[buffer(0)]], device float *out [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0], C = p[1], hq = i / hd, d = i % hd;
  float s = 0;
  for (uint c = 0; c < C; c++) s += part[(hq * C + c) * hd + d];
  out[i] = s;
}
// attend for up to about a thousand keys in one run: a SIMD group
// a head. The lanes make the softmax's maximum and sum together,
// then each lane makes hd / 32 of the head's outputs, reading every
// key's row where attend read a value of every key for each
// output. p as scores.
kernel void attend4(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], hq = t.y, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  const device float *row = sc + hq * p[0];
  float m = -INFINITY;
  for (uint c = t.x; c < cnt; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < cnt; c += 32) sum += exp(row[c] - m);
  sum = simd_sum(sum);
  uint kw = p[5] * hd, nd = hd / 32, at = ((hq % p[1]) / (p[1] / p[5])) * hd + t.x * nd;
  float4 acc[4] = {float4(0), float4(0), float4(0), float4(0)};
  for (uint r = 0; r < cnt; r++) {
    float w = exp(row[r] - m);
    const device float *vr = v + (lo + r) * kw + at;
    for (uint j = 0; j < nd / 4; j++) acc[j] += w * ld4(vr + 4 * j);
  }
  device float *o = out + hq * hd + t.x * nd;
  float inv = 1.0f / sum;
  for (uint j = 0; j < nd / 4; j++) { float4 a = acc[j] * inv; o[4 * j] = a.x; o[4 * j + 1] = a.y; o[4 * j + 2] = a.z; o[4 * j + 3] = a.w; }
}
// ssoft and attend3 for positions of different conversations (a
// row base and a position a batch position from p[8]); p[7] the
// keys a chunk
kernel void ssoftb(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint pos = p[9 + 2 * (t.y / p[1])];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  device float *row = sc + t.y * p[0];
  float m = -INFINITY;
  for (uint c = t.x; c < cnt; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < cnt; c += 32) sum += exp(row[c] - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < cnt; c += 32) row[c] = exp(row[c] - m) / sum;
}
kernel void attend3b(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                     device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], C = p[6], per = p[7], hq = t.y / C, ch = t.y % C, tq = hq / p[1];
  uint base = p[8 + 2 * tq], pos = p[9 + 2 * tq];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, nd = hd / 32, at = ((hq % p[1]) / (p[1] / p[5])) * hd + t.x * nd;
  float4 acc[4] = {float4(0), float4(0), float4(0), float4(0)};
  uint r1 = min(ch * per + per, cnt);
  for (uint r = ch * per; r < r1; r++) {
    float w = row[r];
    const device float *vr = v + (base + lo + r) * kw + at;
    for (uint j = 0; j < nd / 4; j++) acc[j] += w * ld4(vr + 4 * j);
  }
  device float *o = part + t.y * hd + t.x * nd;
  for (uint j = 0; j < nd / 4; j++) { o[4 * j] = acc[j].x; o[4 * j + 1] = acc[j].y; o[4 * j + 2] = acc[j].z; o[4 * j + 3] = acc[j].w; }
}
// attend8 (XO_GEMMA_AT=8, the default; task #890): attend with a SIMD
// group 8 of a head's values (attend: one), so a key's exponential is
// made for 8 values at once, as moe.metal's xattend8. Each value's
// terms are added in attend's order: the same output. p as attend.
kernel void attend8(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, col = ((hq % p[1]) / (p[1] / p[5])) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    const device float *vr = v + (lo + i) * kw + col;
    a0 += e * float4(vr[0], vr[1], vr[2], vr[3]);
    a1 += e * float4(vr[4], vr[5], vr[6], vr[7]);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) {
    device float *o = out + hq * hd + d;
    a0 = a0 / sum; a1 = a1 / sum;
    o[0] = a0.x; o[1] = a0.y; o[2] = a0.z; o[3] = a0.w; o[4] = a1.x; o[5] = a1.y; o[6] = a1.z; o[7] = a1.w;
  }
}
kernel void attend(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], hq = t.y / hd, d = t.y % hd, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  uint kw = p[5] * hd, col = ((hq % p[1]) / (p[1] / p[5])) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0, acc = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    acc += e * v[(lo + i) * kw + col];
  }
  sum = simd_sum(sum);
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc / sum;
}
// x[t] = (x[t] + norm(raw[t]) * w) and, with p[2], times scalar
kernel void postadd(device const float *raw [[buffer(0)]], device const ushort *w [[buffer(1)]],
                    device float *x [[buffer(2)]], device const ushort *scalar [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], tt = t.y / H, g = t.y % H;
  const device float *v = raw + tt * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  if (t.x != 0) return;
  float y = x[t.y] + v[g] * r * bf(w[g]);
  if (p[2]) y *= bf(scalar[0]);
  x[t.y] = y;
}
// the per-layer inputs: each layer's p[0] values normed (weights w),
// plus the token's, over sqrt(2). p: width, layers, eps
kernel void plcomb(device const float *raw [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device const float *tok [[buffer(2)]], device float *pl [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint pd = p[0], j = t.y % pd;
  const device float *v = raw + (t.y - j);
  float r = rsqrt(simd_sum(sq(v, pd, t.x)) / float(pd) + as_type<float>(p[2]));
  if (t.x == 0) pl[t.y] = (v[j] * r * bf(w[j]) + tok[t.y]) * 0.7071067811865476f;
}
// Long prompts (64 positions or more a batch): a 4-bit matrix is
// unpacked to float32 once a batch (deq) and the product goes to
// matmul2d (pmmf, llama.xo's mm_src), as MLX and dooms do. A thread a
// word of 8 values. p: the row width
kernel void deq(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint words = p[0] / 8, grp = (g / words) * (p[0] / 64) + (g % words) / 8;
  float sc = bf(s[grp]), bi = bf(b[grp]);
  uint v = w[g];
  device packed_float4 *o = (device packed_float4 *)(out + g * 8);
  o[0] = nib4(v) * sc + bi;
  o[1] = nib4(v >> 16) * sc + bi;
}
// deq to bfloat (the fast mode: half the bytes for the product to
// read; a weight rounded to 16 bits, as MLX's are)
kernel void deq16(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device ushort *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint words = p[0] / 8, grp = (g / words) * (p[0] / 64) + (g % words) / 8;
  float sc = bf(s[grp]), bi = bf(b[grp]);
  uint v = w[g];
  device packed_ushort4 *o = (device packed_ushort4 *)(out + g * 8);
  o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
  o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
}
// the per-layer gate after its product: raw = gelu(raw) * pl[t][p[2] + j]
kernel void plmul(device float *raw [[buffer(0)]], device const float *pl [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  raw[g] = gelu(raw[g]) * pl[(g / p[0]) * p[1] + p[2] + g % p[0]];
}
// position p[1]'s p[0] values moved to position 0 of the same buffer
kernel void mv(device float *x [[buffer(0)]], constant uint *p [[buffer(30)]],
               uint g [[thread_position_in_grid]]) {
  x[g] = x[p[1] * p[0] + g];
}
// The largest value and its index, 32 values a SIMD group: group g
// of the p[0] values in v (their indexes in ix, or their own
// positions with p[1]) writes its winner to ov[g], oi[g]; the
// lowest index wins a tie. Run again on the winners until one is
// left (the next token, picked on the GPU). p[2], p[3]: where the
// values and the winners start (a position of a batch its own).
kernel void amax(device const float *v [[buffer(0)]], device const uint *ix [[buffer(1)]],
                 device float *ov [[buffer(2)]], device uint *oi [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint at = t.y * 32 + t.x;
  bool in = at < p[0];
  float x = in ? v[p[2] + at] : -INFINITY;
  uint i = in ? (p[1] ? at : ix[p[2] + at]) : 0xffffffffu;
  float m = simd_max(x);
  uint w = simd_min((in && x == m) ? i : 0xffffffffu);
  if (t.x == 0) { ov[p[3] + t.y] = m; oi[p[3] + t.y] = w; }
}
// amax for every position in one run: t.y the position, t.x / 32
// the group; p: count, first, a position's source stride, its
// destination stride
kernel void amaxb(device const float *v [[buffer(0)]], device const uint *ix [[buffer(1)]],
                  device float *ov [[buffer(2)]], device uint *oi [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint at = t.x, src = t.y * p[2];
  bool in = at < p[0];
  float x = in ? v[src + at] : -INFINITY;
  uint i = in ? (p[1] ? at : ix[src + at]) : 0xffffffffu;
  float m = simd_max(x);
  uint w = simd_min((in && x == m) ? i : 0xffffffffu);
  if (at % 32 == 0) { ov[t.y * p[3] + at / 32] = m; oi[t.y * p[3] + at / 32] = w; }
}
// probes for gfloor: a kernel that only stores, and one that also
// calls simd_sum
kernel void p_w(device float *o [[buffer(0)]], uint2 t [[thread_position_in_grid]]) {
  if (t.x == 0) o[t.y] = float(t.y);
}
kernel void p_sum(device float *o [[buffer(0)]], uint2 t [[thread_position_in_grid]]) {
  float s = simd_sum(float(t.x));
  if (t.x == 0) o[t.y] = s;
}
// h = x * r[t] * w, a thread a value. p: hidden
// rms1 then nscale (p[2] 0) or resadd (p[2] 1, or 2 with the
// scalar) in one run: a threadgroup of 256 a position, t.y the
// position; buffers raw, w, in, scalar, out; p: width, eps, mode
kernel void rmsf(device const float *raws [[buffer(0)]], device const ushort *w [[buffer(1)]],
                 device const float *ins [[buffer(2)]], device const ushort *scalar [[buffer(3)]],
                 device float *outs [[buffer(4)]], constant uint *p [[buffer(30)]],
                 uint2 t [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                 uint ln [[thread_index_in_simdgroup]]) {
  threadgroup float part[8];
  uint H = p[0];
  const device float *raw = raws + t.y * H;
  float s = 0;
  for (uint i = t.x; i < H; i += 256) { float a = raw[i]; s += a * a; }
  s = simd_sum(s);
  if (ln == 0) part[sg] = s;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint j = 0; j < 8; j++) tot += part[j];
  float r = rsqrt(tot / float(H) + as_type<float>(p[1]));
  device float *out = outs + t.y * H;
  if (p[2] == 0) {
    for (uint i = t.x; i < H; i += 256) out[i] = raw[i] * r * bf(w[i]);
  } else {
    const device float *in = ins + t.y * H;
    float sc = p[2] == 2 ? bf(scalar[0]) : 1.0f;
    for (uint i = t.x; i < H; i += 256) { float v = in[i] + raw[i] * r * bf(w[i]); out[i] = p[2] == 2 ? v * sc : v; }
  }
}
// rr then resh in one run, a threadgroup of 256 a position:
// x1 = x + norm(raw) * wa, h = norm(x1) * wf
kernel void rrh(device const float *xs [[buffer(0)]], device const float *raws [[buffer(1)]],
                device const ushort *wa [[buffer(2)]], device const ushort *wf [[buffer(3)]],
                device float *x1s [[buffer(4)]], device float *hs [[buffer(5)]],
                constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                uint sg [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]) {
  threadgroup float part[16];
  uint H = p[0];
  float eps = as_type<float>(p[1]);
  const device float *x = xs + t.y * H;
  const device float *raw = raws + t.y * H;
  float s = 0;
  for (uint i = t.x * 4; i < H; i += 1024) { float4 v = ld4(raw + i); s += dot(v, v); }
  s = simd_sum(s);
  if (ln == 0) part[sg] = s;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint j = 0; j < 8; j++) tot += part[j];
  float r1 = rsqrt(tot / float(H) + eps);
  device float *x1 = x1s + t.y * H;
  float s2 = 0;
  for (uint i = t.x * 4; i < H; i += 1024) {
    float4 v = res4(x, raw, wa, r1, i);
    x1[i] = v.x; x1[i + 1] = v.y; x1[i + 2] = v.z; x1[i + 3] = v.w;
    s2 += dot(v, v);
  }
  s2 = simd_sum(s2);
  if (ln == 0) part[8 + sg] = s2;
  threadgroup_barrier(mem_flags::mem_threadgroup | mem_flags::mem_device);
  float tot2 = 0;
  for (uint j = 0; j < 8; j++) tot2 += part[8 + j];
  float r2 = rsqrt(tot2 / float(H) + eps);
  device float *h = hs + t.y * H;
  for (uint i = t.x; i < H; i += 256) h[i] = x1[i] * bf(wf[i]) * r2;
}
// vrms then vapplyb in one run: 32 lanes a vector, t.y the vector;
// p as vapplyb's with eps in p[2]
kernel void vnf(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, per = p[1] * hd;
  const device float *v = in + t.y * hd;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  uint tt = t.y / p[1];
  uint pos = p[9 + 2 * tt];
  for (uint j = t.x; j < hd; j += 32) {
    uint g = t.y * hd + j, e = g % per, i = j % hf;
    float val;
    if (flags & 2) {
      float a = v[i] * r, b = v[i + hf] * r;
      if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
      float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
      float c = cos(ang), sn = sin(ang);
      val = j < hf ? a * c - b * sn : a * sn + b * c;
    } else {
      val = v[j] * r;
      if (flags & 1) val *= bf(w[j]);
    }
    if (flags & 4) out[(p[8 + 2 * tt] + pos) * per + e] = val; else out[g] = val;
  }
}
kernel void nscale(device const float *x [[buffer(0)]], device const float *r [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *h [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  h[g] = x[g] * r[g / p[0]] * bf(w[g % p[0]]);
}
kernel void geglu(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint g [[thread_position_in_grid]]) {
  out[g] = gelu(a[g]) * b[g];
}
// vnorm for long batches in two runs: a scale a vector (a SIMD group
// each), then a thread a value. r[v] for vector v of p[0] values
kernel void vrms(device const float *in [[buffer(0)]], device float *r [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  float s = simd_sum(sq(in + t.y * p[0], p[0], t.x));
  if (t.x == 0) r[t.y] = rsqrt(s / float(p[0]) + as_type<float>(p[1]));
}
// p as vnorm's: head width, vectors a position, (unused), flags,
// first position, rotated, base
// vapply for positions of different conversations (gemma_multi2):
// position t is its conversation's position p[9 + 2t], and with
// flag 4 its row is p[8 + 2t] + that
kernel void vapplyb(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                    device const float *rs [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, per = p[1] * hd;
  uint tt = g / per, e = g % per, j = e % hd, i = j % hf;
  const device float *v = in + (g - j);
  float r = rs[g / hd];
  uint pos = p[9 + 2 * tt];
  float val;
  if (flags & 2) {
    float a = v[i] * r, b = v[i + hf] * r;
    if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
    float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
    float c = cos(ang), sn = sin(ang);
    val = j < hf ? a * c - b * sn : a * sn + b * c;
  } else {
    val = v[j] * r;
    if (flags & 1) val *= bf(w[j]);
  }
  if (flags & 4) out[(p[8 + 2 * tt] + pos) * per + e] = val; else out[g] = val;
}
kernel void vapply(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device const float *rs [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, per = p[1] * hd;
  uint tt = g / per, e = g % per, j = e % hd, i = j % hf;
  const device float *v = in + (g - j);
  float r = rs[g / hd];
  uint pos = p[4] + tt;
  float val;
  if (flags & 2) {
    float a = v[i] * r, b = v[i + hf] * r;
    if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
    float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
    float c = cos(ang), sn = sin(ang);
    val = j < hf ? a * c - b * sn : a * sn + b * c;
  } else {
    val = v[j] * r;
    if (flags & 1) val *= bf(w[j]);
  }
  if (flags & 4) out[pos * per + e] = val; else out[g] = val;
}
// a long batch's scores (one product, every query head against
// every key) made probabilities in place: row (t, h) keeps the keys
// position p[2] + t may see (causal; within p[3] back when p[3] > 0),
// the rest become 0, so that the row times all values is the
// attention. p: keys held, heads, first position, window
// Several key heads (E4B has 2): a long batch's attention is a
// product a key head, so the queries are put in key head order
// (qperm, p[4] 0; back again with 1) and each head's keys and
// values in a block of their own (kperm). p: n, heads, key heads,
// head width, direction; kperm: keys held, key heads, head width
kernel void qperm(device const float *src [[buffer(0)]], device float *dst [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], H = p[1], G = p[2], hd = p[3], hpg = H / G, d = i % hd, r = i / hd, from;
  if (p[4] == 0) {
    uint g = r / (n * hpg), rem = r % (n * hpg);
    from = (rem / hpg) * H + g * hpg + rem % hpg;
  } else {
    uint t = r / H, h = r % H;
    from = (h / hpg) * n * hpg + t * hpg + h % hpg;
  }
  dst[i] = src[from * hd + d];
}
kernel void kperm(device const float *src [[buffer(0)]], device float *dst [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint held = p[0], G = p[1], hd = p[2], d = i % hd, r = i / hd;
  dst[i] = src[(r % held) * G * hd + (r / held) * hd + d];
}
kernel void gsoftmax(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], tq = t.y / p[1], pos = p[2] + (p[4] > 0 ? tq % p[4] : tq);
  uint lo = (p[3] > 0 && pos + 1 > p[3]) ? pos + 1 - p[3] : 0;
  device float *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = lo + t.x; c <= pos; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = lo + t.x; c <= pos; c += 32) sum += exp(row[c] - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < S; c += 32) row[c] = (c >= lo && c <= pos) ? exp(row[c] - m) / sum : 0.0f;
}

// a 4-bit row dot with the row split over p[2] SIMD groups, each
// taking every p[2]-th run of 32 words: a lane's chain of loads is
// what a run costs (about 0.3 us a load, step 32), so a wide row
// gets more lanes. parts[t][g * P + part]; psum adds them.
kernel void qlinp(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                  device float *parts [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], P = p[2], words = k / 8, grp = k / 64;
  uint tt = t.y / (rows * P), e = t.y % (rows * P), g = e / P, part = e % P;
  const device float *y = ys + tt * k;
  const device uint *row = w + g * words;
  float acc = 0;
  for (uint i = t.x + 32 * part; i < words; i += 32 * P) {
    uint v = row[i];
    float4 y0 = ld4(y + i * 8), y1 = ld4(y + i * 8 + 4);
    float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
    acc += bf(s[g * grp + i / 8]) * d + bf(b[g * grp + i / 8]) * (sum4(y0) + sum4(y1));
  }
  acc = simd_sum(acc);
  if (t.x == 0) parts[t.y] = acc;
}
kernel void psum(device const float *parts [[buffer(0)]], device float *out [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  float s = 0;
  for (uint j = 0; j < p[0]; j++) s += parts[g * p[0] + j];
  out[g] = s;
}

// mlp8 with r rows a SIMD group in place of 8 (fewer loads a lane, more
// groups).
template <int T0>
kernel void mlpr_n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device float *out [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / T0, tt = t.y / per, g0 = (t.y % per) * T0, lane = t.x;
  const device float *y = ys + tt * k;
  float ra[T0] = {0};
  float rb[T0] = {0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = ld4(y + base + 4 * j);
      sum += sum4(v);
      xs[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < T0; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xs[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
      const device ushort *qb = (const device ushort *)(wb + (g0 + r) * (k / 8) + base / 8);
      float db = 0;
      for (uint q = 0; q < 4; q++) db += dot4(xs[q], float4(uint4(qb[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      rb[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < T0; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rb[r]);
    if (lane == 0) out[tt * rows + g0 + r] = gelu(va) * vb;
  }
}
template [[host_name("mlpr4")]] kernel void mlpr_n<4>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device float *out [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlpr2")]] kernel void mlpr_n<2>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device float *out [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlpr1")]] kernel void mlpr_n<1>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                 device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device float *out [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
kernel void pmmf(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
#else
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
#endif
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
kernel void pmmb(device float *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
#else
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
#endif
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
kernel void pmmn(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true);
#else
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, false);
#endif
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
// One position's norms made once, in a threadgroup of 1024 (each
// thread up to three values, a norm's sums across the group through
// its memory), where the step's fused kernels make them again in every
// SIMD group: by the GPU's stamps plgf32p is 18.5 us a run on E4B and
// qlin3q 21.9 for 0.33 and 3.9 MB of weights (step 85; 26B's xfinal
// went 23 us to 8 this way). XO_GEMMA_N1.
//   gnr1: x1 = x + norm(raw) * na, and the MLP's input x1 * nf * its
//     norm's scale (mlp8n's first half; mlp8 takes it from there)
//   gpa1: xb = (x + norm(raw) * pw) * scalar (qlin3q's postadd;
//     qlin3r4 takes it from there)
//   gpl1: x2 = x1 + norm(the down product's 4 parts) * wn (plgf32p's
//     residual; the per-layer gate's product takes it from there)
// p: hidden (at most 3072), eps
kernel void gnr1(device const float *x [[buffer(0)]], device const float *raw [[buffer(1)]],
                 device const ushort *na [[buffer(2)]], device const ushort *nf [[buffer(3)]],
                 device float *x1 [[buffer(4)]], device float *hb [[buffer(5)]],
                 constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]],
                 uint lane [[thread_index_in_simdgroup]], uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float ta[32];
  uint H = p[0];
  float eps = as_type<float>(p[1]);
  float rw[3], xv[3];
  float s1 = 0;
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; rw[q] = e < H ? raw[e] : 0.0f; s1 += rw[q] * rw[q]; }
  s1 = simd_sum(s1);
  if (lane == 0) ta[sg] = s1;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t1 = 0;
  for (uint j = 0; j < 32; j++) t1 += ta[j];
  float r1 = rsqrt(t1 / float(H) + eps);
  float s2 = 0;
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; xv[q] = e < H ? x[e] + rw[q] * r1 * bf(na[e]) : 0.0f; s2 += xv[q] * xv[q]; }
  s2 = simd_sum(s2);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lane == 0) ta[sg] = s2;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t2 = 0;
  for (uint j = 0; j < 32; j++) t2 += ta[j];
  float r2 = rsqrt(t2 / float(H) + eps);
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) { x1[e] = xv[q]; hb[e] = xv[q] * bf(nf[e]) * r2; } }
}
// qkvnorm for one position, a SIMD group a head's vector (the lanes
// share the norm, each writes hd / 32 values): bit 8. p as qkvnorm's
kernel void gqkvn1(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                   device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                   device float *keys [[buffer(4)]], device float *values [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, H = p[1], G = p[7], qw = H * hd, kw = G * hd, per = hd / 32, vi = t.y, pos = p[4];
  uint kind = vi < H ? 0 : (vi < H + G ? 1 : 2);
  uint kh = kind == 0 ? vi : (kind == 1 ? vi - H : vi - H - G);
  uint src = kind == 0 ? vi * hd : (kind == 1 ? qw + kh * hd : qw + kw + kh * hd);
  const device float *v = in + src;
  float s = 0;
  for (uint j = t.x * per; j < t.x * per + per; j++) s += v[j] * v[j];
  float r = rsqrt(simd_sum(s) / float(hd) + as_type<float>(p[2]));
  for (uint j = t.x * per; j < t.x * per + per; j++) {
    if (kind == 2) { values[pos * kw + kh * hd + j] = v[j] * r; continue; }
    uint i = j % hf;
    float a = v[i] * r, b = v[i + hf] * r;
    if (kind == 0) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
    float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
    float c = cos(ang), sn = sin(ang);
    float val = j < hf ? a * c - b * sn : a * sn + b * c;
    if (kind == 0) q[vi * hd + j] = val; else keys[pos * kw + kh * hd + j] = val;
  }
}
// a layer's tail for one position in one threadgroup of 1024 (bit
// 16): gpl1, the per-layer gate's product (pl rows, 8 a SIMD
// group), its projection (a SIMD group every 32nd row, a word a
// lane) and gpa1, four runs of 5 to 9 us each for 0.4 MB of
// weights. p: hidden, eps, pl, the layer's offset in mul
kernel void gtail1(device const float *x1 [[buffer(0)]], device const float *parts [[buffer(1)]],
                   device const ushort *wn [[buffer(2)]], device float *x2 [[buffer(3)]],
                   device const uint *gw [[buffer(4)]], device const ushort *gs [[buffer(5)]], device const ushort *gb [[buffer(6)]],
                   device const float *mul [[buffer(7)]], device float *gated [[buffer(8)]],
                   device const uint *jw [[buffer(9)]], device const ushort *js [[buffer(10)]], device const ushort *jb [[buffer(11)]],
                   device const ushort *pn [[buffer(12)]], device const ushort *scalar [[buffer(13)]], device float *xb [[buffer(14)]],
                   device float *raw [[buffer(15)]],
                   constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]],
                   uint lane [[thread_index_in_simdgroup]], uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float ta[32];
  uint H = p[0], P = p[2];
  float eps = as_type<float>(p[1]);
  float dn[3];
  float s1 = 0;
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; dn[q] = e < H ? rawp(parts + 4 * e) : 0.0f; s1 += dn[q] * dn[q]; }
  s1 = simd_sum(s1);
  if (lane == 0) ta[sg] = s1;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t1 = 0;
  for (uint j = 0; j < 32; j++) t1 += ta[j];
  float r = rsqrt(t1 / float(H) + eps);
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) x2[e] = x1[e] + dn[q] * r * bf(wn[e]); }
  threadgroup_barrier(mem_flags::mem_device);
  uint words = H / 8, grp = H / 64;
  for (uint g = sg; g < P; g += 32) {
    float d = simd_sum(qdot(gw + g * words, gs + g * grp, gb + g * grp, x2, words, lane));
    if (lane == 0) gated[g] = gelu(d) * mul[p[3] + g];
  }
  threadgroup_barrier(mem_flags::mem_device);
  uint w2 = P / 8, g2 = P / 64;
  float s2 = 0;
  for (uint e = sg; e < H; e += 32) {
    float d = simd_sum(qdot(jw + e * w2, js + e * g2, jb + e * g2, gated, w2, lane));
    if (lane == 0) raw[e] = d;
    s2 += d * d;
  }
  if (lane == 0) ta[sg] = s2;
  threadgroup_barrier(mem_flags::mem_device | mem_flags::mem_threadgroup);
  float t2 = 0;
  for (uint j = 0; j < 32; j++) t2 += ta[j];
  float rp = rsqrt(t2 / float(H) + eps), sc = bf(scalar[0]);
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) xb[e] = (x2[e] + raw[e] * rp * bf(pn[e])) * sc; }
}
// One position's norms made once, in a threadgroup of 1024 (each
// thread up to three values, a norm's sums across the group through
// its memory), where the step's fused kernels make them again in every
// SIMD group: by the GPU's stamps plgf32p is 18.5 us a run on E4B and
// qlin3q 21.9 for 0.33 and 3.9 MB of weights (step 85; 26B's xfinal
// went 23 us to 8 this way). XO_GEMMA_N1.
//   gnr1: x1 = x + norm(raw) * na, and the MLP's input x1 * nf * its
//     norm's scale (mlp8n's first half; mlp8 takes it from there)
//   gpa1: xb = (x + norm(raw) * pw) * scalar (qlin3q's postadd;
//     qlin3r4 takes it from there)
//   gpl1: x2 = x1 + norm(the down product's 4 parts) * wn (plgf32p's
//     residual; the per-layer gate's product takes it from there)
// p: hidden (at most 3072), eps
kernel void gpa1(device const float *x [[buffer(0)]], device const float *raw [[buffer(1)]],
                 device const ushort *pw [[buffer(2)]], device const ushort *scalar [[buffer(3)]],
                 device float *xb [[buffer(4)]],
                 constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]],
                 uint lane [[thread_index_in_simdgroup]], uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float ta[32];
  uint H = p[0];
  float rw[3];
  float s1 = 0;
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; rw[q] = e < H ? raw[e] : 0.0f; s1 += rw[q] * rw[q]; }
  s1 = simd_sum(s1);
  if (lane == 0) ta[sg] = s1;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t1 = 0;
  for (uint j = 0; j < 32; j++) t1 += ta[j];
  float rp = rsqrt(t1 / float(H) + as_type<float>(p[1])), sc = bf(scalar[0]);
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) xb[e] = (x[e] + rw[q] * rp * bf(pw[e])) * sc; }
}
// One position's norms made once, in a threadgroup of 1024 (each
// thread up to three values, a norm's sums across the group through
// its memory), where the step's fused kernels make them again in every
// SIMD group: by the GPU's stamps plgf32p is 18.5 us a run on E4B and
// qlin3q 21.9 for 0.33 and 3.9 MB of weights (step 85; 26B's xfinal
// went 23 us to 8 this way). XO_GEMMA_N1.
//   gnr1: x1 = x + norm(raw) * na, and the MLP's input x1 * nf * its
//     norm's scale (mlp8n's first half; mlp8 takes it from there)
//   gpa1: xb = (x + norm(raw) * pw) * scalar (qlin3q's postadd;
//     qlin3r4 takes it from there)
//   gpl1: x2 = x1 + norm(the down product's 4 parts) * wn (plgf32p's
//     residual; the per-layer gate's product takes it from there)
// p: hidden (at most 3072), eps
kernel void gpl1(device const float *x1 [[buffer(0)]], device const float *parts [[buffer(1)]],
                 device const ushort *wn [[buffer(2)]], device float *x2 [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]],
                 uint lane [[thread_index_in_simdgroup]], uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float ta[32];
  uint H = p[0];
  float dn[3];
  float s1 = 0;
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; dn[q] = e < H ? rawp(parts + 4 * e) : 0.0f; s1 += dn[q] * dn[q]; }
  s1 = simd_sum(s1);
  if (lane == 0) ta[sg] = s1;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t1 = 0;
  for (uint j = 0; j < 32; j++) t1 += ta[j];
  float r = rsqrt(t1 / float(H) + as_type<float>(p[1]));
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) x2[e] = x1[e] + dn[q] * r * bf(wn[e]); }
}

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0>
kernel void qmmp_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64, parts = p[3], part = tg.y % parts, ty = tg.y / parts;
  uint kper = ((k / 64 + parts - 1) / parts) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + part * p[0] * p[1], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, ty * T0);
  auto a0 = A.slice(0, ty * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, ty * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmmp8")]] kernel void qmmp_n<8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmmp16")]] kernel void qmmp_n<16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmmp32")]] kernel void qmmp_n<32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// The parts of qmmp added: out[g] = the sum over p[1] parts of
// parts[part * p[0] + g], in order.
kernel void kpsum(device const float *parts [[buffer(0)]], device float *out [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  float acc = 0;
  for (uint q = 0; q < p[1]; q++) acc += parts[q * p[0] + g];
  out[g] = acc;
}

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrd_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]) {
  threadgroup float tp[8 * T0];
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 8 - 1) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T0, dextents<int32_t, 2>(32, T1));
  constexpr auto desc = matmul2d_descriptor(T1, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto a0 = A.slice(0, ty * T1);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  auto ct2 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct2.get_capacity(); ++i) { if (ct2.is_valid_element(i)) ct2[i] = 0; }
  uint q4 = 4 * uint(wB.get_multidimensional_index(uint16_t(0))[0]);
  uint rw[8];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < 8; ++e) rw[e] = row0 + uint(wB.get_multidimensional_index(e)[1]);
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[8], bi[8];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 8; e++) { uint grp = rw[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    #pragma clang loop unroll(full)
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint e = 0; e < 8; e++) {
        const device uint *wr = w + rw[e] * (k / 8) + (kk + h) / 8;
        wB[e] = float((wr[0] >> q4) & 15u) * sc[e] + bi[e];
        wB[8 + e] = float((wr[1] >> q4) & 15u) * sc[e] + bi[e];
        wB[16 + e] = float((wr[2] >> q4) & 15u) * sc[e] + bi[e];
        wB[24 + e] = float((wr[3] >> q4) & 15u) * sc[e] + bi[e];
      }
      auto mA = A.slice(kk + h, ty * T1);
      if (h == 0) op.run(mA, wB, ct); else op.run(mA, wB, ct2);
    }
  }
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] += ct2[i]; }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T0; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * T0 + o];
    uint pos = ty * T1 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrd16")]] kernel void qmrd_n<512, 16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrd8")]] kernel void qmrd_n<256, 8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrb_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]) {
  threadgroup float tp[8 * T0];
  threadgroup bfloat ta[8 * T1 * 32];
  threadgroup bfloat *tA = ta + part * T1 * 32;
  uint n = p[0], k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 7) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> AT(tA, dextents<int32_t, 2>(32, T1));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T0, dextents<int32_t, 2>(32, T1));
  constexpr auto desc = matmul2d_descriptor(T1, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto mA = AT.slice(0, 0);
  auto wB = op.template get_right_input_cooperative_tensor<bfloat, bfloat, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  constexpr uint WC = 32;
  uint wc[WC], wrow[WC];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < WC; ++e) { auto ix = wB.get_multidimensional_index(e); wc[e] = uint(ix[0]); wrow[e] = row0 + uint(ix[1]); }
  uint sp = ln * T1 / 32, sc0 = (ln * T1) % 32, gp = ty * T1 + sp;
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[WC], bi[WC];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < WC; e++) { uint grp = wrow[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint i = 0; i < T1; i++) tA[sp * 32 + sc0 + i] = gp < n ? bfloat(a[gp * k + kk + h + sc0 + i]) : bfloat(0);
      #pragma clang loop unroll(full)
      for (uint e = 0; e < WC; e++) {
        uint col = kk + h + wc[e];
        uint wd = w[wrow[e] * (k / 8) + col / 8];
        wB[e] = bfloat(float((wd >> (4 * (col % 8))) & 15u) * sc[e] + bi[e]);
      }
      simdgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, wB, ct);
      simdgroup_barrier(mem_flags::mem_threadgroup);
    }
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T0; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * T0 + o];
    uint pos = ty * T1 + o / 32;
    if (pos < n) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrb16")]] kernel void qmrb_n<512, 16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);
template [[host_name("qmrb8")]] kernel void qmrb_n<256, 8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrh_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]) {
  threadgroup float tp[8 * T0];
  threadgroup half ta[8 * T1 * 32];
  threadgroup half *tA = ta + part * T1 * 32;
  uint n = p[0], k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 7) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> AT(tA, dextents<int32_t, 2>(32, T1));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T0, dextents<int32_t, 2>(32, T1));
  constexpr auto desc = matmul2d_descriptor(T1, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto mA = AT.slice(0, 0);
  auto wB = op.template get_right_input_cooperative_tensor<half, half, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  constexpr uint WC = 32;
  uint wc[WC], wrow[WC];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < WC; ++e) { auto ix = wB.get_multidimensional_index(e); wc[e] = uint(ix[0]); wrow[e] = row0 + uint(ix[1]); }
  uint sp = ln * T1 / 32, sc0 = (ln * T1) % 32, gp = ty * T1 + sp;
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[WC], bi[WC];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < WC; e++) { uint grp = wrow[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint i = 0; i < T1; i++) tA[sp * 32 + sc0 + i] = gp < n ? half(a[gp * k + kk + h + sc0 + i]) : half(0);
      #pragma clang loop unroll(full)
      for (uint e = 0; e < WC; e++) {
        uint col = kk + h + wc[e];
        uint wd = w[wrow[e] * (k / 8) + col / 8];
        wB[e] = half(float((wd >> (4 * (col % 8))) & 15u) * sc[e] + bi[e]);
      }
      simdgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, wB, ct);
      simdgroup_barrier(mem_flags::mem_threadgroup);
    }
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T0; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * T0 + o];
    uint pos = ty * T1 + o / 32;
    if (pos < n) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrh16")]] kernel void qmrh_n<512, 16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);
template [[host_name("qmrh8")]] kernel void qmrh_n<256, 8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrti_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]) {
  threadgroup float tp[8 * T0];
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 8 - 1) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T0, dextents<int32_t, 2>(32, T1));
  constexpr auto desc = matmul2d_descriptor(T1, 32, 32, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto a0 = A.slice(0, ty * T1);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  constexpr uint WC = 32;
  uint wc[WC], wrow[WC];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < WC; ++e) { auto ix = wB.get_multidimensional_index(e); wc[e] = uint(ix[0]); wrow[e] = row0 + uint(ix[1]); }
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[WC], bi[WC];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < WC; e++) { uint grp = wrow[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint e = 0; e < WC; e++) {
        uint col = kk + h + wc[e];
        uint wd = w[wrow[e] * (k / 8) + col / 8];
        wB[e] = float((wd >> (4 * (col % 8))) & 15u) * sc[e] + bi[e];
      }
      auto mA = A.slice(kk + h, ty * T1);
      op.run(mA, wB, ct);
    }
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T0; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * T0 + o];
    uint pos = ty * T1 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrti16")]] kernel void qmrti_n<512, 16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrti32")]] kernel void qmrti_n<1024, 32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrti8")]] kernel void qmrti_n<256, 8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1, int T2, int T3>
kernel void qmrt_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]) {
  threadgroup float tp[T0 * T1];
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + T0 - 1) / T0) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T1, dextents<int32_t, 2>(32, T2));
  constexpr auto desc = matmul2d_descriptor(T2, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto a0 = A.slice(0, ty * T2);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint q4 = 4 * uint(wB.get_multidimensional_index(uint16_t(0))[0]);
  uint rw[8];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < 8; ++e) rw[e] = row0 + uint(wB.get_multidimensional_index(e)[1]);
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[8], bi[8];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 8; e++) { uint grp = rw[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint e = 0; e < 8; e++) {
        const device uint *wr = w + rw[e] * (k / 8) + (kk + h) / 8;
        wB[e] = float((wr[0] >> q4) & 15u) * sc[e] + bi[e];
        wB[8 + e] = float((wr[1] >> q4) & 15u) * sc[e] + bi[e];
        wB[16 + e] = float((wr[2] >> q4) & 15u) * sc[e] + bi[e];
        wB[24 + e] = float((wr[3] >> q4) & 15u) * sc[e] + bi[e];
      }
      auto mA = A.slice(kk + h, ty * T2);
      op.run(mA, wB, ct);
    }
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T1; o += T3) {
    float acc = 0;
    for (uint q = 0; q < T0; q++) acc += tp[q * T1 + o];
    uint pos = ty * T2 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrt16")]] kernel void qmrt_n<8, 512, 16, 256>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrt8")]] kernel void qmrt_n<8, 256, 8, 256>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrw16")]] kernel void qmrt_n<16, 512, 16, 512>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrw8")]] kernel void qmrt_n<16, 256, 8, 512>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
kernel void qmrp16(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]) {
  threadgroup float tp[8 * 512];
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 7) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * 512, dextents<int32_t, 2>(32, 16));
  constexpr auto desc = matmul2d_descriptor(16, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto aL = op.template get_left_input_cooperative_tensor<float, float, float>();
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<decltype(aL), decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint q = uint(wB.get_multidimensional_index(uint16_t(0))[0]), wq = q >> 1, sh = 16 * (q & 1);
  uint rw[8];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < 8; ++e) rw[e] = row0 + uint(wB.get_multidimensional_index(e)[1]);
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[8], bi[8];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 8; e++) { uint grp = rw[e] * (k / 64) + kk / 64; sc[e] = bf(s[grp]); bi[e] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint e = 0; e < 8; e++) {
        float4 f = nib4(w[rw[e] * (k / 8) + (kk + h) / 8 + wq] >> sh) * sc[e] + bi[e];
        wB[e] = f.x; wB[8 + e] = f.y; wB[16 + e] = f.z; wB[24 + e] = f.w;
      }
      #pragma clang loop unroll(full)
      for (uint16_t i = 0; i < aL.get_capacity(); ++i) {
        if (aL.is_valid_element(i)) {
          auto id = aL.get_multidimensional_index(i);
          uint u = uint(id[0]), pos = ty * 16 + uint(id[1]);
          aL[i] = pos < p[0] ? a[pos * k + kk + h + 4 * (u % 8) + u / 8] : 0.0f;
        }
      }
      op.run(aL, wB, ct);
    }
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < 512; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * 512 + o];
    uint pos = ty * 16 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrs_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]) {
  threadgroup float tb[8 * 1024];
  threadgroup float *tw = tb + part * 1024;
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 7) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> W(tw, dextents<int32_t, 2>(32, 32));
  constexpr auto desc = matmul2d_descriptor(T0, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mW = W.slice(0, 0);
  auto a0 = A.slice(0, ty * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(mW)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint wj = ln % 4, r0 = ln / 4;
  for (uint kk = k0; kk < k1; kk += 64) {
    float sc[4], bi[4];
    #pragma clang loop unroll(full)
    for (uint r = 0; r < 4; r++) { uint grp = (row0 + r0 + 8 * r) * (k / 64) + kk / 64; sc[r] = bf(s[grp]); bi[r] = bf(b[grp]); }
    for (uint h = 0; h < 64; h += 32) {
      #pragma clang loop unroll(full)
      for (uint r = 0; r < 4; r++) {
        uint row = r0 + 8 * r;
        uint v = w[(row0 + row) * (k / 8) + (kk + h) / 8 + wj];
        threadgroup float4 *o = (threadgroup float4 *)(tw + row * 32 + wj * 8);
        o[0] = float4(float(v & 15u), float((v >> 4) & 15u), float((v >> 8) & 15u), float((v >> 12) & 15u)) * sc[r] + bi[r];
        o[1] = float4(float((v >> 16) & 15u), float((v >> 20) & 15u), float((v >> 24) & 15u), float(v >> 28)) * sc[r] + bi[r];
      }
      simdgroup_barrier(mem_flags::mem_threadgroup);
      auto mA = A.slice(kk + h, ty * T0);
      op.run(mA, mW, ct);
      simdgroup_barrier(mem_flags::mem_threadgroup);
    }
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tb + part * T1, dextents<int32_t, 2>(32, T0));
  auto mT = T.slice(0, 0);
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T1; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tb[q * T1 + o];
    uint pos = ty * T0 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrs16")]] kernel void qmrs_n<16, 512>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);
template [[host_name("qmrs8")]] kernel void qmrs_n<8, 256>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]], uint ln [[thread_index_in_simdgroup]]);

// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
template <int T0, int T1>
kernel void qmrq_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]) {
  threadgroup float tp[8 * T0];
  uint k = p[2], row0 = tg.x * 32, ty = tg.y;
  uint kper = ((k / 64 + 7) / 8) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> T(tp + part * T0, dextents<int32_t, 2>(32, T1));
  constexpr auto desc = matmul2d_descriptor(T1, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mT = T.slice(0, 0);
  auto a0 = A.slice(0, ty * T1);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint q4 = 4 * uint(wB.get_multidimensional_index(uint16_t(0))[0]);
  uint rw[8];
  #pragma clang loop unroll(full)
  for (uint16_t e = 0; e < 8; ++e) rw[e] = row0 + uint(wB.get_multidimensional_index(e)[1]);
  uint nw[32]; float nsc[8], nbi[8];
  if (k0 < k1) {
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 8; e++) {
      uint grp = rw[e] * (k / 64) + k0 / 64; nsc[e] = bf(s[grp]); nbi[e] = bf(b[grp]);
      const device uint *wr = w + rw[e] * (k / 8) + k0 / 8;
      nw[e] = wr[0]; nw[8 + e] = wr[1]; nw[16 + e] = wr[2]; nw[24 + e] = wr[3];
    }
  }
  for (uint kk = k0; kk < k1; kk += 32) {
    uint cw[32]; float sc[8], bi[8];
    #pragma clang loop unroll(full)
    for (uint i = 0; i < 32; i++) cw[i] = nw[i];
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 8; e++) { sc[e] = nsc[e]; bi[e] = nbi[e]; }
    uint kn = kk + 32;
    if (kn < k1) {
      #pragma clang loop unroll(full)
      for (uint e = 0; e < 8; e++) {
        if (kn % 64 == 0) { uint grp = rw[e] * (k / 64) + kn / 64; nsc[e] = bf(s[grp]); nbi[e] = bf(b[grp]); }
        const device uint *wr = w + rw[e] * (k / 8) + kn / 8;
        nw[e] = wr[0]; nw[8 + e] = wr[1]; nw[16 + e] = wr[2]; nw[24 + e] = wr[3];
      }
    }
    #pragma clang loop unroll(full)
    for (uint i = 0; i < 32; i++) wB[i] = float((cw[i] >> q4) & 15u) * sc[i % 8] + bi[i % 8];
    auto mA = A.slice(kk, ty * T1);
    op.run(mA, wB, ct);
  }
  ct.store(mT);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint o = lid; o < T0; o += 256) {
    float acc = 0;
    for (uint q = 0; q < 8; q++) acc += tp[q * T0 + o];
    uint pos = ty * T1 + o / 32;
    if (pos < p[0]) c[pos * p[1] + row0 + o % 32] = acc;
  }
}
template [[host_name("qmrq16")]] kernel void qmrq_n<512, 16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmrq8")]] kernel void qmrq_n<256, 8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint part [[simdgroup_index_in_threadgroup]]);
// qmr16's input with its columns permuted a block of 32 at a time: tile
// column q + 8 m (q < 8, m < 4) is the input's column 4 q + m. p: width
kernel void xperm(device const float *x [[buffer(0)]], device float *out [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint c = g % p[0], u = c % 32;
  out[g] = x[g - u + 4 * (u % 8) + u / 8];
}
// A probe (metalgen qlayout): which elements of matmul2d's right input
// and of its destination each thread of a SIMD group holds, for a tile
// of p[0] positions by 32 rows by 32 columns: out[lane * 128 + i] =
// index 0 | index 1 << 8 | valid << 16 | capacity << 24, the input in
// the first 64 slots a lane and the destination in the next 64.
kernel void qmrlay(device uint *out [[buffer(0)]], constant uint *p [[buffer(30)]],
                   uint lane [[thread_index_in_simdgroup]]) {
  constexpr auto desc = matmul2d_descriptor(16, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A((device float *)out, dextents<int32_t, 2>(32, 16));
  auto a0 = A.slice(0, 0);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  for (uint16_t i = 0; i < 64; ++i) {
    uint v = 0xffffffffu;
    if (i < wB.get_capacity()) { auto id = wB.get_multidimensional_index(i); v = uint(id[0]) | uint(id[1]) << 8 | (wB.is_valid_element(i) ? 1u : 0u) << 16 | uint(wB.get_capacity()) << 24; }
    out[lane * 128 + i] = v;
    uint u2 = 0xffffffffu;
    if (i < ct.get_capacity()) { auto id = ct.get_multidimensional_index(i); u2 = uint(id[0]) | uint(id[1]) << 8 | (ct.is_valid_element(i) ? 1u : 0u) << 16 | uint(ct.get_capacity()) << 24; }
    out[lane * 128 + 64 + i] = u2;
  }
}
// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
kernel void qmr16(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lane [[thread_index_in_simdgroup]]) {
  uint k = p[2], row0 = tg.x * 32, parts = p[3], part = tg.y % parts, ty = tg.y / parts;
  uint kper = ((k / 64 + parts - 1) / parts) * 64, k0 = part * kper, k1 = min(k, k0 + kper);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + part * p[0] * p[1], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(16, 32, 32, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto mC = C.slice(row0, ty * 16);
  auto a0 = A.slice(0, ty * 16);
  auto wB = op.template get_right_input_cooperative_tensor<float, float, float>();
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, decltype(wB), float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 32) {
    if (p[4] & 4) {
      #pragma clang loop unroll(full)
      for (uint16_t i = 0; i < wB.get_capacity(); ++i) {
        if (wB.is_valid_element(i)) {
          auto id = wB.get_multidimensional_index(i);
          uint row = row0 + uint(id[1]), col = kk + uint(id[0]);
          uint v = w[row * (k / 8) + col / 8];
          uint grp = row * (k / 64) + col / 64;
          wB[i] = float((v >> (4 * (col % 8))) & 15u) * bf(s[grp]) + bf(b[grp]);
        }
      }
    } else {
      auto id0 = wB.get_multidimensional_index(uint16_t(0));
      uint q = uint(id0[0]), t = uint(id0[1]) / 2;
      #pragma clang loop unroll(full)
      for (uint e = 0; e < 8; e++) {
        uint row = row0 + 2 * t + (e & 1) + 8 * (e >> 1);
        uint v = w[row * (k / 8) + kk / 8 + (q >> 1)];
        uint grp = row * (k / 64) + kk / 64;
        float4 f = nib4(v >> (16 * (q & 1))) * bf(s[grp]) + bf(b[grp]);
        wB[e] = f.x; wB[8 + e] = f.y; wB[16 + e] = f.z; wB[24 + e] = f.w;
      }
    }
    auto mA = A.slice(kk, ty * 16);
    op.run(mA, wB, ct);
  }
  ct.store(mC);
}

// mlp8 with r rows a SIMD group in place of 8 (fewer loads a lane, more
// groups).
template <int T0>
kernel void mlpn_n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], per = rows / T0, tt = t.y / per, gy = t.y % per, g0 = gy * T0, lane = t.x;
  const device float *x = xs + tt * k;
  const device float *raw = raws + tt * k;
  float eps = as_type<float>(p[2]);
  float r1 = rsqrt(simd_sum(sq(raw, k, lane)) / float(k) + eps);
  float s2 = 0;
  for (uint i = lane * 4; i < k; i += 128) { float4 v = res4(x, raw, na, r1, i); s2 += dot(v, v); }
  float r2 = rsqrt(simd_sum(s2) / float(k) + eps);
  if (gy < k / 32) { uint g = gy * 32 + lane; x1[tt * k + g] = res(x, raw, na, r1, g); }
  float ra[T0] = {0};
  float rb[T0] = {0};
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xv[4];
    float sum = 0;
    for (uint j = 0; j < 4; j++) {
      float4 v = res4(x, raw, na, r1, base + 4 * j) * bf4(nf + base + 4 * j) * r2;
      sum += sum4(v);
      xv[j] = v * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
    }
    for (uint r = 0; r < T0; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      float da = 0;
      for (uint q = 0; q < 4; q++) da += dot4(xv[q], float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      ra[r] += bf(sa[gi]) * da + bf(ba[gi]) * sum;
      const device ushort *qb = (const device ushort *)(wb + (g0 + r) * (k / 8) + base / 8);
      float db = 0;
      for (uint q = 0; q < 4; q++) db += dot4(xv[q], float4(uint4(qb[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000)));
      rb[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < T0; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rb[r]);
    if (lane == 0) out[tt * rows + g0 + r] = gelu(va) * vb;
  }
}
template [[host_name("mlp4n")]] kernel void mlpn_n<4>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlp2n")]] kernel void mlpn_n<2>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlp1n")]] kernel void mlpn_n<1>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);

// `fast`: the products' arithmetic in 16-bit floats (half4), sums and
// everything else in float32. Off, all of it is float32.
// MLX's qmv_wide for 4 bits (mlx/backend/metal/kernels/quantized.h, MIT
// license, Copyright 2023-2024 Apple Inc.) written out for a float
// input: out[m][row] = W[row] . x[m] for M vectors, exact in float32.
// A lane takes every `lanes`-th group of 64 weights of a row, unpacks 8
// at a time and uses them for `vecs` vectors; a SIMD group makes
// 32 / lanes rows, a threadgroup two SIMD groups. p: M, rows, k
template <int T0>
kernel void wq_n_(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]) {
  const int M = p[0], out_size = p[1], in_size = p[2];
  const int k_lane = simd_lid % 16, sg_row = simd_lid / 16, rps = 32 / 16;
  const int out_row = tid.y * (rps * 2) + rps * simd_gid + sg_row;
  const int vec0 = tid.x * T0;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *wrow = (const device uchar *)w + row * in_w;
  const device ushort *srow = scales + row * in_g;
  const device ushort *brow = biases + row * in_g;
  const device float *xv[T0];
  for (int v = 0; v < T0; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[T0];
  for (int v = 0; v < T0; v++) result[v] = 0;
  for (int g = k_lane; g < in_g; g += 16) {
    float scale = bf(srow[g]), bias = bf(brow[g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *wc = wrow + k0 / 2;
      float wd[8];
      for (int i = 0; i < 4; i++) {
        wd[2 * i] = scale * float(wc[i] & 0x0f) + bias;
        wd[2 * i + 1] = scale * float(wc[i] >> 4) + bias;
      }
      for (int v = 0; v < T0; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0;
        for (int i = 0; i < 8; i++) acc += xc[i] * wd[i];
        result[v] += acc;
      }
    }
  }
  for (int v = 0; v < T0; v++) {
    result[v] += simd_shuffle_down(result[v], 8);
    result[v] += simd_shuffle_down(result[v], 4);
    result[v] += simd_shuffle_down(result[v], 2);
    result[v] += simd_shuffle_down(result[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < T0; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v];
    }
  }
}
template [[host_name("wq3")]] kernel void wq_n_<8>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq4")]] kernel void wq_n_<16>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq7")]] kernel void wq_n_<4>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
// `fast`: the products' arithmetic in 16-bit floats (half4), sums and
// everything else in float32. Off, all of it is float32.
// MLX's qmv_wide for 4 bits (mlx/backend/metal/kernels/quantized.h, MIT
// license, Copyright 2023-2024 Apple Inc.) written out for a float
// input: out[m][row] = W[row] . x[m] for M vectors, exact in float32.
// A lane takes every `lanes`-th group of 64 weights of a row, unpacks 8
// at a time and uses them for `vecs` vectors; a SIMD group makes
// 32 / lanes rows, a threadgroup two SIMD groups. p: M, rows, k
kernel void wq8(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]) {
  const int M = p[0], out_size = p[1], in_size = p[2];
  const int k_lane = simd_lid % 32, sg_row = simd_lid / 32, rps = 32 / 32;
  const int out_row = tid.y * (rps * 2) + rps * simd_gid + sg_row;
  const int vec0 = tid.x * 16;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *wrow = (const device uchar *)w + row * in_w;
  const device ushort *srow = scales + row * in_g;
  const device ushort *brow = biases + row * in_g;
  const device float *xv[16];
  for (int v = 0; v < 16; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[16];
  for (int v = 0; v < 16; v++) result[v] = 0;
  for (int g = k_lane; g < in_g; g += 32) {
    float scale = bf(srow[g]), bias = bf(brow[g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *wc = wrow + k0 / 2;
      float wd[8];
      for (int i = 0; i < 4; i++) {
        wd[2 * i] = scale * float(wc[i] & 0x0f) + bias;
        wd[2 * i + 1] = scale * float(wc[i] >> 4) + bias;
      }
      for (int v = 0; v < 16; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0;
        for (int i = 0; i < 8; i++) acc += xc[i] * wd[i];
        result[v] += acc;
      }
    }
  }
  for (int v = 0; v < 16; v++) {
    result[v] += simd_shuffle_down(result[v], 16);
    result[v] += simd_shuffle_down(result[v], 8);
    result[v] += simd_shuffle_down(result[v], 4);
    result[v] += simd_shuffle_down(result[v], 2);
    result[v] += simd_shuffle_down(result[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < 16; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v];
    }
  }
}

// `fast`: the products' arithmetic in 16-bit floats (half4), sums and
// everything else in float32. Off, all of it is float32.
// MLX's qmv_wide for 4 bits (mlx/backend/metal/kernels/quantized.h, MIT
// license, Copyright 2023-2024 Apple Inc.) written out for a float
// input: out[m][row] = W[row] . x[m] for M vectors, exact in float32.
// A lane takes every `lanes`-th group of 64 weights of a row, unpacks 8
// at a time and uses them for `vecs` vectors; a SIMD group makes
// 32 / lanes rows, a threadgroup two SIMD groups. p: M, rows, k
template <int T0>
kernel void wq_n__(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]) {
  const int M = p[0], out_size = p[1], in_size = p[2];
  const int k_lane = simd_lid % 4, sg_row = simd_lid / 4, rps = 32 / 4;
  const int out_row = tid.y * (rps * 2) + rps * simd_gid + sg_row;
  const int vec0 = tid.x * T0;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *wrow = (const device uchar *)w + row * in_w;
  const device ushort *srow = scales + row * in_g;
  const device ushort *brow = biases + row * in_g;
  const device float *xv[T0];
  for (int v = 0; v < T0; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[T0];
  for (int v = 0; v < T0; v++) result[v] = 0;
  for (int g = k_lane; g < in_g; g += 4) {
    float scale = bf(srow[g]), bias = bf(brow[g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *wc = wrow + k0 / 2;
      float wd[8];
      for (int i = 0; i < 4; i++) {
        wd[2 * i] = scale * float(wc[i] & 0x0f) + bias;
        wd[2 * i + 1] = scale * float(wc[i] >> 4) + bias;
      }
      for (int v = 0; v < T0; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0;
        for (int i = 0; i < 8; i++) acc += xc[i] * wd[i];
        result[v] += acc;
      }
    }
  }
  for (int v = 0; v < T0; v++) {
    result[v] += simd_shuffle_down(result[v], 2);
    result[v] += simd_shuffle_down(result[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < T0; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v];
    }
  }
}
template [[host_name("wq6")]] kernel void wq_n__<8>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq10")]] kernel void wq_n__<4>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq11")]] kernel void wq_n__<2>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
// `fast`: the products' arithmetic in 16-bit floats (half4), sums and
// everything else in float32. Off, all of it is float32.
// MLX's qmv_wide for 4 bits (mlx/backend/metal/kernels/quantized.h, MIT
// license, Copyright 2023-2024 Apple Inc.) written out for a float
// input: out[m][row] = W[row] . x[m] for M vectors, exact in float32.
// A lane takes every `lanes`-th group of 64 weights of a row, unpacks 8
// at a time and uses them for `vecs` vectors; a SIMD group makes
// 32 / lanes rows, a threadgroup two SIMD groups. p: M, rows, k
template <int T0>
kernel void wq_n(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]) {
  const int M = p[0], out_size = p[1], in_size = p[2];
  const int k_lane = simd_lid % 8, sg_row = simd_lid / 8, rps = 32 / 8;
  const int out_row = tid.y * (rps * 2) + rps * simd_gid + sg_row;
  const int vec0 = tid.x * T0;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *wrow = (const device uchar *)w + row * in_w;
  const device ushort *srow = scales + row * in_g;
  const device ushort *brow = biases + row * in_g;
  const device float *xv[T0];
  for (int v = 0; v < T0; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[T0];
  for (int v = 0; v < T0; v++) result[v] = 0;
  for (int g = k_lane; g < in_g; g += 8) {
    float scale = bf(srow[g]), bias = bf(brow[g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *wc = wrow + k0 / 2;
      float wd[8];
      for (int i = 0; i < 4; i++) {
        wd[2 * i] = scale * float(wc[i] & 0x0f) + bias;
        wd[2 * i + 1] = scale * float(wc[i] >> 4) + bias;
      }
      for (int v = 0; v < T0; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0;
        for (int i = 0; i < 8; i++) acc += xc[i] * wd[i];
        result[v] += acc;
      }
    }
  }
  for (int v = 0; v < T0; v++) {
    result[v] += simd_shuffle_down(result[v], 4);
    result[v] += simd_shuffle_down(result[v], 2);
    result[v] += simd_shuffle_down(result[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < T0; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v];
    }
  }
}
template [[host_name("wq1")]] kernel void wq_n<4>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq2")]] kernel void wq_n<8>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq5")]] kernel void wq_n<16>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq9")]] kernel void wq_n<2>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("wq12")]] kernel void wq_n<6>(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]);
// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
kernel void qmmp(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
#if XO_FAST
  threadgroup ushort wt[64 * 64];
#else
  threadgroup float wt[64 * 64];
#endif
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
#if XO_FAST
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
#else
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
#endif
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(XO_PM, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
#else
  constexpr auto desc = matmul2d_descriptor(XO_PM, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
#endif
  matmul2d<desc, execution_simdgroups<XO_PS>> op;
  auto mC = C.slice(row0, tg.y * XO_PM);
  auto a0 = A.slice(0, tg.y * XO_PM);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < (16 / XO_PS); q++) {
      uint wi = lid * (16 / XO_PS) + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
#if XO_FAST
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
#else
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
#endif
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * XO_PM);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// MLX's way (quantized_nax.h): no unpacked matrix in memory. A
// threadgroup of four SIMD groups owns a tile of 32 positions by 64
// rows; each group of 64 values of k its threads unpack the tile's
// 64 by 64 weights into threadgroup memory (4 words a thread) and
// matmul2d adds that slice's product into c. p: positions, rows, k
// (a as bfloat too, in the fast mode, was tried: no gain, 63 ms
// either way for the 424 token prompt, so a stays float32)
template <int T0>
kernel void qmm_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
#if XO_FAST
  threadgroup ushort wt[64 * 64];
#else
  threadgroup float wt[64 * 64];
#endif
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
#if XO_FAST
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
#else
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
#endif
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
#else
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
#endif
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * T0);
  auto a0 = A.slice(0, tg.y * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
#if XO_FAST
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
#else
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
#endif
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmm")]] kernel void qmm_n<32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm8")]] kernel void qmm_n<8>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm16")]] kernel void qmm_n<16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// qmm_src2 with the element types of a and c (float or bfloat: half
// the bytes read and written, a probe)
kernel void qmm64(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
#if XO_FAST
  threadgroup ushort wt[64 * 64];
#else
  threadgroup float wt[64 * 64];
#endif
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
#if XO_FAST
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
#else
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
#endif
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
#if XO_FAST
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
#else
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<8>> op;
#endif
  auto mC = C.slice(row0, tg.y * 64);
  auto a0 = A.slice(0, tg.y * 64);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
#if XO_FAST
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
#else
    for (uint q = 0; q < 2; q++) {
      uint wi = lid * 2 + q, r = wi / 8, wc = wi % 8;
#endif
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
#if XO_FAST
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
#else
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
#endif
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 64);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
