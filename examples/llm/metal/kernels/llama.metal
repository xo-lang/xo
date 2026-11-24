// SmolLM2 (llama) kernels, embedded by llama.xo (decision 0766).
// Six kernel runs a layer, for any number of positions at once (a
// prompt goes through in chunks of CHUNK positions, generation one at
// a time). A GPU thread is slow alone, so no thread runs a long loop:
// each row of a matrix belongs to one SIMD group (32 threads, grid x),
// whose lanes each take every 32nd element and add their parts with
// simd_sum; lane 0 stores the row's result. Grid y counts rows within a
// position, then positions. The small shared parts (the norm's sum of
// squares) are redone a group. Buffers at indexes 0 up, parameters at
// index 30.
// XO_FAST (defined by the loader, 0 or 1): the prompt path's matrix
// products in matmul2d's relaxed precision (MLX's mode); 0, every
// product is exact float32.
// xo:metal -DXO_FAST=0
// xo:metal -DXO_FAST=1
#ifndef XO_FAST
#define XO_FAST 0
#endif
#include <metal_stdlib>
#include <metal_tensor>
#include <MetalPerformancePrimitives/MetalPerformancePrimitives.h>
using namespace metal;
using namespace mpp::tensor_ops;
static inline float bf(ushort v) { return as_type<float>(uint(v) << 16); }
// four values at a time (a lane takes every 32nd group of four: a
// lane's loop length was the cost of a run, xo-ai notes step 19)
static inline float4 ld4(const device float *p) { return float4(*(const device packed_float4 *)p); }
static inline float4 bf4(const device ushort *p) { return as_type<float4>(uint4(ushort4(*(const device packed_ushort4 *)p)) << 16); }
// The prompt's kernels (several positions a batch): the matrix
// products go to MetalPerformancePrimitives' matmul2d, exact, the
// weights read as bfloat, so norms, rotary positions and residuals
// are runs of their own (16 a layer). h[t] = norm(x[t]) * w. p:
// hidden, eps
kernel void prms(device const float *x [[buffer(0)]], device float *r [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  float s = 0;
  for (uint i = t.x * 4; i < H; i += 128) { float4 v = ld4(x + t.y * H + i); s += dot(v, v); }
  s = simd_sum(s);
  if (t.x == 0) r[t.y] = rsqrt(s / float(H) + as_type<float>(p[1]));
}
kernel void pscale(device const float *x [[buffer(0)]], device const float *r [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *h [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  h[g] = x[g] * r[g / p[0]] * bf(w[g % p[0]]);
}
// the scores of a chunk as one product, softmax over each row in
// place: row (t, h) keeps the columns (s, g) of its own key group
// with s at or before its position, the rest become 0, so that
// probabilities times all values is the attention. p: keys held,
// heads, kv heads, scale, first position
kernel void psoftmax(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint cols = p[0] * p[2], g = (t.y % p[1]) / (p[1] / p[2]), pos = p[4] + t.y / p[1];
  device float *row = sc + t.y * cols;
  float scale = as_type<float>(p[3]);
  float m = -INFINITY;
  for (uint c = t.x; c < cols; c += 32)
    if (c % p[2] == g && c / p[2] <= pos) m = max(m, row[c] * scale);
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < cols; c += 32)
    if (c % p[2] == g && c / p[2] <= pos) sum += exp(row[c] * scale - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < cols; c += 32)
    row[c] = (c % p[2] == g && c / p[2] <= pos) ? exp(row[c] * scale - m) / sum : 0.0f;
}
// A matmul2d kernel: c[t][g] (c from element p[3]) = a[t] times a
// matrix of K values, its rows the output's columns when ROWS (W as
// stored, a transposed right operand), else its columns (a plain
// product). p: a's rows, the output's width, the inner width, where c
// starts, a's start, w's start. A threadgroup of four SIMD groups a 32
// by 64 tile.
template <typename K, bool ROWS>
kernel void mm(device float *a [[buffer(0)]], device K *w [[buffer(1)]],
               device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
               uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device K, dextents<int32_t, 2>, tensor_inline> B(w + p[5], ROWS ? dextents<int32_t, 2>(p[2], p[1]) : dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, ROWS, XO_FAST);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = ROWS ? B.slice(0, tg.x * 64) : B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
template [[host_name("pmm")]] kernel void mm<bfloat, true>(device float *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
    device float *c [[buffer(2)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("pmmt")]] kernel void mm<float, true>(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
    device float *c [[buffer(2)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("pmmn")]] kernel void mm<float, false>(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
    device float *c [[buffer(2)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]]);
// rotary positions in place: p[1] vectors of p[2] values a position
// from v[p[0]], first position p[3], base p[4]
kernel void prope(device float *v [[buffer(0)]], constant uint *p [[buffer(30)]],
                  uint g [[thread_position_in_grid]]) {
  uint hf = p[2] / 2, per = p[1] * hf, tt = g / per, e = g % per, i = e % hf;
  uint at = p[0] + tt * p[1] * p[2] + (e / hf) * p[2] + i;
  float ang = float(p[3] + tt) * exp(-float(i) * log(as_type<float>(p[4])) / float(hf));
  float c = cos(ang), s = sin(ang);
  float a = v[at], b = v[at + hf];
  v[at] = a * c - b * s;
  v[at + hf] = a * s + b * c;
}
kernel void padd(device float *x [[buffer(0)]], device const float *y [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  x[g] += y[g];
}
kernel void pswiglu(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint g [[thread_position_in_grid]]) {
  out[g] = a[g] / (1.0f + exp(-a[g])) * b[g];
}
// this lane's part of sum(x^2)
static inline float sq(const device float *x, uint n, uint lane) {
  float s = 0;
  for (uint i = lane * 4; i < n; i += 128) { float4 v = ld4(x + i); s += dot(v, v); }
  return s;
}
// this lane's part of a BF16 row dot (x times the norm's weights)
static inline float ndot(const device ushort *r, const device float *x, const device ushort *nw, uint k, uint lane) {
  float s = 0;
  for (uint i = lane * 4; i < k; i += 128) s += dot(bf4(r + i), ld4(x + i) * bf4(nw + i));
  return s;
}
static inline float dotf(const device ushort *r, const device float *x, uint k, uint lane) {
  float s = 0;
  for (uint i = lane * 4; i < k; i += 128) s += dot(bf4(r + i), ld4(x + i));
  return s;
}
// x's position t = the table's row p[1 + t]; width p[0]
// embed for one position whose token is read from ring[p[1]] (the
// pick of the step before: steps handed over ahead), idput, which
// leaves a step's pick in ring[p[0]], and amax, the pick made on
// the GPU 32 values to 1 a round (the lowest index among equals,
// as the loop over the logits it replaces)
kernel void embedr(device const ushort *e [[buffer(0)]], device float *x [[buffer(1)]],
                   device const uint *ring [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  x[g] = bf(e[ring[p[1]] * p[0] + g % p[0]]);
}
kernel void idput(device const uint *src [[buffer(0)]], device uint *ring [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  ring[p[0]] = src[0];
}
kernel void amax(device const float *v [[buffer(0)]], device const uint *ix [[buffer(1)]],
                 device float *ov [[buffer(2)]], device uint *oi [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint at = t.y * 32 + t.x;
  bool in = at < p[0];
  float x = in ? v[at] : -INFINITY;
  uint i = in ? (p[1] ? at : ix[at]) : 0xffffffffu;
  float m = simd_max(x);
  uint w = simd_min((in && x == m) ? i : 0xffffffffu);
  if (t.x == 0) { ov[t.y] = m; oi[t.y] = w; }
}
kernel void embed(device const ushort *e [[buffer(0)]], device float *x [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  x[g] = bf(e[p[1 + g / p[0]] * p[0] + g % p[0]]);
}
// norm, the q, k and v projections, rotary positions on q and k,
// k and v written at the cache's row p[4] + t. p: hidden, heads, kv
// heads, head width, first position, eps, rotary base. A row within
// a position is an element of q, then of k, then of v.
kernel void qkv(device const ushort *wq [[buffer(0)]], device const ushort *wk [[buffer(1)]],
                device const ushort *wv [[buffer(2)]], device const ushort *nw [[buffer(3)]],
                device const float *xs [[buffer(4)]], device float *q [[buffer(5)]],
                device float *keys [[buffer(6)]], device float *values [[buffer(7)]],
                constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], hd = p[3], kvw = p[2] * hd, hf = hd / 2, lane = t.x;
  uint tt = t.y / (H + 2 * kvw), g = t.y % (H + 2 * kvw), pos = p[4] + tt;
  const device float *x = xs + tt * H;
  float r = rsqrt(simd_sum(sq(x, H, lane)) / float(H) + as_type<float>(p[5]));
  if (g >= H + kvw) {
    uint e = g - H - kvw;
    float v = simd_sum(ndot(wv + e * H, x, nw, H, lane)) * r;
    if (lane == 0) values[pos * kvw + e] = v;
    return;
  }
  bool isq = g < H;
  uint e = isq ? g : g - H;
  uint j = e % hd, i = j % hf, lo = e - j + i;
  float pa, pb;
  if (isq) {
    pa = ndot(wq + lo * H, x, nw, H, lane);
    pb = ndot(wq + (lo + hf) * H, x, nw, H, lane);
  } else {
    pa = ndot(wk + lo * H, x, nw, H, lane);
    pb = ndot(wk + (lo + hf) * H, x, nw, H, lane);
  }
  float a = simd_sum(pa) * r, b = simd_sum(pb) * r;
  if (lane != 0) return;
  float ang = float(pos) * exp(-float(i) * log(as_type<float>(p[6])) / float(hf));
  float c = cos(ang), s = sin(ang);
  float v = j < hf ? a * c - b * s : a * s + b * c;
  if (isq) q[tt * H + e] = v; else keys[pos * kvw + e] = v;
}
// sc[(t * heads + h) * S + s] = scale * q[t]_h . K[s][h's group],
// for the keys s a query at position p[5] + t may see. p: S (the
// keys held), heads, kv heads, head width, scale, first position
kernel void scores(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                   device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint s = t.y % p[0], hq = t.y / p[0], h = hq % p[1], tq = hq / p[1];
  if (s > p[5] + tq) return;
  const device float *qh = q + tq * p[1] * p[3] + h * p[3];
  const device float *kr = k + s * p[2] * p[3] + (h / (p[1] / p[2])) * p[3];
  float d = 0;
  for (uint i = t.x * 4; i < p[3]; i += 128) d += dot(ld4(qh + i), ld4(kr + i));
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d * as_type<float>(p[4]);
}
// out[t][h * hd + d] = sum over s of softmax(sc[t][h])[s] * V[s][group][d],
// the lanes sharing the positions s
kernel void attend(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint H = p[1] * p[3], tq = t.y / H, e = t.y % H, h = e / p[3], d = e % p[3];
  uint n = p[5] + tq + 1;
  const device float *row = sc + (tq * p[1] + h) * p[0];
  float m = -INFINITY;
  for (uint i = t.x; i < n; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0, acc = 0;
  uint col = (h / (p[1] / p[2])) * p[3] + d, step = p[2] * p[3];
  for (uint i = t.x; i < n; i += 32) {
    float w = exp(row[i] - m);
    sum += w;
    acc += w * v[i * step + col];
  }
  sum = simd_sum(sum);
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc / sum;
}
// qkv, scores, attend and head for a batch whose positions belong
// to different conversations (llama_multi): position t's keys start
// at row p[8 + 2t] of a layer's buffers and it is that
// conversation's position p[9 + 2t]; the logits are a position each.
kernel void qkvb(device const ushort *wq [[buffer(0)]], device const ushort *wk [[buffer(1)]],
                 device const ushort *wv [[buffer(2)]], device const ushort *nw [[buffer(3)]],
                 device const float *xs [[buffer(4)]], device float *q [[buffer(5)]],
                 device float *keys [[buffer(6)]], device float *values [[buffer(7)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], hd = p[3], kvw = p[2] * hd, hf = hd / 2, lane = t.x;
  uint tt = t.y / (H + 2 * kvw), g = t.y % (H + 2 * kvw);
  uint pos = p[9 + 2 * tt], row = p[8 + 2 * tt] + pos;
  const device float *x = xs + tt * H;
  float r = rsqrt(simd_sum(sq(x, H, lane)) / float(H) + as_type<float>(p[5]));
  if (g >= H + kvw) {
    uint e = g - H - kvw;
    float v = simd_sum(ndot(wv + e * H, x, nw, H, lane)) * r;
    if (lane == 0) values[row * kvw + e] = v;
    return;
  }
  bool isq = g < H;
  uint e = isq ? g : g - H;
  uint j = e % hd, i = j % hf, lo = e - j + i;
  float pa, pb;
  if (isq) {
    pa = ndot(wq + lo * H, x, nw, H, lane);
    pb = ndot(wq + (lo + hf) * H, x, nw, H, lane);
  } else {
    pa = ndot(wk + lo * H, x, nw, H, lane);
    pb = ndot(wk + (lo + hf) * H, x, nw, H, lane);
  }
  float a = simd_sum(pa) * r, b = simd_sum(pb) * r;
  if (lane != 0) return;
  float ang = float(pos) * exp(-float(i) * log(as_type<float>(p[6])) / float(hf));
  float c = cos(ang), s = sin(ang);
  float v = j < hf ? a * c - b * s : a * s + b * c;
  if (isq) q[tt * H + e] = v; else keys[row * kvw + e] = v;
}
kernel void scoresb(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint s = t.y % p[0], hq = t.y / p[0], h = hq % p[1], tq = hq / p[1];
  if (s > p[9 + 2 * tq]) return;
  const device float *qh = q + tq * p[1] * p[3] + h * p[3];
  const device float *kr = k + (p[8 + 2 * tq] + s) * p[2] * p[3] + (h / (p[1] / p[2])) * p[3];
  float d = 0;
  for (uint i = t.x * 4; i < p[3]; i += 128) d += dot(ld4(qh + i), ld4(kr + i));
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d * as_type<float>(p[4]);
}
kernel void attendb(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint H = p[1] * p[3], tq = t.y / H, e = t.y % H, h = e / p[3], d = e % p[3];
  uint n = p[9 + 2 * tq] + 1, base = p[8 + 2 * tq];
  const device float *row = sc + (tq * p[1] + h) * p[0];
  float m = -INFINITY;
  for (uint i = t.x; i < n; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0, acc = 0;
  uint col = (h / (p[1] / p[2])) * p[3] + d, step = p[2] * p[3];
  for (uint i = t.x; i < n; i += 32) {
    float w = exp(row[i] - m);
    sum += w;
    acc += w * v[(base + i) * step + col];
  }
  sum = simd_sum(sum);
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc / sum;
}
kernel void headb(device const ushort *e [[buffer(0)]], device const ushort *nw [[buffer(1)]],
                  device const float *xs [[buffer(2)]], device float *logits [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  const device float *x = xs + (t.y / p[0]) * p[1];
  float r = rsqrt(simd_sum(sq(x, p[1], t.x)) / float(p[1]) + as_type<float>(p[2]));
  float s = simd_sum(ndot(e + (t.y % p[0]) * p[1], x, nw, p[1], t.x));
  if (t.x == 0) logits[t.y] = s * r;
}
// x[t][g] += row g of W (p[0] rows, p[1] wide) dot y[t]
kernel void lin_add(device const ushort *w [[buffer(0)]], device const float *y [[buffer(1)]],
                    device float *x [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint tt = t.y / p[0], g = t.y % p[0];
  float s = simd_sum(dotf(w + g * p[1], y + tt * p[1], p[1], t.x));
  if (t.x == 0) x[t.y] += s;
}
// norm, gate and up, ff = silu(gate) * up. p: rows, hidden, eps
kernel void mlp(device const ushort *wg [[buffer(0)]], device const ushort *wu [[buffer(1)]],
                device const ushort *nw [[buffer(2)]], device const float *xs [[buffer(3)]],
                device float *ff [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint2 t [[thread_position_in_grid]]) {
  uint tt = t.y / p[0], g = t.y % p[0];
  const device float *x = xs + tt * p[1];
  float r = rsqrt(simd_sum(sq(x, p[1], t.x)) / float(p[1]) + as_type<float>(p[2]));
  float a = simd_sum(ndot(wg + g * p[1], x, nw, p[1], t.x)) * r;
  float b = simd_sum(ndot(wu + g * p[1], x, nw, p[1], t.x)) * r;
  if (t.x == 0) ff[t.y] = a / (1.0f + exp(-a)) * b;
}
// the last norm and the logits of position p[3]. p: vocabulary,
// hidden, eps, position
kernel void head(device const ushort *e [[buffer(0)]], device const ushort *nw [[buffer(1)]],
                 device const float *xs [[buffer(2)]], device float *logits [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  const device float *x = xs + p[3] * p[1];
  float r = rsqrt(simd_sum(sq(x, p[1], t.x)) / float(p[1]) + as_type<float>(p[2]));
  float s = simd_sum(ndot(e + t.y * p[1], x, nw, p[1], t.x));
  if (t.x == 0) logits[t.y] = s * r;
}
