// Inkling 2 Mini (inkling2_loop) on the GPU (ink.xo, task #1001): the kernels of one token's step, float32
// throughout. The math is examples/llm/inkref's (task #1008), which follows mlx-vlm's models/inkling and
// llama.cpp's src/models/inkling2-loop.cpp: 24 layers of which 6..17 run three times (48 layer steps a token,
// each with its own attention cache and convolution states), 20 layers attend over a window of 1,024 positions
// and 4 over every position, relative position logits, a sink logit, a mix over depth before attention and
// before the experts, 128 experts a layer with 8 picked. The oQ4e build: dense matrices at 8 bits (MLX affine,
// groups of 64, bf16 scale and bias), the experts of layers 0..19 as 4 bit floating point codes with a one byte
// scale a block of 16 and a float a expert, the experts of layers 20..23 at 4 bits affine.
//
// Parts of this file are ports of kernels of mlx and mlx-lm (Apple Inc., MIT license; the notice follows and
// is repeated above ikattfa), each named where it stands: the experts' weight decode (ikxn_fp4, ikxn_e4m3:
// mlx 0.32.5, mlx/backend/metal/kernels/fp4.h and fp8.h), the one pass attention (ikattfa, ikattfak: mlx-lm
// 0.32.3, mlx_lm/models/inkling2/kernels.py) and its form on matmul2d (ikattfn, ikattfnk: mlx 0.32.5,
// kernels/steel/attn/nax.h and steel_attention_nax.h).
//
// MIT License
//
// Copyright (c) 2023 Apple Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
// documentation files (the "Software"), to deal in the Software without restriction, including without
// limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the
// Software, and to permit persons to whom the Software is furnished to do so, subject to the following
// conditions:
//
// The above copyright notice and this permission notice shall be included in all copies or substantial
// portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT
// LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO
// EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN
// AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE
// OR OTHER DEALINGS IN THE SOFTWARE.

static inline float ikbf(ushort h) { return as_type<float>(uint(h) << 16); }

// The 16 values of a 4 bit floating point code (E2M1: a sign and 0, .5, 1, 1.5, 2, 3, 4, 6).
// The positions of a batch that share a walk of the keys in ikattv.
#define IKVP 8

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

// The experts' weights as mlx decodes them (xw #506; ikxqfh and ikxqf64h): a 4 bit E2M1 code and an 8 bit
// E4M3 scale to half by bit moves, where ike4m3 calls exp2 and the codes went through a table (IKFP4T). The
// values are the same, so the products' bytes are; the experts' kernels took 1.825 s of the 16,468-token read
// with this decode against 1.947 s (bench/results/ink-fuse-2026-11-27.md). From mlx 0.32.5,
// mlx/backend/metal/kernels/fp4.h (fp4_e2m1's operator float16_t) and fp8.h (fp8_e4m3's), under mlx's MIT
// license, Copyright (c) 2023 Apple Inc., whose notice is printed in full in this file's header.
static inline half ikxn_fp4(uchar bits) {
  half converted = as_type<half>(ushort((bits & 7) << 9));
  converted *= 16384.0h;
  return bits & 8 ? -converted : converted;
}
static inline half ikxn_e4m3(uchar bits) {
  ushort v = bits & 127;
  ushort sign_bit = ushort(ushort((bits >> 7) & 1) << 15);
  ushort u = ushort((v << 7) | (((v + 1) >> 7) << 14) | sign_bit);
  half converted = as_type<half>(u);
  return converted * 256.0h;
}

// Every kernel below takes a batch of positions (task #1012): position b of the batch has its own row of each
// buffer, `stride` elements apart, and the grid's y (or the thread's index) says which position a thread works
// for. A batch of one is the token at a time form.

// A batch's embedding rows: 8 bit codes (byte i of a row is value i), code * scale + bias a group of 64;
// out[b * K + i] for token ids[b]. A thread a value. p: K
kernel void ikemb(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const uint *ids [[buffer(3)]],
                  device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint t [[thread_position_in_grid]]) {
  uint K = p[0], i = t % K, row = ids[t / K];
  ulong at = ulong(row) * (K / 4) + i / 4;
  float c = float((w[at] >> (8u * (i & 3u))) & 255u);
  ulong g = ulong(row) * (K / 64) + i / 64;
  out[t] = c * ikbf(s[g]) + ikbf(b[g]);
}

// matmul2d's reduced-precision flag in the experts' products (ikxqf, ikxqf64, ikxqa, ikxqa64: IKXRED) and in the
// dense product in tiles of 64 positions (ikmmx64: IKMRED; ikmmr is ikmmx with the flag). False, exact, in this
// source as it stands, which is what the kernels' unit tests compile. The engine's default since 2026-11-27 is
// the flag (the owner's decision, xw #501: the precision of mlx-lm's and llama.cpp's products): load_ink
// compiles these kernels with both words defined true ahead of the source (ink_red_src), and XO_INK_MM=1 or
// XO_INK_XMM=1 give the exact kernels back.
// The 16 bit type of the experts' and dense products' operands under XO_INK_XH (the gathered inputs, the
// unpacked rows): IEEE half in this source as it stands; XO_INK_XH16=bfloat compiles those kernels with
// IKH16 defined bfloat, the type of mlx-lm's stream and of its weight tiles (xw #506).
#ifndef IKH16
#define IKH16 half
#endif
// The 16 bit type of the key and value caches under XO_INK_KVH (the "k" kernels and ikattfak): IEEE half in
// this source as it stands (XO_INK_KVH=1); XO_INK_KVH=3 compiles them with IKKV defined bfloat, the type of
// mlx-lm's caches (xw #506, task #1045 step D).
#ifndef IKKV
#define IKKV half
#endif
#ifndef IKXRED
#define IKXRED false
#endif
#ifndef IKMRED
#define IKMRED false
#endif

// The kernels that reduce a whole vector (a norm, a product of two vectors) run as one threadgroup of IKW
// threads a vector: a thread takes the elements tid, tid + IKW, ...; a SIMD group's sum goes to threadgroup
// memory and after a barrier every thread adds the groups' sums. (One SIMD group of 32 threads walked 72
// elements a thread one after the other; a token ran several hundred such kernels and its time followed them.)
#define IKW 256u
#define IKG 8u

// out[ooff + b * ostride + i] = x[xoff + b * xstride + i] / rms(x) * (bf16 weight, when p[2] is set). A
// threadgroup of IKW a position. p: n, eps, weights, xoff, ooff, xstride, ostride
kernel void ikrms(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]],
                  uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                  uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[IKG];
  uint n = p[0], xo = p[3] + t.y * p[5], oo = p[4] + t.y * p[6];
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

// The most positions a batch holds (ink.xo's INK_B): the size of a thread's sums, one a position.
#define IKB 64u
// An expert's row of the users list: the count, then room for every position of the largest batch (ink.xo's
// INK_BX).
#define IKU 2049u

// out[ooff + b * ostride + r] = (row row0 + r of an 8 bit affine matrix) . x[xoff + b * xstride..] for the nb
// positions of a batch. A SIMD group a row: a lane takes the words lane, lane + 32, ... (4 codes a word), each
// word decoded once and used for every position, so the batch reads the matrix once.
// p: K, row0, xoff, ooff, rows, xstride, ostride, nb
kernel void iklin8(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64, r = t.y, nb = p[7];
  ulong row = ulong(p[1]) + r;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  float acc[IKB];
  for (uint bi = 0; bi < nb; bi++) acc[bi] = 0;
  // (16 weights a step, as iklin8m)
  for (uint bk = t.x; bk < words / 4u; bk += 32) {
    float c[16];
    for (uint q = 0; q < 4u; q++) {
      uint v = wr[bk * 4u + q];
      c[q * 4u] = float(v & 255u); c[q * 4u + 1u] = float((v >> 8) & 255u); c[q * 4u + 2u] = float((v >> 16) & 255u); c[q * 4u + 3u] = float(v >> 24);
    }
    float sc = ikbf(sr[bk / 4u]), bs = ikbf(br[bk / 4u]);
    for (uint bi = 0; bi < nb; bi++) {
      const device float *xr = x + p[2] + bi * p[5] + bk * 16u;
      float d = 0, sm = 0;
      for (uint n = 0; n < 16u; n++) { d += c[n] * xr[n]; sm += xr[n]; }
      acc[bi] += sc * d + bs * sm;
    }
  }
  for (uint bi = 0; bi < nb; bi++) {
    float a = simd_sum(acc[bi]);
    if (t.x == 0) out[p[3] + bi * p[6] + r] = a;
  }
}

// iklin8 for the whole matrix from row 0 with the input chosen by the row: rows under b1 take x[x0..], under b2
// x[x1..], under b3 x[x2..], the others x[x3..] (the attention's fused projection: q, k, v and the rest each from
// its own input), all within the position's row of x. out[b * ostride + row].
// p: K, b1, b2, b3, x0, x1, x2, x3, rows, xstride, ostride, nb
kernel void iklin8m(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64, r = t.y, nb = p[11];
  ulong row = r;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  uint xo = r < p[1] ? p[4] : (r < p[2] ? p[5] : (r < p[3] ? p[6] : p[7]));
  float acc[IKB];
  for (uint bi = 0; bi < nb; bi++) acc[bi] = 0;
  // (a thread takes 16 weights at a time, 4 words: with 4 a step the batch's positions, each a row of x of its
  // own, were changed between 4 times as often, and the dense rows were 6 times the experts' cost a product)
  for (uint bk = t.x; bk < words / 4u; bk += 32) {
    float c[16];
    for (uint q = 0; q < 4u; q++) {
      uint v = wr[bk * 4u + q];
      c[q * 4u] = float(v & 255u); c[q * 4u + 1u] = float((v >> 8) & 255u); c[q * 4u + 2u] = float((v >> 16) & 255u); c[q * 4u + 3u] = float(v >> 24);
    }
    float sc = ikbf(sr[bk / 4u]), bs = ikbf(br[bk / 4u]);
    for (uint bi = 0; bi < nb; bi++) {
      const device float *xr = x + bi * p[9] + xo + bk * 16u;
      float d = 0, sm = 0;
      for (uint n = 0; n < 16u; n++) { d += c[n] * xr[n]; sm += xr[n]; }
      acc[bi] += sc * d + bs * sm;
    }
  }
  for (uint bi = 0; bi < nb; bi++) {
    float a = simd_sum(acc[bi]);
    if (t.x == 0) out[bi * p[10] + r] = a;
  }
}

// The router's scores: out[b * E + e] = sigmoid(w[e] . x[xoff + b * xstride..]), float32 rows. A SIMD group a
// (position, expert). p: K, xoff, E, xstride
kernel void ikrouter(device const float *w [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bi = t.y / p[2], e = t.y % p[2];
  const device float *xr = x + p[1] + bi * p[3];
  float a = 0;
  for (uint i = t.x; i < K; i += 32) a += w[e * K + i] * xr[i];
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = 1.0f / (1.0f + exp(-a));
}

// out[t] = sigmoid(out[t]) in place: the router's scores from its logits when the logits are one matmul2d
// product (task #1045, XO_INK_FUSE bit 274877906944). A thread a value.
kernel void iksig(device float *out [[buffer(0)]], uint t [[thread_position_in_grid]]) {
  out[t] = 1.0f / (1.0f + exp(-out[t]));
}

// The picks of each position: the K experts with the largest score + bias (idx[b * 32..], in that order), their
// scores to sc[b * 32..]. A SIMD group a (position, expert). p: E, K
kernel void ikrank(device const float *score [[buffer(0)]], device const float *bias [[buffer(1)]],
                   device uint *idx [[buffer(2)]], device float *sc [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint E = p[0], bi = t.y / E, e = t.y % E;
  const device float *sr = score + bi * E;
  float mine = sr[e] + bias[e];
  uint above = 0;
  for (uint o = t.x; o < E; o += 32) {
    float v = sr[o] + bias[o];
    above += (o != e && (v > mine || (v == mine && o < e))) ? 1 : 0;
  }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[bi * 32 + above] = e; sc[bi * 32 + above] = sr[e]; }
}

// A short causal convolution of a batch of positions with its residual: out = (x + sum over lag 0..3 of
// k(c, lag) * x[t - lag]) / div (+ res). The inputs before a position are the batch's own earlier rows, and
// before the batch st's three (st[0] the oldest); st is moved on by ikconvst afterwards. Plain taps are
// w[c * 4 + 3 - lag] (bf16); by lag (p[1] set: the full attention layers) w[lag * C + c] plus the position's own
// taps dyn[doff + b * dstride + head * 4 + lag], and div is 3 instead of sqrt(5). A thread a (position, channel).
// p: C, by lag, residual, xoff, doff, channels a head, ooff, xstride, dstride, rstride, ostride
kernel void ikconv(device const float *x [[buffer(0)]], device const float *st [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device const float *dyn [[buffer(3)]],
                   device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint C = p[0], c = t % C, bi = t / C;
  bool lag = p[1] != 0;
  float cur = x[p[3] + bi * p[7] + c];
  float h2 = bi >= 1 ? x[p[3] + (bi - 1) * p[7] + c] : st[2 * C + c];
  float h1 = bi >= 2 ? x[p[3] + (bi - 2) * p[7] + c] : st[(1 + bi) * C + c];
  float h0 = bi >= 3 ? x[p[3] + (bi - 3) * p[7] + c] : st[bi * C + c];
  float k0, k1, k2, k3;
  if (lag) {
    uint d = p[4] + bi * p[8] + (c / p[5]) * 4;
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
  out[p[6] + bi * p[10] + c] = p[2] != 0 ? s + res[bi * p[9] + c] : s;
}

// ikconv for one position with ikconvst in it (task #1030, XO_INK_FUSE bit 8): the thread of channel c reads
// the three inputs before this one from st, writes the result as ikconv does, and then moves st on as ikconvst
// does for a batch of one (st's rows 1 and 2 to rows 0 and 1, this input to row 2). No other thread touches
// channel c's state, so the read and the write need no second dispatch. One position only: with more, the
// threads of later positions read st too. p as ikconv's.
kernel void ikconvs(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device const float *dyn [[buffer(3)]],
                    device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint C = p[0], c = t;
  bool lag = p[1] != 0;
  float cur = x[p[3] + c];
  float h2 = st[2 * C + c];
  float h1 = st[C + c];
  float h0 = st[c];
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

// One channel of ikconvs: the result from the three inputs before this one, then the state moved on.
static inline void ikconvs1(const device float *x, device float *st, const device ushort *w, device float *out,
                            uint C, bool lag, uint xo, uint dynoff, uint grp, uint ooff, uint c) {
  float cur = x[xo + c];
  float h2 = st[2 * C + c];
  float h1 = st[C + c];
  float h0 = st[c];
  float k0, k1, k2, k3;
  if (lag) {
    uint d = dynoff + (c / grp) * 4;
    k0 = ikbf(w[c]) + x[d];
    k1 = ikbf(w[C + c]) + x[d + 1];
    k2 = ikbf(w[2 * C + c]) + x[d + 2];
    k3 = ikbf(w[3 * C + c]) + x[d + 3];
  } else {
    k0 = ikbf(w[c * 4 + 3]);
    k1 = ikbf(w[c * 4 + 2]);
    k2 = ikbf(w[c * 4 + 1]);
    k3 = ikbf(w[c * 4]);
  }
  float s = cur + k0 * cur + k1 * h2 + k2 * h1 + k3 * h0;
  s = s * (lag ? (1.0f / 3.0f) : rsqrt(5.0f));
  out[ooff + c] = s;
  st[c] = h1;
  st[C + c] = h2;
  st[2 * C + c] = cur;
}

// The keys' and the values' convolutions of one position side by side (task #1032, XO_INK_FUSE bit 512 with
// 8): two ikconvs dispatches as one, threads 0 to C - 1 the first (x0, st0, w0, out0) and C to 2C - 1 the
// second. No residual; the dynamic taps of the lagged form are read from the input itself (x at dynoff), as
// the engine's two sites have them. The same values as ikconv then ikconvst.
// p: C, lag, xoff of the first, xoff of the second, dynoff, group, ooff
kernel void ikconvs2(device const float *x0 [[buffer(0)]], device const float *x1 [[buffer(1)]],
                     device float *st0 [[buffer(2)]], device float *st1 [[buffer(3)]],
                     device const ushort *w0 [[buffer(4)]], device const ushort *w1 [[buffer(5)]],
                     device float *out0 [[buffer(6)]], device float *out1 [[buffer(7)]],
                     constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint C = p[0], c = t % C;
  bool lag = p[1] != 0;
  if (t < C) ikconvs1(x0, st0, w0, out0, C, lag, p[2], p[4], p[5], p[6], c);
  else ikconvs1(x1, st1, w1, out1, C, lag, p[3], p[4], p[5], p[6], c);
}

// A convolution's state after a batch of B positions: the three inputs before the next position (the batch's
// last rows, and st's own where the batch is shorter than three). A thread a channel. p: C, xoff, xstride, B
kernel void ikconvst(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  uint C = p[0], B = p[3];
  float v[3];
  for (uint k = 0; k < 3; k++) {
    int rel = int(B) - 3 + int(k);
    v[k] = rel >= 0 ? x[p[1] + uint(rel) * p[2] + c] : st[uint(3 + rel) * C + c];
  }
  st[c] = v[0];
  st[C + c] = v[1];
  st[2 * C + c] = v[2];
}

// The first key position b of a batch attends to, and how many: every held position, or the last `window`.
static inline uint ikfirst(uint pos, uint sliding, uint window) {
  return (sliding != 0u && pos + 1u > window) ? pos + 1u - window : 0u;
}

// ikclip for q, r and k and ikvnorm for v in one grid, a batch of positions: of a position's groups, 0..heads-1
// clip q (its proj row, times q_scale and tau, to qc), the next heads clip r (proj[roff..], times r_scale and
// tau, to rc), the next kv heads clip k (kcv to the cache at the position's slot) and the last kv heads
// normalise v (vcv to the cache). tau is 1, or with p[10] set 1 + 0.1 ln(max(1, (pos + 1) / 8192)). A SIMD
// group a (position, head). p: head dim, d_rel, heads, kv heads, roff, pos0, ring, eps, q/k threshold,
// r threshold, tau by position, proj stride, kv width
kernel void ikqkv(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device float *kc [[buffer(7)]], device float *vc [[buffer(8)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(pos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32) qc[bi * NH * D + at + i] = pr[at + i] * ikbf(qs[at + i]) * k;
  } else if (y < 2 * NH) {
    uint at = (y - NH) * DR;
    float ss = 0;
    for (uint i = t.x; i < DR; i += 32) { float v = pr[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32) rc[bi * NH * DR + at + i] = pr[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (y < 2 * NH + KH) {
    uint at = (y - 2 * NH) * D;
    const device float *kr = kcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += kr[at + i] * kr[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32) kc[ko + at + i] = kr[at + i] * k;
  } else {
    uint at = (y - 2 * NH - KH) * D;
    const device float *vr = vcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += vr[at + i] * vr[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32) vc[ko + at + i] = vr[at + i] * r;
  }
}

// ikqkv for one position, with ikattqg1's copy in it (task #1030): a query head's clipped values go to qc and
// also to qm as ikattqg1 lays them out for the matmul attention (row g * 8 + i for head g * per + i of key head
// g; the last head of a key head zeroes the rows per to 7). One position only (bi is 0 for qm). p as ikqkv's,
// then per (heads a key head, at most 8).
kernel void ikqkvg(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device float *kc [[buffer(7)]], device float *vc [[buffer(8)]],
                  device float *qm [[buffer(9)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(pos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    uint per = p[13], g = y / per, hi = y % per;
    for (uint i = t.x; i < D; i += 32) {
      float v = pr[at + i] * ikbf(qs[at + i]) * k;
      qc[bi * NH * D + at + i] = v;
      qm[(ulong(g) * 8u + hi) * D + i] = v;
      if (hi == per - 1u) for (uint r = per; r < 8u; r++) qm[(ulong(g) * 8u + r) * D + i] = 0.0f;
    }
  } else if (y < 2 * NH) {
    uint at = (y - NH) * DR;
    float ss = 0;
    for (uint i = t.x; i < DR; i += 32) { float v = pr[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32) rc[bi * NH * DR + at + i] = pr[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (y < 2 * NH + KH) {
    uint at = (y - 2 * NH) * D;
    const device float *kr = kcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += kr[at + i] * kr[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32) kc[ko + at + i] = kr[at + i] * k;
  } else {
    uint at = (y - 2 * NH - KH) * D;
    const device float *vr = vcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += vr[at + i] * vr[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32) vc[ko + at + i] = vr[at + i] * r;
  }
}

// Attention's logits for a batch of query positions: sc[b * heads * S + h * S + jj] for the key first + jj of
// position pos0 + b: q[b][h] . k[key][h / per] / sqrt(D) plus, nearer than the extent, r[b][h] . rel[:, distance].
// The grid has the last position's count of keys a (position, head); a position with fewer leaves the rest.
// A SIMD group a (position, head, key). p: D, kv width, grid keys, pos0, S, d_rel, extent, heads a kv head,
// ring, sliding, window, heads, b0 (the dispatch's first position), the position whose scores are sc's first
// (the batch's attention runs in parts of the score buffer's positions)
kernel void ikattsc(device const float *q [[buffer(0)]], device const float *r [[buffer(1)]],
                    device const float *kc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device float *sc [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  // (a thread is a key: it reads the key's D numbers in order and writes its score; a row of the grid is 32
  // keys of a (position, head). A key spread over 32 threads, 4 products each and a sum across them, was a
  // third of a 15,000-token read's attention: task #1012.)
  uint D = p[0], GK = p[2], NH = p[11], S = p[4], C = (GK + 31u) / 32u;
  uint bi = p[12] + t.y / (NH * C), h = (t.y / C) % NH, jj = (t.y % C) * 32u + t.x;
  uint pos = p[3] + bi, first = ikfirst(pos, p[9], p[10]);
  if (jj >= GK || first + jj > pos) return;
  uint j = first + jj;
  const device float *kk = kc + ulong(j % p[8]) * p[1] + (h / p[7]) * D;
  const device float *qq = q + (bi * NH + h) * D;
  float a = 0;
  for (uint d = 0; d < D; d++) a += qq[d] * kk[d];
  a = a * rsqrt(float(D));
  uint dist = pos - j;
  if (dist < p[6]) {
    const device float *rr = r + (bi * NH + h) * p[5];
    for (uint d = 0; d < p[5]; d++) a += rr[d] * ikbf(rel[d * p[6] + dist]);
  }
  sc[(ulong(bi - p[13]) * NH + h) * S + jj] = a;
}

// A head's logits to probabilities in place, the sink's logit (the position's proj row at sinkoff + h) one more
// entry of the softmax (its value is zero, so it only takes probability away). A SIMD group a (position, head).
// p: S, sinkoff, pos0, sliding, window, proj stride, heads
kernel void ikattsm(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint NH = p[6], bi = t.y / NH, h = t.y % NH, pos = p[2] + bi;
  uint keys = pos - ikfirst(pos, p[3], p[4]) + 1u;
  device float *row = sc + (ulong(bi) * NH + h) * p[0];
  float sk = sink[bi * p[5] + p[1] + h];
  float top = sk;
  for (uint j = t.x; j < keys; j += 32) top = max(top, row[j]);
  top = simd_max(top);
  float sum = t.x == 0 ? exp(sk - top) : 0.0f;
  for (uint j = t.x; j < keys; j += 32) {
    float e = exp(row[j] - top);
    row[j] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  for (uint j = t.x; j < keys; j += 32) row[j] /= sum;
}

// The heads' outputs times the gate: out[b * heads * D + h * D + d] = sigmoid(gate) * sum over the keys of
// sc[b][h][jj] * v[first + jj][h / per][d]. A SIMD group a (position, head, d). p: D, kv width, pos0, S, heads a
// kv head, gateoff, ring, sliding, window, proj stride, heads, unused, the position of out the first is
kernel void ikattv(device const float *sc [[buffer(0)]], device const float *vc [[buffer(1)]],
                   device const float *gate [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], QW = NH * D, bi = t.y / QW, hd = t.y % QW, h = hd / D, d = hd % D;
  uint pos = p[2] + bi, first = ikfirst(pos, p[7], p[8]), keys = pos - first + 1u;
  uint col = (h / p[4]) * D + d;
  const device float *row = sc + (ulong(bi) * NH + h) * p[3];
  float a = 0;
  for (uint jj = t.x; jj < keys; jj += 32) a += row[jj] * vc[ulong((first + jj) % p[6]) * p[1] + col];
  a = simd_sum(a);
  if (t.x == 0) out[p[12] * QW + t.y] = a / (1.0f + exp(-gate[bi * p[9] + p[5] + hd]));
}

// ikattv for a batch of 8 positions or more (task #1012). A row of the grid is a head, 32 of its D outputs and
// IKVP positions of the batch: a thread is one output, and the row walks the keys in order, so a key's values
// are read once for those positions, side by side, and not once an output across the whole cache (at 15,000
// keys ikattv's walk by output was the read's largest part). An output's sum is over its keys in order, where
// ikattv sums 32 strides and then across them: the two differ in the last bits. Not for a batch of one: there
// its few rows leave the GPU idle (a 5,113-token read a token at a time took 503 s for 109). p[11]: the batch;
// p[12]: the position of out its first is.
kernel void ikattvg(device const float *sc [[buffer(0)]], device const float *vc [[buffer(1)]],
                    device const float *gate [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], nb = p[11], DB = D / 32u;
  uint b0 = (t.y / (NH * DB)) * IKVP, h = (t.y / DB) % NH, d = (t.y % DB) * 32u + t.x;
  uint np = min(uint(IKVP), nb - b0);
  const device float *vb = vc + (h / p[4]) * D + d;
  float a[IKVP];
  uint fi[IKVP];
  for (uint i = 0; i < IKVP; i++) { fi[i] = ikfirst(p[2] + b0 + min(i, np - 1u), p[7], p[8]); a[i] = 0; }
  uint p0 = p[2] + b0, last = p0 + np - 1u;
  // (the keys every one of the positions has, lo..p0, need no test: the walk's long middle; the first of a
  // sliding window's keys and the batch's own positions are the two short ends. Keys in order throughout.)
  uint lo = min(fi[np - 1u], p0 + 1u);
  const device float *srow = sc + (ulong(b0) * NH + h) * p[3];
  ulong st = ulong(NH) * p[3];
  for (uint j = fi[0]; j < lo; j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = 0; i < np; i++) if (j >= fi[i]) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  if (np == IKVP) {
    for (uint j = lo; j <= p0; j++) {
      float v = vb[ulong(j % p[6]) * p[1]];
      for (uint i = 0; i < IKVP; i++) a[i] += srow[i * st + (j - fi[i])] * v;
    }
  } else {
    for (uint j = lo; j <= p0; j++) {
      float v = vb[ulong(j % p[6]) * p[1]];
      for (uint i = 0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
    }
  }
  for (uint j = max(lo, p0 + 1u); j <= last; j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = j - p0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  uint hd = h * D + d;
  for (uint i = 0; i < np; i++) out[(p[12] + b0 + i) * NH * D + hd] = a[i] / (1.0f + exp(-gate[(b0 + i) * p[9] + p[5] + hd]));
}

// Attention of a batch by matmul2d (task #1020, stage 6), exact precision. A part of the batch is sn <= 64
// positions from position p0; J0 is the first key of its first position and KT the keys J0 .. p0 + sn - 1. The
// part's score buffer: row h * 64 + b (a head's 64 positions are two tiles of 32 on one kv head), S2 columns a
// row (max_pos + 64), column j - J0: every position of the part shares the column of a key, so the products
// are tiles of rows by keys, and the entries outside a position's own keys are set to 0 after the softmax.

// qm[(h * 64 + b) * D + d] = qc[((sb0 + b) * NH + h) * D + d], 0 past the part. A thread a value.
// p: D, heads, sb0, sn
kernel void ikattqg(device const float *qc [[buffer(0)]], device float *qm [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint D = p[0], row = t / D, d = t % D, h = row / 64u, b = row % 64u;
  qm[t] = b < p[3] ? qc[(ulong(p[2] + b) * p[1] + h) * D + d] : 0.0f;
}

// sc[row][j - J0] = q[row] . k[j][h / per]: a threadgroup a tile of 32 rows by 64 keys; for each 64 of the D
// values its 128 threads copy the tile's keys from the cache (slot j % ring, the kv head's block of a kvw-wide
// row) and add their products into the cooperative tensor. Keys past the part's last count as zero.
// p: D, kv width, S2, J0, ring, heads a kv head, KT, heads
kernel void ikattqm(device float *q [[buffer(0)]], device const float *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[7] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device float *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// The scores of a part's keys nearer than the extent: sc[row][c] = sc[row][c] / sqrt(D) + r . rel[:, distance],
// the product's scale and the relative term in ikattsc's order. A thread a (row, distance): in the softmax's
// SIMD group, a lane a 32nd of a row's keys, these 16 terms a key were most of the group's time (10 ms a token
// in generation). p: S2, p0, sliding, window, heads, sn, J0, D, d_rel, extent, sb0
kernel void ikattrl2(device float *sc [[buffer(0)]], device const float *r [[buffer(1)]],
                     device const ushort *rel [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint E = p[9], rowi = t / E, e = t % E, h = rowi / 64u, b = rowi % 64u;
  if (b >= p[5]) return;
  uint pos = p[1] + b, first = ikfirst(pos, p[2], p[3]);
  if (e > pos - first) return;
  device float *row = sc + ulong(rowi) * p[0];
  const device float *rr = r + (ulong(p[10] + b) * p[4] + h) * p[8];
  uint c = pos - p[6] - e;
  float a = row[c] * rsqrt(float(p[7]));
  for (uint d = 0; d < p[8]; d++) a += rr[d] * ikbf(rel[d * E + e]);
  row[c] = a;
}

// A row's products to probabilities in place: each of the position's keys gets its product / sqrt(D) plus,
// nearer than the extent, r . rel[:, distance]; the softmax with the sink's logit as one more entry (ikattsm);
// every other column up to KT64 is set to 0, so the values' product can take whole chunks. A SIMD group a row.
// p: S2, sinkoff (the part's first position's), p0, sliding, window, proj stride, heads, sn, J0, KT64, D, d_rel,
// extent, sb0
kernel void ikattsm2(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint h = t.y / 64u, b = t.y % 64u;
  if (b >= p[7]) return;
  uint pos = p[2] + b, first = ikfirst(pos, p[3], p[4]), lo = first - p[8], hi = pos - p[8];
  device float *row = sc + ulong(t.y) * p[0];
  float sk = sink[b * p[5] + p[1] + h];
  float sd = rsqrt(float(p[10]));
  float top = sk;
  for (uint c = lo + t.x; c <= hi; c += 32) {
    // (the keys nearer than the extent were scaled, with their relative term added, by ikattrl2)
    float a = (hi - c) < p[12] ? row[c] : row[c] * sd;
    row[c] = a;
    top = max(top, a);
  }
  top = simd_max(top);
  float sum = t.x == 0 ? exp(sk - top) : 0.0f;
  for (uint c = lo + t.x; c <= hi; c += 32) {
    float e = exp(row[c] - top);
    row[c] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  for (uint c = lo + t.x; c <= hi; c += 32) row[c] /= sum;
  for (uint c = t.x; c < lo; c += 32) row[c] = 0;
  for (uint c = hi + 1 + ((t.x + 32u - ((hi + 1) % 32u)) % 32u); c < p[9]; c += 32) row[c] = 0;
}

// vm[row][d] = sum over the keys of sc[row][j - J0] * v[j][h / per][d]: a threadgroup a tile of 32 rows by 16
// of the D outputs; for each 64 keys its threads copy the keys' 16 values and add the products. (16 outputs a
// tile, task #1020: with 64 a part ran 96 threadgroups, each walking every key, and the GPU was under-occupied,
// 2.5 times the product's floor where the scores' 816 threadgroups are at 1.3; with 16 it runs 384, copies the
// same values in all and adds the same products a value in the same order, so the bits are the same; 8 outputs
// a tile gave the gain back.)
// p: D, kv width, S2, J0, ring, heads a kv head, KT, KT64, heads
kernel void ikattvm(device float *sc [[buffer(0)]], device const float *vc [[buffer(1)]],
                    device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 16];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[8] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(16, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(32, 16, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 16, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < p[7]; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 2; w8++) {
      uint wi = lid * 2 + w8, r = wi / 4, wc = wi % 4, jj = kk + r;
      threadgroup float *o = wt + r * 16 + wc * 4;
      if (jj < p[6]) {
        const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 16 + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// ikattqm with the key cache as the product's second operand where a tile's 64 keys lie whole in the cache
// (task #1043, XO_INK_FUSE bit 67108864; ikattqm1d's way for a batch): no copy through threadgroup memory and no
// barriers for those tiles; a tile that wraps the ring or holds the tail is copied as before. p as ikattqm's.
kernel void ikattqmd(device float *q [[buffer(0)]], device float *kc [[buffer(1)]],
                     device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[7] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> KD(kc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint j0 = tg.x * 64, r0 = (p[3] + j0) % p[4];
  bool whole = j0 + 64u <= p[6] && r0 + 64u <= p[4];
  for (uint kk = 0; kk < D; kk += 64) {
    auto mA = A.slice(kk, tg.y * 32);
    if (whole) {
      auto mB = KD.slice(g * D + kk, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = j0 + r;
        threadgroup float *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device float *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// ikattvm with the value cache as the product's second operand for the steps whose 64 keys lie whole in the
// cache (task #1043, XO_INK_FUSE bit 67108864); a step that wraps the ring or holds the tail is copied as
// before. p as ikattvm's.
kernel void ikattvmd(device float *sc [[buffer(0)]], device float *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 16];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[8] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(16, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(32, 16, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 16, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < p[7]; kk += 64) {
    auto mA = A.slice(kk, tg.y * 32);
    uint r0 = (p[3] + kk) % p[4];
    if (kk + 64u <= p[6] && r0 + 64u <= p[4]) {
      auto mB = VD.slice(g * D + tg.x * 16, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 2; w8++) {
        uint wi = lid * 2 + w8, r = wi / 4, wc = wi % 4, jj = kk + r;
        threadgroup float *o = wt + r * 16 + wc * 4;
        if (jj < p[6]) {
          const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 16 + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// The read's products in tiles of 64 rows (task #1043; the same bits, in the default): each is the kernel
// named before the 64 with 64 rows in the descriptor and in the slices, nothing else. ikmmx64 (XO_INK_FUSE bit
// 536870912): n a multiple of 64. ikattvmd64 (2147483648): a threadgroup a head's 64 positions. (The scores'
// ikattqmd64 gave nothing on the model and was removed.)
kernel void ikmmx64(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, static_cast<int>(dynamic_extent), false, true, IKMRED);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 64);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 64);
  op.run(mA, mB, mC);
}

kernel void ikattvmd64(device float *sc [[buffer(0)]], device float *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 16];
  uint D = p[0], h = tg.y, g = h / p[5], rows = p[8] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(16, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(64, 16, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 16, tg.y * 64);
  auto a0 = A.slice(0, tg.y * 64);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < p[7]; kk += 64) {
    auto mA = A.slice(kk, tg.y * 64);
    uint r0 = (p[3] + kk) % p[4];
    if (kk + 64u <= p[6] && r0 + 64u <= p[4]) {
      auto mB = VD.slice(g * D + tg.x * 16, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 2; w8++) {
        uint wi = lid * 2 + w8, r = wi / 4, wc = wi % 4, jj = kk + r;
        threadgroup float *o = wt + r * 16 + wc * 4;
        if (jj < p[6]) {
          const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 16 + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// out[(sb0 + b) * heads * D + h * D + d] = vm[(h * 64 + b) * D + d] * sigmoid(gate). A thread a value.
// p: D, heads, sb0, proj stride, gateoff
kernel void ikattgo(device const float *vm [[buffer(0)]], device const float *gate [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint D = p[0], QW = p[1] * D, b = t / QW, hd = t % QW, h = hd / D, d = hd % D;
  float a = vm[(ulong(h) * 64u + b) * D + d];
  out[ulong(p[2] + b) * QW + hd] = a / (1.0f + exp(-gate[ulong(p[2] + b) * p[3] + p[4] + hd]));
}

// A batch part's values by ranges of keys (task #1045, XO_INK_FUSE bit 8589934592; ANOTHER ORDER of a value's
// sum, so a switch, off): ikattvmd64's text for a tile of 64 rows by 64 outputs over the keys of one range
// (p[9] keys, a multiple of 64): threadgroup row = range * heads + head, the sums into vm's block of the range
// (heads * 64 rows of D). A part of a long prompt gets ranges * heads * D / 64 threadgroups where ikattvmd64 has
// heads * D / 16 whatever the keys. p as ikattvm's, then the keys a range.
kernel void ikattvrb(device float *sc [[buffer(0)]], device float *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], h = tg.y % p[8], cr = tg.y / p[8], g = h / p[5], rows = p[8] * 64u;
  uint k0 = cr * p[9], k1 = min(k0 + p[9], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(cr) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, h * 64);
  auto a0 = A.slice(0, h * 64);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    auto mA = A.slice(kk, h * 64);
    uint r0 = (p[3] + kk) % p[4];
    if (kk + 64u <= p[6] && r0 + 64u <= p[4]) {
      auto mB = VD.slice(g * D + tg.x * 64, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
        threadgroup float *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// out[(sb0 + b) * heads * D + h * D + d] = (the sum over the ranges, in order, of vm[range][(h * 64 + b) * D + d])
// * sigmoid(gate): ikattgo for ikattvrb's blocks. A thread a value. p: D, heads, sb0, proj stride, gateoff, ranges
kernel void ikattgor(device const float *vm [[buffer(0)]], device const float *gate [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint D = p[0], QW = p[1] * D, b = t / QW, hd = t % QW, h = hd / D, d = hd % D;
  ulong blk = ulong(p[1]) * 64u * D;
  float a = 0;
  for (uint c = 0; c < p[5]; c++) a += vm[c * blk + (ulong(h) * 64u + b) * D + d];
  out[ulong(p[2] + b) * QW + hd] = a / (1.0f + exp(-gate[ulong(p[2] + b) * p[3] + p[4] + hd]));
}

// A batch's attention in one pass, mlx-lm's method for this model (task #1045, xw #504 to #506; XO_INK_FUSE bit
// 34359738368): a port of the relative_attention kernel of mlx-lm 0.32.3 (mlx_lm/models/inkling2/kernels.py,
// Copyright 2026 Apple Inc., MIT license, below) to Xo's buffers: the same tiling, fragments, online softmax
// and order of sums; the differences are the float32 inputs (rounded to half where mlx-lm's bfloat16 ones
// are), the cache's ring, the relative terms' table in half (ikattrb) where mlx-lm's is bfloat16, and the
// gate's sigmoid at the store.
//
// MIT License
//
// Copyright (c) 2023 Apple Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated
// documentation files (the "Software"), to deal in the Software without restriction, including without
// limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the
// Software, and to permit persons to whom the Software is furnished to do so, subject to the following
// conditions:
//
// The above copyright notice and this permission notice shall be included in all copies or substantial
// portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT
// LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO
// EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN
// AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE
// OR OTHER DEALINGS IN THE SOFTWARE.
//
// No score matrix: a threadgroup is 32 positions of one
// head (4 SIMD groups of 8 rows) and walks the keys IKFBK at a time. For a block: the keys' and values' D
// numbers go to threadgroup memory as half; the scores are simdgroup_matrix products of the rows' queries
// (half, held in registers) with the keys, summed in float32; a key the row may see gets its score times
// log2(e) / sqrt(D) plus, nearer than the extent, its relative term (ikattrb's table) times log2(e); the softmax is online in
// base 2: the row's maximum and sum start from the sink's logit (sum 1), a block raises the maximum, scales
// the sum and the row's accumulators by 2^(old - new) and adds its probabilities (half) times the values.
// out = accumulators / sum, times sigmoid(gate) (ikattgo's last step). A lane holds row fm and columns fn,
// fn + 1 of each 8 x 8 fragment (the layout mlx-lm's kernel relies on). D is 128.
// p: kv width, heads, heads a kv head, sb0, positions, p0 (the first position), sliding, window, ring, (unused),
// extent, proj stride, sinkoff, gateoff
// The relative terms a (position, head) for ikattfa, mlx-lm's position_bias: bt[((sb0 + b) * heads + h) * E + e] =
// r . rel[:, e] as half (mlx-lm holds the table in bfloat16). A thread a (row, distance). p: heads, d_rel,
// extent, sb0
kernel void ikattrb(device const float *r [[buffer(0)]], device const ushort *rel [[buffer(1)]],
                    device half *bt [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint E = p[2], rowi = t / E, e = t % E;
  const device float *rr = r + (ulong(p[3]) * p[0] + rowi) * p[1];
  float a = 0;
  for (uint d = 0; d < p[1]; d++) a += rr[d] * ikbf(rel[d * E + e]);
  bt[(ulong(p[3]) * p[0] + rowi) * E + e] = half(a);
}

// ikattrb as one product by matmul2d (task #1045, XO_INK_FUSE bit 137438953472), as mlx-lm computes its
// position_bias (a Linear): bt [rows, E] (half) = r [rows, d_rel] (float32) times rel [d_rel, E] (bfloat16 as
// stored), tiles of 64 rows by 64 distances, where ikattrb runs a thread a (row, distance). Another order of
// a term's 16 products. p: heads, d_rel, extent, sb0, rows (positions x heads)
kernel void ikattrbm(device float *r [[buffer(0)]], device bfloat *rel [[buffer(1)]],
                     device half *bt [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]]) {
  uint E = p[2], rows = p[4];
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(r + ulong(p[3]) * p[0] * p[1], dextents<int32_t, 2>(p[1], rows));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(rel, dextents<int32_t, 2>(E, p[1]));
  // (d_rel is 16: the descriptor's inner extent; matmul2d has no half destination, so the sums stay in the op's
  // registers and each is stored as half at its own (distance, row))
  constexpr auto desc = matmul2d_descriptor(64, 64, 16, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 64);
  auto mB = B.slice(tg.x * 64, 0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, metal::remove_addrspace_t<decltype(mB)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  op.run(mA, mB, ct);
  device half *base = bt + ulong(p[3]) * p[0] * E;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (ct.is_valid_element(i)) {
      auto ids = ct.get_multidimensional_index(i);
      uint e = tg.x * 64 + uint(ids[0]), row = tg.y * 64 + uint(ids[1]);
      if (row < rows) base[ulong(row) * E + e] = half(ct[i]);
    }
  }
}

// (The body below is mlx-lm's text with only its inputs substituted: the sizes, the queries, the sinks, the bias
// table, the caches' addressing and the store. A first port that spelled the same method anew ran 1.8 times
// slower through the same shim, 19.4 ms against 10.6 ms a dispatch of 1,024 rows over 16,384 keys, for a
// reason not found; with the inputs substituted their text stays at 10.9 ms. D, BQ and TG are its names.)
#define D 128
#define BQ 32
#define TG 128
#define KT float
kernel void ikattfa(device const float *qc [[buffer(0)]], device const KT *kc [[buffer(1)]],
                    device const KT *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                    device const float *proj [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]],
                    uint3 threadgroup_position_in_grid [[threadgroup_position_in_grid]],
                    uint3 thread_position_in_threadgroup [[thread_position_in_threadgroup]],
                    uint simdgroup_index_in_threadgroup [[simdgroup_index_in_threadgroup]],
                    uint thread_index_in_simdgroup [[thread_index_in_simdgroup]]) {
    constexpr float LOG2E = 1.4426950408889634f;
    constexpr int BK = 16;
    constexpr int LDK = BK + 8;
    constexpr int LDV = D + 8;
    const int L = int(p[4]);
    const int S = int(p[5]) + int(p[4]);
    const int HQ = int(p[1]);
    const int R = int(p[10]);
    const int WINDOW = p[6] != 0u ? int(p[7]) : 0;
    const uint tid = thread_position_in_threadgroup.x;
    const uint sg = simdgroup_index_in_threadgroup;
    const uint lane = thread_index_in_simdgroup;
    const int head = threadgroup_position_in_grid.y;
    const int kv_head = head / int(p[2]);
    const int q0 = threadgroup_position_in_grid.x * BQ;
    const int start = 0;
    const float qscale = rsqrt(float(D)) * LOG2E;

    // The lane holds row fm and columns fn, fn + 1 of each 8x8 fragment.
    const short fm = ((lane / 4) & 4) + (lane / 2) % 4;
    const short fn = ((lane / 4) & 2) * 2 + (lane % 2) * 2;
    const int row = q0 + int(sg) * 8 + fm;
    const bool row_ok = row < L;
    const int diag = S - L + row;

    // q and k are clipped and v has unit RMS, so half holds them.
    threadgroup half Ks[D * LDK];
    threadgroup half Vs[BK * LDV];

    simdgroup_half8x8 q_frag[D / 8];
    for (int db = 0; db < D / 8; ++db) {
        half2 qv = half2(0.0h);
        if (row_ok) {
            const device float* qp = qc + (size_t(int(p[3]) + row) * HQ + head) * D + db * 8 + fn;
            qv = half2(half(qp[0]), half(qp[1]));
        }
        q_frag[db].thread_elements()[0] = qv.x;
        q_frag[db].thread_elements()[1] = qv.y;
    }
    simdgroup_float8x8 acc[D / 8];
    for (int db = 0; db < D / 8; ++db) {
        acc[db] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
    }
    float row_max = row_ok ? float(proj[size_t(p[3] + row) * p[11] + p[12] + head]) * LOG2E : 0.0f;
    float row_sum = 1.0f;
    const int bias_row = int(p[3]) + (row_ok ? row : 0);
    const device half* bias = bt + (size_t(bias_row) * HQ + head) * R;

    const int first_diag = S - L + q0;
    const int last_diag = S - L + min(q0 + BQ, L) - 1;
    int first_key = WINDOW > 0 ? max(0, first_diag - WINDOW + 1) : 0;
    first_key = max(first_key, start);
    const uint ring = p[8];
    const size_t kvw = p[0];

    for (int k0 = first_key / BK * BK; k0 <= last_diag; k0 += BK) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        for (int c = tid; c < BK * D / 8; c += TG) {
            const int r = c / (D / 8);
            const int col = (c % (D / 8)) * 8;
            const int key = k0 + r;
            vec<KT, 4> kv[2] = {vec<KT, 4>(0), vec<KT, 4>(0)};
            vec<KT, 4> vv[2] = {vec<KT, 4>(0), vec<KT, 4>(0)};
            if (key < S) {
                auto kp = (const device vec<KT, 4>*)(kc + size_t(uint(key) % ring) * kvw + kv_head * D + col);
                auto vp = (const device vec<KT, 4>*)(vc + size_t(uint(key) % ring) * kvw + kv_head * D + col);
                kv[0] = kp[0];
                kv[1] = kp[1];
                vv[0] = vp[0];
                vv[1] = vp[1];
            }
            for (int j = 0; j < 8; ++j) {
                Ks[(col + j) * LDK + r] = half(float(kv[j / 4][j % 4]));
                Vs[r * LDV + col + j] = half(float(vv[j / 4][j % 4]));
            }
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);
        if (q0 + int(sg) * 8 >= L) {
            continue;
        }

        simdgroup_float8x8 scores[BK / 8];
        for (int kb = 0; kb < BK / 8; ++kb) {
            scores[kb] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
            for (int db = 0; db < D / 8; ++db) {
                simdgroup_half8x8 k_frag;
                simdgroup_load(k_frag, Ks + db * 8 * LDK + kb * 8, LDK);
                simdgroup_multiply_accumulate(scores[kb], q_frag[db], k_frag, scores[kb]);
            }
        }

        float tile_max = -INFINITY;
        for (int kb = 0; kb < BK / 8; ++kb) {
            for (int e = 0; e < 2; ++e) {
                const int key = k0 + kb * 8 + fn + e;
                const int d = diag - key;
                const bool visible = row_ok && d >= 0 && key >= start
                    && (WINDOW == 0 || d < WINDOW);
                float s = -INFINITY;
                if (visible) {
                    s = scores[kb].thread_elements()[e] * qscale;
                    if (d < R) {
                        s += float(bias[d]) * LOG2E;
                    }
                }
                scores[kb].thread_elements()[e] = s;
                tile_max = max(tile_max, s);
            }
        }
        // The 4 lanes of a row are lane ^ 1 and lane ^ 8 apart.
        tile_max = max(tile_max, simd_shuffle_xor(tile_max, 1));
        tile_max = max(tile_max, simd_shuffle_xor(tile_max, 8));
        const float new_max = max(row_max, tile_max);
        const float factor = fast::exp2(row_max - new_max);
        float tile_sum = 0.0f;
        simdgroup_half8x8 probs[BK / 8];
        for (int kb = 0; kb < BK / 8; ++kb) {
            for (int e = 0; e < 2; ++e) {
                const float p = fast::exp2(scores[kb].thread_elements()[e] - new_max);
                probs[kb].thread_elements()[e] = half(p);
                tile_sum += p;
            }
        }
        tile_sum += simd_shuffle_xor(tile_sum, 1);
        tile_sum += simd_shuffle_xor(tile_sum, 8);
        row_sum = row_sum * factor + tile_sum;
        row_max = new_max;
        for (int db = 0; db < D / 8; ++db) {
            acc[db].thread_elements()[0] *= factor;
            acc[db].thread_elements()[1] *= factor;
            for (int kb = 0; kb < BK / 8; ++kb) {
                simdgroup_half8x8 v_frag;
                simdgroup_load(v_frag, Vs + kb * 8 * LDV + db * 8, LDV);
                simdgroup_multiply_accumulate(acc[db], probs[kb], v_frag, acc[db]);
            }
        }
    }

    if (row_ok) {
        device float* op = out + (size_t(int(p[3]) + row) * HQ + head) * D;
        const device float* gp = proj + size_t(p[3] + row) * p[11] + p[13] + head * D;
        for (int db = 0; db < D / 8; ++db) {
            op[db * 8 + fn] = (acc[db].thread_elements()[0] / row_sum) / (1.0f + exp(-gp[db * 8 + fn]));
            op[db * 8 + fn + 1] = (acc[db].thread_elements()[1] / row_sum) / (1.0f + exp(-gp[db * 8 + fn + 1]));
        }
    }
}
#undef KT

// ikattfa for half caches (XO_INK_KVH; task #1045 step D): the keys and values are read as they are stored, 2
// bytes a value, as mlx-lm's kernel reads its 16 bit caches. p as ikattfa's.
#define KT IKKV
kernel void ikattfak(device const float *qc [[buffer(0)]], device const KT *kc [[buffer(1)]],
                    device const KT *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                    device const float *proj [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]],
                    uint3 threadgroup_position_in_grid [[threadgroup_position_in_grid]],
                    uint3 thread_position_in_threadgroup [[thread_position_in_threadgroup]],
                    uint simdgroup_index_in_threadgroup [[simdgroup_index_in_threadgroup]],
                    uint thread_index_in_simdgroup [[thread_index_in_simdgroup]]) {
    constexpr float LOG2E = 1.4426950408889634f;
    constexpr int BK = 16;
    constexpr int LDK = BK + 8;
    constexpr int LDV = D + 8;
    const int L = int(p[4]);
    const int S = int(p[5]) + int(p[4]);
    const int HQ = int(p[1]);
    const int R = int(p[10]);
    const int WINDOW = p[6] != 0u ? int(p[7]) : 0;
    const uint tid = thread_position_in_threadgroup.x;
    const uint sg = simdgroup_index_in_threadgroup;
    const uint lane = thread_index_in_simdgroup;
    const int head = threadgroup_position_in_grid.y;
    const int kv_head = head / int(p[2]);
    const int q0 = threadgroup_position_in_grid.x * BQ;
    const int start = 0;
    const float qscale = rsqrt(float(D)) * LOG2E;

    // The lane holds row fm and columns fn, fn + 1 of each 8x8 fragment.
    const short fm = ((lane / 4) & 4) + (lane / 2) % 4;
    const short fn = ((lane / 4) & 2) * 2 + (lane % 2) * 2;
    const int row = q0 + int(sg) * 8 + fm;
    const bool row_ok = row < L;
    const int diag = S - L + row;

    // q and k are clipped and v has unit RMS, so half holds them.
    threadgroup half Ks[D * LDK];
    threadgroup half Vs[BK * LDV];

    simdgroup_half8x8 q_frag[D / 8];
    for (int db = 0; db < D / 8; ++db) {
        half2 qv = half2(0.0h);
        if (row_ok) {
            const device float* qp = qc + (size_t(int(p[3]) + row) * HQ + head) * D + db * 8 + fn;
            qv = half2(half(qp[0]), half(qp[1]));
        }
        q_frag[db].thread_elements()[0] = qv.x;
        q_frag[db].thread_elements()[1] = qv.y;
    }
    simdgroup_float8x8 acc[D / 8];
    for (int db = 0; db < D / 8; ++db) {
        acc[db] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
    }
    float row_max = row_ok ? float(proj[size_t(p[3] + row) * p[11] + p[12] + head]) * LOG2E : 0.0f;
    float row_sum = 1.0f;
    const int bias_row = int(p[3]) + (row_ok ? row : 0);
    const device half* bias = bt + (size_t(bias_row) * HQ + head) * R;

    const int first_diag = S - L + q0;
    const int last_diag = S - L + min(q0 + BQ, L) - 1;
    int first_key = WINDOW > 0 ? max(0, first_diag - WINDOW + 1) : 0;
    first_key = max(first_key, start);
    const uint ring = p[8];
    const size_t kvw = p[0];

    for (int k0 = first_key / BK * BK; k0 <= last_diag; k0 += BK) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        for (int c = tid; c < BK * D / 8; c += TG) {
            const int r = c / (D / 8);
            const int col = (c % (D / 8)) * 8;
            const int key = k0 + r;
            vec<KT, 4> kv[2] = {vec<KT, 4>(0), vec<KT, 4>(0)};
            vec<KT, 4> vv[2] = {vec<KT, 4>(0), vec<KT, 4>(0)};
            if (key < S) {
                auto kp = (const device vec<KT, 4>*)(kc + size_t(uint(key) % ring) * kvw + kv_head * D + col);
                auto vp = (const device vec<KT, 4>*)(vc + size_t(uint(key) % ring) * kvw + kv_head * D + col);
                kv[0] = kp[0];
                kv[1] = kp[1];
                vv[0] = vp[0];
                vv[1] = vp[1];
            }
            for (int j = 0; j < 8; ++j) {
                Ks[(col + j) * LDK + r] = half(float(kv[j / 4][j % 4]));
                Vs[r * LDV + col + j] = half(float(vv[j / 4][j % 4]));
            }
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);
        if (q0 + int(sg) * 8 >= L) {
            continue;
        }

        simdgroup_float8x8 scores[BK / 8];
        for (int kb = 0; kb < BK / 8; ++kb) {
            scores[kb] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
            for (int db = 0; db < D / 8; ++db) {
                simdgroup_half8x8 k_frag;
                simdgroup_load(k_frag, Ks + db * 8 * LDK + kb * 8, LDK);
                simdgroup_multiply_accumulate(scores[kb], q_frag[db], k_frag, scores[kb]);
            }
        }

        float tile_max = -INFINITY;
        for (int kb = 0; kb < BK / 8; ++kb) {
            for (int e = 0; e < 2; ++e) {
                const int key = k0 + kb * 8 + fn + e;
                const int d = diag - key;
                const bool visible = row_ok && d >= 0 && key >= start
                    && (WINDOW == 0 || d < WINDOW);
                float s = -INFINITY;
                if (visible) {
                    s = scores[kb].thread_elements()[e] * qscale;
                    if (d < R) {
                        s += float(bias[d]) * LOG2E;
                    }
                }
                scores[kb].thread_elements()[e] = s;
                tile_max = max(tile_max, s);
            }
        }
        // The 4 lanes of a row are lane ^ 1 and lane ^ 8 apart.
        tile_max = max(tile_max, simd_shuffle_xor(tile_max, 1));
        tile_max = max(tile_max, simd_shuffle_xor(tile_max, 8));
        const float new_max = max(row_max, tile_max);
        const float factor = fast::exp2(row_max - new_max);
        float tile_sum = 0.0f;
        simdgroup_half8x8 probs[BK / 8];
        for (int kb = 0; kb < BK / 8; ++kb) {
            for (int e = 0; e < 2; ++e) {
                const float p = fast::exp2(scores[kb].thread_elements()[e] - new_max);
                probs[kb].thread_elements()[e] = half(p);
                tile_sum += p;
            }
        }
        tile_sum += simd_shuffle_xor(tile_sum, 1);
        tile_sum += simd_shuffle_xor(tile_sum, 8);
        row_sum = row_sum * factor + tile_sum;
        row_max = new_max;
        for (int db = 0; db < D / 8; ++db) {
            acc[db].thread_elements()[0] *= factor;
            acc[db].thread_elements()[1] *= factor;
            for (int kb = 0; kb < BK / 8; ++kb) {
                simdgroup_half8x8 v_frag;
                simdgroup_load(v_frag, Vs + kb * 8 * LDV + db * 8, LDV);
                simdgroup_multiply_accumulate(acc[db], probs[kb], v_frag, acc[db]);
            }
        }
    }

    if (row_ok) {
        device float* op = out + (size_t(int(p[3]) + row) * HQ + head) * D;
        const device float* gp = proj + size_t(p[3] + row) * p[11] + p[13] + head * D;
        for (int db = 0; db < D / 8; ++db) {
            op[db * 8 + fn] = (acc[db].thread_elements()[0] / row_sum) / (1.0f + exp(-gp[db * 8 + fn]));
            op[db * 8 + fn + 1] = (acc[db].thread_elements()[1] / row_sum) / (1.0f + exp(-gp[db * 8 + fn + 1]));
        }
    }
}
#undef KT
#undef D
#undef BQ
#undef TG

// The one pass attention in the form of mlx's steel attention "nax" kernels (task #1045, XO_INK_FUSE bit
// 549755813888 with 34359738368): where ikattfa multiplies 8 by 8 simdgroup matrices through threadgroup
// tiles, this runs matmul2d 16 x 32 x 16 a SIMD group with the operands and the results in cooperative
// tensors (registers) and the reduced-precision flag, mlx's own form for its scaled dot product attention
// (not the kernel mlx-lm runs for this model, which is ikattfa's). From mlx 0.32.5,
// mlx/backend/metal/kernels/steel/attn/nax.h (BaseNAXFrag: the lane's coordinates, load, row_reduce, mma)
// and kernels/steel_attention_nax.h (attention_nax: the loops' order, the softmax, the barriers; the files
// say Copyright 2025 Apple Inc.), under mlx's MIT license, Copyright (c) 2023 Apple Inc., whose notice is
// printed in full above ikattfa and covers this kernel too; their text with Inkling's inputs
// substituted: float32 queries, the caches' ring and row layout, the relative terms' table (ikattrb), the
// sink, the window, the gate at the store. A threadgroup is 64 query rows of a head (4 SIMD groups of 16);
// a block is 32 keys: a ring that wraps must be a multiple of 32 (a block is then contiguous in it), and a
// cache has 32 keys of room past its last (a block's keys past the last are read and not used). p as
// ikattfa's.
//
// A lane holds 8 elements of a 16 x 16 fragment: rows fm and fm + 8, columns fn .. fn + 3.
template <typename CT, typename QT, typename FT>
static inline void ikfn_mma_s(thread vec<CT, 8> &c0, thread vec<CT, 8> &c1, const thread vec<QT, 8> &a,
                              const thread vec<FT, 8> &b0, const thread vec<FT, 8> &b1) {
  constexpr auto desc = mpp::tensor_ops::matmul2d_descriptor(16, 32, 16, false, true, true, mpp::tensor_ops::matmul2d_descriptor::mode::multiply_accumulate);
  mpp::tensor_ops::matmul2d<desc, metal::execution_simdgroup> op;
  auto ca = op.template get_left_input_cooperative_tensor<QT, FT, CT>();
  auto cb = op.template get_right_input_cooperative_tensor<QT, FT, CT>();
  auto cc = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(ca)>, metal::remove_addrspace_t<decltype(cb)>, CT>();
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { ca[i] = a[i]; }
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { cb[i] = b0[i]; cb[8 + i] = b1[i]; }
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { cc[i] = c0[i]; cc[8 + i] = c1[i]; }
  op.run(ca, cb, cc);
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { c0[i] = cc[i]; c1[i] = cc[8 + i]; }
}

template <typename CT, typename FT>
static inline void ikfn_mma_v(thread vec<CT, 8> &c0, thread vec<CT, 8> &c1, const thread vec<CT, 8> &a,
                              const thread vec<FT, 8> &b0, const thread vec<FT, 8> &b1) {
  constexpr auto desc = mpp::tensor_ops::matmul2d_descriptor(16, 32, 16, false, false, true, mpp::tensor_ops::matmul2d_descriptor::mode::multiply_accumulate);
  mpp::tensor_ops::matmul2d<desc, metal::execution_simdgroup> op;
  auto ca = op.template get_left_input_cooperative_tensor<CT, FT, CT>();
  auto cb = op.template get_right_input_cooperative_tensor<CT, FT, CT>();
  auto cc = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(ca)>, metal::remove_addrspace_t<decltype(cb)>, CT>();
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { ca[i] = a[i]; }
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { cb[i] = b0[i]; cb[8 + i] = b1[i]; }
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { cc[i] = c0[i]; cc[8 + i] = c1[i]; }
  op.run(ca, cb, cc);
  #pragma clang loop unroll(full)
  for (short i = 0; i < 8; i++) { c0[i] = cc[i]; c1[i] = cc[8 + i]; }
}

// A fragment's 8 elements of a lane from src (rows ld apart): rows fm and fm + 8, columns fn .. fn + 3.
template <typename FT, typename ST>
static inline vec<FT, 8> ikfn_load(const device ST *src, const ulong ld, const short fm, const short fn) {
  vec<FT, 8> f;
  src += fm * ld + fn;
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 4; j++) { f[i * 4 + j] = FT(src[i * 8 * ld + j]); }
  }
  return f;
}

template <typename KT, typename FT, typename QT>
static inline void ikattfn_body(device const float *qc, device const KT *kc, device const KT *vc,
                                device const half *bt, device const float *proj, device float *out,
                                constant uint *p, uint3 tgp, uint sg, uint lane) {
  constexpr float LOG2E = 1.4426950408889634f;
  constexpr int D = 128, BQ = 64, BK = 32;
  const int L = int(p[4]);
  const int S = int(p[5]) + int(p[4]);
  const int HQ = int(p[1]);
  const int R = int(p[10]);
  const int WINDOW = p[6] != 0u ? int(p[7]) : 0;
  const int head = tgp.y;
  const int kv_head = head / int(p[2]);
  const int q0 = tgp.x * BQ;
  const int sb0 = int(p[3]);
  const float qscale = rsqrt(float(D)) * LOG2E;
  const uint ring = p[8];
  const ulong kvw = p[0];
  // (BaseNAXFrag::get_coord)
  const short qid = lane >> 2;
  const short fm = ((qid & 4) | ((lane >> 1) & 3));
  const short fn = ((qid & 2) | (lane & 1)) * 4;
  const int tm = 16 * int(sg);
  // the lane's two rows
  int row[2];
  bool row_ok[2];
  int diag[2];
  float max_score[2];
  float sum_score[2];
  const device half *bias[2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    row[i] = q0 + tm + fm + i * 8;
    row_ok[i] = row[i] < L;
    diag[i] = S - L + row[i];
    max_score[i] = row_ok[i] ? float(proj[ulong(sb0 + row[i]) * p[11] + p[12] + head]) * LOG2E : 0.0f;
    sum_score[i] = 1.0f;
    bias[i] = bt + (ulong(sb0 + (row_ok[i] ? row[i] : 0)) * HQ + head) * R;
  }
  // (the queries' rows of this lane; a row past the batch reads the batch's last row, and its results are
  // not stored. Where mlx's load_rows cuts a fragment at the last row, this clamps the row.)
  const device float *qrow[2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    qrow[i] = qc + (ulong(sb0 + min(row[i], L - 1)) * HQ + head) * D + fn;
  }
  vec<float, 8> ot[8];
  #pragma clang loop unroll(full)
  for (short id = 0; id < 8; id++) { ot[id] = vec<float, 8>(0.0f); }

  const int first_diag = S - L + q0;
  const int last_diag = S - L + min(q0 + BQ, L) - 1;
  const int first_key = WINDOW > 0 ? max(0, first_diag - WINDOW + 1) : 0;

  for (int k0 = first_key / BK * BK; k0 <= last_diag; k0 += BK) {
    const device KT *kp = kc + ulong(uint(k0) % ring) * kvw + kv_head * D;
    const device KT *vp = vc + ulong(uint(k0) % ring) * kvw + kv_head * D;
    // S = Q @ K.T
    vec<float, 8> st[2];
    st[0] = vec<float, 8>(0.0f);
    st[1] = vec<float, 8>(0.0f);
    #pragma clang loop unroll_count(4)
    for (short id = 0; id < 8; id++) {
      vec<QT, 8> qf;
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j++) { qf[i * 4 + j] = QT(qrow[i][id * 16 + j]); }
      }
      const vec<FT, 8> k0f = ikfn_load<FT>(kp + id * 16, kvw, fm, fn);
      const vec<FT, 8> k1f = ikfn_load<FT>(kp + 16 * kvw + id * 16, kvw, fm, fn);
      ikfn_mma_s(st[0], st[1], qf, k0f, k1f);
    }
    // the scale, the relative term, what a row may not see
    #pragma clang loop unroll(full)
    for (short ik = 0; ik < 2; ik++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j++) {
          const int key = k0 + ik * 16 + fn + j;
          const int d = diag[i] - key;
          const bool visible = row_ok[i] && d >= 0 && (WINDOW == 0 || d < WINDOW);
          float s = -INFINITY;
          if (visible) {
            s = st[ik][i * 4 + j] * qscale;
            if (d < R) {
              s += float(bias[i][d]) * LOG2E;
            }
          }
          st[ik][i * 4 + j] = s;
        }
      }
    }
    // the softmax (attention_nax: row max, exp2(S - max), the factor, the row sum)
    float new_max[2];
    float factor[2];
    #pragma clang loop unroll(full)
    for (short i = 0; i < 2; i++) {
      new_max[i] = max_score[i];
      #pragma clang loop unroll(full)
      for (short ik = 0; ik < 2; ik++) {
        float thr = max(max(st[ik][i * 4 + 0], st[ik][i * 4 + 1]), max(st[ik][i * 4 + 2], st[ik][i * 4 + 3]));
        float qgr = simd_shuffle_xor(thr, ushort(1));
        qgr = max(thr, qgr);
        float sgr = simd_shuffle_xor(qgr, ushort(8));
        sgr = max(qgr, sgr);
        new_max[i] = max(new_max[i], sgr);
      }
    }
    #pragma clang loop unroll(full)
    for (short ik = 0; ik < 2; ik++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j++) { st[ik][i * 4 + j] = fast::exp2(st[ik][i * 4 + j] - new_max[i]); }
      }
    }
    #pragma clang loop unroll(full)
    for (short i = 0; i < 2; i++) {
      factor[i] = fast::exp2(max_score[i] - new_max[i]);
      max_score[i] = new_max[i];
      sum_score[i] = sum_score[i] * factor[i];
      #pragma clang loop unroll(full)
      for (short ik = 0; ik < 2; ik++) {
        float thr = (st[ik][i * 4 + 0] + st[ik][i * 4 + 1]) + (st[ik][i * 4 + 2] + st[ik][i * 4 + 3]);
        float qgr = simd_shuffle_xor(thr, ushort(1));
        qgr = thr + qgr;
        float sgr = simd_shuffle_xor(qgr, ushort(8));
        sgr = qgr + sgr;
        sum_score[i] = sum_score[i] + sgr;
      }
    }
    #pragma clang loop unroll(full)
    for (short id = 0; id < 8; id++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j++) { ot[id][i * 4 + j] *= factor[i]; }
      }
    }
    simdgroup_barrier(mem_flags::mem_none);
    // O = P @ V
    #pragma clang loop unroll(full)
    for (short id = 0; id < 8; id += 2) {
      if (id == 4) {
        threadgroup_barrier(mem_flags::mem_none);
      }
      #pragma clang loop unroll(full)
      for (short ik = 0; ik < 2; ik++) {
        const vec<FT, 8> v0f = ikfn_load<FT>(vp + ik * 16 * kvw + id * 16, kvw, fm, fn);
        const vec<FT, 8> v1f = ikfn_load<FT>(vp + ik * 16 * kvw + id * 16 + 16, kvw, fm, fn);
        ikfn_mma_v(ot[id], ot[id + 1], st[ik], v0f, v1f);
      }
    }
  }
  threadgroup_barrier(mem_flags::mem_none);
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    if (row_ok[i]) {
      const float rcp = 1.0f / sum_score[i];
      device float *op = out + (ulong(sb0 + row[i]) * HQ + head) * D + fn;
      const device float *gp = proj + ulong(sb0 + row[i]) * p[11] + p[13] + head * D + fn;
      #pragma clang loop unroll(full)
      for (short id = 0; id < 8; id++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j++) {
          op[id * 16 + j] = (ot[id][i * 4 + j] * rcp) / (1.0f + exp(-gp[id * 16 + j]));
        }
      }
    }
  }
}

kernel void ikattfn(device const float *qc [[buffer(0)]], device const float *kc [[buffer(1)]],
                    device const float *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                    device const float *proj [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]],
                    uint3 tgp [[threadgroup_position_in_grid]],
                    uint sg [[simdgroup_index_in_threadgroup]],
                    uint lane [[thread_index_in_simdgroup]]) {
  ikattfn_body<float, half, half>(qc, kc, vc, bt, proj, out, p, tgp, sg, lane);
}

// The type of ikattfnk's key and value fragments (matmul2d's right operands in cooperative tensors): half in
// this source as it stands, so a bfloat cache's values are converted as they are loaded (fabench: 8,157 us a
// dispatch where half caches take 4,756); IKFT defined bfloat (with IKKV bfloat) keeps them as stored
// (4,690 us). Not the same results on the model: a bfloat outside half's range of exponents does not convert
// exactly, so the half fragments round some values the bfloat ones keep (xo-ai's fo2.out: other logits; the
// text measure 242 of 256 the same top token where the half fragments give 244, mean KL 3.30e-3 where
// 3.17e-3). On values inside half's range the two agree in every bit (the unit test). IKFQ is the queries'
// fragment type, half; IKFQ bfloat with IKFT bfloat is every operand as bfloat, mlx's own form with a
// bfloat16 model (the 65,788-token read in 19,622 ms where IKFT alone is slower and half fragments take
// 23,050; the text measure 241 of 256, mean KL 3.35e-3). Switches, with bfloat caches and XO_INK_FUSE bit
// 549755813888: XO_INK_FNFT=1 is IKFT bfloat, XO_INK_FNFT=2 both (Ink.kvbf); task #1045.
#ifndef IKFT
#define IKFT half
#endif
#ifndef IKFQ
#define IKFQ half
#endif

// ikattfn on 16 bit caches (XO_INK_KVH: IKKV is half or bfloat).
kernel void ikattfnk(device const float *qc [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                     device const IKKV *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                     device const float *proj [[buffer(4)]], device float *out [[buffer(5)]],
                     constant uint *p [[buffer(30)]],
                     uint3 tgp [[threadgroup_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]],
                     uint lane [[thread_index_in_simdgroup]]) {
  ikattfn_body<IKKV, IKFT, IKFQ>(qc, kc, vc, bt, proj, out, p, tgp, sg, lane);
}

// Attention for one position (generation; task #1012) through matmul2d, exact precision, as a batch's is: the
// kernels a head read a key's and a value's row of the cache once a head, strided, and at 131,548 tokens of
// context a token was 113 ms (8.8 tokens a second); a batch's products, which copy the cache a tile at a time,
// spend 0.06 ms a position on the values at 5,113 tokens. Here a row tile is a kv head's heads (8 rows, the
// first `per` used): the score buffer's row is g * 8 + i for head g * per + i, S2 columns, column j - J0 with
// J0 the position's first key.

// qm[(g * 8 + i) * D + d] = qc[(g * per + i) * D + d], 0 for the rows past per. A thread a value. p: D, per
kernel void ikattqg1(device const float *qc [[buffer(0)]], device float *qm [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint D = p[0], row = t / D, d = t % D, g = row / 8u, i = row % 8u;
  qm[t] = i < p[1] ? qc[(ulong(g) * p[1] + i) * D + d] : 0.0f;
}

// ikattqm with a row tile a kv head (tg.y) of 8 rows. p: D, kv width, S2, J0, ring, unused, KT, kv heads
kernel void ikattqm1(device float *q [[buffer(0)]], device const float *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], g = tg.y, rows = p[7] * 8u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  auto a0 = A.slice(0, tg.y * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device float *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// ikattrl2 for one position: a thread a (head, distance), the head's row g * 8 + i. p: S2, pos, sliding,
// window, heads a kv head, D, d_rel, extent
kernel void ikattrl1(device float *sc [[buffer(0)]], device const float *r [[buffer(1)]],
                     device const ushort *rel [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint E = p[7], h = t / E, e = t % E, pos = p[1], hi = pos - ikfirst(pos, p[2], p[3]);
  if (e > hi) return;
  device float *row = sc + ulong((h / p[4]) * 8u + h % p[4]) * p[0];
  const device float *rr = r + h * p[6];
  uint c = hi - e;
  float a = row[c] * rsqrt(float(p[5]));
  for (uint d = 0; d < p[6]; d++) a += rr[d] * ikbf(rel[d * E + e]);
  row[c] = a;
}

// ikattsm2 for one position: a SIMD group a head, its row g * 8 + i, its keys the columns 0 .. pos - J0; the
// columns after them up to KT64 are set to 0. p: S2, sinkoff, pos, sliding, window, heads a kv head, unused,
// KT64, D, d_rel, extent
kernel void ikattsm3(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint h = t.y, pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float sk = sink[p[1] + h];
  float sd = rsqrt(float(p[8]));
  float top = sk;
  for (uint c = t.x; c <= hi; c += 32) {
    // (the keys nearer than the extent were scaled, with their relative term added, by ikattrl1)
    float a = (hi - c) < p[10] ? row[c] : row[c] * sd;
    row[c] = a;
    top = max(top, a);
  }
  top = simd_max(top);
  float sum = t.x == 0 ? exp(sk - top) : 0.0f;
  for (uint c = t.x; c <= hi; c += 32) {
    float e = exp(row[c] - top);
    row[c] = e;
    sum += e;
  }
  sum = simd_sum(sum);
  for (uint c = t.x; c <= hi; c += 32) row[c] /= sum;
  for (uint c = hi + 1 + ((t.x + 32u - ((hi + 1) % 32u)) % 32u); c < p[7]; c += 32) row[c] = 0;
}

// ikattsm3 for a long row (task #1012), in three kernels a thread a (head, chunk of CK keys), where ikattsm3's
// SIMD group a head walks every key in 32 lanes (12.6 ms a token at 65,788 tokens of context): the chunk's
// scores scaled (those ikattrl1 left) and their largest; the exponentials against the row's largest and the
// chunk's sum; the division by the row's sum (the sink's term first, then the chunks in order) and the zeros
// after the position's keys. mx[h * chunks + c] holds a chunk's largest, mx[(heads + h) * chunks + c] its sum.
// p: S2, sinkoff, pos, sliding, window, heads a kv head, heads, KT64, D, CK, extent, chunks
kernel void ikattsx1(device float *sc [[buffer(0)]], device float *mx [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint NC = p[11], h = t / NC, c = t % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float sd = rsqrt(float(p[8]));
  float m = -3.0e38f;
  uint k1 = min(c * CK + CK, hi + 1u);
  for (uint k = c * CK; k < k1; k++) {
    float a = (hi - k) < p[10] ? row[k] : row[k] * sd;
    row[k] = a;
    m = max(m, a);
  }
  mx[h * NC + c] = m;
}
kernel void ikattsx2(device float *sc [[buffer(0)]], device float *mx [[buffer(1)]],
                     device const float *sink [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint NC = p[11], h = t / NC, c = t % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float top = sink[p[1] + h];
  for (uint i = 0; i < NC; i++) top = max(top, mx[h * NC + i]);
  float sum = 0;
  uint k1 = min(c * CK + CK, hi + 1u);
  for (uint k = c * CK; k < k1; k++) {
    float e = exp(row[k] - top);
    row[k] = e;
    sum += e;
  }
  mx[(p[6] + h) * NC + c] = sum;
}
kernel void ikattsx3(device float *sc [[buffer(0)]], device const float *mx [[buffer(1)]],
                     device const float *sink [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint NC = p[11], h = t / NC, c = t % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float sk = sink[p[1] + h];
  float top = sk;
  for (uint i = 0; i < NC; i++) top = max(top, mx[h * NC + i]);
  float sum = exp(sk - top);
  for (uint i = 0; i < NC; i++) sum += mx[(p[6] + h) * NC + i];
  uint k1 = min(c * CK + CK, hi + 1u);
  for (uint k = c * CK; k < k1; k++) row[k] /= sum;
  uint z1 = min(c * CK + CK, p[7]);
  for (uint k = max(c * CK, hi + 1u); k < z1; k++) row[k] = 0;
}

// ikattsx1 to 3 with a thread a key (task #1031, XO_INK_FUSE bit 128): a threadgroup of IKW (= CK, 256) threads
// a (head, chunk), where a thread of ikattsx1 to 3 walks its chunk's 256 keys one after another, three times a
// softmax (a thread's own run of loads is what a kernel costs: 68 to 96 us a run at 65,788 keys). The values
// are the same in every bit. A maximum is exact in any order (simd_max, then the SIMD groups' through
// threadgroup memory). A sum is added in ikattsx's order, one value after another: IKSY_ORDERED below. Key k of
// the chunk is the thread of SIMD group k / 32, lane k % 32. p and mx as ikattsx1 to 3; CK must be IKW.

// The ordered sum of `count` values, one a thread (thread j's is v, j = sg * 32 + li; `count` up to IKW), on
// top of `start`: start + v0, + v1, ... as a loop over them adds. Lane 0 of each SIMD group takes its group's
// values through simd_shuffle_down and adds them in lane order onto what the group before it handed on in
// carry (threadgroup memory, a barrier a group). Leaves the sum in carry[IKG - 1] for every thread.
#define IKSY_ORDERED(v, count, start, carry) \
  { \
    float iksy_vals[32]; \
    for (uint iksy_d = 0; iksy_d < 32u; iksy_d++) iksy_vals[iksy_d] = simd_shuffle_down(v, ushort(iksy_d)); \
    for (uint iksy_g = 0; iksy_g < IKG; iksy_g++) { \
      if (sg == iksy_g && li == 0u) { \
        float iksy_s = iksy_g == 0u ? (start) : carry[iksy_g - 1u]; \
        for (uint iksy_d = 0; iksy_d < 32u; iksy_d++) { \
          if (iksy_g * 32u + iksy_d < (count)) iksy_s += iksy_vals[iksy_d]; \
        } \
        carry[iksy_g] = iksy_s; \
      } \
      threadgroup_barrier(mem_flags::mem_threadgroup); \
    } \
  }

// The row's largest scaled score (the chunks' maxima of ikattsx1 / ikattsy1) with the sink's term, as ikattsx2
// and ikattsx3 make it, the chunks spread over the threadgroup's threads.
#define IKSY_TOP(top, pm) \
  { \
    float iksy_t = -3.0e38f; \
    for (uint iksy_i = sg * 32u + li; iksy_i < NC; iksy_i += IKW) iksy_t = max(iksy_t, mx[h * NC + iksy_i]); \
    iksy_t = simd_max(iksy_t); \
    if (li == 0u) pm[sg] = iksy_t; \
    threadgroup_barrier(mem_flags::mem_threadgroup); \
    top = sink[p[1] + h]; \
    for (uint iksy_g = 0; iksy_g < IKG; iksy_g++) top = max(top, pm[iksy_g]); \
  }

kernel void ikattsy1(device float *sc [[buffer(0)]], device float *mx [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[IKG];
  uint NC = p[11], h = t.y / NC, c = t.y % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float sd = rsqrt(float(p[8]));
  uint k = c * CK + sg * 32u + li;
  float a = -3.0e38f;
  if (k < hi + 1u) {
    a = (hi - k) < p[10] ? row[k] : row[k] * sd;
    row[k] = a;
  }
  float m = simd_max(a);
  if (li == 0u) pm[sg] = m;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (sg == 0u && li == 0u) {
    float mm = -3.0e38f;
    for (uint g = 0; g < IKG; g++) mm = max(mm, pm[g]);
    mx[h * NC + c] = mm;
  }
}

kernel void ikattsy2(device float *sc [[buffer(0)]], device float *mx [[buffer(1)]],
                     device const float *sink [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[IKG];
  threadgroup float carry[IKG];
  uint NC = p[11], h = t.y / NC, c = t.y % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float top;
  IKSY_TOP(top, pm)
  uint k = c * CK + sg * 32u + li;
  uint k1 = min(c * CK + CK, hi + 1u);
  float e = 0;
  if (k < k1) {
    e = exp(row[k] - top);
    row[k] = e;
  }
  uint count = k1 > c * CK ? k1 - c * CK : 0u;
  IKSY_ORDERED(e, count, 0.0f, carry)
  if (sg == 0u && li == 0u) mx[(p[6] + h) * NC + c] = carry[IKG - 1u];
}

kernel void ikattsy3(device float *sc [[buffer(0)]], device const float *mx [[buffer(1)]],
                     device const float *sink [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[IKG];
  threadgroup float carry[IKG];
  uint NC = p[11], h = t.y / NC, c = t.y % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float top;
  IKSY_TOP(top, pm)
  // the row's sum: the sink's term, then the chunks' sums in order, IKW of them a round
  float sum = exp(sink[p[1] + h] - top);
  for (uint r0 = 0; r0 < NC; r0 += IKW) {
    uint j = r0 + sg * 32u + li;
    float v = j < NC ? mx[(p[6] + h) * NC + j] : 0.0f;
    uint count = min(NC - r0, IKW);
    IKSY_ORDERED(v, count, sum, carry)
    sum = carry[IKG - 1u];
  }
  uint k = c * CK + sg * 32u + li;
  if (k < min(c * CK + CK, hi + 1u)) row[k] /= sum;
  else if (k < min(c * CK + CK, p[7])) row[k] = 0;
}

// The thread-a-key softmax with the row's two reductions made once a head (task #1031, XO_INK_FUSE bit 256 with
// 128): in ikattsy2 and ikattsy3 every (head, chunk) threadgroup makes the row's largest value again, and in
// ikattsy3 the row's sum too (a barrier a SIMD group a round). ikattsyt makes the largest value once a head
// after ikattsy1 (rt[h]), ikattsy2b reads it; ikattsyr makes the row's sum once a head after it (rt[heads + h],
// the sink's term first, then the chunks' sums in order, as ikattsx3 adds them), and ikattsy3b divides and
// zeroes, a plain thread a key. The same values as ikattsx1 to 3. p and mx as theirs.
kernel void ikattsyt(device const float *mx [[buffer(0)]], device const float *sink [[buffer(1)]],
                     device float *rt [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[IKG];
  uint NC = p[11], h = t.y;
  float top;
  IKSY_TOP(top, pm)
  if (sg == 0u && li == 0u) rt[h] = top;
}

kernel void ikattsy2b(device float *sc [[buffer(0)]], device float *mx [[buffer(1)]],
                      device const float *rt [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]],
                      uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float carry[IKG];
  uint NC = p[11], h = t.y / NC, c = t.y % NC, CK = p[9], pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float top = rt[h];
  uint k = c * CK + sg * 32u + li;
  uint k1 = min(c * CK + CK, hi + 1u);
  float e = 0;
  if (k < k1) {
    e = exp(row[k] - top);
    row[k] = e;
  }
  uint count = k1 > c * CK ? k1 - c * CK : 0u;
  IKSY_ORDERED(e, count, 0.0f, carry)
  if (sg == 0u && li == 0u) mx[(p[6] + h) * NC + c] = carry[IKG - 1u];
}

kernel void ikattsyr(device const float *mx [[buffer(0)]], device const float *sink [[buffer(1)]],
                     device float *rt [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float carry[IKG];
  uint NC = p[11], h = t.y;
  float sum = exp(sink[p[1] + h] - rt[h]);
  for (uint r0 = 0; r0 < NC; r0 += IKW) {
    uint j = r0 + sg * 32u + li;
    float v = j < NC ? mx[(p[6] + h) * NC + j] : 0.0f;
    uint count = min(NC - r0, IKW);
    IKSY_ORDERED(v, count, sum, carry)
    sum = carry[IKG - 1u];
  }
  if (sg == 0u && li == 0u) rt[p[6] + h] = sum;
}

kernel void ikattsy3b(device float *sc [[buffer(0)]], device const float *rt [[buffer(1)]],
                      constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint NC = p[11], CK = p[9], h = t / (NC * CK), k = t % (NC * CK), pos = p[2];
  uint hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  if (k < hi + 1u) row[k] /= rt[p[6] + h];
  else if (k < p[7]) row[k] = 0;
}

// ikattsm2 with a thread a key (task #1033, XO_INK_FUSE bit 1024): a threadgroup of 1,024 threads a (head,
// position) row, where a SIMD group a row has each lane walk every 32nd key, three times (515 loads in a row a
// pass for a layer that attends over a 16,468 token prompt). The values are the same in every bit:
// - thread (SIMD group g, lane l) takes the keys lo + g + 32 * (l + 32 * round): group g holds, in lane order
//   and round by round, exactly the values ikattsm2's lane g adds one after another, so lane 0 of the group
//   adds them in that order through simd_shuffle_down (the sink's term first in group 0, as lane 0 has it);
// - the 32 groups' sums go through threadgroup memory into every SIMD group's lanes (lane l gets old lane l's
//   sum) for the same simd_sum;
// - the row's maximum is exact in any order; dividing and zeroing are a thread a key.
// A thread keeps its keys' values (at most IKSNR rounds: KT64 up to IKSNR * 1,024). p as ikattsm2's.
#define IKSNR 64u
kernel void ikattsn(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                    uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[32];
  threadgroup float ls[32];
  uint h = t.y / 64u, b = t.y % 64u;
  if (b >= p[7]) return;
  uint pos = p[2] + b, first = ikfirst(pos, p[3], p[4]), lo = first - p[8], hi = pos - p[8];
  device float *row = sc + ulong(t.y) * p[0];
  float sk = sink[b * p[5] + p[1] + h];
  float sd = rsqrt(float(p[10]));
  uint rounds = (hi - lo + 1024u) / 1024u;
  float v[IKSNR];
  float m = -3.0e38f;
  for (uint r = 0; r < rounds; r++) {
    uint c = lo + sg + 32u * (li + 32u * r);
    float a = -3.0e38f;
    if (c <= hi) a = (hi - c) < p[12] ? row[c] : row[c] * sd;
    v[r] = a;
    m = max(m, a);
  }
  m = simd_max(m);
  if (li == 0u) pm[sg] = m;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float top = sk;
  for (uint g = 0; g < 32u; g++) top = max(top, pm[g]);
  // the exponentials, and old lane sg's sum in its order
  float s = sg == 0u ? exp(sk - top) : 0.0f;
  for (uint r = 0; r < rounds; r++) {
    uint c = lo + sg + 32u * (li + 32u * r);
    float e = c <= hi ? exp(v[r] - top) : 0.0f;
    v[r] = e;
    for (uint d = 0; d < 32u; d++) {
      float x = simd_shuffle_down(e, ushort(d));
      if (li == 0u && lo + sg + 32u * (d + 32u * r) <= hi) s += x;
    }
  }
  if (li == 0u) ls[sg] = s;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float sum = simd_sum(ls[li]);
  for (uint r = 0; r < rounds; r++) {
    uint c = lo + sg + 32u * (li + 32u * r);
    if (c <= hi) row[c] = v[r] / sum;
  }
  // every other column up to KT64 is 0
  for (uint z = sg * 32u + li; z < p[9]; z += 1024u) {
    if (z < lo || z > hi) row[z] = 0;
  }
}

// ikattsm3 with a thread a key (task #1033, XO_INK_FUSE bit 2048): ikattsn's shape for one position, a
// threadgroup of 1,024 threads a head, where a SIMD group a head has each lane walk every 32nd key three times
// (32 loads in a row a pass for a full window of 1,024 keys). Thread (SIMD group g, lane l) takes the keys
// g + 32 * (l + 32 * round), so group g holds old lane g's values in the order it adds them. The same values
// in every bit. At most 4 rounds (this branch is taken below 4,096 keys). p as ikattsm3's.
kernel void ikattsn3(device float *sc [[buffer(0)]], device const float *sink [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pm[32];
  threadgroup float ls[32];
  uint h = t.y, pos = p[2], hi = pos - ikfirst(pos, p[3], p[4]);
  device float *row = sc + ulong((h / p[5]) * 8u + h % p[5]) * p[0];
  float sk = sink[p[1] + h];
  float sd = rsqrt(float(p[8]));
  uint rounds = (hi + 1024u) / 1024u;
  float v[8];
  float m = -3.0e38f;
  for (uint r = 0; r < rounds; r++) {
    uint c = sg + 32u * (li + 32u * r);
    float a = -3.0e38f;
    if (c <= hi) a = (hi - c) < p[10] ? row[c] : row[c] * sd;
    v[r] = a;
    m = max(m, a);
  }
  m = simd_max(m);
  if (li == 0u) pm[sg] = m;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float top = sk;
  for (uint g = 0; g < 32u; g++) top = max(top, pm[g]);
  float s = sg == 0u ? exp(sk - top) : 0.0f;
  for (uint r = 0; r < rounds; r++) {
    uint c = sg + 32u * (li + 32u * r);
    float e = c <= hi ? exp(v[r] - top) : 0.0f;
    v[r] = e;
    for (uint d = 0; d < 32u; d++) {
      float x = simd_shuffle_down(e, ushort(d));
      if (li == 0u && sg + 32u * (d + 32u * r) <= hi) s += x;
    }
  }
  if (li == 0u) ls[sg] = s;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float sum = simd_sum(ls[li]);
  for (uint r = 0; r < rounds; r++) {
    uint c = sg + 32u * (li + 32u * r);
    if (c <= hi) row[c] = v[r] / sum;
  }
  for (uint z = sg * 32u + li; z < p[7]; z += 1024u) {
    if (z > hi) row[z] = 0;
  }
}

// ikrouter with shorter runs a thread (tasks #1034 and #1035, XO_INK_FUSE bit 8192): a threadgroup of G SIMD
// groups a (position, expert), G a power of two up to 32, where ikrouter is one SIMD group whose lanes each add
// K / 32 products one after another (72 loads of w and of x in a row at K 2,304). SIMD group g makes the old
// lanes g, g + G, ... one after another; for old lane L its lane l holds the terms L + 32 * (l + 32 * round),
// which are the terms old lane L adds, in its order: lane 0 takes w and x of each through simd_shuffle_down
// and adds their product as ikrouter's lane does. The 32 old lanes' sums go through threadgroup memory into
// every group's lanes for the same simd_sum. A thread makes 32 / G * K / 1,024 loads of each. The same values.
// p: K, xoff, E, xstride, G
kernel void ikrouterw(device const float *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]],
                      uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float ls[32];
  uint K = p[0], G = p[4], bi = t.y / p[2], e = t.y % p[2];
  const device float *xr = x + p[1] + bi * p[3];
  const device float *wr = w + ulong(e) * K;
  for (uint q = 0; q < 32u / G; q++) {
    uint L = sg + G * q;
    float a = 0;
    for (uint r = 0; L + 1024u * r < K; r++) {
      uint i = L + 32u * (li + 32u * r);
      float wv = i < K ? wr[i] : 0.0f;
      float xv = i < K ? xr[i] : 0.0f;
      for (uint d = 0; d < 32u; d++) {
        float w1 = simd_shuffle_down(wv, ushort(d));
        float x1 = simd_shuffle_down(xv, ushort(d));
        if (li == 0u && L + 32u * (d + 32u * r) < K) a += w1 * x1;
      }
    }
    if (li == 0u) ls[L] = a;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = simd_sum(ls[li]);
  if (sg == 0u && li == 0u) out[t.y] = 1.0f / (1.0f + exp(-tot));
}

// ikctlog with a SIMD group a value (task #1035, XO_INK_FUSE bit 16384): the thread of a value in ikctlo and
// ikctlog adds R products for the gain and R for the forget one after another (192 loads in a row at R 64, 24
// us a run). Here the 32 threads of SIMD group e are value e: lane l loads the hidden number and the two table
// entries of rows l, l + 32, ..., and lane 0 takes them through simd_shuffle_down and adds the products row by
// row, r = 0, 1, 2, ...: ikctlo's order exactly, so the same bits (bits 16 and 32 split the sums instead and
// change them). With P lanes a value (p[11]: 32, 16 or 8; 0 is 32) a SIMD group holds 32 / P values and lane l
// of a value loads rows l, l + P, ...: fewer threads, more loads each, the same order. R a multiple of P. The
// grid is G * H * P threads a position.
// p: H, R, c, xoff, moff, -, xstride, mstride, -, G, nq, P
kernel void ikctlogw(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                     device const float *hid [[buffer(2)]], device const float *gf [[buffer(3)]],
                     device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]], uint li [[thread_index_in_simdgroup]]) {
  uint H = p[0], R = p[1], G = p[9], P = p[11] == 0u ? 32u : p[11];
  uint e = t / P, l = li % P, v = e / H, i = e % H, bi = v / G, gy = v % G, c = p[2] + gy;
  float gain = 0, forget = 0;
  for (uint r0 = 0; r0 < R; r0 += P) {
    uint r = r0 + l;
    uint row = (c * R + r) * 2 * H;
    float h1 = hid[v * R + r];
    float g1 = gf[row + i];
    float f1 = gf[row + H + i];
    for (uint d = 0; d < P; d++) {
      float hd = simd_shuffle_down(h1, ushort(d));
      float gd = simd_shuffle_down(g1, ushort(d));
      float fd = simd_shuffle_down(f1, ushort(d));
      if (l == 0u) {
        gain += hd * gd;
        forget += hd * fd;
      }
    }
  }
  if (l == 0u) {
    float val = x[p[3] + min(gy, p[10] - 1u) * H + bi * p[6] + i];
    out[v * H + i] = val - tanh(forget) * val + tanh(gain) * msg[p[4] + gy * H + bi * p[7] + i];
  }
}

// ikattvm for one position, the keys in ranges so the walk is many threadgroups: group y is (range c, kv head
// g), its keys c * R .. (c + 1) * R (R a multiple of 64), its result part[c][g * 8 + i][d]. p: D, kv width, S2,
// J0, ring, R, KT, KT64, kv heads
kernel void ikattvm1(device float *sc [[buffer(0)]], device const float *vc [[buffer(1)]],
                    device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], KH = p[8], g = tg.y % KH, c = tg.y / KH, rows = KH * 8u;
  uint k0 = c * p[5], k1 = min(k0 + p[5], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(c) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, g * 8);
  auto a0 = A.slice(0, g * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, g * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// ikattqm1 with the key cache as the product's second operand where a tile's 64 keys lie whole in the cache
// (task #1037, XO_INK_FUSE bit 131072): no copy through threadgroup memory and no barriers for those tiles; a
// tile that wraps the ring or holds the tail is copied as before. p as ikattqm1's.
kernel void ikattqm1d(device float *q [[buffer(0)]], device float *kc [[buffer(1)]],
                     device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], g = tg.y, rows = p[7] * 8u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> KD(kc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  auto a0 = A.slice(0, tg.y * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint j0 = tg.x * 64, r0 = (p[3] + j0) % p[4];
  bool whole = j0 + 64u <= p[6] && r0 + 64u <= p[4];
  for (uint kk = 0; kk < D; kk += 64) {
    auto mA = A.slice(kk, tg.y * 8);
    if (whole) {
      auto mB = KD.slice(g * D + kk, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = j0 + r;
        threadgroup float *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device float *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// ikattvm1 with the value cache as the product's second operand for the steps whose 64 keys lie whole in the
// cache (task #1037, XO_INK_FUSE bit 131072); a step that wraps the ring or holds the tail is copied as before.
// p as ikattvm1's.
kernel void ikattvm1d(device float *sc [[buffer(0)]], device float *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], KH = p[8], g = tg.y % KH, c = tg.y / KH, rows = KH * 8u;
  uint k0 = c * p[5], k1 = min(k0 + p[5], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(c) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, g * 8);
  auto a0 = A.slice(0, g * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    auto mA = A.slice(kk, g * 8);
    uint r0 = (p[3] + kk) % p[4];
    if (kk + 64u <= p[6] && r0 + 64u <= p[4]) {
      auto mB = VD.slice(g * D + tg.x * 64, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
        threadgroup float *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device float *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// out[h * D + d] = sigmoid(gate) * the ranges' sum, in order. A thread a (head, d). p: D, heads a kv head,
// kv heads, ranges, gateoff
kernel void ikattvr2(device const float *part [[buffer(0)]], device const float *gate [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint D = p[0], per = p[1], KH = p[2], h = t / D, d = t % D, row = (h / per) * 8u + h % per;
  float a = 0;
  for (uint c = 0; c < p[3]; c++) a += part[(ulong(c) * KH * 8u + row) * D + d];
  out[t] = a / (1.0f + exp(-gate[p[4] + t]));
}

// The batched read's dense products by MetalPerformancePrimitives' matmul2d (task #1020; as qwen.metal's QW_MM):
// c [n positions, rows] (from element p[3]) = a [n, K] (from p[4]) times the rows of w [rows, K] (from p[5]),
// float32 throughout; tiles of 32 positions by 64 rows, 128 threads. ikmmx is exact; ikmmr is matmul2d's relaxed
// precision (MLX's mode), measured and never the default (decision 0287). p: n, rows, K, c's, a's and w's offsets.
kernel void ikmmx(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
kernel void ikmmr(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}

// ikmmx without the unpacked copy (as gemma.metal's qmmp_n): a threadgroup is a tile of 64 rows by 32 positions; for
// each 64 columns it unpacks the tile's 4,096 weights into threadgroup memory (a thread 8 words) and adds their
// products into matmul2d's cooperative tensor, stored at the end. The unpack is 1/32 of a tile's products, so the
// form also suits a matrix used by few positions (the experts). Exact precision. Rows past the matrix count as
// zero. p: n (a multiple of 32), rows (a multiple of 64), K (a multiple of 64), the first row, the matrix's rows
// from it.
kernel void ikqmm8(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                   device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 8; q++) {
      uint wi = lid * 8 + q, r = wi / 16, wc = wi % 16;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (row0 + r < p[4]) {
        ulong row = ulong(p[3]) + row0 + r;
        uint v = w[row * (k / 4) + kk / 4 + wc];
        ulong grp = row * (k / 64) + kk / 64;
        float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
        o[0] = float(v & 255u) * sc + bs; o[1] = float((v >> 8) & 255u) * sc + bs;
        o[2] = float((v >> 16) & 255u) * sc + bs; o[3] = float(v >> 24) * sc + bs;
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// A dense matrix's rows p[1] up unpacked to float32 for ikmmx: a thread a word of 4 weights, each its byte times
// the group's scale plus its bias (iklin8 adds scale * byte * x and bias * x apart: the same value, rounded
// otherwise). p: K, the first row.
kernel void ikdeq8(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64;
  ulong row = ulong(p[1]) + g / words;
  uint i = g % words, v = w[row * words + i];
  float sc = ikbf(s[row * groups + i / 16]), bs = ikbf(b[row * groups + i / 16]);
  device float *o = out + ulong(g) * 4;
  o[0] = float(v & 255u) * sc + bs; o[1] = float((v >> 8) & 255u) * sc + bs;
  o[2] = float((v >> 16) & 255u) * sc + bs; o[3] = float(v >> 24) * sc + bs;
}

// out[doff + b * dstride + i] = src[soff + b * sstride + i] for i under n. A thread a value.
// p: soff, doff, n, sstride, dstride
kernel void ikcopy(device const float *src [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint bi = t / p[2], i = t % p[2];
  out[p[1] + bi * p[4] + i] = src[p[0] + bi * p[3] + i];
}

static inline float iksitu(float gate, float up) {
  return 4.0f * tanh(gate * 0.25f) / (1.0f + exp(-gate)) * 25.0f * tanh(up * 0.04f);
}

// One row of 4 bit floating point codes (low nibble first in the words, a one byte scale a block of 16) times
// x: the lane's share (blocks lane, lane + 32, ...). K values a row.
// (one block of 16 codes times 16 values, scaled: the one place this product is written, so the kernels a
// (position, pick) and the kernels by expert make the same sums to the last bit)
// A block's 16 codes as floats, read once for a batch (the grouped expert kernels: every user of the expert
// multiplies the same 16 values), and the block's product in ikfpblk's order.
#define IKFPDEC(c, v0, v1) float c[16]; for (uint n_ = 0; n_ < 8; n_++) { c[n_] = ikfp4(((v0) >> (4u * n_)) & 15u); c[8 + n_] = ikfp4(((v1) >> (4u * n_)) & 15u); }
static inline float ikfpdot(const thread float *c, float es, const device float *y) {
  float d = 0;
  for (uint n = 0; n < 8; n++) d += c[n] * y[n] + c[8 + n] * y[8 + n];
  return es * d;
}

static inline float ikfpblk(uint v0, uint v1, float es, const device float *y) {
  float d = 0;
  for (uint n = 0; n < 8; n++) {
    d += ikfp4((v0 >> (4u * n)) & 15u) * y[n] + ikfp4((v1 >> (4u * n)) & 15u) * y[8 + n];
  }
  return es * d;
}
static inline float ikfpdot(const device uint *w, const device uchar *s, const device float *x, uint K, uint lane) {
  float acc = 0;
  for (uint bl = lane; bl < K / 16; bl += 32) {
    acc += ikfpblk(w[bl * 2], w[bl * 2 + 1], ike4m3(uint(s[bl])), x + bl * 16);
  }
  return acc;
}
// (a pick's part of a position's sum, written once for the same reason)
static inline float ikpick(float wt, float sc, float g, float d) { return wt * sc * g / 2688.0f * d; }

// The picked experts' gate and up rows and their activation, floating point codes (layers 0..19): row 2i of an
// expert is gate i, row 2i + 1 up i. h[(b * picks + pick) * I + i]. A SIMD group a (position, pick, i).
// p: H, I, xoff, picks, xstride, b0 (the dispatch's first position)
kernel void ikx13f(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                   device const uint *idx [[buffer(4)]], device float *h [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], bi = p[5] + t.y / (NP * I), pick = (t.y / I) % NP, i = t.y % I, e = idx[bi * 32 + pick];
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device float *xr = x + p[2] + bi * p[4];
  float g = simd_sum(ikfpdot(w + row * (H / 8), s + row * (H / 16), xr, H, t.x));
  float u = simd_sum(ikfpdot(w + (row + 1) * (H / 8), s + (row + 1) * (H / 16), xr, H, t.x));
  float k = gs[e] / 2688.0f;
  if (t.x == 0) h[(bi * NP + pick) * I + i] = iksitu(g * k, u * k);
}

// The picked experts' down rows and the weighted sum, floating point codes: out[b * H + r] = sum over the picks
// of the pick's weight * (row r of the expert's w2) . h[pick] (wt[b * 32..] holds the picks' scores: a pick's
// weight is its score / (their sum + 1e-20) * the scale). A SIMD group a (position, row).
// p: H, I, picks, the weights' scale
kernel void ikx2f(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                  device const float *gs [[buffer(2)]], device const float *h [[buffer(3)]],
                  device const uint *idx [[buffer(4)]], device const float *wt [[buffer(5)]],
                  device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[2], bi = t.y / H, r = t.y % H;
  float tot = 0;
  for (uint pick = 0; pick < NP; pick++) tot += wt[bi * 32 + pick];
  float sc = as_type<float>(p[3]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < NP; pick++) {
    uint e = idx[bi * 32 + pick];
    ulong row = ulong(e) * H + r;
    // (a pick's product is summed over the lanes first, then the picks are added in order: the same sums as
    // the grouped kernels below make, so a token is the same alone and in a batch)
    float d = simd_sum(ikfpdot(w + row * (I / 8), s + row * (I / 16), h + (bi * NP + pick) * I, I, t.x));
    acc += ikpick(wt[bi * 32 + pick], sc, gs[e], d);
  }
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

// ikx13f for the affine experts (layers 20..23). p: H, I, xoff, picks, xstride, b0
kernel void ikx13a(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                   device const uint *idx [[buffer(4)]], device float *h [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], bi = p[5] + t.y / (NP * I), pick = (t.y / I) % NP, i = t.y % I, e = idx[bi * 32 + pick];
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device float *xr = x + p[2] + bi * p[4];
  float g = simd_sum(ika4dot(w + row * (H / 8), s + row * (H / 64), b + row * (H / 64), xr, H, t.x));
  float u = simd_sum(ika4dot(w + (row + 1) * (H / 8), s + (row + 1) * (H / 64), b + (row + 1) * (H / 64), xr, H, t.x));
  if (t.x == 0) h[(bi * NP + pick) * I + i] = iksitu(g, u);
}

// ikx2f for the affine experts. p: H, I, picks, the weights' scale
kernel void ikx2a(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *h [[buffer(3)]],
                  device const uint *idx [[buffer(4)]], device const float *wt [[buffer(5)]],
                  device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[2], bi = t.y / H, r = t.y % H;
  float tot = 0;
  for (uint pick = 0; pick < NP; pick++) tot += wt[bi * 32 + pick];
  float sc = as_type<float>(p[3]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < NP; pick++) {
    ulong row = ulong(idx[bi * 32 + pick]) * H + r;
    float d = simd_sum(ika4dot(w + row * (I / 8), s + row * (I / 64), b + row * (I / 64), h + (bi * NP + pick) * I, I, t.x));
    acc += wt[bi * 32 + pick] * sc * d;
  }
  if (t.x == 0) out[t.y] = acc;
}

// The experts by expert, for a batch (task #1012): each expert's weights are read once and used for every
// position that picked it. ikusers lists an expert's users; the gate/up kernel and the down kernel run a SIMD
// group a (expert, row) over that list; ikxsum adds a position's picks. The sums are those of the kernels a
// (position, pick) above, in the same order, so a position's result does not depend on its batch.

// users[e * IKU] = how many of the batch's picks are expert e, then that many entries b * 32 + pick, in the
// order of b, then pick. A SIMD group an expert (task #1020: a thread an expert walked the batch's 4,096 picks
// alone, 357 us a run of a 512-position batch, 3% of a read): each lane counts its share of the positions
// (lane 0 the first, in order), the lanes before it give its place, and it writes its own. p: nb, picks
kernel void ikusers(device const uint *idx [[buffer(0)]], device uint *users [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]]) {
  threadgroup uint cnt[32];
  uint e = t.y, nb = p[0], per = (nb + 31u) / 32u, b0 = min(tid * per, nb), b1 = min(b0 + per, nb);
  uint n = 0;
  for (uint bi = b0; bi < b1; bi++) {
    for (uint pick = 0; pick < p[1]; pick++) {
      if (idx[bi * 32 + pick] == e) n++;
    }
  }
  cnt[tid] = n;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  uint base = 0;
  for (uint i = 0; i < tid; i++) base += cnt[i];
  uint k = 0;
  for (uint bi = b0; bi < b1; bi++) {
    for (uint pick = 0; pick < p[1]; pick++) {
      if (idx[bi * 32 + pick] == e) users[e * IKU + 1 + base + k++] = bi * 32 + pick;
    }
  }
  if (tid == 31u) users[e * IKU] = base + n;
}

// ikx13f by expert: h[(b * picks + pick) * I + i] for every user of expert e. A SIMD group an (expert, i).
// p: H, I, xoff, picks, xstride
// (Tried and removed, task #1035: ikx13f and ikx2f with a thread a block of 16 codes, each lane's sum added
// block by block from threadgroup memory. On the model it was 5.7 ms a token SLOWER, 60.6 to 45.1 tokens a
// second: 3 million threads a step, a barrier each. And not the same bits, a stream 2.9e-7 of its norm apart
// at step 13, though a unit test on made-up rows passed: a block's value went through memory before it was
// added, where ikfpdot adds it in a register, and Metal's default math may fuse that add with the block's last
// product. A sum is only the same when the adds are written as the old kernel writes them.)
kernel void ikx13fg(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], e = t.y / I, i = t.y % I, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device uint *wg = w + row * (H / 8), *wu = w + (row + 1) * (H / 8);
  const device uchar *sg = s + row * (H / 16), *su = s + (row + 1) * (H / 16);
  float ag[IKB], au[IKB];
  for (uint k = 0; k < n; k++) { ag[k] = 0; au[k] = 0; }
  for (uint bl = t.x; bl < H / 16; bl += 32) {
    uint g0 = wg[bl * 2], g1 = wg[bl * 2 + 1], u0 = wu[bl * 2], u1 = wu[bl * 2 + 1];
    float eg = ike4m3(uint(sg[bl])), eu = ike4m3(uint(su[bl]));
    IKFPDEC(cg, g0, g1)
    IKFPDEC(cu, u0, u1)
    for (uint k = 0; k < n; k++) {
      const device float *y = x + p[2] + (users[e * IKU + 1 + k] / 32) * p[4] + bl * 16;
      ag[k] += ikfpdot(cg, eg, y);
      au[k] += ikfpdot(cu, eu, y);
    }
  }
  float kk = gs[e] / 2688.0f;
  for (uint k = 0; k < n; k++) {
    float g = simd_sum(ag[k]), u = simd_sum(au[k]);
    uint us = users[e * IKU + 1 + k];
    if (t.x == 0) h[((us / 32) * NP + us % 32) * I + i] = iksitu(g * kk, u * kk);
  }
}

// The down rows by expert: part[(b * picks + pick) * H + r] = (row r of expert e's w2) . h[b, pick] for every
// user of expert e. A SIMD group an (expert, row). p: H, I, picks
kernel void ikx2fg(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *h [[buffer(2)]], device const uint *users [[buffer(3)]],
                   device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[2], e = t.y / H, r = t.y % H, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * H + r;
  const device uint *wr = w + row * (I / 8);
  const device uchar *sr = s + row * (I / 16);
  float acc[IKB];
  for (uint k = 0; k < n; k++) acc[k] = 0;
  for (uint bl = t.x; bl < I / 16; bl += 32) {
    uint v0 = wr[bl * 2], v1 = wr[bl * 2 + 1];
    float es = ike4m3(uint(sr[bl]));
    IKFPDEC(c, v0, v1)
    for (uint k = 0; k < n; k++) {
      uint us = users[e * IKU + 1 + k];
      acc[k] += ikfpdot(c, es, h + ((us / 32) * NP + us % 32) * I + bl * 16);
    }
  }
  for (uint k = 0; k < n; k++) {
    float d = simd_sum(acc[k]);
    uint us = users[e * IKU + 1 + k];
    if (t.x == 0) part[((us / 32) * NP + us % 32) * H + r] = d;
  }
}

// ikx13fg for the affine experts. p: H, I, xoff, picks, xstride
kernel void ikx13ag(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], e = t.y / I, i = t.y % I, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device uint *wg = w + row * (H / 8), *wu = w + (row + 1) * (H / 8);
  const device ushort *sg = s + row * (H / 64), *su = s + (row + 1) * (H / 64);
  const device ushort *bg = b + row * (H / 64), *bu = b + (row + 1) * (H / 64);
  float ag[IKB], au[IKB];
  for (uint k = 0; k < n; k++) { ag[k] = 0; au[k] = 0; }
  for (uint j = t.x; j < H / 8; j += 32) {
    uint vg = wg[j], vu = wu[j];
    float cg[8], cu[8];
    for (uint m = 0; m < 8; m++) { cg[m] = float((vg >> (4u * m)) & 15u); cu[m] = float((vu >> (4u * m)) & 15u); }
    float s1 = ikbf(sg[j / 8]), b1 = ikbf(bg[j / 8]), s2 = ikbf(su[j / 8]), b2 = ikbf(bu[j / 8]);
    for (uint k = 0; k < n; k++) {
      const device float *y = x + p[2] + (users[e * IKU + 1 + k] / 32) * p[4] + j * 8;
      float dg = 0, du = 0, sum = 0;
      for (uint m = 0; m < 8; m++) { dg += cg[m] * y[m]; sum += y[m]; }
      float sum2 = 0;
      for (uint m = 0; m < 8; m++) { du += cu[m] * y[m]; sum2 += y[m]; }
      ag[k] += s1 * dg + b1 * sum;
      au[k] += s2 * du + b2 * sum2;
    }
  }
  for (uint k = 0; k < n; k++) {
    float g = simd_sum(ag[k]), u = simd_sum(au[k]);
    uint us = users[e * IKU + 1 + k];
    if (t.x == 0) h[((us / 32) * NP + us % 32) * I + i] = iksitu(g, u);
  }
}

// ikx2fg for the affine experts. p: H, I, picks
kernel void ikx2ag(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device const float *h [[buffer(3)]],
                   device const uint *users [[buffer(4)]], device float *part [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[2], e = t.y / H, r = t.y % H, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * H + r;
  const device uint *wr = w + row * (I / 8);
  const device ushort *sr = s + row * (I / 64);
  const device ushort *br = b + row * (I / 64);
  float acc[IKB];
  for (uint k = 0; k < n; k++) acc[k] = 0;
  for (uint j = t.x; j < I / 8; j += 32) {
    uint v = wr[j];
    float c[8];
    for (uint m = 0; m < 8; m++) c[m] = float((v >> (4u * m)) & 15u);
    float s1 = ikbf(sr[j / 8]), b1 = ikbf(br[j / 8]);
    for (uint k = 0; k < n; k++) {
      uint us = users[e * IKU + 1 + k];
      const device float *y = h + ((us / 32) * NP + us % 32) * I + j * 8;
      float d = 0, sum = 0;
      for (uint m = 0; m < 8; m++) { d += c[m] * y[m]; sum += y[m]; }
      acc[k] += s1 * d + b1 * sum;
    }
  }
  for (uint k = 0; k < n; k++) {
    float d = simd_sum(acc[k]);
    uint us = users[e * IKU + 1 + k];
    if (t.x == 0) part[((us / 32) * NP + us % 32) * H + r] = d;
  }
}

// out[b * H + r] = the picks' weighted sum of part (see ikx2f for the weights; gs the experts' floats, or p[4]
// 0 for the affine experts, whose rows need none). A thread a (position, row). p: H, picks, scale, unused, floats
kernel void ikxsum(device const float *part [[buffer(0)]], device const float *gs [[buffer(1)]],
                   device const uint *idx [[buffer(2)]], device const float *wt [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint t [[thread_position_in_grid]]) {
  uint H = p[0], NP = p[1], bi = t / H, r = t % H;
  float tot = 0;
  for (uint pick = 0; pick < NP; pick++) tot += wt[bi * 32 + pick];
  float sc = as_type<float>(p[2]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < NP; pick++) {
    float d = part[(bi * NP + pick) * H + r];
    if (p[4] != 0u) acc += ikpick(wt[bi * 32 + pick], sc, gs[idx[bi * 32 + pick]], d);
    else acc += wt[bi * 32 + pick] * sc * d;
  }
  out[t] = acc;
}

// The floating point experts by matmul2d (task #1020): the batch's picks sorted by expert into slots, an expert's
// users in tiles of IKXM slots (the last tile padded), so every tile multiplies one expert's weights, unpacked in
// the threadgroup as ikqmm8 does. ikxslots numbers the slots, ikxgath gathers the inputs, ikxqf is the product
// (gate and up rows, then the down rows), ikxact the activation, ikxsums a position's sum. The sums' order is
// matmul2d's, so the last bits differ from the kernels above.
#define IKXM 16u
// ikfp4's sixteen values (the tile unpack reads 4,096 codes a tile of 64 columns: a table, not the branches).
constant float IKFP4T[16] = {0.0f, 0.5f, 1.0f, 1.5f, 2.0f, 3.0f, 4.0f, 6.0f, -0.0f, -0.5f, -1.0f, -1.5f, -2.0f, -3.0f, -4.0f, -6.0f};

// A thread an expert: its slots start after those of the experts before it. slotof[b * 32 + pick] = the pick's
// slot; slotb[slot] = b * 32 + pick, or ~0 for padding and for the slots past the last; texp[tile] = its expert,
// ~0 past the last. p: experts, slots (the buffers' room, a multiple of IKXM)
kernel void ikxslots(device const uint *users [[buffer(0)]], device uint *slotof [[buffer(1)]],
                     device uint *slotb [[buffer(2)]], device uint *texp [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint n = users[e * IKU], base = 0;
  for (uint f = 0; f < e; f++) base += (users[f * IKU] + IKXM - 1) / IKXM * IKXM;
  uint nt = (n + IKXM - 1) / IKXM;
  for (uint k = 0; k < nt * IKXM; k++) {
    if (k < n) {
      uint us = users[e * IKU + 1 + k];
      slotof[us] = base + k;
      slotb[base + k] = us;
    } else {
      slotb[base + k] = 0xffffffffu;
    }
  }
  for (uint t = 0; t < nt; t++) texp[base / IKXM + t] = e;
  if (e + 1 == p[0]) {
    for (uint sl = base + nt * IKXM; sl < p[1]; sl++) slotb[sl] = 0xffffffffu;
    for (uint t = base / IKXM + nt; t < p[1] / IKXM; t++) texp[t] = 0xffffffffu;
  }
}

// xg[slot * H + i] = the slot's position's input (0 for padding). A thread a value. p: H, xoff, xstride
kernel void ikxgath(device const float *x [[buffer(0)]], device const uint *slotb [[buffer(1)]],
                    device float *xg [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint sl = t / p[0], i = t % p[0], us = slotb[sl];
  xg[t] = us == 0xffffffffu ? 0.0f : x[p[1] + (us / 32) * p[2] + i];
}

// c [slots, R] = a [slots, K] times the R rows of each tile's expert (4 bit floating point codes, a one byte
// scale a block of 16): a threadgroup a tile of 64 rows by IKXM slots; for each 64 columns its 128 threads
// unpack the tile's 4,096 weights (a thread 4 words) and add their products into the cooperative tensor.
// p: K, R (rows an expert), slots
kernel void ikxqf(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const uchar *s [[buffer(2)]], device const uint *texp [[buffer(3)]],
                  device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint e = texp[tg.y];
  if (e == 0xffffffffu) return;
  uint k = p[0], R = p[1], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(int(IKXM), 64, 64, false, true, IKXRED, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * IKXM);
  auto a0 = A.slice(0, tg.y * IKXM);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      float es = ike4m3(uint(s[row * (k / 16) + kk / 16 + wc / 2]));
      threadgroup float *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = IKFP4T[(v >> (4u * n)) & 15u] * es;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * IKXM);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// The experts' tiles of 64 slots (task #1038, XO_INK_FUSE bit 1048576). A thread an expert: of its nt units of
// IKXM slots (ikxslots' layout) every 4 in a row are one tile of 64: tbig[j] = the tile's first unit, ~0 past
// the last; tsm[unit] = the expert for the units left over (ikxqf's texp for them), ~0 for a unit inside a
// tile of 64 and past the last. p: experts, slots
kernel void ikxtiles(device const uint *users [[buffer(0)]], device uint *tbig [[buffer(1)]],
                     device uint *tsm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint e [[thread_position_in_grid]]) {
  uint n = users[e * IKU], base = 0, bbase = 0;
  for (uint f = 0; f < e; f++) {
    uint nf = (users[f * IKU] + IKXM - 1) / IKXM;
    base += nf;
    bbase += nf / 4u;
  }
  uint nt = (n + IKXM - 1) / IKXM, nbig = nt / 4u;
  for (uint j = 0; j < nbig; j++) tbig[bbase + j] = base + 4u * j;
  for (uint t = 0; t < nt; t++) tsm[base + t] = t < nbig * 4u ? 0xffffffffu : e;
  if (e + 1 == p[0]) {
    for (uint j = bbase + nbig; j < p[1] / (4u * IKXM); j++) tbig[j] = 0xffffffffu;
    for (uint t = base + nt; t < p[1] / IKXM; t++) tsm[t] = 0xffffffffu;
  }
}

// ikxqf for a tile of 64 slots of one expert (task #1038, XO_INK_FUSE bit 1048576): the tile's first unit from
// tbig, its expert from texp; the 64 x 64 weights of a step unpacked once for 64 slots. p as ikxqf's.
kernel void ikxqf64(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                    device const uchar *s [[buffer(2)]], device const uint *texp [[buffer(3)]],
                    device float *c [[buffer(4)]], device const uint *tbig [[buffer(5)]],
                    constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint u0 = tbig[tg.y];
  if (u0 == 0xffffffffu) return;
  uint e = texp[u0];
  uint k = p[0], R = p[1], row0 = tg.x * 64, sl0 = u0 * IKXM;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, IKXRED, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, sl0);
  auto a0 = A.slice(0, sl0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      float es = ike4m3(uint(s[row * (k / 16) + kk / 16 + wc / 2]));
      threadgroup float *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = IKFP4T[(v >> (4u * n)) & 15u] * es;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, sl0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// (Tried with the tiles of 64 and removed, tasks #1038 and #1043, all with ikxqf's bits on the model: the unpack
// staged in two threadgroup tiles with one barrier a step (the 16,468 token read 11% SLOWER); the weights as an
// input cooperative tensor decoded in registers, which MetalPerformancePrimitives allows for a single SIMD
// group only, so an op a SIMD group (78% slower); the tile as bfloat with float32 inputs (exact, about 5% in
// the single kernel bench: the fast path wants both operands in 16 bits or the reduced flag).
// bench/results/ink-fuse-2026-11-27.md.)
// A measurement switch, off by default (task #1020, XO_INK_XH=1, never the default without the owner's word: xw decision #473): the
// floating point experts' products in half precision, as mlx-lm computes this model. A tile's weights are exact
// in half (a 4 bit code times an E4M3 scale has at most 5 significant bits); the inputs are rounded to half
// (ikxgathh, and ikxacth for the activations); the sums are matmul2d's from half operands into float32.
kernel void ikxqfh(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const uchar *s [[buffer(2)]], device const uint *texp [[buffer(3)]],
                  device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKH16 wt[64 * 64];
  uint e = texp[tg.y];
  if (e == 0xffffffffu) return;
  uint k = p[0], R = p[1], row0 = tg.x * 64;
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup IKH16, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(int(IKXM), 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * IKXM);
  auto a0 = A.slice(0, tg.y * IKXM);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      float es = float(ikxn_e4m3(s[row * (k / 16) + kk / 16 + wc / 2]));
      threadgroup IKH16 *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = static_cast<IKH16>(es * float(ikxn_fp4(uchar((v >> (4u * n)) & 15u))));
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * IKXM);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// ikxgath into half. p: H, xoff, xstride
kernel void ikxgathh(device const float *x [[buffer(0)]], device const uint *slotb [[buffer(1)]],
                     device IKH16 *xg [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint t [[thread_position_in_grid]]) {
  uint sl = t / p[0], i = t % p[0], us = slotb[sl];
  xg[t] = us == 0xffffffffu ? IKH16(0.0f) : IKH16(x[p[1] + (us / 32) * p[2] + i]);
}

// ikxact into half. p: I, floats
kernel void ikxacth(device const float *c [[buffer(0)]], device const float *gs [[buffer(1)]],
                    device const uint *texp [[buffer(2)]], device IKH16 *h [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint I = p[0], sl = t / I, i = t % I, e = texp[sl / IKXM];
  if (e == 0xffffffffu) { h[t] = IKH16(0.0f); return; }
  float k = p[1] != 0u ? gs[e] / 2688.0f : 1.0f;
  h[t] = IKH16(iksitu(c[ulong(sl) * 2 * I + 2 * i] * k, c[ulong(sl) * 2 * I + 2 * i + 1] * k));
}

// ikxqf for the affine experts (layers 20..23): 4 bit codes, code * scale + bias a group of 64 (bf16).
// p: K, R, slots
kernel void ikxqa(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device const uint *texp [[buffer(4)]], device float *c [[buffer(5)]],
                  constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint e = texp[tg.y];
  if (e == 0xffffffffu) return;
  uint k = p[0], R = p[1], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(int(IKXM), 64, 64, false, true, IKXRED, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * IKXM);
  auto a0 = A.slice(0, tg.y * IKXM);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      ulong grp = row * (k / 64) + kk / 64;
      float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
      threadgroup float *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = float((v >> (4u * n)) & 15u) * sc + bs;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * IKXM);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// ikxqa for a tile of 64 slots of one expert (task #1043, XO_INK_FUSE bit 16777216): the tile's first unit from
// ikxtiles' tbig, its expert from texp; a step's 64 x 64 weights unpacked once for 64 slots. p as ikxqa's.
kernel void ikxqa64(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                    device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                    device const uint *texp [[buffer(4)]], device float *c [[buffer(5)]],
                    device const uint *tbig [[buffer(6)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint u0 = tbig[tg.y];
  if (u0 == 0xffffffffu) return;
  uint e = texp[u0];
  uint k = p[0], R = p[1], row0 = tg.x * 64, sl0 = u0 * IKXM;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, IKXRED, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, sl0);
  auto a0 = A.slice(0, sl0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      ulong grp = row * (k / 64) + kk / 64;
      float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
      threadgroup float *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = float((v >> (4u * n)) & 15u) * sc + bs;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, sl0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// h[slot * I + i] = the activation of the slot's gate i (row 2i of c) and up i (row 2i + 1), each times the
// expert's float / 2688 (p[1] 0: the affine experts, which have none). A thread a value. p: I, floats
kernel void ikxact(device const float *c [[buffer(0)]], device const float *gs [[buffer(1)]],
                   device const uint *texp [[buffer(2)]], device float *h [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint I = p[0], sl = t / I, i = t % I, e = texp[sl / IKXM];
  if (e == 0xffffffffu) { h[t] = 0; return; }
  float k = p[1] != 0u ? gs[e] / 2688.0f : 1.0f;
  h[t] = iksitu(c[ulong(sl) * 2 * I + 2 * i] * k, c[ulong(sl) * 2 * I + 2 * i + 1] * k);
}

// ikxsum over the slots: out[b * H + r] = the picks' weighted sum of part[slotof[b * 32 + pick] * H + r].
// A thread a (position, row). p: H, picks, scale, floats (0 for the affine experts)
kernel void ikxsums(device const float *part [[buffer(0)]], device const float *gs [[buffer(1)]],
                    device const uint *idx [[buffer(2)]], device const float *wt [[buffer(3)]],
                    device const uint *slotof [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint H = p[0], NP = p[1], bi = t / H, r = t % H;
  float tot = 0;
  for (uint pick = 0; pick < NP; pick++) tot += wt[bi * 32 + pick];
  float sc = as_type<float>(p[2]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < NP; pick++) {
    float d = part[ulong(slotof[bi * 32 + pick]) * H + r];
    if (p[3] != 0u) acc += ikpick(wt[bi * 32 + pick], sc, gs[idx[bi * 32 + pick]], d);
    else acc += wt[bi * 32 + pick] * sc * d;
  }
  out[t] = acc;
}

// The mix over depth for one query a threadgroup of IKW, whole: the scores states[i] . query / sqrt(H), their
// softmax, the weighted sum of the states, and (unless raw) its RMS norm times the bf16 weights w. Group y of a
// position takes query qoff + y and writes at ooff + b * ostride + y * H; the position's states are at
// soff + b * sstride. At most 8 states. p: H, n, soff, qoff, ooff, eps, weights, raw, queries, sstride, ostride
kernel void ikmixq(device const float *st [[buffer(0)]], device const float *q [[buffer(1)]],
                   device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[8 * IKG];
  threadgroup float part2[IKG];
  uint H = p[0], n = p[1], bi = t.y / p[8], y = t.y % p[8];
  const device float *qq = q + p[3] + y * H;
  const device float *s0 = st + p[2] + bi * p[9];
  device float *o = out + p[4] + bi * p[10] + y * H;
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

// A core layer's message gate, the 64 numbers a position, from the input and the message as they are (each is
// normalised here): hid[b * R + r] = sum over i of x[i] / rms(x) * down[c][0][i][r] + msg[i] / rms(msg) *
// down[c][1][i][r]. A threadgroup of IKW a (position, number). p: H, R, c, xoff, moff, eps, xstride, mstride
kernel void ikctlh2(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const float *down [[buffer(2)]], device float *hid [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                    uint li [[thread_index_in_simdgroup]]) {
  threadgroup float px[IKG];
  threadgroup float pm[IKG];
  threadgroup float pa[IKG];
  uint H = p[0], R = p[1], c = p[2], bi = t.y / R, y = t.y % R;
  const device float *xr = x + p[3] + bi * p[6];
  const device float *mr = msg + p[4] + bi * p[7];
  float sx = 0, sm = 0;
  for (uint i = tid; i < H; i += IKW) {
    float a = xr[i], b = mr[i];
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
    a += xr[i] * rx * down[((c * 2) * H + i) * R + y] + mr[i] * rm * down[((c * 2 + 1) * H + i) * R + y];
  }
  a = simd_sum(a);
  if (li == 0) pa[sg] = a;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float tot = 0;
    for (uint g = 0; g < IKG; g++) tot += pa[g];
    hid[t.y] = tot;
  }
}

// ikctlh2 for a batch by matmul2d (task #1020): ikctln makes each position's two norms once and writes the
// normalized stream and message side by side, xn[b * 2H + i] and xn[b * 2H + H + i]; ikmmn multiplies them with
// the gate's down block [2H, R] as it lies (the right side not transposed), exact precision.
// A threadgroup of IKW a position. p: H, xoff, moff, eps, xstride, mstride
kernel void ikctln(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                   device float *xn [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float px[IKG];
  threadgroup float pm[IKG];
  uint H = p[0], bi = t.y;
  const device float *xr = x + p[1] + bi * p[4];
  const device float *mr = msg + p[2] + bi * p[5];
  float sx = 0, sm = 0;
  for (uint i = tid; i < H; i += IKW) {
    float a = xr[i], b = mr[i];
    sx += a * a;
    sm += b * b;
  }
  sx = simd_sum(sx);
  sm = simd_sum(sm);
  if (li == 0) { px[sg] = sx; pm[sg] = sm; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tx = 0, tm = 0;
  for (uint g = 0; g < IKG; g++) { tx += px[g]; tm += pm[g]; }
  float rx = rsqrt(tx / float(H) + as_type<float>(p[3]));
  float rm = rsqrt(tm / float(H) + as_type<float>(p[3]));
  device float *o = xn + ulong(bi) * 2 * H;
  for (uint i = tid; i < H; i += IKW) {
    o[i] = xr[i] * rx;
    o[H + i] = mr[i] * rm;
  }
}
// c [n, rows] (from element p[3]) = a [n, K] (from p[4]) times w [K, rows] (from p[5]): tiles of 32 positions by
// 64 rows, 128 threads. p: n, rows, K, c's, a's and w's offsets.
kernel void ikmmn(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                  device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
// ikmmn in tiles of 32 positions by 16 rows (task #1033, XO_INK_FUSE bit 4096): for the gates' hidden numbers
// the product has 64 rows and 4,608 inner terms, one tile column and so 16 threadgroups for 512 positions;
// tiles of 16 rows make 4 times as many. rows a multiple of 16. p as ikmmn's.
kernel void ikmmn16(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                  device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 16, static_cast<int>(dynamic_extent), false, false, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(tg.x * 16, 0);
  auto mC = C.slice(tg.x * 16, tg.y * 32);
  op.run(mA, mB, mC);
}

// The message gate's result (a thread a value: the 128 terms a value over one SIMD group took 6 times a whole
// token's time, measured; the norm after it is ikrms's): out = x - tanh(forget) * x + tanh(gain) * msg, gain[i]
// = sum over r of hid[b * R + r] * gf[c][r][i], forget from the columns H... A thread a (position, value).
// p: H, R, c, xoff, moff, ooff, xstride, mstride, ostride
kernel void ikctlo(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                   device const float *hid [[buffer(2)]], device const float *gf [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint t [[thread_position_in_grid]]) {
  uint H = p[0], R = p[1], c = p[2], bi = t / H, i = t % H;
  float gain = 0, forget = 0;
  for (uint r = 0; r < R; r++) {
    uint row = (c * R + r) * 2 * H;
    gain += hid[bi * R + r] * gf[row + i];
    forget += hid[bi * R + r] * gf[row + H + i];
  }
  float v = x[p[3] + bi * p[6] + i];
  out[p[5] + bi * p[8] + i] = v - tanh(forget) * v + tanh(gain) * msg[p[4] + bi * p[7] + i];
}

// (the values a thread of ikrmsmixq keeps: H up to IKGV * IKW)
#define IKGV 16u
// The stream's norm and the mix over depth that reads it as one dispatch (task #1030): ikrms without weights
// on x, then ikmixq whose last state (n - 1) is that norm, each sum in the order the two kernels make it. A
// thread keeps the normalised values of its own lanes (tid, tid + IKW, ...: at most IKGV), which are the ones
// its lanes of the mix read; group 0 of a position also writes them to the states' row n - 1, where later
// mixes read them (the other groups of the position read rows 0 to n - 2 of st only). Query y's result gets
// the bf16 weights w, w1 or w2 (bit y of `weights`) unless raw.
// p: H, n, soff, qoff, ooff, eps, weights, raw, queries, sstride, ostride, xoff, xstride
kernel void ikrmsmixq(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                      device const float *q [[buffer(2)]], device const ushort *w [[buffer(3)]],
                      device const ushort *w1 [[buffer(4)]], device const ushort *w2 [[buffer(5)]],
                      device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                      uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pn[IKG];
  threadgroup float part[8 * IKG];
  threadgroup float part2[IKG];
  uint H = p[0], n = p[1], bi = t.y / p[8], y = t.y % p[8];
  const device float *xr = x + p[11] + bi * p[12];
  device float *s0 = st + p[2] + bi * p[9];
  float ss0 = 0;
  for (uint i = tid; i < H; i += IKW) ss0 += xr[i] * xr[i];
  ss0 = simd_sum(ss0);
  if (li == 0) pn[sg] = ss0;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot0 = 0;
  for (uint g = 0; g < IKG; g++) tot0 += pn[g];
  float r0 = rsqrt(tot0 / float(H) + as_type<float>(p[5]));
  float nv[IKGV];
  uint k = 0;
  for (uint i = tid; i < H; i += IKW) {
    float v = xr[i] * r0 * 1.0f;
    nv[k++] = v;
    if (y == 0u) s0[(n - 1u) * H + i] = v;
  }
  const device float *qq = q + p[3] + y * H;
  device float *o = out + p[4] + bi * p[10] + y * H;
  for (uint i = 0; i < n; i++) {
    float a = 0;
    k = 0;
    for (uint d = tid; d < H; d += IKW) {
      float sv = i == n - 1u ? nv[k] : s0[i * H + d];
      k++;
      a += sv * qq[d];
    }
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
  k = 0;
  for (uint d = tid; d < H; d += IKW) {
    float v = 0;
    for (uint i = 0; i < n; i++) v += sc[i] * (i == n - 1u ? nv[k] : s0[i * H + d]);
    k++;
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
  const device ushort *wy = y == 0u ? w : (y == 1u ? w1 : w2);
  bool weighted = ((p[6] >> y) & 1u) != 0u;
  for (uint d = tid; d < H; d += IKW) o[d] = o[d] * r * (weighted ? ikbf(wy[d]) : 1.0f);
}

// ikrmsmixq with four threads a lane (task #1035, XO_INK_FUSE bit 65536): a threadgroup of 1,024 threads a
// (position, query), SIMD group 4 * g + j being part j of ikrmsmixq's SIMD group g, with the same lanes. A lane
// of ikrmsmixq makes, one after another, its H / 256 products of each of the n states and then its H / 256
// values of the weighted sum, each a sum over the states (about 150 loads in a row at 8 states). Here part j
// of a lane makes the scores' sums of the states j, j + 4 (each sum whole, in its order, then the same
// simd_sum, the lanes being ikrmsmixq's) and the lane's values j, j + 4, ... of the weighted sum (each a whole
// sum over the states); the values go to threadgroup memory, where part 0 adds the lane's squares in the old
// order for the norm. The same values in every bit. p and the buffers as ikrmsmixq's.
kernel void ikrmsmixqw(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                       device const float *q [[buffer(2)]], device const ushort *w [[buffer(3)]],
                       device const ushort *w1 [[buffer(4)]], device const ushort *w2 [[buffer(5)]],
                       device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                       uint2 t [[thread_position_in_grid]],
                       uint sg [[simdgroup_index_in_threadgroup]], uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pn[IKG];
  threadgroup float part[8 * IKG];
  threadgroup float part2[IKG];
  threadgroup float vv[IKW * IKGV];
  uint H = p[0], n = p[1], bi = t.y / p[8], y = t.y % p[8];
  uint og = sg / 4u, j = sg % 4u, L = og * 32u + li;
  const device float *xr = x + p[11] + bi * p[12];
  device float *s0 = st + p[2] + bi * p[9];
  float ss0 = 0;
  if (j == 0u) {
    for (uint i = L; i < H; i += IKW) ss0 += xr[i] * xr[i];
  }
  ss0 = simd_sum(ss0);
  if (j == 0u && li == 0u) pn[og] = ss0;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot0 = 0;
  for (uint g = 0; g < IKG; g++) tot0 += pn[g];
  float r0 = rsqrt(tot0 / float(H) + as_type<float>(p[5]));
  float nv[IKGV];
  uint k = 0;
  for (uint i = L; i < H; i += IKW) {
    float v = xr[i] * r0 * 1.0f;
    nv[k++] = v;
    if (y == 0u && j == 0u) s0[(n - 1u) * H + i] = v;
  }
  const device float *qq = q + p[3] + y * H;
  device float *o = out + p[4] + bi * p[10] + y * H;
  for (uint i = j; i < n; i += 4u) {
    float a = 0;
    k = 0;
    for (uint d = L; d < H; d += IKW) {
      float sv = i == n - 1u ? nv[k] : s0[i * H + d];
      k++;
      a += sv * qq[d];
    }
    a = simd_sum(a);
    if (li == 0u) part[i * IKG + og] = a;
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
  for (uint kk = j; L + IKW * kk < H; kk += 4u) {
    uint d = L + IKW * kk;
    float v = 0;
    for (uint i = 0; i < n; i++) v += sc[i] * (i == n - 1u ? nv[kk] : s0[i * H + d]);
    v /= sum;
    o[d] = v;
    vv[L * IKGV + kk] = v;
  }
  if (p[7] != 0) return;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float ss = 0;
  if (j == 0u) {
    k = 0;
    for (uint d = L; d < H; d += IKW) {
      float v = vv[L * IKGV + k];
      k++;
      ss += v * v;
    }
  }
  ss = simd_sum(ss);
  if (j == 0u && li == 0u) part2[og] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < IKG; g++) tot += part2[g];
  float r = rsqrt(tot / float(H) + as_type<float>(p[5]));
  const device ushort *wy = y == 0u ? w : (y == 1u ? w1 : w2);
  bool weighted = ((p[6] >> y) & 1u) != 0u;
  for (uint kk = j; L + IKW * kk < H; kk += 4u) {
    uint d = L + IKW * kk;
    o[d] = vv[L * IKGV + kk] * r * (weighted ? ikbf(wy[d]) : 1.0f);
  }
}

// A layer step's three message gates side by side (task #1030): ikctlh2, ikctlo and ikrms as they are, a
// thread doing what it does there, with the G gates of a position as G rows of the grid, so the three chains of
// three dispatches are three dispatches. Row v = position * G + y is gate c + y: its stream is query
// min(y, nq - 1) of x (H apart), its message is y * H further on, its hidden numbers are hid's row v and its
// values ct's row v. (One threadgroup doing a gate's three steps serially was tried first and ran 4.5 times
// as long as the chain: a thread's own run is what costs, gotchas/metal-thread-walks-its-own-run.md.)
// p: H, R, c, xoff, moff, eps, xstride, mstride, G, nq
kernel void ikctlh2g(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                     device const float *down [[buffer(2)]], device float *hid [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]],
                     uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                     uint li [[thread_index_in_simdgroup]]) {
  threadgroup float px[IKG];
  threadgroup float pm[IKG];
  threadgroup float pa[IKG];
  uint H = p[0], R = p[1], G = p[8], v = t.y / R, y = t.y % R, bi = v / G, gy = v % G, c = p[2] + gy;
  const device float *xr = x + p[3] + min(gy, p[9] - 1u) * H + bi * p[6];
  const device float *mr = msg + p[4] + gy * H + bi * p[7];
  float sx = 0, sm = 0;
  for (uint i = tid; i < H; i += IKW) {
    float a = xr[i], b = mr[i];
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
    a += xr[i] * rx * down[((c * 2) * H + i) * R + y] + mr[i] * rm * down[((c * 2 + 1) * H + i) * R + y];
  }
  a = simd_sum(a);
  if (li == 0) pa[sg] = a;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float tot = 0;
    for (uint g = 0; g < IKG; g++) tot += pa[g];
    hid[t.y] = tot;
  }
}

// ikctlo for the gates side by side: a thread a (row, value), the result in out's row v. (The table laid out
// by value, a thread's 2 * R numbers together, was tried twice and lost about 5% of a token each time:
// neighbouring threads reading neighbouring floats is the good pattern here.)
// p: H, R, c, xoff, moff, -, xstride, mstride, -, G, nq
kernel void ikctlog(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const float *hid [[buffer(2)]], device const float *gf [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint H = p[0], R = p[1], G = p[9], v = t / H, i = t % H, bi = v / G, gy = v % G, c = p[2] + gy;
  float gain = 0, forget = 0;
  for (uint r = 0; r < R; r++) {
    uint row = (c * R + r) * 2 * H;
    gain += hid[v * R + r] * gf[row + i];
    forget += hid[v * R + r] * gf[row + H + i];
  }
  float val = x[p[3] + min(gy, p[10] - 1u) * H + bi * p[6] + i];
  out[v * H + i] = val - tanh(forget) * val + tanh(gain) * msg[p[4] + gy * H + bi * p[7] + i];
}

// ikctlog with each value's two sums split over P threads (task #1030; P a power of two up to 32 that divides
// R): thread e * P + part of value e adds the R / P products of rows part * R / P on, and the P lanes of a value,
// neighbours in one SIMD group, add their parts pairwise (simd_shuffle_xor by 1, 2, 4: ((p0 + p1) + (p2 + p3))
// + ...). A value's sum is therefore made in ANOTHER ORDER than ikctlo's row by row one: the last bits differ,
// on purpose, and this kernel is never a default without a measurement of what that does to the model's
// output. Why: a thread's own run of loads is what a kernel costs (ikctlo: 128 a thread, 24 us a run).
// The grid is G * H * P threads a position, a multiple of 32.
// p: H, R, c, xoff, moff, -, xstride, mstride, -, G, nq, -, P
kernel void ikctlos(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const float *hid [[buffer(2)]], device const float *gf [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint H = p[0], R = p[1], G = p[9], P = p[12];
  uint e = t / P, part = t % P, v = e / H, i = e % H, bi = v / G, gy = v % G, c = p[2] + gy, n = R / P;
  float gain = 0, forget = 0;
  for (uint r = part * n; r < (part + 1u) * n; r++) {
    uint row = (c * R + r) * 2 * H;
    gain += hid[v * R + r] * gf[row + i];
    forget += hid[v * R + r] * gf[row + H + i];
  }
  for (uint s = 1; s < P; s <<= 1) {
    gain += simd_shuffle_xor(gain, ushort(s));
    forget += simd_shuffle_xor(forget, ushort(s));
  }
  if (part == 0u) {
    float val = x[p[3] + min(gy, p[10] - 1u) * H + bi * p[6] + i];
    out[v * H + i] = val - tanh(forget) * val + tanh(gain) * msg[p[4] + gy * H + bi * p[7] + i];
  }
}

// The gate's result from its gain and forget sums made by matmul2d (task #1030, XO_INK_FUSE bit 64, batches):
// gs[b * 2H + i] is position b's gain for value i and gs[b * 2H + H + i] its forget (ikmmn: the hidden numbers
// [positions, R] times the gate's block of gf, [R, 2H] as it lies). out = x - tanh(forget) * x + tanh(gain) *
// msg, ikctlo's rule; the sums are matmul2d's, ANOTHER ORDER than ikctlo's row by row one, so other last bits.
// A thread a (position, value). p: H, xoff, moff, xstride, mstride
kernel void ikctlom(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint H = p[0], bi = t / H, i = t % H;
  float gain = gs[ulong(bi) * 2 * H + i];
  float forget = gs[ulong(bi) * 2 * H + H + i];
  float v = x[p[1] + bi * p[3] + i];
  out[ulong(bi) * H + i] = v - tanh(forget) * v + tanh(gain) * msg[p[2] + bi * p[4] + i];
}

// ikrms for the gates side by side: row v of x normalised to out at ooff + y * n + position * ostride, times the
// bf16 weights w, w1 or w2 for gate y (bit y of `weights` says whether it has any). A threadgroup of IKW a row.
// p: n, eps, ooff, ostride, weights, G
kernel void ikrmsg(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                   device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float part[IKG];
  uint n = p[0], G = p[5], bi = t.y / G, gy = t.y % G, xo = t.y * n, oo = p[2] + gy * n + bi * p[3];
  float ss = 0;
  for (uint i = tid; i < n; i += IKW) ss += x[xo + i] * x[xo + i];
  ss = simd_sum(ss);
  if (li == 0) part[sg] = ss;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float tot = 0;
  for (uint g = 0; g < IKG; g++) tot += part[g];
  float r = rsqrt(tot / float(n) + as_type<float>(p[1]));
  const device ushort *wy = gy == 0u ? w : (gy == 1u ? w1 : w2);
  bool weighted = ((p[4] >> gy) & 1u) != 0u;
  for (uint i = tid; i < n; i += IKW) out[oo + i] = x[xo + i] * r * (weighted ? ikbf(wy[i]) : 1.0f);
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

// A 16 bit cache's values widened to float32 and back, for snapshots (task #1045 step D): a file's caches are
// values in the file's format whatever the engine's cache type (IKKV). A thread a value. p: soff, doff
kernel void iksnkw(device const IKKV *src [[buffer(0)]], device float *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  dst[p[1] + t] = float(src[p[0] + t]);
}

kernel void iksnkn(device const float *src [[buffer(0)]], device IKKV *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  dst[p[1] + t] = IKKV(src[p[0] + t]);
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

// A measurement switch, off by default (XO_INK_XH, never the default without the owner's word: xw decisions #473 and #488): the
// affine experts' products, the batch's dense products, the message gate's product and the attention's scores
// with half operands, the sums matmul2d's into float32. Each is its float32 kernel with the operands' type
// changed (the weights and the inputs rounded to half).
kernel void ikxqah(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device const uint *texp [[buffer(4)]], device float *c [[buffer(5)]],
                  constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKH16 wt[64 * 64];
  uint e = texp[tg.y];
  if (e == 0xffffffffu) return;
  uint k = p[0], R = p[1], row0 = tg.x * 64;
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup IKH16, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(int(IKXM), 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, tg.y * IKXM);
  auto a0 = A.slice(0, tg.y * IKXM);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      ulong grp = row * (k / 64) + kk / 64;
      float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
      threadgroup IKH16 *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = IKH16(float((v >> (4u * n)) & 15u) * sc + bs);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * IKXM);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikcopyh(device const float *src [[buffer(0)]], device IKH16 *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint bi = t / p[2], i = t % p[2];
  out[p[1] + bi * p[4] + i] = IKH16(src[p[0] + bi * p[3] + i]);
}

kernel void ikdeq8h(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                   device const ushort *b [[buffer(2)]], device IKH16 *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint K = p[0], words = K / 4, groups = K / 64;
  ulong row = ulong(p[1]) + g / words;
  uint i = g % words, v = w[row * words + i];
  float sc = ikbf(s[row * groups + i / 16]), bs = ikbf(b[row * groups + i / 16]);
  device IKH16 *o = out + ulong(g) * 4;
  o[0] = IKH16(float(v & 255u) * sc + bs); o[1] = IKH16(float((v >> 8) & 255u) * sc + bs);
  o[2] = IKH16(float((v >> 16) & 255u) * sc + bs); o[3] = IKH16(float(v >> 24) * sc + bs);
}

kernel void ikmmxh(device IKH16 *a [[buffer(0)]], device IKH16 *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}

// XO_INK_XH's half operand products in tiles of 64 rows (the lead's ask of 2026-11-27, measurement kernels, never
// the default without the owner's word): ikxqf64h and ikxqa64h are ikxqfh and ikxqah for ikxtiles' tiles of 64
// slots (the tile's first unit from tbig, as ikxqf64 and ikxqa64), ikmmx64h is ikmmxh with 64 positions a tile.
// Each is the half kernel's text with the tile's rows changed.
kernel void ikxqf64h(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const uchar *s [[buffer(2)]], device const uint *texp [[buffer(3)]],
                  device float *c [[buffer(4)]], device const uint *tbig [[buffer(5)]],
                  constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKH16 wt[64 * 64];
  uint u0 = tbig[tg.y];
  if (u0 == 0xffffffffu) return;
  uint e = texp[u0];
  uint k = p[0], R = p[1], row0 = tg.x * 64, sl0 = u0 * IKXM;
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup IKH16, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, sl0);
  auto a0 = A.slice(0, sl0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      float es = float(ikxn_e4m3(s[row * (k / 16) + kk / 16 + wc / 2]));
      threadgroup IKH16 *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = static_cast<IKH16>(es * float(ikxn_fp4(uchar((v >> (4u * n)) & 15u))));
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, sl0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikxqa64h(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device const uint *texp [[buffer(4)]], device float *c [[buffer(5)]],
                  device const uint *tbig [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKH16 wt[64 * 64];
  uint u0 = tbig[tg.y];
  if (u0 == 0xffffffffu) return;
  uint e = texp[u0];
  uint k = p[0], R = p[1], row0 = tg.x * 64, sl0 = u0 * IKXM;
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[2]));
  tensor<threadgroup IKH16, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(R, p[2]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, sl0);
  auto a0 = A.slice(0, sl0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(e) * R + row0 + r;
      uint v = w[row * (k / 8) + kk / 8 + wc];
      ulong grp = row * (k / 64) + kk / 64;
      float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
      threadgroup IKH16 *o = wt + r * 64 + wc * 8;
      for (uint n = 0; n < 8; n++) o[n] = IKH16(float((v >> (4u * n)) & 15u) * sc + bs);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, sl0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikmmx64h(device IKH16 *a [[buffer(0)]], device IKH16 *w [[buffer(1)]],
                 device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 64);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 64);
  op.run(mA, mB, mC);
}

kernel void ikmmnh(device IKH16 *a [[buffer(0)]], device IKH16 *w [[buffer(1)]],
                  device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}

kernel void ikattqgh(device const float *qc [[buffer(0)]], device half *qm [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint D = p[0], row = t / D, d = t % D, h = row / 64u, b = row % 64u;
  qm[t] = half(b < p[3] ? qc[(ulong(p[2] + b) * p[1] + h) * D + d] : 0.0f);
}

kernel void ikattqmh(device half *q [[buffer(0)]], device const float *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup half wt[64 * 64];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[7] * 64u;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup half *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device float *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = half(src[0]); o[1] = half(src[1]); o[2] = half(src[2]); o[3] = half(src[3]);
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

// XO_INK_KVH's forms of the fusions that wrote or read float32 caches only (task #1045 step D): ikqkvg writing
// half caches (XO_INK_FUSE bit 4), and ikattqm1d / ikattvm1d with the half cache as matmul2d's second operand
// (bit 131072). Each is the float32 kernel with the caches' type changed.
kernel void ikqkvgk(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device IKKV *kc [[buffer(7)]], device IKKV *vc [[buffer(8)]],
                  device float *qm [[buffer(9)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(pos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    uint per = p[13], g = y / per, hi = y % per;
    for (uint i = t.x; i < D; i += 32) {
      float v = pr[at + i] * ikbf(qs[at + i]) * k;
      qc[bi * NH * D + at + i] = v;
      qm[(ulong(g) * 8u + hi) * D + i] = v;
      if (hi == per - 1u) for (uint r = per; r < 8u; r++) qm[(ulong(g) * 8u + r) * D + i] = 0.0f;
    }
  } else if (y < 2 * NH) {
    uint at = (y - NH) * DR;
    float ss = 0;
    for (uint i = t.x; i < DR; i += 32) { float v = pr[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32) rc[bi * NH * DR + at + i] = pr[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (y < 2 * NH + KH) {
    uint at = (y - 2 * NH) * D;
    const device float *kr = kcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += kr[at + i] * kr[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32) kc[ko + at + i] = IKKV(kr[at + i] * k);
  } else {
    uint at = (y - 2 * NH - KH) * D;
    const device float *vr = vcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += vr[at + i] * vr[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32) vc[ko + at + i] = IKKV(vr[at + i] * r);
  }
}

kernel void ikattqm1dk(device float *q [[buffer(0)]], device IKKV *kc [[buffer(1)]],
                     device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKKV wt[64 * 64];
  uint D = p[0], g = tg.y, rows = p[7] * 8u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup IKKV, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device IKKV, dextents<int32_t, 2>, tensor_inline> KD(kc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  auto a0 = A.slice(0, tg.y * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint j0 = tg.x * 64, r0 = (p[3] + j0) % p[4];
  bool whole = j0 + 64u <= p[6] && r0 + 64u <= p[4];
  for (uint kk = 0; kk < D; kk += 64) {
    auto mA = A.slice(kk, tg.y * 8);
    if (whole) {
      auto mB = KD.slice(g * D + kk, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = j0 + r;
        threadgroup IKKV *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device IKKV *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

kernel void ikattvm1dk(device float *sc [[buffer(0)]], device IKKV *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKKV wt[64 * 64];
  uint D = p[0], KH = p[8], g = tg.y % KH, c = tg.y / KH, rows = KH * 8u;
  uint k0 = c * p[5], k1 = min(k0 + p[5], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup IKKV, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device IKKV, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[4]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(c) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, g * 8);
  auto a0 = A.slice(0, g * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    auto mA = A.slice(kk, g * 8);
    uint r0 = (p[3] + kk) % p[4];
    if (kk + 64u <= p[6] && r0 + 64u <= p[4]) {
      auto mB = VD.slice(g * D + tg.x * 64, r0);
      op.run(mA, mB, ct);
    } else {
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint w8 = 0; w8 < 8; w8++) {
        uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
        threadgroup IKKV *o = wt + r * 64 + wc * 4;
        if (jj < p[6]) {
          const device IKKV *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
          o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
        } else {
          o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
        }
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      op.run(mA, B, ct);
    }
  }
  ct.store(mC);
}

// The key and value caches in 16 bits (XO_INK_KVH): as IEEE half (1), a measurement switch and never the
// default (xw decision #489), or as bfloat16 (3), mlx-lm's own storage, which the owner's later direction
// covers (xw #506, the plan's step D). Written rounded by ikqkvk; the readers' sums stay float32. Each is its
// float32 kernel with the caches' type changed to IKKV.
kernel void ikqkvk(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device IKKV *kc [[buffer(7)]], device IKKV *vc [[buffer(8)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(pos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32) qc[bi * NH * D + at + i] = pr[at + i] * ikbf(qs[at + i]) * k;
  } else if (y < 2 * NH) {
    uint at = (y - NH) * DR;
    float ss = 0;
    for (uint i = t.x; i < DR; i += 32) { float v = pr[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32) rc[bi * NH * DR + at + i] = pr[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (y < 2 * NH + KH) {
    uint at = (y - 2 * NH) * D;
    const device float *kr = kcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += kr[at + i] * kr[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32) kc[ko + at + i] = IKKV(kr[at + i] * k);
  } else {
    uint at = (y - 2 * NH - KH) * D;
    const device float *vr = vcv + bi * kvw;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) ss += vr[at + i] * vr[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32) vc[ko + at + i] = IKKV(vr[at + i] * r);
  }
}

kernel void ikattqmk(device float *q [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[7] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device IKKV *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikattvmk(device float *sc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                    device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 16];
  uint D = p[0], h = tg.y / 2u, g = h / p[5], rows = p[8] * 64u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(16, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(32, 16, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 16, tg.y * 32);
  auto a0 = A.slice(0, tg.y * 32);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < p[7]; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 2; w8++) {
      uint wi = lid * 2 + w8, r = wi / 4, wc = wi % 4, jj = kk + r;
      threadgroup float *o = wt + r * 16 + wc * 4;
      if (jj < p[6]) {
        const device IKKV *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 16 + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikattqm1k(device float *q [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], g = tg.y, rows = p[7] * 8u;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  auto a0 = A.slice(0, tg.y * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device IKKV *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikattvm1k(device float *sc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                    device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint D = p[0], KH = p[8], g = tg.y % KH, c = tg.y / KH, rows = KH * 8u;
  uint k0 = c * p[5], k1 = min(k0 + p[5], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(c) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, g * 8);
  auto a0 = A.slice(0, g * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
      threadgroup float *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device IKKV *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, g * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikattsck(device const float *q [[buffer(0)]], device const float *r [[buffer(1)]],
                    device const IKKV *kc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device float *sc [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  // (a thread is a key: it reads the key's D numbers in order and writes its score; a row of the grid is 32
  // keys of a (position, head). A key spread over 32 threads, 4 products each and a sum across them, was a
  // third of a 15,000-token read's attention: task #1012.)
  uint D = p[0], GK = p[2], NH = p[11], S = p[4], C = (GK + 31u) / 32u;
  uint bi = p[12] + t.y / (NH * C), h = (t.y / C) % NH, jj = (t.y % C) * 32u + t.x;
  uint pos = p[3] + bi, first = ikfirst(pos, p[9], p[10]);
  if (jj >= GK || first + jj > pos) return;
  uint j = first + jj;
  const device IKKV *kk = kc + ulong(j % p[8]) * p[1] + (h / p[7]) * D;
  const device float *qq = q + (bi * NH + h) * D;
  float a = 0;
  for (uint d = 0; d < D; d++) a += qq[d] * kk[d];
  a = a * rsqrt(float(D));
  uint dist = pos - j;
  if (dist < p[6]) {
    const device float *rr = r + (bi * NH + h) * p[5];
    for (uint d = 0; d < p[5]; d++) a += rr[d] * ikbf(rel[d * p[6] + dist]);
  }
  sc[(ulong(bi - p[13]) * NH + h) * S + jj] = a;
}

kernel void ikattvk(device const float *sc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                   device const float *gate [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], QW = NH * D, bi = t.y / QW, hd = t.y % QW, h = hd / D, d = hd % D;
  uint pos = p[2] + bi, first = ikfirst(pos, p[7], p[8]), keys = pos - first + 1u;
  uint col = (h / p[4]) * D + d;
  const device float *row = sc + (ulong(bi) * NH + h) * p[3];
  float a = 0;
  for (uint jj = t.x; jj < keys; jj += 32) a += row[jj] * vc[ulong((first + jj) % p[6]) * p[1] + col];
  a = simd_sum(a);
  if (t.x == 0) out[p[12] * QW + t.y] = a / (1.0f + exp(-gate[bi * p[9] + p[5] + hd]));
}

kernel void ikattvgk(device const float *sc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                    device const float *gate [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], nb = p[11], DB = D / 32u;
  uint b0 = (t.y / (NH * DB)) * IKVP, h = (t.y / DB) % NH, d = (t.y % DB) * 32u + t.x;
  uint np = min(uint(IKVP), nb - b0);
  const device IKKV *vb = vc + (h / p[4]) * D + d;
  float a[IKVP];
  uint fi[IKVP];
  for (uint i = 0; i < IKVP; i++) { fi[i] = ikfirst(p[2] + b0 + min(i, np - 1u), p[7], p[8]); a[i] = 0; }
  uint p0 = p[2] + b0, last = p0 + np - 1u;
  // (the keys every one of the positions has, lo..p0, need no test: the walk's long middle; the first of a
  // sliding window's keys and the batch's own positions are the two short ends. Keys in order throughout.)
  uint lo = min(fi[np - 1u], p0 + 1u);
  const device float *srow = sc + (ulong(b0) * NH + h) * p[3];
  ulong st = ulong(NH) * p[3];
  for (uint j = fi[0]; j < lo; j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = 0; i < np; i++) if (j >= fi[i]) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  if (np == IKVP) {
    for (uint j = lo; j <= p0; j++) {
      float v = vb[ulong(j % p[6]) * p[1]];
      for (uint i = 0; i < IKVP; i++) a[i] += srow[i * st + (j - fi[i])] * v;
    }
  } else {
    for (uint j = lo; j <= p0; j++) {
      float v = vb[ulong(j % p[6]) * p[1]];
      for (uint i = 0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
    }
  }
  for (uint j = max(lo, p0 + 1u); j <= last; j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = j - p0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  uint hd = h * D + d;
  for (uint i = 0; i < np; i++) out[(p[12] + b0 + i) * NH * D + hd] = a[i] / (1.0f + exp(-gate[(b0 + i) * p[9] + p[5] + hd]));
}

// A measurement switch, off by default (XO_INK_KVH=2, decision #489): one position's attention over half caches with the tiles in
// half too (no conversion at the copy): the scores' product with half operands, the values' with the float32
// probabilities and half values; the sums float32.
kernel void ikattqg1h(device const float *qc [[buffer(0)]], device half *qm [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint D = p[0], row = t / D, d = t % D, g = row / 8u, i = row % 8u;
  qm[t] = half(i < p[1] ? qc[(ulong(g) * p[1] + i) * D + d] : 0.0f);
}

kernel void ikattqm1h2(device half *q [[buffer(0)]], device const half *kc [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup half wt[64 * 64];
  uint D = p[0], g = tg.y, rows = p[7] * 8u;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> A(q, dextents<int32_t, 2>(D, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(sc, dextents<int32_t, 2>(p[2], rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  auto a0 = A.slice(0, tg.y * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < D; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = tg.x * 64 + r;
      threadgroup half *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device half *src = kc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + kk + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikattvm1h2(device float *sc [[buffer(0)]], device const half *vc [[buffer(1)]],
                    device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup half wt[64 * 64];
  uint D = p[0], KH = p[8], g = tg.y % KH, c = tg.y / KH, rows = KH * 8u;
  uint k0 = c * p[5], k1 = min(k0 + p[5], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ulong(c) * rows * D, dextents<int32_t, 2>(D, rows));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(tg.x * 64, g * 8);
  auto a0 = A.slice(0, g * 8);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = k0; kk < k1; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint w8 = 0; w8 < 8; w8++) {
      uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
      threadgroup half *o = wt + r * 64 + wc * 4;
      if (jj < p[6]) {
        const device half *src = vc + ulong((p[3] + jj) % p[4]) * p[1] + g * D + tg.x * 64 + wc * 4;
        o[0] = src[0]; o[1] = src[1]; o[2] = src[2]; o[3] = src[3];
      } else {
        o[0] = 0; o[1] = 0; o[2] = 0; o[3] = 0;
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, g * 8);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
