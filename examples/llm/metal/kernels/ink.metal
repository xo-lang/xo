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
// Also mlx's sdpa_vector.h (sdpa_vector_2pass_1 and _2, mlx 0.32.0; ikatp1, ikatp2), under the same MIT notice.
// Parts are ports of oMLX's kernels (jundot/omlx, Copyright (c) 2025 the oMLX authors, Apache License 2.0,
// https://www.apache.org/licenses/LICENSE-2.0): the flash decode
// (ikattfb, ikattfd3, ikattfm), the loop controller (ikldt, ikldown, iklgates, iklout) and the pair order and
// the verify attention's structure (ikattvgp, ikattvgm, ikpord), each named where it stands. Changed from
// oMLX's Python sources: the kernels are rewritten in Xo's Metal for Xo's buffers.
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

// The greedy token on the GPU (task #1050, the overlap of a step's encoding with the one before it): stage 1,
// a threadgroup of 256 threads (grid: 256 by chunks) takes a chunk of the logits and leaves its best value and
// lowest index of it in part[2 * chunk], part[2 * chunk + 1] (the CPU's loop: the first of the largest, NaN
// never taken). p: vocab, chunks
kernel void ikargp(device const float *lg [[buffer(0)]], device uint *part [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[8];
  threadgroup uint pi[8];
  uint g = gt.y;
  uint cl = (p[0] + p[1] - 1u) / p[1];
  uint lo = g * cl;
  uint hi = min(p[0], lo + cl);
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float v = lg[j];
    if (v > best) { best = v; bi = j; }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < 8u; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[g * 2u] = as_type<uint>(bv);
    part[g * 2u + 1u] = bj;
  }
}

// Stage 2 (one threadgroup of 32 threads, p[0] <= 32 chunks): the best of the chunks' results goes to ids[0], the
// next step's token (ikemb reads it), and to hist[p[1]], the token history the host reads one step behind.
kernel void ikargr(device const uint *part [[buffer(0)]], device uint *ids [[buffer(1)]],
                   device uint *hist [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint t [[thread_index_in_threadgroup]]) {
  float v = -INFINITY;
  uint j = 0xFFFFFFFFu;
  if (t < p[0]) {
    v = as_type<float>(part[t * 2u]);
    j = part[t * 2u + 1u];
  }
  float mv = simd_max(v);
  uint mi = simd_min(v == mv ? j : 0xFFFFFFFFu);
  if (t == 0) {
    uint r = mi == 0xFFFFFFFFu ? 0u : mi;
    ids[0] = r;
    hist[p[1]] = r;
  }
}

// Sampling on the GPU (task #1051, the async decode for sampled generation): the Gumbel-max trick. A token drawn from
// softmax(softcap(logits) / T) is the argmax of softcap(x_j) / T + g_j with g_j = -ln(-ln(u_j)), u_j in (0, 1) from a
// counter-based hash of (seed, step, j), so no state is kept between steps and the host computes the same noise
// (ink.xo's ink_gumbel). The key goes through ikargr's chunk reduction like ikargp's logits. softcap(x) = 30 tanh(x / 30).
// p: vocab, chunks, seed, step, bits of 1 / T, 1 when thr[0] (ikthr's) cuts the tokens whose softcap(x) is under it
inline uint ikfmix(uint x) {
  x ^= x >> 16; x *= 0x85EBCA6Bu; x ^= x >> 13; x *= 0xC2B2AE35u; x ^= x >> 16;
  return x;
}
inline float ikgumbel(uint seed, uint step, uint j) {
  uint h = ikfmix(j * 0x9E3779B1u + step * 0x85EBCA6Bu + seed * 0xC2B2AE35u);
  h = ikfmix(h + 0x165667B1u);
  float u = (float(h >> 8) + 0.5f) * (1.0f / 16777216.0f);
  return -metal::precise::log(-metal::precise::log(u));
}
kernel void ikargs(device const float *lg [[buffer(0)]], device uint *part [[buffer(1)]],
                   device const float *thr [[buffer(2)]],
                   constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                   uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                   uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[8];
  threadgroup uint pi[8];
  uint g = gt.y;
  uint cl = (p[0] + p[1] - 1u) / p[1];
  uint lo = g * cl;
  uint hi = min(p[0], lo + cl);
  float it = as_type<float>(p[4]);
  float th = p[5] != 0u ? thr[0] : -INFINITY;
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float sc = 30.0f * metal::precise::tanh(lg[j] / 30.0f);
    float x = sc * it + ikgumbel(p[2], p[3], j);
    if (sc >= th && x > best) { best = x; bi = j; }
  }
  float mv = simd_max(best);
  uint mi = simd_min(best == mv ? bi : 0xFFFFFFFFu);
  if (li == 0) { pv[sg] = mv; pi[sg] = mi; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0) {
    float bv = pv[0];
    uint bj = pi[0];
    for (uint q = 1; q < 8u; q++) {
      if (pv[q] > bv || (pv[q] == bv && pi[q] < bj)) { bv = pv[q]; bj = pi[q]; }
    }
    part[g * 2u] = as_type<uint>(bv);
    part[g * 2u + 1u] = bj;
  }
}

// top_p and min_p on the GPU, mlx_lm's sample_utils rules (on softmax(softcap(x)), before the temperature): a token is
// kept when its probability is at least min_p times the best's, and when the probability of the tokens ahead of it (the
// larger ones) is under top_p. One threadgroup of 256 threads leaves in thr[0] the cut: the keepers are the tokens with
// softcap(x) >= thr[0]. top_p is a bisection on the cut (32 rounds over scratch sc, the soft-capped scores): the
// largest cut that keeps a mass of at least top_p. Ties are all kept. p: vocab, bits of top_p, bits of min_p
kernel void ikthr(device const float *lg [[buffer(0)]], device float *sc [[buffer(1)]], device float *thr [[buffer(2)]],
                  constant uint *p [[buffer(30)]], uint tid [[thread_index_in_threadgroup]],
                  uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float red[8];
  uint vocab = p[0];
  float top_p = as_type<float>(p[1]);
  float min_p = as_type<float>(p[2]);
  float mx = -INFINITY;
  for (uint j = tid; j < vocab; j += 256u) {
    float v = 30.0f * metal::precise::tanh(lg[j] / 30.0f);
    sc[j] = v;
    mx = max(mx, v);
  }
  mx = simd_max(mx);
  if ((tid & 31u) == 0) { red[sg] = mx; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  mx = red[0];
  for (uint q = 1; q < 8u; q++) { mx = max(mx, red[q]); }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float z = 0.0f;
  for (uint j = tid; j < vocab; j += 256u) { z += metal::precise::exp(sc[j] - mx); }
  z = simd_sum(z);
  if ((tid & 31u) == 0) { red[sg] = z; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  z = 0.0f;
  for (uint q = 0; q < 8u; q++) { z += red[q]; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float cut = min_p > 0.0f ? mx + metal::precise::log(min_p) : -INFINITY;
  if (top_p < 1.0f) {
    float a = mx - 60.0f;
    float b = mx + 1.0f;
    for (uint r = 0; r < 32u; r++) {
      float mid = 0.5f * (a + b);
      float m = 0.0f;
      for (uint j = tid; j < vocab; j += 256u) {
        float v = sc[j];
        if (v >= mid) { m += metal::precise::exp(v - mx); }
      }
      m = simd_sum(m);
      if ((tid & 31u) == 0) { red[sg] = m; }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      float tot = 0.0f;
      for (uint q = 0; q < 8u; q++) { tot += red[q]; }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      if (tot >= top_p * z) { a = mid; } else { b = mid; }
    }
    cut = max(cut, a);
  }
  if (tid == 0) { thr[0] = cut; }
}

// Fast 64-chunk parallel dual-histogram top_p/min_p cutoff (task #1054), replacing 34-pass single-TG ikthr
// (~3.2 ms -> <0.1 ms on M5 Ultra).
// Stage 1: softcap logits into sc[j] and compute per-chunk max into thr_meta[chunk].
// Grid: 256 by chunks (64), threadgroup 256. p: vocab, chunks
kernel void ikthr1(device const float *lg [[buffer(0)]], device float *sc [[buffer(1)]],
                   device float *thr_meta [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float red[8];
  uint vocab = p[0], chunks = p[1];
  uint chunk = gt.y;
  uint cl = (vocab + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(vocab, lo + cl);
  float mx = -INFINITY;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float v = 30.0f * tanh(lg[j] * (1.0f / 30.0f));
    sc[j] = v;
    mx = max(mx, v);
  }
  mx = simd_max(mx);
  if ((tid & 31u) == 0u) red[sg] = mx;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0u) {
    float m = red[0];
    for (uint q = 1u; q < 8u; q++) m = max(m, red[q]);
    thr_meta[chunk] = m;
  }
}

// Stage 2 (only when top_p < 1.0): build per-chunk wide ([mx-60, mx], 256 bins) and fine ([mx-16, mx], 512 bins)
// histograms plus exact float chunk normalizer z_c into thr_meta[chunks + chunk].
// Grid: 256 by chunks (64), threadgroup 256. p: vocab, chunks
kernel void ikthr2(device const float *sc [[buffer(0)]], device float *thr_meta [[buffer(1)]],
                   device float *thr_hist [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 gt [[thread_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup atomic_uint hw[256];
  threadgroup atomic_uint hf[512];
  threadgroup float red[8];
  uint vocab = p[0], chunks = p[1];
  uint chunk = gt.y;
  float mx = -INFINITY;
  for (uint c = 0u; c < chunks; c++) mx = max(mx, thr_meta[c]);
  atomic_store_explicit(&hw[tid], 0u, memory_order_relaxed);
  atomic_store_explicit(&hf[tid], 0u, memory_order_relaxed);
  atomic_store_explicit(&hf[tid + 256u], 0u, memory_order_relaxed);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  uint cl = (vocab + chunks - 1u) / chunks;
  uint lo = chunk * cl, hi = min(vocab, lo + cl);
  float lo_w = mx - 60.0f;
  float lo_f = mx - 16.0f;
  float zc = 0.0f;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float v = sc[j];
    float w = exp(v - mx);
    zc += w;
    uint q = uint(w * 1048576.0f + 0.5f);
    if (q > 0u) {
      uint bw = v < lo_w ? 0u : min(255u, 1u + uint((v - lo_w) * (254.0f / 60.0f)));
      atomic_fetch_add_explicit(&hw[bw], q, memory_order_relaxed);
      if (v >= lo_f) {
        uint bf = min(511u, 1u + uint((v - lo_f) * (510.0f / 16.0f)));
        atomic_fetch_add_explicit(&hf[bf], q, memory_order_relaxed);
      }
    }
  }
  zc = simd_sum(zc);
  if ((tid & 31u) == 0u) red[sg] = zc;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0u) {
    float zs = 0.0f;
    for (uint q = 0u; q < 8u; q++) zs += red[q];
    thr_meta[chunks + chunk] = zs;
  }
  ulong base = ulong(chunk) * 768u;
  thr_hist[base + tid] = float(atomic_load_explicit(&hw[tid], memory_order_relaxed));
  thr_hist[base + 256u + tid] = float(atomic_load_explicit(&hf[tid], memory_order_relaxed));
  thr_hist[base + 512u + tid] = float(atomic_load_explicit(&hf[tid + 256u], memory_order_relaxed));
}

// Stage 3 (1 threadgroup, zero vocab reads): reduce dual histograms and write cut into thr[0].
// Grid: 256 by 1, threadgroup 256. p: chunks, top_p_bits, min_p_bits
kernel void ikthr3(device const float *thr_meta [[buffer(0)]], device const float *thr_hist [[buffer(1)]],
                   device float *thr [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint tid [[thread_index_in_threadgroup]]) {
  threadgroup float Hw[256], Hf[512];
  uint chunks = p[0];
  float top_p = as_type<float>(p[1]);
  float min_p = as_type<float>(p[2]);
  float mx = -INFINITY;
  for (uint c = 0u; c < chunks; c++) mx = max(mx, thr_meta[c]);
  if (top_p < 1.0f) {
    float sw = 0.0f, sf0 = 0.0f, sf1 = 0.0f;
    for (uint c = 0u; c < chunks; c++) {
      ulong base = ulong(c) * 768u;
      sw += thr_hist[base + tid];
      sf0 += thr_hist[base + 256u + tid];
      sf1 += thr_hist[base + 512u + tid];
    }
    Hw[tid] = sw;
    Hf[tid] = sf0;
    Hf[tid + 256u] = sf1;
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  if (tid == 0u) {
    float cut = min_p > 0.0f ? mx + log(min_p) : -INFINITY;
    if (top_p < 1.0f) {
      float tot = 0.0f;
      for (uint c = 0u; c < chunks; c++) tot += thr_meta[chunks + c];
      float target = top_p * tot * 1048576.0f;
      float cum = 0.0f;
      int hit_f = 0;
      for (int b = 511; b >= 1; b--) {
        cum += Hf[b];
        if (cum >= target) { hit_f = b; break; }
      }
      float tp_cut;
      if (hit_f > 0) {
        tp_cut = mx - 16.0f + float(hit_f - 1) * (16.0f / 510.0f);
      } else {
        cum = 0.0f;
        int hit_w = 0;
        for (int b = 255; b >= 0; b--) {
          cum += Hw[b];
          if (cum >= target) { hit_w = b; break; }
        }
        tp_cut = hit_w > 0 ? (mx - 60.0f + float(hit_w - 1) * (60.0f / 254.0f)) : -INFINITY;
      }
      cut = max(cut, tp_cut);
    }
    thr[0] = cut;
  }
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

// Register-only iklin8 / iklin8m for nb <= 8 (task #1054): avoids the 64-float acc[IKB] thread-memory spill,
// loads 4 weight words via uint4 and 16 input floats via float4, and runs 4 SIMD groups (4 rows) per threadgroup.
// Exact same fp32 dot-product order as iklin8 / iklin8m (bit-identical).
template <uint NB>
static inline void iklin8_core(const device uint *wr, const device ushort *sr, const device ushort *br,
                               const device float *x, device float *out, uint words, uint xbase, uint xstride,
                               uint obase, uint ostride, uint nb, uint lane) {
  float acc[NB];
#pragma unroll
  for (uint bi = 0; bi < NB; bi++) acc[bi] = 0.0f;
  const device uint4 *wr4 = (const device uint4 *)wr;
  for (uint bk = lane; bk < words / 4u; bk += 32u) {
    uint4 wv = wr4[bk];
    float c[16] = {
      float(wv.x & 255u), float((wv.x >> 8) & 255u), float((wv.x >> 16) & 255u), float(wv.x >> 24),
      float(wv.y & 255u), float((wv.y >> 8) & 255u), float((wv.y >> 16) & 255u), float(wv.y >> 24),
      float(wv.z & 255u), float((wv.z >> 8) & 255u), float((wv.z >> 16) & 255u), float(wv.z >> 24),
      float(wv.w & 255u), float((wv.w >> 8) & 255u), float((wv.w >> 16) & 255u), float(wv.w >> 24)
    };
    float sc = ikbf(sr[bk / 4u]), bs = ikbf(br[bk / 4u]);
#pragma unroll
    for (uint bi = 0; bi < NB; bi++) {
      if (bi < nb) {
        const device float *xr = x + xbase + bi * xstride + bk * 16u;
        float d = 0.0f, sm = 0.0f;
        for (uint n = 0; n < 16u; n++) { d += c[n] * xr[n]; sm += xr[n]; }
        acc[bi] += sc * d + bs * sm;
      }
    }
  }
#pragma unroll
  for (uint bi = 0; bi < NB; bi++) {
    if (bi < nb) {
      float a = simd_sum(acc[bi]);
      if (lane == 0u) out[obase + bi * ostride] = a;
    }
  }
}

// p: K, row0, xoff, ooff, rows, xstride, ostride, nb
kernel void iklin8v(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint2 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                    uint lane [[thread_index_in_simdgroup]]) {
  uint r = tg.y * 4u + sg;
  if (r >= p[4]) return;
  uint K = p[0], words = K / 4u, groups = K / 64u, nb = p[7];
  ulong row = ulong(p[1]) + r;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  if (nb == 1u) iklin8_core<1u>(wr, sr, br, x, out, words, p[2], p[5], p[3] + r, p[6], 1u, lane);
  else if (nb == 2u) iklin8_core<2u>(wr, sr, br, x, out, words, p[2], p[5], p[3] + r, p[6], 2u, lane);
  else if (nb <= 4u) iklin8_core<4u>(wr, sr, br, x, out, words, p[2], p[5], p[3] + r, p[6], nb, lane);
  else iklin8_core<8u>(wr, sr, br, x, out, words, p[2], p[5], p[3] + r, p[6], nb, lane);
}

// p: K, b1, b2, b3, x0, x1, x2, x3, rows, xstride, ostride, nb
kernel void iklin8mv(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                     device const ushort *b [[buffer(2)]], device const float *x [[buffer(3)]],
                     device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                     uint2 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                     uint lane [[thread_index_in_simdgroup]]) {
  uint r = tg.y * 4u + sg;
  if (r >= p[8]) return;
  uint K = p[0], words = K / 4u, groups = K / 64u, nb = p[11];
  ulong row = r;
  const device uint *wr = w + row * words;
  const device ushort *sr = s + row * groups;
  const device ushort *br = b + row * groups;
  uint xo = r < p[1] ? p[4] : (r < p[2] ? p[5] : (r < p[3] ? p[6] : p[7]));
  if (nb == 1u) iklin8_core<1u>(wr, sr, br, x, out, words, xo, p[9], r, p[10], 1u, lane);
  else if (nb == 2u) iklin8_core<2u>(wr, sr, br, x, out, words, xo, p[9], r, p[10], 2u, lane);
  else if (nb <= 4u) iklin8_core<4u>(wr, sr, br, x, out, words, xo, p[9], r, p[10], nb, lane);
  else iklin8_core<8u>(wr, sr, br, x, out, words, xo, p[9], r, p[10], nb, lane);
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

// ikrank with a SIMD group a position (task #1051, the by-expert bookkeeping): the same idx and sc, bit for bit
// (the same sum score + bias, the same order: value descending, the lower expert first among equals). The lanes hold
// the position's experts (lane, lane + 32, ...; at most 256) and take the top p[1] one a round: the best value by
// simd_max, then the lowest index holding it by simd_min. Rows are the positions (run: 32 lanes by nb rows).
kernel void ikrankp(device const float *score [[buffer(0)]], device const float *bias [[buffer(1)]],
                    device uint *idx [[buffer(2)]], device float *sc [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint E = p[0], bi = t.y, lane = t.x;
  const device float *sr = score + bi * E;
  float v[8];
  for (uint j = 0; j < 8; j++) {
    uint o = lane + 32 * j;
    v[j] = o < E ? sr[o] + bias[o] : -INFINITY;
  }
  for (uint r = 0; r < p[1]; r++) {
    float best = -INFINITY;
    for (uint j = 0; j < 8; j++) best = max(best, v[j]);
    best = simd_max(best);
    uint mine = 0xffffffffu;
    for (uint j = 0; j < 8; j++) {
      uint o = lane + 32 * j;
      if (o < E && v[j] == best) { mine = min(mine, o); }
    }
    uint win = simd_min(mine);
    if (win == 0xffffffffu) break;
    if (lane == 0) { idx[bi * 32 + r] = win; sc[bi * 32 + r] = sr[win]; }
    if (win % 32 == lane) { v[win / 32] = -INFINITY; }
  }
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
  st[3 * C + c] = h0;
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
  st[3 * C + c] = h0;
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
// last rows, and st's own where the batch is shorter than three), and in a fourth row the one before them
// (task #1051: a step in flight past a stop is undone by shifting the rows back, ink.xo's conv_unstep; st holds
// four rows, ikconvs and ikconvs1 write the fourth too). A thread a channel. p: C, xoff, xstride, B
kernel void ikconvst(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  uint C = p[0], B = p[3];
  float v[4];
  for (uint k = 0; k < 4; k++) {
    int rel = int(B) - 4 + int(k);
    v[k] = rel >= 0 ? x[p[1] + uint(rel) * p[2] + c] : st[uint(3 + rel) * C + c];
  }
  st[3 * C + c] = v[0];
  st[c] = v[1];
  st[C + c] = v[2];
  st[2 * C + c] = v[3];
}

// Multi-position causal convolution fused with state update and optional rollback history (task #1054):
// one thread per channel c loops over bi = 0..nb-1, reading st once and updating st (and hist if p[12]!=0)
// in one dispatch. When p[13] (tree_split) > 0, row p[13] resets its conv state to the post-row-0 state
// (supporting 2-branch speculative trees with zero overhead on linear chains).
// p: C, lag, residual, xoff, doff, grp, ooff, xstride, dstride, rstride, ostride, nb, save_hist, tree_split
kernel void ikconvm(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device const float *dyn [[buffer(3)]],
                    device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                    device float *hist [[buffer(6)]], constant uint *p [[buffer(30)]],
                    uint c [[thread_position_in_grid]]) {
  uint C = p[0], nb = p[11], split = p[13];
  bool lag = p[1] != 0u, save_h = p[12] != 0u;
  float h0 = st[c], h1 = st[C + c], h2 = st[2u * C + c], hp = st[3u * C + c];
  float ha0 = h0, ha1 = h1, ha2 = h2, hap = hp;
  if (save_h) {
    hist[c] = h0;
    hist[C + c] = h1;
    hist[2u * C + c] = h2;
  }
  for (uint bi = 0; bi < nb; bi++) {
    if (split > 0u && bi == split) { h0 = ha0; h1 = ha1; h2 = ha2; hp = hap; }
    float cur = x[p[3] + bi * p[7] + c];
    if (save_h) hist[(3u + bi) * C + c] = cur;
    float k0, k1, k2, k3;
    if (lag) {
      uint d = p[4] + bi * p[8] + (c / p[5]) * 4u;
      k0 = ikbf(w[c]) + dyn[d];
      k1 = ikbf(w[C + c]) + dyn[d + 1u];
      k2 = ikbf(w[2u * C + c]) + dyn[d + 2u];
      k3 = ikbf(w[3u * C + c]) + dyn[d + 3u];
    } else {
      k0 = ikbf(w[c * 4u + 3u]);
      k1 = ikbf(w[c * 4u + 2u]);
      k2 = ikbf(w[c * 4u + 1u]);
      k3 = ikbf(w[c * 4u]);
    }
    float s = fma(k0, cur, fma(k3, h0, fma(k2, h1, fma(k1, h2, cur))));
    s = s * (lag ? (1.0f / 3.0f) : rsqrt(5.0f));
    out[p[6] + bi * p[10] + c] = p[2] != 0u ? s + res[bi * p[9] + c] : s;
    hp = h0; h0 = h1; h1 = h2; h2 = cur;
    if (split > 0u && bi == 0u) { ha0 = h0; ha1 = h1; ha2 = h2; hap = hp; }
  }
  st[3u * C + c] = hp;
  st[c] = h0;
  st[C + c] = h1;
  st[2u * C + c] = h2;
}

static inline void ikconvm1(const device float *x, device float *st, const device ushort *w, device float *out,
                            device float *hist, uint C, bool lag, uint xoff, uint dynoff, uint grp, uint ooff,
                            uint xstride, uint ostride, uint nb, bool save_h, uint split, uint c) {
  float h0 = st[c], h1 = st[C + c], h2 = st[2u * C + c], hp = st[3u * C + c];
  float ha0 = h0, ha1 = h1, ha2 = h2, hap = hp;
  if (save_h) {
    hist[c] = h0;
    hist[C + c] = h1;
    hist[2u * C + c] = h2;
  }
  for (uint bi = 0; bi < nb; bi++) {
    if (split > 0u && bi == split) { h0 = ha0; h1 = ha1; h2 = ha2; hp = hap; }
    float cur = x[xoff + bi * xstride + c];
    if (save_h) hist[(3u + bi) * C + c] = cur;
    float k0, k1, k2, k3;
    if (lag) {
      uint d = dynoff + bi * xstride + (c / grp) * 4u;
      k0 = ikbf(w[c]) + x[d];
      k1 = ikbf(w[C + c]) + x[d + 1u];
      k2 = ikbf(w[2u * C + c]) + x[d + 2u];
      k3 = ikbf(w[3u * C + c]) + x[d + 3u];
    } else {
      k0 = ikbf(w[c * 4u + 3u]);
      k1 = ikbf(w[c * 4u + 2u]);
      k2 = ikbf(w[c * 4u + 1u]);
      k3 = ikbf(w[c * 4u]);
    }
    float s = fma(k0, cur, fma(k3, h0, fma(k2, h1, fma(k1, h2, cur))));
    s = s * (lag ? (1.0f / 3.0f) : rsqrt(5.0f));
    out[ooff + bi * ostride + c] = s;
    hp = h0; h0 = h1; h1 = h2; h2 = cur;
    if (split > 0u && bi == 0u) { ha0 = h0; ha1 = h1; ha2 = h2; hap = hp; }
  }
  st[3u * C + c] = hp;
  st[c] = h0;
  st[C + c] = h1;
  st[2u * C + c] = h2;
}

// Paired k/v multi-position causal convolution fused with state update and optional history (task #1054).
// p: C, lag, xoff0, xoff1, dynoff, grp, ooff, xstride, ostride, nb, save_hist, tree_split
kernel void ikconvm2(device const float *x0 [[buffer(0)]], device const float *x1 [[buffer(1)]],
                     device float *st0 [[buffer(2)]], device float *st1 [[buffer(3)]],
                     device const ushort *w0 [[buffer(4)]], device const ushort *w1 [[buffer(5)]],
                     device float *out0 [[buffer(6)]], device float *out1 [[buffer(7)]],
                     device float *hist0 [[buffer(8)]], device float *hist1 [[buffer(9)]],
                     constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint C = p[0], c = t % C, split = p[11];
  bool lag = p[1] != 0u, save_h = p[10] != 0u;
  if (t < C) ikconvm1(x0, st0, w0, out0, hist0, C, lag, p[2], p[4], p[5], p[6], p[7], p[8], p[9], save_h, split, c);
  else ikconvm1(x1, st1, w1, out1, hist1, C, lag, p[3], p[4], p[5], p[6], p[7], p[8], p[9], save_h, split, c);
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
                  device bfloat *qh [[buffer(9)]], device bfloat *sk [[buffer(10)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  uint lpos = (p[15] != 0u && bi >= p[15]) ? (p[5] + 1u + (bi - p[15])) : pos;
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(lpos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32) {
      float qv = pr[at + i] * ikbf(qs[at + i]) * k;
      qc[bi * NH * D + at + i] = qv;
      if (p[13] != 0u) qh[bi * NH * D + at + i] = bfloat(qv);
    }
    if (p[13] != 0u && t.x == 0u) sk[bi * NH + y] = bfloat(pr[p[14] + y]);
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

// ikfn_load from a threadgroup tile of FT (rows ld apart)
template <typename FT>
static inline vec<FT, 8> ikfn_loadt(const threadgroup FT *src, const short ld, const short fm, const short fn) {
  vec<FT, 8> f;
  src += fm * ld + fn;
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 4; j++) { f[i * 4 + j] = src[i * 8 * ld + j]; }
  }
  return f;
}

// One thread's share of a 32 key by 128 column tile of the 8 bit form into a threadgroup tile of FT (128 threads: a
// thread a row's quarter, 32 columns in one group of 64): the dequantization a simdgroup would repeat 4 times.
template <typename FT>
static inline void ikfn_tile_q(threadgroup FT *tile, const device uchar *codes, const device uchar *side, const ulong rs, const uint t) {
  const uint r = t / 4u, c = (t % 4u) * 32u;
  const uint sw = *(const device uint *)(side + r * rs + (c / 64u) * 4u);
  const float sc = ikbf(ushort(sw & 0xffffu)), bi = ikbf(ushort(sw >> 16));
  const device uchar *src = codes + r * rs + c;
  #pragma clang loop unroll(full)
  for (uint j = 0; j < 8; j++) {
    const float4 v = float4(*(const device uchar4 *)(src + j * 4)) * sc + bi;
    #pragma clang loop unroll(full)
    for (uint e = 0; e < 4; e++) { tile[r * 128u + c + j * 4 + e] = FT(v[e]); }
  }
}

// ikfn_load on the 8 bit form (ikkvq's rows: codes, then a side word a group of 64): src the codes of the
// fragment's first row and column, side the side word of the group the columns are in, on the same row.
template <typename FT>
static inline vec<FT, 8> ikfn_loadq(const device uchar *src, const device uchar *side, const ulong rs,
                                    const short fm, const short fn) {
  vec<FT, 8> f;
  src += fm * rs + fn;
  side += fm * rs;
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    const uint sw = *(const device uint *)(side + i * 8 * rs);
    const float sc = ikbf(ushort(sw & 0xffffu)), bi = ikbf(ushort(sw >> 16));
    // (fn is a multiple of 4 and rs of 4: one aligned 4 byte load)
    const float4 c = float4(*(const device uchar4 *)(src + i * 8 * rs));
    const float4 v = c * sc + bi;
    #pragma clang loop unroll(full)
    for (short j = 0; j < 4; j++) { f[i * 4 + j] = FT(v[j]); }
  }
  return f;
}

// KT uchar: the caches are the 8 bit form (kc, vc are ikkvq's kq, vq)
template <typename KT, typename FT, typename QT>
static inline void ikattfn_body(device const float *qc, device const KT *kc, device const KT *vc,
                                device const half *bt, device const float *proj, device float *out,
                                constant uint *p, uint3 tgp, uint sg, uint lane,
                                threadgroup FT *ktile, threadgroup FT *vtile) {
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
    constexpr bool Q8 = metal::is_same<KT, uchar>::value;
    const ulong rs = Q8 ? kvw + (kvw / 64) * 4 : kvw;
    const device KT *kp = kc + ulong(uint(k0) % ring) * rs + kv_head * D;
    const device KT *vp = vc + ulong(uint(k0) % ring) * rs + kv_head * D;
    // (8 bit: the side word of the head's group g is at the row's kvw + (kv_head * 2 + g) * 4)
    const device KT *ks = kc + ulong(uint(k0) % ring) * rs + kvw + kv_head * 8;
    const device KT *vs = vc + ulong(uint(k0) % ring) * rs + kvw + kv_head * 8;
    if constexpr (Q8) {
      // (the keys' and values' tile once for the threadgroup's 4 simdgroups)
      threadgroup_barrier(mem_flags::mem_threadgroup);
      ikfn_tile_q<FT>(ktile, (const device uchar *)kp, (const device uchar *)ks, rs, sg * 32u + lane);
      ikfn_tile_q<FT>(vtile, (const device uchar *)vp, (const device uchar *)vs, rs, sg * 32u + lane);
      threadgroup_barrier(mem_flags::mem_threadgroup);
    }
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
      vec<FT, 8> k0f, k1f;
      if constexpr (Q8) {
        k0f = ikfn_loadt<FT>(ktile + id * 16, 128, fm, fn);
        k1f = ikfn_loadt<FT>(ktile + 16 * 128 + id * 16, 128, fm, fn);
      } else {
        k0f = ikfn_load<FT>(kp + id * 16, kvw, fm, fn);
        k1f = ikfn_load<FT>(kp + 16 * kvw + id * 16, kvw, fm, fn);
      }
      ikfn_mma_s(st[0], st[1], qf, k0f, k1f);
    }
    // the scale, the relative term, what a row may not see (a key block where every row of the simdgroup sees
    // every key beyond the relative extent, and inside the window, takes the scale only: the same bits,
    // task #1050, as mlx's has_band test; IKNOPLAIN, the sliding layers' build, never does)
    const int dlo = S - L + q0 + tm;
#ifdef IKNOPLAIN
    const bool plain = false;
#else
    const bool plain = (q0 + tm + 15 < L) && (dlo - (k0 + 31) >= R) && (WINDOW == 0 || dlo + 15 - k0 < WINDOW);
#endif
    if (plain) {
      #pragma clang loop unroll(full)
      for (short ik = 0; ik < 2; ik++) {
        #pragma clang loop unroll(full)
        for (short e = 0; e < 8; e++) { st[ik][e] = st[ik][e] * qscale; }
      }
    } else {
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
        vec<FT, 8> v0f, v1f;
        if constexpr (Q8) {
          v0f = ikfn_loadt<FT>(vtile + ik * 16 * 128 + id * 16, 128, fm, fn);
          v1f = ikfn_loadt<FT>(vtile + ik * 16 * 128 + id * 16 + 16, 128, fm, fn);
        } else {
          v0f = ikfn_load<FT>(vp + ik * 16 * kvw + id * 16, kvw, fm, fn);
          v1f = ikfn_load<FT>(vp + ik * 16 * kvw + id * 16 + 16, kvw, fm, fn);
        }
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
  ikattfn_body<float, half, half>(qc, kc, vc, bt, proj, out, p, tgp, sg, lane, nullptr, nullptr);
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
  ikattfn_body<IKKV, IKFT, IKFQ>(qc, kc, vc, bt, proj, out, p, tgp, sg, lane, nullptr, nullptr);
}

// ikattfnk on the 8 bit caches (ikkvq's kq, vq in place of kc, vc); p as ikattfnk's
kernel void ikattfnq(device const float *qc [[buffer(0)]], device const uchar *kq [[buffer(1)]],
                     device const uchar *vq [[buffer(2)]], device const half *bt [[buffer(3)]],
                     device const float *proj [[buffer(4)]], device float *out [[buffer(5)]],
                     constant uint *p [[buffer(30)]],
                     uint3 tgp [[threadgroup_position_in_grid]],
                     uint sg [[simdgroup_index_in_threadgroup]],
                     uint lane [[thread_index_in_simdgroup]]) {
  threadgroup IKFT ktile[32 * 128];
  threadgroup IKFT vtile[32 * 128];
  ikattfn_body<uchar, IKFT, IKFQ>(qc, kq, vq, bt, proj, out, p, tgp, sg, lane, ktile, vtile);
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

// The router's scores as one SIMD group a (position, expert) with float4 loads and one simd_sum (task #1050,
// XO_INK_FUSE bit 2251799813685248): ikrouter's and ikrouterw's sums add the terms one lane after another to
// keep an old order; this adds each lane's terms of 4 apart and sums the lanes in the hardware's order, so the
// scores' last bits differ (a near tie in the picks can flip). K a multiple of 128. p: K, xoff, E, xstride
kernel void ikrouterp(device const float *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]], uint li [[thread_index_in_simdgroup]]) {
  uint K = p[0], bi = t.y / p[2], e = t.y % p[2];
  const device float4 *xr = (const device float4 *)(x + p[1] + bi * p[3]);
  const device float4 *wr = (const device float4 *)(w + ulong(e) * K);
  float a = 0;
  for (uint i = li; i < K / 4u; i += 32u) {
    float4 wv = wr[i], xv = xr[i];
    a += wv.x * xv.x + wv.y * xv.y + wv.z * xv.z + wv.w * xv.w;
  }
  float tot = simd_sum(a);
  if (li == 0u) out[t.y] = 1.0f / (1.0f + exp(-tot));
}

// ikrouter's scores bit for bit with its loads hoisted (task #1050, XO_INK_FUSE bit 4503599627370496): lane l adds
// the terms l, l + 32, l + 64, ... one after another as ikrouter's lane does (the same adds, so the same bits), but
// 8 terms' loads of the weights and of the stream are issued before the 8 adds, where ikrouter's loop waits on each.
// K a multiple of 256. p: K, xoff, E, xstride
kernel void ikrouteru(device const float *w [[buffer(0)]], device const float *x [[buffer(1)]],
                      device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]]) {
  uint K = p[0], bi = t.y / p[2], e = t.y % p[2];
  const device float *xr = x + p[1] + bi * p[3];
  const device float *wr = w + ulong(e) * K;
  float a = 0;
  for (uint i0 = t.x; i0 < K; i0 += 256u) {
    float wv[8], xv[8];
    for (uint j = 0; j < 8u; j++) {
      wv[j] = wr[i0 + 32u * j];
      xv[j] = xr[i0 + 32u * j];
    }
    for (uint j = 0; j < 8u; j++) a += wv[j] * xv[j];
  }
  a = simd_sum(a);
  if (t.x == 0) out[t.y] = 1.0f / (1.0f + exp(-a));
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

// Flash decode for one position of a full-attention layer (XO_INK_FUSE bit 9007199254740992, task #1051), ported from
// oMLX's patches/inkling2/fused.py (Apache-2.0): long_attention and long_attention_merge, one query, D 128, ROWS
// heads a kv head. ikattfb makes the relative terms of the nearest E keys, bias[h * S2 + e] for head h and distance e
// (ikattrl1's sum without the scores). ikattfd: a threadgroup of 8 SIMD groups, a SIMD group the 256 keys of a split
// for a kv head: lane j is key tile + j for the products with q (scaled by rsqrt(D) and log2 e, in threadgroup memory
// as float4), the online softmax in base 2 over the 32 keys of a tile (simd_max, simd_sum), then the values a lane 4
// dimensions with the tile's weights staged in threadgroup memory; (acc, m, l) go to part[(h * splits + split) * 130].
// ikattfm: a threadgroup a head folds the splits g in SIMD group g % 8 in ascending g, the sink in the largest value
// and the sum, and writes out[h * D + d] = sum / l * sigmoid(gate). No score buffer.
// ikattfb p: S2, pos, d_rel, extent. A thread a (head, distance).
kernel void ikattfb(device float *bs [[buffer(0)]], device const float *r [[buffer(1)]],
                    device const ushort *rel [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint E = p[3], h = t / E, e = t % E;
  if (e > p[1]) return;
  const device float *rr = r + h * p[2];
  float a = 0;
  for (uint d = 0; d < p[2]; d++) a += rr[d] * ikbf(rel[d * E + e]);
  bs[ulong(h) * p[0] + e] = a;
}

// ikattfd3 (3 heads a kv head) p: D (128), kv width, KT (keys), splits, ring, S2, extent, keys a split (a multiple of 32), kv heads
kernel void ikattfd3(device const float *qc [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                     device const IKKV *vc [[buffer(2)]], device const float *bs [[buffer(3)]],
                     device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  constexpr float LOG2E = 1.4426950408889634f;
  constexpr uint ROWS = 3u;  // (heads a kv head)
  const uint D = 128u;
  threadgroup float4 qs[ROWS][32];
  threadgroup float ps[8][ROWS][32];
  uint KH = p[8], g = tg.y % KH, split = (tg.y / KH) * 8u + sg;
  float qscale = rsqrt(float(p[0])) * LOG2E;
  for (uint i = tid; i < ROWS * 32u; i += 256u) {
    uint row = i / 32u, c = i % 32u;
    const device float *qp = qc + (g * ROWS + row) * D + c * 4u;
    qs[row][c] = float4(qp[0], qp[1], qp[2], qp[3]) * qscale;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (split >= p[3]) return;
  uint SP = p[7], s0 = split * SP, s1 = min(p[2], s0 + SP);
  uint last = p[2] - 1u;
  float m[ROWS], l[ROWS], acc[ROWS][4];
  for (uint r = 0; r < ROWS; ++r) {
    m[r] = -INFINITY; l[r] = 0.0f;
    for (uint i = 0; i < 4; ++i) acc[r][i] = 0.0f;
  }
  for (uint tile = s0; tile < s1; tile += 32u) {
    uint j = tile + lane;
    float sc[ROWS];
    if (j < s1) {
      float kd[ROWS];
      for (uint r = 0; r < ROWS; ++r) kd[r] = 0.0f;
      const device IKKV *kp = kc + ulong(j % p[4]) * p[1] + g * D;
      for (uint c = 0; c < 32u; ++c) {
        const float4 kv = float4(kp[4 * c], kp[4 * c + 1], kp[4 * c + 2], kp[4 * c + 3]);
        for (uint r = 0; r < ROWS; ++r) kd[r] += dot(qs[r][c], kv);
      }
      uint d = last - j;
      for (uint r = 0; r < ROWS; ++r) {
        float s = kd[r];
        if (d < p[6]) s += bs[ulong(g * ROWS + r) * p[5] + d] * LOG2E;
        sc[r] = s;
      }
    } else {
      for (uint r = 0; r < ROWS; ++r) sc[r] = -INFINITY;
    }
    float pr[ROWS];
    for (uint r = 0; r < ROWS; ++r) {
      const float mn = max(m[r], simd_max(sc[r]));
      if (mn == -INFINITY) { pr[r] = 0.0f; continue; }
      const float f = m[r] == -INFINITY ? 0.0f : fast::exp2(m[r] - mn);
      pr[r] = sc[r] == -INFINITY ? 0.0f : fast::exp2(sc[r] - mn);
      l[r] = l[r] * f + simd_sum(pr[r]);
      for (uint i = 0; i < 4; ++i) acc[r][i] *= f;
      m[r] = mn;
    }
    const uint nk = min(32u, s1 - tile);
    for (uint r = 0; r < ROWS; ++r) ps[sg][r][lane] = pr[r];
    simdgroup_barrier(mem_flags::mem_threadgroup);
    for (uint kk = 0; kk < nk; ++kk) {
      const device IKKV *vp = vc + ulong((tile + kk) % p[4]) * p[1] + g * D + lane * 4u;
      const float4 vv = float4(vp[0], vp[1], vp[2], vp[3]);
      for (uint r = 0; r < ROWS; ++r) {
        const float pk = ps[sg][r][kk];
        if (pk != 0.0f) {
          for (uint i = 0; i < 4; ++i) acc[r][i] += pk * vv[i];
        }
      }
    }
    simdgroup_barrier(mem_flags::mem_threadgroup);
  }
  for (uint r = 0; r < ROWS; ++r) {
    device float *pp = part + (ulong(g * ROWS + r) * p[3] + split) * (D + 2u);
    for (uint i = 0; i < 4; ++i) pp[lane * 4u + i] = acc[r][i];
    if (lane == 0u) { pp[D] = m[r]; pp[D + 1u] = l[r]; }
  }
}
// ikattfm p: D (128), splits, sink offset in proj, gate offset in proj. A threadgroup of 256 threads a head (tg.y).
kernel void ikattfm(device const float *part [[buffer(0)]], device const float *proj [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]],
                    uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  constexpr float LOG2E = 1.4426950408889634f;
  const uint D = 128u, DPL = 4u, NSG = 8u;
  uint h = tg.y, nsplit = p[1];
  const device float *pp = part + ulong(h) * nsplit * (D + 2u);
  const float sk = proj[p[2] + h] * LOG2E;
  threadgroup float tm[8];
  threadgroup float to[8][129];
  float mt = sk;
  for (uint g = sg * 32u + lane; g < nsplit; g += NSG * 32u) mt = max(mt, pp[g * (D + 2u) + D]);
  mt = simd_max(mt);
  if (lane == 0u) tm[sg] = mt;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint i = 0; i < NSG; ++i) mt = max(mt, tm[i]);
  float lt = 0.0f;
  float o[4] = {0.0f, 0.0f, 0.0f, 0.0f};
  for (uint g = sg; g < nsplit; g += NSG) {
    const float mg = pp[g * (D + 2u) + D];
    if (mg == -INFINITY) continue;
    const float f = fast::exp2(mg - mt);
    lt += pp[g * (D + 2u) + D + 1u] * f;
    for (uint i = 0; i < DPL; ++i) o[i] += pp[g * (D + 2u) + lane + 32u * i] * f;
  }
  for (uint i = 0; i < DPL; ++i) to[sg][lane + 32u * i] = o[i];
  if (lane == 0u) to[sg][D] = lt;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (sg != 0u) return;
  lt = fast::exp2(sk - mt);
  for (uint i = 0; i < NSG; ++i) lt += to[i][D];
  const float inv = 1.0f / lt;
  for (uint i = 0; i < DPL; ++i) {
    float o_sum = 0.0f;
    for (uint j = 0; j < NSG; ++j) o_sum += to[j][lane + 32u * i];
    uint z = h * D + lane + 32u * i;
    out[z] = (o_sum * inv) / (1.0f + exp(-proj[p[3] + z]));
  }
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

// One position's picked experts as mlx's gather_qmv runs one row of x (task #1050, XO_INK_FUSE bit 281474976710656).
// A port of fp_gather_qmv, mlx 0.32.5, mlx/backend/metal/kernels/fp_quantized.h (fp_qmv_impl, qdot, qdot_safe),
// under mlx's MIT license, Copyright (c) 2023 Apple Inc., whose notice is printed in full in this file's header.
// mlx dispatches a row of x (M = 1) through gather_qmv (quantized.cpp, GatherQMM::eval_gpu: the sorted form wants
// B >= 16 and B / E >= 4, and M >= vector_limit goes to gather_qmm); the form is fp_gather_qmv_fast only when
// K % 512 == 0 (qmv_fast_k_alignment), and the model's K are 2304 and 1152, so the form here is fp_qmv_impl: a
// threadgroup of 2 SIMD groups of 4 rows each, a lane 8 values of every block of 256 (one scale a pair of lanes),
// the lane's 8 products summed as 2 groups of 4 and the group's scale applied once, the lanes added by simd_sum.
// The gate and up rows of an expert are rows 2i and 2i + 1 here, so a SIMD group's 4 rows are 2 units of the
// activation. mlx rounds a product's result to bf16; this keeps the float.
// qdot for 8 codes: v holds them low nibble first.
static inline float ikmqdot(uint v, const thread float *x, float scale) {
  float acc = 0;
  for (uint i = 0; i < 2; i++) {
    uint q = v >> (16u * i);
    acc += x[4 * i] * float(ikxn_fp4(uchar(q))) + x[4 * i + 1] * float(ikxn_fp4(uchar(q >> 4))) +
           x[4 * i + 2] * float(ikxn_fp4(uchar(q >> 8))) + x[4 * i + 3] * float(ikxn_fp4(uchar(q >> 12)));
  }
  return scale * acc;
}
// Four rows of K values against x[lane * 8 ...]: the SIMD group's sums (every lane holds them after simd_sum).
// w and s point at the first row; a row is K / 8 words and K / 16 scale bytes.
static inline void ikmqmv(const device uint *w, const device uchar *s, const device float *x, uint K, uint lane,
                          thread float *r) {
  for (uint k = 0; k < K; k += 256) {
    uint at = k + lane * 8;
    if (at >= K) break;
    float xv[8];
    for (uint i = 0; i < 8; i++) xv[i] = x[k + lane * 8 + i];
    for (uint row = 0; row < 4; row++) {
      float sc = float(ikxn_e4m3(s[ulong(row) * (K / 16) + k / 16 + lane / 2]));
      r[row] += ikmqdot(w[ulong(row) * (K / 8) + k / 8 + lane], xv, sc);
    }
  }
  for (uint row = 0; row < 4; row++) r[row] = simd_sum(r[row]);
}

// The pairs (position * picks + pick) sorted by expert, then by pair: ord[rank] = pair (mlx's pair_order in oMLX's
// moe_verify_gather.py, Apache-2.0). p: pairs, picks
kernel void ikpord(device const uint *idx [[buffer(0)]], device uint *ord [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint P = p[0], NP = p[1];
  if (t >= P) return;
  uint e = idx[(t / NP) * 32 + t % NP], rank = 0;
  for (uint q = 0; q < P; q++) {
    uint f = idx[(q / NP) * 32 + q % NP];
    rank += (f < e || (f == e && q < t)) ? 1u : 0u;
  }
  ord[rank] = t;
}

// ikx13f for a threadgroup of 2 SIMD groups, 4 units of the activation. A threadgroup (4 units, position * pick).
// p: H, I, xoff, picks, xstride, b0
kernel void ikx13m(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                   device const uint *idx [[buffer(4)]], device float *h [[buffer(5)]],
                   device const uint *ord [[buffer(6)]], constant uint *p [[buffer(30)]],
                   uint2 tg0 [[threadgroup_position_in_grid]],
                   uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  // p[6]: 1 the pair on the grid's x, 2 the same through ord (ikpord: the pairs by expert, mlx's verify_experts order)
  uint2 tg = p[6] != 0 ? tg0.yx : tg0;
  if (p[6] == 2) tg.y = ord[tg.y];
  uint H = p[0], I = p[1], NP = p[3], bi = p[5] + tg.y / NP, pick = tg.y % NP, e = idx[bi * 32 + pick];
  uint u0 = tg.x * 4 + sg * 2;
  ulong row = ulong(e) * 2 * I + 2 * u0;
  float r[4] = {0, 0, 0, 0};
  ikmqmv(w + row * (H / 8), s + row * (H / 16), x + p[2] + bi * p[4], H, lane, r);
  float k = gs[e] / 2688.0f;
  if (lane == 0) {
    h[(bi * NP + pick) * I + u0] = iksitu(r[0] * k, r[1] * k);
    h[(bi * NP + pick) * I + u0 + 1] = iksitu(r[2] * k, r[3] * k);
  }
}

// ikx2f's products for a threadgroup of 2 SIMD groups, 8 rows: part[(b * picks + pick) * H + r] is the row's
// product with the pick's activation; ikxsum adds the picks in order with their weights. A threadgroup (8 rows,
// position * pick). p: H, I, picks
kernel void ikx2m(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                  device const float *h [[buffer(2)]], device const uint *idx [[buffer(3)]],
                  device float *part [[buffer(4)]], device const uint *ord [[buffer(5)]], constant uint *p [[buffer(30)]],
                  uint2 tg0 [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                  uint lane [[thread_index_in_simdgroup]]) {
  uint2 tg = p[3] != 0 ? tg0.yx : tg0;
  if (p[3] == 2) tg.y = ord[tg.y];
  uint H = p[0], I = p[1], NP = p[2], bi = tg.y / NP, pick = tg.y % NP, e = idx[bi * 32 + pick];
  uint r0 = tg.x * 8 + sg * 4;
  ulong row = ulong(e) * H + r0;
  float r[4] = {0, 0, 0, 0};
  ikmqmv(w + row * (I / 8), s + row * (I / 16), h + tg.y * I, I, lane, r);
  if (lane < 4) part[tg.y * H + r0 + lane] = r[lane];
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

// ikx13fg and ikx2fg for a batch of at most 8 positions (task #1050, XO_INK_FUSE bit 4398046511104): an expert has
// at most 8 users, so the sums are eight registers (a loop over the lane's runtime count n indexed an array of
// IKB, 64, floats that the compiler kept in thread memory), the users' offsets are read once, and a lane's blocks
// are loaded five at a time before they are decoded and added (the loads of the next blocks wait for no sum). The
// adds are written as ikx13fg and ikx2fg write them, block after block in the lane's order and a user's
// product as ikfpdot makes it, so the result is the same bits (the removed experiment of task #1035 differs in
// that it put a block's value through memory before it was added).
#define IKV8 8u
template <uint IKVC>
static inline void ikx13fvT(device const uint *w, device const uchar *s,
                    device const float *gs, device const float *x,
                    device const uint *users, device float *h,
                    constant uint *p, uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], e = t.y / I, i = t.y % I, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device uint *wg = w + row * (H / 8), *wu = w + (row + 1) * (H / 8);
  const device uchar *sg = s + row * (H / 16), *su = s + (row + 1) * (H / 16);
  uint xo[IKV8];
  float ag[IKV8], au[IKV8];
  for (uint k = 0; k < IKV8; k++) {
    ag[k] = 0;
    au[k] = 0;
    xo[k] = k < n ? p[2] + (users[e * IKU + 1 + k] / 32) * p[4] : 0u;
  }
  uint nbk = H / 16;
  for (uint c0 = t.x; c0 < nbk; c0 += 32u * IKVC) {
    uint g0[IKVC], g1[IKVC], u0[IKVC], u1[IKVC];
    float eg[IKVC], eu[IKVC];
    for (uint j = 0; j < IKVC; j++) {
      uint bl = c0 + 32u * j;
      if (bl < nbk) {
        g0[j] = wg[bl * 2]; g1[j] = wg[bl * 2 + 1]; u0[j] = wu[bl * 2]; u1[j] = wu[bl * 2 + 1];
        eg[j] = ike4m3(uint(sg[bl])); eu[j] = ike4m3(uint(su[bl]));
      }
    }
    for (uint j = 0; j < IKVC; j++) {
      uint bl = c0 + 32u * j;
      if (bl >= nbk) break;
      IKFPDEC(cg, g0[j], g1[j])
      IKFPDEC(cu, u0[j], u1[j])
#pragma unroll
      for (uint k = 0; k < IKV8; k++) {
        if (k < n) {
          const device float *y = x + xo[k] + bl * 16;
          ag[k] += ikfpdot(cg, eg[j], y);
          au[k] += ikfpdot(cu, eu[j], y);
        }
      }
    }
  }
  float kk = gs[e] / 2688.0f;
#pragma unroll
  for (uint k = 0; k < IKV8; k++) {
    if (k < n) {
      float g = simd_sum(ag[k]), u = simd_sum(au[k]);
      uint us = users[e * IKU + 1 + k];
      if (t.x == 0) h[((us / 32) * NP + us % 32) * I + i] = iksitu(g * kk, u * kk);
    }
  }
}

// ikx2fg likewise. p: H, I, picks
template <uint IKVC>
static inline void ikx2fvT(device const uint *w, device const uchar *s,
                   device const float *h, device const uint *users,
                   device float *part, constant uint *p,
                   uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[2], e = t.y / H, r = t.y % H, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * H + r;
  const device uint *wr = w + row * (I / 8);
  const device uchar *sr = s + row * (I / 16);
  uint ho[IKV8];
  float acc[IKV8];
  for (uint k = 0; k < IKV8; k++) {
    acc[k] = 0;
    uint us = k < n ? users[e * IKU + 1 + k] : 0u;
    ho[k] = ((us / 32) * NP + us % 32) * I;
  }
  uint nbk = I / 16;
  for (uint c0 = t.x; c0 < nbk; c0 += 32u * IKVC) {
    uint v0[IKVC], v1[IKVC];
    float es[IKVC];
    for (uint j = 0; j < IKVC; j++) {
      uint bl = c0 + 32u * j;
      if (bl < nbk) {
        v0[j] = wr[bl * 2]; v1[j] = wr[bl * 2 + 1];
        es[j] = ike4m3(uint(sr[bl]));
      }
    }
    for (uint j = 0; j < IKVC; j++) {
      uint bl = c0 + 32u * j;
      if (bl >= nbk) break;
      IKFPDEC(c, v0[j], v1[j])
#pragma unroll
      for (uint k = 0; k < IKV8; k++) {
        if (k < n) acc[k] += ikfpdot(c, es[j], h + ho[k] + bl * 16);
      }
    }
  }
#pragma unroll
  for (uint k = 0; k < IKV8; k++) {
    if (k < n) {
      float d = simd_sum(acc[k]);
      uint us = users[e * IKU + 1 + k];
      if (t.x == 0) part[((us / 32) * NP + us % 32) * H + r] = d;
    }
  }
}

kernel void ikx13fv(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  ikx13fvT<5>(w, s, gs, x, users, h, p, t);
}
kernel void ikx2fv(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *h [[buffer(2)]], device const uint *users [[buffer(3)]],
                   device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  ikx2fvT<5>(w, s, h, users, part, p, t);
}
kernel void ikx13fv1(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  ikx13fvT<1>(w, s, gs, x, users, h, p, t);
}
kernel void ikx2fv1(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *h [[buffer(2)]], device const uint *users [[buffer(3)]],
                   device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  ikx2fvT<1>(w, s, h, users, part, p, t);
}
kernel void ikx13fv2(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  ikx13fvT<2>(w, s, gs, x, users, h, p, t);
}
kernel void ikx2fv2(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                   device const float *h [[buffer(2)]], device const uint *users [[buffer(3)]],
                   device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  ikx2fvT<2>(w, s, h, users, part, p, t);
}

// Diagnostics for task #1050 (not for the engine; results wrong on purpose): ikx13fz1 reads the weights and scales of
// ikx13fg and adds their words, no activations and no decode; ikx13fz2 decodes and adds with the activations but reads
// no weights (words made from the lane and block).
kernel void ikx13fz1(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], e = t.y / I, i = t.y % I, n = users[e * IKU];
  if (n == 0) return;
  ulong row = ulong(e) * 2 * I + 2 * i;
  const device uint *wg = w + row * (H / 8), *wu = w + (row + 1) * (H / 8);
  const device uchar *sg = s + row * (H / 16), *su = s + (row + 1) * (H / 16);
  uint a = 0;
  for (uint bl = t.x; bl < H / 16; bl += 32) {
    a += wg[bl * 2] + wg[bl * 2 + 1] + wu[bl * 2] + wu[bl * 2 + 1] + uint(sg[bl]) + uint(su[bl]);
  }
  float v = simd_sum(float(a & 255u));
  if (t.x == 0) h[((users[e * IKU + 1] / 32) * NP + users[e * IKU + 1] % 32) * I + i] = v;
}
kernel void ikx13fz2(device const uint *w [[buffer(0)]], device const uchar *s [[buffer(1)]],
                    device const float *gs [[buffer(2)]], device const float *x [[buffer(3)]],
                    device const uint *users [[buffer(4)]], device float *h [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], I = p[1], NP = p[3], e = t.y / I, i = t.y % I, n = users[e * IKU];
  if (n == 0) return;
  float ag[IKB], au[IKB];
  for (uint k = 0; k < n; k++) { ag[k] = 0; au[k] = 0; }
  for (uint bl = t.x; bl < H / 16; bl += 32) {
    uint g0 = bl * 2654435761u + i, g1 = g0 * 40503u, u0 = g1 + e, u1 = u0 * 69069u;
    float eg = 1.0f, eu = 1.0f;
    IKFPDEC(cg, g0, g1)
    IKFPDEC(cu, u0, u1)
    for (uint k = 0; k < n; k++) {
      const device float *y = x + p[2] + (users[e * IKU + 1 + k] / 32) * p[4] + bl * 16;
      ag[k] += ikfpdot(cg, eg, y);
      au[k] += ikfpdot(cu, eu, y);
    }
  }
  for (uint k = 0; k < n; k++) {
    float g = simd_sum(ag[k]), u = simd_sum(au[k]);
    uint us = users[e * IKU + 1 + k];
    if (t.x == 0) h[((us / 32) * NP + us % 32) * I + i] = g + u;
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

// ikxslots with a SIMD group an expert (task #1051, the by-expert bookkeeping): the same slotof, slotb and texp, bit
// for bit. The first slot of an expert is the sum over the experts before it of their users rounded up to tiles,
// taken by the lanes together (a lane a stride of 32 experts, then simd_sum: integers, so the same sum), and the
// slots and tiles are written a lane at a time. One thread an expert took 176 us a layer on a 2,048 position batch.
// Rows are the experts (run: 32 lanes by experts rows); p: experts, slots
kernel void ikxslotsp(device const uint *users [[buffer(0)]], device uint *slotof [[buffer(1)]],
                      device uint *slotb [[buffer(2)]], device uint *texp [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint e = t.y, lane = t.x;
  uint n = users[e * IKU], part = 0;
  for (uint f = lane; f < e; f += 32) part += (users[f * IKU] + IKXM - 1) / IKXM * IKXM;
  uint base = simd_sum(part);
  uint nt = (n + IKXM - 1) / IKXM;
  for (uint k = lane; k < nt * IKXM; k += 32) {
    if (k < n) {
      uint us = users[e * IKU + 1 + k];
      slotof[us] = base + k;
      slotb[base + k] = us;
    } else {
      slotb[base + k] = 0xffffffffu;
    }
  }
  for (uint tt = lane; tt < nt; tt += 32) texp[base / IKXM + tt] = e;
  if (e + 1 == p[0]) {
    for (uint sl = base + nt * IKXM + lane; sl < p[1]; sl += 32) slotb[sl] = 0xffffffffu;
    for (uint tt = base / IKXM + nt + lane; tt < p[1] / IKXM; tt += 32) texp[tt] = 0xffffffffu;
  }
}

// ikxslots with every user in a tile of its own (task #1050, XO_INK_FUSE bit 140737488355328): a row's product
// then never shares a tile with another position's row. A thread an expert; p: experts, slots
kernel void ikxslots1(device const uint *users [[buffer(0)]], device uint *slotof [[buffer(1)]],
                      device uint *slotb [[buffer(2)]], device uint *texp [[buffer(3)]],
                      constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint n = users[e * IKU], base = 0;
  for (uint f = 0; f < e; f++) base += users[f * IKU] * IKXM;
  for (uint k = 0; k < n; k++) {
    uint us = users[e * IKU + 1 + k], sl = base + k * IKXM;
    slotof[us] = sl;
    slotb[sl] = us;
    for (uint j = 1; j < IKXM; j++) slotb[sl + j] = 0xffffffffu;
    texp[sl / IKXM] = e;
  }
  if (e + 1 == p[0]) {
    for (uint sl = base + n * IKXM; sl < p[1]; sl++) slotb[sl] = 0xffffffffu;
    for (uint t = (base + n * IKXM) / IKXM; t < p[1] / IKXM; t++) texp[t] = 0xffffffffu;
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

kernel void ikxqfhp(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
  // (the next step's words and scales are loaded before this step's product runs: a step's loads were issued
  // after the barrier and waited for at once; the same products)
  uint rr = lid / 2, wc0 = (lid % 2) * 4;
  ulong rowb = ulong(e) * R + row0 + rr;
  const device uint *wp = w + rowb * (k / 8) + wc0;
  const device uchar *sp = s + rowb * (k / 16) + wc0 / 2;
  uint4 vc = uint4(wp[0], wp[1], wp[2], wp[3]);
  uint2 sc = uint2(sp[0], sp[1]);
  for (uint kk = 0; kk < k; kk += 64) {
    uint4 vn = vc;
    uint2 sn = sc;
    if (kk + 64 < k) {
      vn = uint4(wp[(kk + 64) / 8], wp[(kk + 64) / 8 + 1], wp[(kk + 64) / 8 + 2], wp[(kk + 64) / 8 + 3]);
      sn = uint2(sp[(kk + 64) / 16], sp[(kk + 64) / 16 + 1]);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint v = vc[q];
      float es = float(ikxn_e4m3(uchar(sc[q / 2])));
      threadgroup IKH16 *o = wt + rr * 64 + (wc0 + q) * 8;
      for (uint n = 0; n < 8; n++) o[n] = static_cast<IKH16>(es * float(ikxn_fp4(uchar((v >> (4u * n)) & 15u))));
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * IKXM);
    op.run(mA, B, ct);
    vc = vn;
    sc = sn;
  }
  ct.store(mC);
}

// Diagnostics for task #1050 (XO_INK_XQD=1 or 2; results wrong): ikxqfhd1 is ikxqfh without the product (loads and unpack only), ikxqfhd2 with a plain shift for the decode.
kernel void ikxqfhd1(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
    if (kk == 0xfffffff0u) op.run(mA, B, ct);
  }
  ct.store(mC);
}


kernel void ikxqfhd2(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
      for (uint n = 0; n < 8; n++) o[n] = static_cast<IKH16>(es * float((v >> (4u * n)) & 15u));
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
// ikctln writing the normalised rows as IKH16 (what ikcopyh made of them; task #1051)
kernel void ikctlnh(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                   device IKH16 *xn [[buffer(2)]], constant uint *p [[buffer(30)]],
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
  device IKH16 *o = xn + ulong(bi) * 2 * H;
  for (uint i = tid; i < H; i += IKW) {
    o[i] = IKH16(xr[i] * rx);
    o[H + i] = IKH16(mr[i] * rm);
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
                      device float *out [[buffer(6)]], device IKH16 *oh [[buffer(7)]], constant uint *p [[buffer(30)]],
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
  for (uint d = tid; d < H; d += IKW) {
    float v = o[d] * r * (weighted ? ikbf(wy[d]) : 1.0f);
    o[d] = v;
    // (p[13]: query 0's result also as IKH16 at bi * H + d, what ikcopyh made of it; task #1051)
    if (p[13] != 0u && y == 0u) oh[bi * H + d] = IKH16(v);
  }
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

// (task #1051) ikdeq8h + ikmmxh in one kernel (what mlx's qmm_t_nax does for a dense matrix): the 64 x 64 tile of the 8 bit rows
// decoded into threadgroup memory as IKH16(code * scale + bias), as ikdeq8h writes it, then matmul2d on the batch's inputs
// (half or bfloat as ikcopyh writes them). p: positions (a multiple of 32), rows (a multiple of 64), k, first row, rows.
kernel void ikqmm8h(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                    device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                    device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  // 128 positions a group (four products of 32 on one decoded tile of rows: the tile was decoded once a 32 positions before)
  threadgroup IKH16 wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64, pos0 = tg.y * 128;
  tensor<device IKH16, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup IKH16, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto a0 = A.slice(0, pos0);
  auto ct0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  auto ct1 = ct0; auto ct2 = ct0; auto ct3 = ct0;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct0.get_capacity(); ++i) {
    if (ct0.is_valid_element(i)) { ct0[i] = 0; ct1[i] = 0; ct2[i] = 0; ct3[i] = 0; }
  }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (a thread decodes 8 consecutive words of one row of the tile: one scale and bias, two 16 byte loads)
    {
      uint r = lid / 2, wc0 = (lid % 2) * 8;
      threadgroup IKH16 *o = wt + r * 64 + wc0 * 4;
      if (row0 + r < p[4]) {
        ulong row = ulong(p[3]) + row0 + r;
        ulong grp = row * (k / 64) + kk / 64;
        float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
        device const uint4 *wv = (device const uint4 *)(w + row * (k / 4) + kk / 4 + wc0);
        #pragma clang loop unroll(full)
        for (uint h = 0; h < 2; h++) {
          uint4 v4 = wv[h];
          #pragma clang loop unroll(full)
          for (uint j = 0; j < 4; j++) {
            uint v = v4[j];
            threadgroup IKH16 *oo = o + (h * 4 + j) * 4;
            oo[0] = IKH16(float(v & 255u) * sc + bs); oo[1] = IKH16(float((v >> 8) & 255u) * sc + bs);
            oo[2] = IKH16(float((v >> 16) & 255u) * sc + bs); oo[3] = IKH16(float(v >> 24) * sc + bs);
          }
        }
      } else {
        #pragma clang loop unroll(full)
        for (uint j = 0; j < 32; j++) { o[j] = 0; }
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    if (pos0 < p[0]) { auto mA0 = A.slice(kk, pos0); op.run(mA0, B, ct0); }
    if (pos0 + 32 < p[0]) { auto mA1 = A.slice(kk, pos0 + 32); op.run(mA1, B, ct1); }
    if (pos0 + 64 < p[0]) { auto mA2 = A.slice(kk, pos0 + 64); op.run(mA2, B, ct2); }
    if (pos0 + 96 < p[0]) { auto mA3 = A.slice(kk, pos0 + 96); op.run(mA3, B, ct3); }
          }
  if (pos0 < p[0]) { ct0.store(C.slice(row0, pos0)); }
  if (pos0 + 32 < p[0]) { ct1.store(C.slice(row0, pos0 + 32)); }
  if (pos0 + 64 < p[0]) { ct2.store(C.slice(row0, pos0 + 64)); }
  if (pos0 + 96 < p[0]) { ct3.store(C.slice(row0, pos0 + 96)); }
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

// One position's attention as MLX's sdpa_vector_2pass (task #1050; mlx/backend/metal/kernels/sdpa_vector.h, MIT,
// Apple), which oMLX runs below 32,768 keys: a bias band, then a pass over key blocks, then a merge. Here the
// bias band is the relative term (ikattrl1's sum over d_rel) for the E nearest keys, and the merge also takes
// the sink's start and the output gate.
// ikatp1: a threadgroup a (key block tg.x, kv head tg.y) of one SIMD group a head, a lane 4 of the 128 values;
// the block's keys c = block, block + B, ... (KT of them, the first at ring slot (J0 + c) % RING); the online
// softmax's partial output (unnormalised), sum and largest score, the first block starting from the sink.
// part[(h * B + b) * 128 + d]; then sums [h * B + b] and maxs [heads * B + h * B + b] after the partials.
// the relative term of the E nearest keys: lane l < d_rel holds r[h, l], the sum over lanes of r * rel[l * E + e]
// p: unused, kv width, ring, J0, KT, E, B, per, scale/sqrt(D) bits, sink offset, heads, d_rel
kernel void ikatp1(device const float *qm [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                   device const IKKV *vc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                   device const float *sink [[buffer(4)]], device float *part [[buffer(5)]],
                   device const float *rr [[buffer(6)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                   uint lid [[thread_index_in_threadgroup]]) {
  uint sg = lid / 32u, lane = lid % 32u, g = tg.y, h = g * p[7] + sg, blk = tg.x, B = p[6], KT = p[4], E = p[5];
  float sd = as_type<float>(p[8]);
  float q[4], o[4] = {0, 0, 0, 0};
  const device float *qp = qm + ulong(g * 8u + sg) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) q[i] = qp[i] * sd;
  float mx = -3.0e38f, sm = 0;
  if (blk == 0) { mx = sink[p[9] + h]; sm = 1.0f; }
  float rv = lane < p[11] ? rr[h * p[11] + lane] : 0.0f;
  // the ring row of key c, walked a block's stride at a time (no division a key): rb = row * width, wrapped by subtraction
  ulong rw = ulong(p[2]) * p[1], sb = ulong(B % p[2]) * p[1], gl = g * 128u + lane * 4u;
  ulong rb = ulong((p[3] + blk) % p[2]) * p[1];
  uint c = blk;
  for (; c + 3u * B < KT; c += 4u * B) {
    float kr[4][4], vr[4][4];
    for (uint t = 0; t < 4; t++) {
      ulong ro = rb + gl;
      rb += sb; if (rb >= rw) rb -= rw;
      for (uint i = 0; i < 4; i++) { kr[t][i] = float(kc[ro + i]); vr[t][i] = float(vc[ro + i]); }
    }
    for (uint t = 0; t < 4; t++) {
      float s = q[0] * kr[t][0] + q[1] * kr[t][1] + q[2] * kr[t][2] + q[3] * kr[t][3];
      s = simd_sum(s);
      uint e = KT - 1u - (c + t * B);
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vr[t][i];
    }
  }
  for (; c < KT; c += B) {
    ulong ro = rb + gl;
    rb += sb; if (rb >= rw) rb -= rw;
    float s = 0;
    for (uint i = 0; i < 4; i++) s += q[i] * float(kc[ro + i]);
    s = simd_sum(s);
    uint e = KT - 1u - c;
    if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
    float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
    mx = nm; sm = sm * f + x;
    for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * float(vc[ro + i]);
  }
  ulong H = p[10];
  device float *op = part + (ulong(h) * B + blk) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) op[i] = o[i];
  if (lane == 0) {
    part[H * B * 128u + ulong(h) * B + blk] = sm;
    part[H * B * 128u + H * B + ulong(h) * B + blk] = mx;
  }
}

// ikatp2: the blocks merged and the output gate: out[h * 128 + d] = sum / sigmoid's divisor. A threadgroup a head
// of 1,024 threads, 8 a value taking every 8th block. p: B, heads, gate offset
kernel void ikatp2(device const float *part [[buffer(0)]], device const float *gate [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float fs[128], red[4], ac[8 * 128];
  uint h = tg.x, B = p[0], sgi = lid / 32u, d = lid % 128u, bs = lid / 128u;
  ulong H = p[1];
  const device float *sums = part + H * B * 128u + ulong(h) * B;
  const device float *maxs = sums + H * B;
  bool lead = lid < 128u && lid < B;
  float m = lead ? maxs[lid] : -3.0e38f;
  float sm = lead ? sums[lid] : 0.0f;
  float M = simd_max(m);
  if (lid < 128u && lid % 32u == 0) red[sgi] = M;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  M = max(max(red[0], red[1]), max(red[2], red[3]));
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float f = lead ? exp(m - M) : 0.0f;
  if (lid < 128u) fs[lid] = f;
  float dn = simd_sum(f * sm);
  if (lid < 128u && lid % 32u == 0) red[sgi] = dn;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float a = 0;
  const device float *pp = part + ulong(h) * B * 128u + d;
  for (uint b = bs; b < B; b += 8u) a += fs[b] * pp[b * 128u];
  ac[bs * 128u + d] = a;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 128u) {
    float den = red[0] + red[1] + red[2] + red[3];
    float t = 0;
    for (uint i = 0; i < 8u; i++) t += ac[i * 128u + lid];
    out[h * 128u + lid] = (t / den) / (1.0f + exp(-gate[p[2] + h * 128u + lid]));
  }
}

// ikatpr1, ikatpr2: ikatp1 and ikatp2 for the rows of a verify block (XO_INK_FUSE bit 2^58, task #1054), the
// method of oMLX's verify_attention.py (rows_attention): every row is the decode step of its position over the keys
// up to its own, the same blocks B as the one row kernels, so a row's bits are the one position's. Row r is
// position P0 + r with its own key count and window start; the threadgroup's y is row * kv heads + kv head.
// ikatpr1 p: P0, kv width, ring, slide, window, E, B, per, scale/sqrt(D) bits, sink offset, heads, d_rel, proj row
// stride, kv heads, queries' row stride (heads * D), rel row stride (heads * d_rel)
kernel void ikatpr1(device const float *qc [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                    device const IKKV *vc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device const float *sink [[buffer(4)]], device float *part [[buffer(5)]],
                    device const float *rr [[buffer(6)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  uint sg = lid / 32u, lane = lid % 32u, row = tg.y / p[13], g = tg.y % p[13], h = g * p[7] + sg, blk = tg.x, B = p[6], E = p[5];
  uint P0 = p[0], split = p[16];
  bool is_b = split != 0u && row >= split;
  uint pos = is_b ? (P0 + 1u + (row - split)) : (P0 + row);
  uint J0 = (p[3] != 0u && pos + 1u > p[4]) ? pos + 1u - p[4] : 0u;
  uint KT = pos - J0 + 1u;
  float sd = as_type<float>(p[8]);
  float q[4], o[4] = {0, 0, 0, 0};
  const device float *qp = qc + ulong(row) * p[14] + ulong(h) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) q[i] = qp[i] * sd;
  float mx = -3.0e38f, sm = 0;
  if (blk == 0) { mx = sink[ulong(row) * p[12] + p[9] + h]; sm = 1.0f; }
  const device float *rrow = rr + ulong(row) * p[15];
  float rv = lane < p[11] ? rrow[h * p[11] + lane] : 0.0f;
  ulong gl = g * 128u + lane * 4u;
  if (is_b) {
    for (uint c = blk; c < KT; c += B) {
      uint kp = J0 + c;
      uint slot = kp <= P0 ? (kp % p[2]) : ((P0 + split + (kp - P0 - 1u)) % p[2]);
      ulong ro = ulong(slot) * p[1] + gl;
      float s = 0;
      for (uint i = 0; i < 4; i++) s += q[i] * float(kc[ro + i]);
      s = simd_sum(s);
      uint e = KT - 1u - c;
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * float(vc[ro + i]);
    }
  } else {
    ulong rw = ulong(p[2]) * p[1], sb = ulong(B % p[2]) * p[1];
    ulong rb = ulong((J0 + blk) % p[2]) * p[1];
    uint c = blk;
    for (; c + 3u * B < KT; c += 4u * B) {
      float kr[4][4], vr[4][4];
      for (uint t = 0; t < 4; t++) {
        ulong ro = rb + gl;
        rb += sb; if (rb >= rw) rb -= rw;
        for (uint i = 0; i < 4; i++) { kr[t][i] = float(kc[ro + i]); vr[t][i] = float(vc[ro + i]); }
      }
      for (uint t = 0; t < 4; t++) {
        float s = q[0] * kr[t][0] + q[1] * kr[t][1] + q[2] * kr[t][2] + q[3] * kr[t][3];
        s = simd_sum(s);
        uint e = KT - 1u - (c + t * B);
        if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
        float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
        mx = nm; sm = sm * f + x;
        for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vr[t][i];
      }
    }
    for (; c < KT; c += B) {
      ulong ro = rb + gl;
      rb += sb; if (rb >= rw) rb -= rw;
      float s = 0;
      for (uint i = 0; i < 4; i++) s += q[i] * float(kc[ro + i]);
      s = simd_sum(s);
      uint e = KT - 1u - c;
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * float(vc[ro + i]);
    }
  }
  ulong H = p[10];
  device float *pb = part + ulong(row) * H * B * 130u;
  device float *op = pb + (ulong(h) * B + blk) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) op[i] = o[i];
  if (lane == 0) {
    pb[H * B * 128u + ulong(h) * B + blk] = sm;
    pb[H * B * 128u + H * B + ulong(h) * B + blk] = mx;
  }
}

// ikatpr2: ikatp2 a row (the threadgroup's y). p: B, heads, gate offset, proj row stride
kernel void ikatpr2(device const float *part [[buffer(0)]], device const float *gate [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float fs[128], red[4], ac[8 * 128];
  uint h = tg.x, row = tg.y, B = p[0], sgi = lid / 32u, d = lid % 128u, bs = lid / 128u;
  ulong H = p[1];
  const device float *pbase = part + ulong(row) * H * B * 130u;
  const device float *sums = pbase + H * B * 128u + ulong(h) * B;
  const device float *maxs = sums + H * B;
  bool lead = lid < 128u && lid < B;
  float m = lead ? maxs[lid] : -3.0e38f;
  float sm = lead ? sums[lid] : 0.0f;
  float M = simd_max(m);
  if (lid < 128u && lid % 32u == 0) red[sgi] = M;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  M = max(max(red[0], red[1]), max(red[2], red[3]));
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float f = lead ? exp(m - M) : 0.0f;
  if (lid < 128u) fs[lid] = f;
  float dn = simd_sum(f * sm);
  if (lid < 128u && lid % 32u == 0) red[sgi] = dn;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float a = 0;
  const device float *pp = pbase + ulong(h) * B * 128u + d;
  for (uint b = bs; b < B; b += 8u) a += fs[b] * pp[b * 128u];
  ac[bs * 128u + d] = a;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 128u) {
    float den = red[0] + red[1] + red[2] + red[3];
    float t = 0;
    for (uint i = 0; i < 8u; i++) t += ac[i * 128u + lid];
    out[ulong(row) * H * 128u + h * 128u + lid] = (t / den) / (1.0f + exp(-gate[ulong(row) * p[3] + p[2] + h * 128u + lid]));
  }
}

// The key and value caches in 16 bits (XO_INK_KVH): as IEEE half (1), a measurement switch and never the
// default (xw decision #489), or as bfloat16 (3), mlx-lm's own storage, which the owner's later direction
// covers (xw #506, the plan's step D). Written rounded by ikqkvk; the readers' sums stay float32. Each is its
// float32 kernel with the caches' type changed to IKKV.
kernel void ikqkvk(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                  device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                  device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                  device float *rc [[buffer(6)]], device IKKV *kc [[buffer(7)]], device IKKV *vc [[buffer(8)]],
                  device bfloat *qh [[buffer(9)]], device bfloat *sk [[buffer(10)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2 * NH + 2 * KH, bi = t.y / G, y = t.y % G;
  uint pos = p[5] + bi, kvw = p[12];
  uint lpos = (p[15] != 0u && bi >= p[15]) ? (p[5] + 1u + (bi - p[15])) : pos;
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(lpos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + bi * p[11];
  ulong ko = ulong(pos % p[6]) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0;
    for (uint i = t.x; i < D; i += 32) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32) {
      float qv = pr[at + i] * ikbf(qs[at + i]) * k;
      qc[bi * NH * D + at + i] = qv;
      if (p[13] != 0u) qh[bi * NH * D + at + i] = bfloat(qv);
    }
    if (p[13] != 0u && t.x == 0u) sk[bi * NH + y] = bfloat(pr[p[14] + y]);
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

// The verify pass's values (task #1050, XO_INK_FUSE bit 1099511627776, off by default): ikattvgk's walk with the
// keys split into blocks, each block's partial sums to its own slice and a merge kernel adding them (ikattvgm).
// Structure from oMLX's verify_attention (jundot/omlx at 633d6cf629, omlx_patches_inkling2_verify_attention.py lines 143-246 "_PASS1_SHARED" a block of keys, up to
// 8 rows sharing one walk of the keys' values, then lines 248-300 "_PASS2" merging the blocks' partials; Apache-2.0); the arithmetic is
// Xo's: ikattvgk's float32 sums in key order inside a block, the blocks added in order, the gate as ikattvgk.
// Why: ikattvgk is one thread a (head, value) walking every key (8,192 threads for 16,000 keys: 63 ms a step
// at 16,468 context where the one row decode takes 1). The partial sums are another order of the sum, so the
// last bits differ from ikattvgk's (the answers agree within the logits' rounding; see the tests).
// Copyright notice for the structure: oMLX, Copyright (c) 2025 the oMLX authors, Apache License 2.0
// (https://www.apache.org/licenses/LICENSE-2.0); no oMLX code is copied.
// p as ikattvgk's, plus p[13] the keys a block, p[14] the blocks, p[15] the batch's rows padded to 8 (a stride).
kernel void ikattvgp(device const float *sc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                    device float *part [[buffer(2)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], nb = p[11], DB = D / 32u;
  uint G = (nb + uint(IKVP) - 1u) / uint(IKVP);
  uint yy = t.y, c = yy / (G * NH * DB);
  yy = yy % (G * NH * DB);
  uint b0 = (yy / (NH * DB)) * IKVP, h = (yy / DB) % NH, d = (yy % DB) * 32u + t.x;
  uint np = min(uint(IKVP), nb - b0);
  const device IKKV *vb = vc + (h / p[4]) * D + d;
  float a[IKVP];
  uint fi[IKVP];
  for (uint i = 0; i < IKVP; i++) { fi[i] = ikfirst(p[2] + b0 + min(i, np - 1u), p[7], p[8]); a[i] = 0; }
  uint p0 = p[2] + b0, last = p0 + np - 1u;
  uint lo = min(fi[np - 1u], p0 + 1u);
  uint kb0 = fi[0] + c * p[13], kb1 = min(kb0 + p[13], last + 1u);
  const device float *srow = sc + (ulong(b0) * NH + h) * p[3];
  ulong st = ulong(NH) * p[3];
  for (uint j = max(fi[0], kb0); j < min(lo, kb1); j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = 0; i < np; i++) if (j >= fi[i]) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  for (uint j = max(lo, kb0); j < min(p0 + 1u, kb1); j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = 0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  for (uint j = max(max(lo, p0 + 1u), kb0); j < kb1; j++) {
    float v = vb[ulong(j % p[6]) * p[1]];
    for (uint i = j - p0; i < np; i++) a[i] += srow[i * st + (j - fi[i])] * v;
  }
  uint hd = h * D + d;
  for (uint i = 0; i < np; i++) part[(ulong(c) * p[15] + b0 + i) * NH * D + hd] = a[i];
}

// The merge of ikattvgp's blocks and the gate (ikattvgk's last line). One thread a (row, head, value).
kernel void ikattvgm(device const float *part [[buffer(0)]], device const float *gate [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[10], QW = NH * D, i = t / QW, hd = t % QW;
  float a = 0;
  for (uint c = 0; c < p[14]; c++) a += part[(ulong(c) * p[15] + i) * QW + hd];
  out[(p[12] + i) * QW + hd] = a / (1.0f + exp(-gate[i * p[9] + p[5] + hd]));
}

// The verify pass's values through matmul2d (task #1050, XO_INK_FUSE bit 2199023255552, off by default): the
// one row decode's values (ikattvm1dk: tiles of a key/value head's heads by 64 keys against a tile of the
// values cache) for each of a batch's nb <= 8 positions over the keys every position has, 0..p0 of a layer
// with no sliding window. A position's rows of a head group (per heads, 3 here) are rows of its score grid
// that follow each other; the 8 row tile starts at the group's first row, moved back to fit in the grid
// at its end, and only the group's rows are read from the partial it stores. The keys are in blocks (a
// threadgroup a key/value head, a block and a tile of 64 values), merged by ikattvgn, which adds the
// positions' own keys past p0 (7 at most) and the gate. Structure of the blocks and the merge from oMLX's
// verify_attention (jundot/omlx at 633d6cf629, omlx_patches_inkling2_verify_attention.py lines 23-140 _PASS1 and 143-246 _PASS1_SHARED for the key blocks, 248-300 _PASS2 for the merge; Apache-2.0); the arithmetic is Xo's (float32 sums, the blocks
// added in order); the tile products are the one row decode's, ikattvm1dk's text with Xo's inputs.
// p: 0 D, 1 kvw, 2 the grid's row length, 3 heads, 4 heads a key/value head, 5 gate offset, 6 ring, 7 keys every
// position has (p0 + 1), 8 key/value heads, 9 gate stride, 10 positions, 11 blocks, 12 first position's output
// row, 13 keys a block (a multiple of 64), 14 the grid's rows (positions x heads, at least 8).
kernel void ikattvmv(device float *sc [[buffer(0)]], device IKKV *vc [[buffer(1)]],
                     device float *vm [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup IKKV wt[64 * 64];
  uint D = p[0], KH = p[8], nb = p[10], g = tg.y % KH, c = tg.y / KH;
  uint k0 = c * p[13], k1 = min(k0 + p[13], p[7]);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(sc, dextents<int32_t, 2>(p[2], p[14]));
  tensor<threadgroup IKKV, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device IKKV, dextents<int32_t, 2>, tensor_inline> VD(vc, dextents<int32_t, 2>(p[1], p[6]));
  constexpr auto desc = matmul2d_descriptor(8, 64, 64, false, false, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  for (uint b = 0; b < nb; b++) {
    uint row = b * p[3] + g * p[4], rs = min(row, p[14] - 8u);
    tensor<device float, dextents<int32_t, 2>, tensor_inline> C(vm + ((ulong(c) * KH + g) * nb + b) * 8u * D, dextents<int32_t, 2>(D, 8));
    auto mC = C.slice(tg.x * 64, 0);
    auto a0 = A.slice(0, rs);
    auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
    for (uint kk = k0; kk < k1; kk += 64) {
      auto mA = A.slice(kk, rs);
      uint r0 = kk % p[6];
      if (kk + 64u <= p[7] && r0 + 64u <= p[6]) {
        auto mB = VD.slice(g * D + tg.x * 64, r0);
        op.run(mA, mB, ct);
      } else {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        for (uint w8 = 0; w8 < 8; w8++) {
          uint wi = lid * 8 + w8, r = wi / 16, wc = wi % 16, jj = kk + r;
          threadgroup IKKV *o = wt + r * 64 + wc * 4;
          if (jj < p[7]) {
            const device IKKV *src = vc + ulong(jj % p[6]) * p[1] + g * D + tg.x * 64 + wc * 4;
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
}

// The merge of ikattvmv's blocks, the positions' own keys past p0 and the gate. One thread a (position, head, value).
kernel void ikattvgn(device const float *part [[buffer(0)]], device const float *sc [[buffer(1)]],
                    device const IKKV *vc [[buffer(2)]], device const float *gate [[buffer(3)]],
                    device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                    uint t [[thread_position_in_grid]]) {
  uint D = p[0], NH = p[3], QW = NH * D, KH = p[8], nb = p[10], i = t / QW, hd = t % QW;
  uint h = hd / D, d = hd % D, g = h / p[4], hh = h % p[4];
  uint row = i * NH + g * p[4], rs = min(row, p[14] - 8u), r = row - rs + hh;
  float a = 0;
  for (uint c = 0; c < p[11]; c++) a += part[((((ulong(c) * KH + g) * nb + i) * 8u + r) * D) + d];
  const device float *srow = sc + ulong(i * NH + h) * p[2];
  for (uint j = p[7]; j < p[7] + i; j++) a += srow[j] * float(vc[ulong(j % p[6]) * p[1] + g * D + d]);
  out[(p[12] + i) * QW + hd] = a / (1.0f + exp(-gate[i * p[9] + p[5] + hd]));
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

// A convolution state's history for a verify batch (rollback of the DSpark verify, spec.xo, task #1049): hist rows 0 to 2 are the state before
// the batch, rows 3 to 3 + nb the batch's inputs, so the state after keeping k positions is rows k to k + 2.
// A thread a channel. p: C, xoff, xstride, nb
kernel void ikconvh(device const float *x [[buffer(0)]], device const float *st [[buffer(1)]],
                    device float *hist [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint c [[thread_position_in_grid]]) {
  uint C = p[0];
  for (uint r = 0; r < 3; r++) hist[r * C + c] = st[r * C + c];
  for (uint r = 0; r < p[3]; r++) hist[(3 + r) * C + c] = x[p[1] + r * p[2] + c];
}

// oMLX's loop controller kernels, ported (task #1051, XO_INK_FUSE bit 144115188075855872): oMLX's
// kernels.py _LOOP_DOWN_BF16_SOURCE, _LOOP_GATES_BF16_SOURCE and _LOOP_OUT_SOURCE (oMLX, Apache 2.0): the
// controller's down and up tables as bf16 (ikldt makes them at load, down [n][2][R][H] and gf [n][H][2][R]),
// the unit norms inside the down product (a threadgroup of 128 a (rank value, gate row), float4 reads, two SIMD
// sums), the hidden numbers rounded to bf16, a threadgroup of 4 SIMD groups of 4 columns each for the up
// product, and the gate rule with the norm after it in one threadgroup a row. Another order of the sums and
// the bf16 roundings than ikctlh2g, ikctlogw and ikrmsg: the bits differ on purpose.
static inline float ikbfr(float f) {
  uint b = as_type<uint>(f);
  b += 0x7fffu + ((b >> 16) & 1u);
  return as_type<float>(b & 0xFFFF0000u);
}

// A table's float32 values as bf16 in the oMLX layout. p: values, H, R, mode (0 down: [n][2][H][R] to
// [n][2][R][H]; 1 gf: [n][R][2][H] to [n][H][2][R])
kernel void ikldt(device const float *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint tot = p[0], H = p[1], R = p[2];
  if (t >= tot) return;
  ulong s;
  if (p[3] == 0u) {
    uint i = t % H, r = (t / H) % R, k = (t / (H * R)) % 2u, nn = t / (H * R * 2u);
    s = ((ulong(nn) * 2 + k) * H + i) * R + r;
  } else {
    uint r = t % R, k = (t / R) % 2u, h = (t / (R * 2u)) % H, nn = t / (R * 2u * H);
    s = ((ulong(nn) * R + r) * 2 + k) * H + h;
  }
  uint b = as_type<uint>(src[s]);
  b += 0x7fffu + ((b >> 16) & 1u);
  dst[t] = ushort(b >> 16);
}

// The gates' hidden numbers: a threadgroup of 128 a (rank value r, row v = position * G + y); gate c + y's
// stream is query min(y, nq - 1) of x, its message y * H further on; the result bf16 rounded in hid[v * R + r].
// H a multiple of 128 and at most 4096. p: H, R, c, xoff, moff, eps, xstride, mstride, G, nq
kernel void ikldown(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                    device const ushort *dt [[buffer(2)]], device float *hid [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]]) {
  uint H = p[0], R = p[1], G = p[8], r = tg.x, v = tg.y, bi = v / G, gy = v % G, c = p[2] + gy;
  uint VECS = H / 4u, sg = tid / 32u, lane = tid % 32u;
  const device float4 *xp = (const device float4 *)(x + p[3] + min(gy, p[9] - 1u) * H + bi * p[6]);
  const device float4 *mp = (const device float4 *)(msg + p[4] + gy * H + bi * p[7]);
  const device uint2 *dxp = (const device uint2 *)(dt + ((ulong(c) * 2 + 0) * R + r) * H);
  const device uint2 *dmp = (const device uint2 *)(dt + ((ulong(c) * 2 + 1) * R + r) * H);
  float4 xv[8], mv[8];
  float ax = 0.0f, am = 0.0f;
  #pragma unroll
  for (uint s = 0; s < 8u; ++s) {
    uint idx = s * 128u + tid;
    if (idx < VECS) {
      float4 xw = xp[idx], mw = mp[idx];
      xv[s] = xw;
      mv[s] = mw;
      ax = fma(xw.x, xw.x, fma(xw.y, xw.y, fma(xw.z, xw.z, fma(xw.w, xw.w, ax))));
      am = fma(mw.x, mw.x, fma(mw.y, mw.y, fma(mw.z, mw.z, fma(mw.w, mw.w, am))));
    }
  }
  threadgroup float sgs[8];
  threadgroup float sgs_a[4];
  float sx = simd_sum(ax), sm = simd_sum(am);
  if (lane == 0u) { sgs[sg] = sx; sgs[4 + sg] = sm; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float eps = as_type<float>(p[5]);
  float inv_x = rsqrt((sgs[0] + sgs[1] + sgs[2] + sgs[3]) / float(H) + eps);
  float inv_m = rsqrt((sgs[4] + sgs[5] + sgs[6] + sgs[7]) / float(H) + eps);
  float acc = 0.0f;
  #pragma unroll
  for (uint s = 0; s < 8u; ++s) {
    uint idx = s * 128u + tid;
    if (idx < VECS) {
      float4 xw = xv[s], mw = mv[s];
      uint2 dx = dxp[idx], dm = dmp[idx];
      acc = fma(ikbfr(xw.x * inv_x), as_type<float>(dx.x << 16), acc);
      acc = fma(ikbfr(xw.y * inv_x), as_type<float>(dx.x & 0xFFFF0000u), acc);
      acc = fma(ikbfr(xw.z * inv_x), as_type<float>(dx.y << 16), acc);
      acc = fma(ikbfr(xw.w * inv_x), as_type<float>(dx.y & 0xFFFF0000u), acc);
      acc = fma(ikbfr(mw.x * inv_m), as_type<float>(dm.x << 16), acc);
      acc = fma(ikbfr(mw.y * inv_m), as_type<float>(dm.x & 0xFFFF0000u), acc);
      acc = fma(ikbfr(mw.z * inv_m), as_type<float>(dm.y << 16), acc);
      acc = fma(ikbfr(mw.w * inv_m), as_type<float>(dm.y & 0xFFFF0000u), acc);
    }
  }
  float sa = simd_sum(acc);
  if (lane == 0u) sgs_a[sg] = sa;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (tid == 0u) hid[v * R + r] = ikbfr(sgs_a[0] + sgs_a[1] + sgs_a[2] + sgs_a[3]);
}

// The gates' gain and forget sums: a threadgroup of 128 (4 SIMD groups of 4 columns) a row v, 16 columns a
// threadgroup, the table gf_t [n][H][2][R] as bf16 words; gates[v * 2H + h] gain, + H forget. R a multiple of 64,
// H of 16. p: H, R, c, G
kernel void iklgates(device const float *hid [[buffer(0)]], device const ushort *gt [[buffer(1)]],
                     device float *gates [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                     uint lane [[thread_index_in_simdgroup]]) {
  uint H = p[0], R = p[1], G = p[3], RW = R / 2u, RS = R / 64u, v = tg.y, c = p[2] + v % G;
  uint h0 = (tg.x * 4u + sg) * 4u;
  const device uint *gfp = (const device uint *)(gt + ulong(c) * H * 2 * R);
  for (uint k = 0; k < 4u; ++k) {
    uint h = h0 + k;
    ulong gbase = ulong(h) * 2 * RW;
    float g_acc = 0.0f, f_acc = 0.0f;
    for (uint rs = 0; rs < RS; ++rs) {
      uint ri = rs * 32u + lane;
      float l0 = hid[ulong(v) * R + ri * 2u], l1 = hid[ulong(v) * R + ri * 2u + 1u];
      uint gw = gfp[gbase + ri], fw = gfp[gbase + RW + ri];
      g_acc = fma(l0, as_type<float>(gw << 16), g_acc);
      g_acc = fma(l1, as_type<float>(gw & 0xFFFF0000u), g_acc);
      f_acc = fma(l0, as_type<float>(fw << 16), f_acc);
      f_acc = fma(l1, as_type<float>(fw & 0xFFFF0000u), f_acc);
    }
    g_acc = simd_sum(g_acc);
    f_acc = simd_sum(f_acc);
    if (lane == 0u) {
      gates[ulong(v) * 2 * H + h] = g_acc;
      gates[ulong(v) * 2 * H + H + h] = f_acc;
    }
  }
}

// The gate rule and the norm: (1 - tanh(forget)) * x + tanh(gain) * message, then the bf16 weights of gate y (bit
// y of p[4]) times the unit norm, a threadgroup of TG = a multiple of 32 at least H / 4 threads a row, four
// values a thread. out at ooff + y * H + position * ostride. p: H, eps, ooff, ostride, weights, G, xoff, moff,
// xstride, mstride, nq
kernel void iklout(device const float *x [[buffer(0)]], device const float *msg [[buffer(1)]],
                   device const float *gates [[buffer(2)]], device const ushort *w [[buffer(3)]],
                   device const ushort *w1 [[buffer(4)]], device const ushort *w2 [[buffer(5)]],
                   device float *out [[buffer(6)]], constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  uint H = p[0], G = p[5], v = tg.y, bi = v / G, gy = v % G;
  const device float *xs = x + p[6] + min(gy, p[10] - 1u) * H + bi * p[8];
  const device float *ms = msg + p[7] + gy * H + bi * p[9];
  const device float *gs = gates + ulong(v) * 2 * H;
  threadgroup float local_sums[32];
  threadgroup float inv_mean[1];
  float ov[4];
  float acc = 0.0f;
  if (tid * 4u < H) {
    for (uint e = 0; e < 4u; ++e) {
      uint h = tid * 4u + e;
      float gain = precise::tanh(gs[h]);
      float forget = precise::tanh(gs[H + h]);
      float keep = 1.0f - forget;
      float kept = keep * xs[h];
      float added = gain * ms[h];
      ov[e] = kept + added;
      acc = fma(ov[e], ov[e], acc);
    }
  }
  acc = simd_sum(acc);
  if (sg == 0u) local_sums[lane] = 0.0f;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lane == 0u) local_sums[sg] = acc;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (sg == 0u) {
    float a2 = simd_sum(local_sums[lane]);
    if (lane == 0u) inv_mean[0] = precise::rsqrt(a2 / float(H) + as_type<float>(p[1]));
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float inv = inv_mean[0];
  if (tid * 4u < H) {
    const device ushort *wy = gy == 0u ? w : (gy == 1u ? w1 : w2);
    bool weighted = ((p[4] >> gy) & 1u) != 0u;
    uint oo = p[2] + gy * H + bi * p[3];
    for (uint e = 0; e < 4u; ++e) {
      uint h = tid * 4u + e;
      out[oo + h] = (weighted ? ikbf(wy[h]) : 1.0f) * (ov[e] * inv);
    }
  }
}

// ---- the caches in 8 bits (XO_INK_KV8, task #1050): mlx_lm's QuantizedKVCache form, groups of 64 values, 8 bits,
// a bfloat16 scale and bias a group (w = q * scale + bias, scale = (max - min) / 255, bias = min). A kv head's
// 128 values are 2 groups. A position's row is the kvw bytes of the codes, then a 4 byte side entry (scale in
// the low 16 bits, bias in the high 16) for each of the kvw / 64 groups. The 16 bit caches stay the source
// (prefill and the other kernels read them); these are a copy of them in 8 bits that decode attention reads.

// the dequantised 4 values at data and side
static inline float4 ikq8x4(device const uchar *data, device const uchar *side) {
  const uint s = *(device const uint *)side;
  return float4(*(device const uchar4 *)data) * ikbf(ushort(s & 0xffffu)) + ikbf(ushort(s >> 16));
}

// ikkvq: the rows of the caches written this step (pos0 ... pos0 + nb - 1) quantised. A threadgroup of one SIMD
// group a (row, kv head, K or V), z = (bi * kv heads + head) * 2 + isV. p: kvw, ring, pos0, kv heads, the ring of the
// 16 bit caches the rows are read from (the same ring, or a batch's room when those are only a staging area)
kernel void ikkvq(device const IKKV *kc [[buffer(0)]], device const IKKV *vc [[buffer(1)]],
                  device uchar *kq [[buffer(2)]], device uchar *vq [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                  uint lane [[thread_index_in_threadgroup]]) {
  const uint KH = p[3], z = tg.y, bi = z / (KH * 2u), r = z % (KH * 2u), h = r / 2u, isv = r % 2u;
  const ulong slot = ulong((p[2] + bi) % p[1]);
  const ulong rs = ulong(p[0]) + ulong(p[0] / 64u) * 4u;
  const ulong sslot = ulong((p[2] + bi) % p[4]);
  const device IKKV *src = (isv != 0u ? vc : kc) + sslot * p[0] + h * 128u;
  device uchar *dst = (isv != 0u ? vq : kq) + slot * rs;
  float v[2][2];
  for (uint g = 0; g < 2u; g++) {
    v[g][0] = float(src[g * 64u + lane]);
    v[g][1] = float(src[g * 64u + 32u + lane]);
  }
  for (uint g = 0; g < 2u; g++) {
    const float mx = simd_max(max(v[g][0], v[g][1]));
    const float mn = simd_min(min(v[g][0], v[g][1]));
    const float sc = ikbfr(max((mx - mn) / 255.0f, 1e-7f));
    const float bi2 = ikbfr(mn);
    for (uint i = 0; i < 2u; i++) {
      dst[h * 128u + g * 64u + i * 32u + lane] = uchar(clamp(rint((v[g][i] - bi2) / sc), 0.0f, 255.0f));
    }
    if (lane == 0u) {
      const uint sb = as_type<uint>(sc) >> 16, bb = as_type<uint>(bi2) >> 16;
      *(device uint *)(dst + p[0] + (h * 2u + g) * 4u) = sb | (bb << 16);
    }
  }
}

// ikattfd3q: ikattfd3 reading the 8 bit caches (kq, vq in place of kc, vc). p as ikattfd3's, p[1] the kv width
kernel void ikattfd3q(device const float *qc [[buffer(0)]], device const uchar *kq [[buffer(1)]],
                      device const uchar *vq [[buffer(2)]], device const float *bs [[buffer(3)]],
                      device float *part [[buffer(4)]], constant uint *p [[buffer(30)]],
                      uint3 tg [[threadgroup_position_in_grid]], uint tid [[thread_index_in_threadgroup]],
                      uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  constexpr float LOG2E = 1.4426950408889634f;
  constexpr uint ROWS = 3u;
  const uint D = 128u;
  threadgroup float4 qs[ROWS][32];
  threadgroup float ps[8][ROWS][32];
  uint KH = p[8], g = tg.y % KH, split = (tg.y / KH) * 8u + sg;
  const ulong rs = ulong(p[1]) + ulong(p[1] / 64u) * 4u;
  float qscale = rsqrt(float(p[0])) * LOG2E;
  for (uint i = tid; i < ROWS * 32u; i += 256u) {
    uint row = i / 32u, c = i % 32u;
    const device float *qp = qc + (g * ROWS + row) * D + c * 4u;
    qs[row][c] = float4(qp[0], qp[1], qp[2], qp[3]) * qscale;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (split >= p[3]) return;
  uint SP = p[7], s0 = split * SP, s1 = min(p[2], s0 + SP);
  uint last = p[2] - 1u;
  float m[ROWS], l[ROWS], acc[ROWS][4];
  for (uint r = 0; r < ROWS; ++r) {
    m[r] = -INFINITY; l[r] = 0.0f;
    for (uint i = 0; i < 4; ++i) acc[r][i] = 0.0f;
  }
  for (uint tile = s0; tile < s1; tile += 32u) {
    uint j = tile + lane;
    float sc[ROWS];
    if (j < s1) {
      float kd[ROWS];
      for (uint r = 0; r < ROWS; ++r) kd[r] = 0.0f;
      const device uchar *kp = kq + ulong(j % p[4]) * rs + g * D;
      const device uchar *ks = kq + ulong(j % p[4]) * rs + p[1] + g * 8u;
      for (uint c = 0; c < 32u; ++c) {
        const float4 kv = ikq8x4(kp + 4u * c, ks + (c / 16u) * 4u);
        for (uint r = 0; r < ROWS; ++r) kd[r] += dot(qs[r][c], kv);
      }
      uint d = last - j;
      for (uint r = 0; r < ROWS; ++r) {
        float s = kd[r];
        if (d < p[6]) s += bs[ulong(g * ROWS + r) * p[5] + d] * LOG2E;
        sc[r] = s;
      }
    } else {
      for (uint r = 0; r < ROWS; ++r) sc[r] = -INFINITY;
    }
    float pr[ROWS];
    for (uint r = 0; r < ROWS; ++r) {
      const float mn = max(m[r], simd_max(sc[r]));
      if (mn == -INFINITY) { pr[r] = 0.0f; continue; }
      const float f = m[r] == -INFINITY ? 0.0f : fast::exp2(m[r] - mn);
      pr[r] = sc[r] == -INFINITY ? 0.0f : fast::exp2(sc[r] - mn);
      l[r] = l[r] * f + simd_sum(pr[r]);
      for (uint i = 0; i < 4; ++i) acc[r][i] *= f;
      m[r] = mn;
    }
    const uint nk = min(32u, s1 - tile);
    for (uint r = 0; r < ROWS; ++r) ps[sg][r][lane] = pr[r];
    simdgroup_barrier(mem_flags::mem_threadgroup);
    for (uint kk = 0; kk < nk; ++kk) {
      const ulong ro = ulong((tile + kk) % p[4]) * rs;
      const float4 vv = ikq8x4(vq + ro + g * D + lane * 4u, vq + ro + p[1] + (g * 2u + lane / 16u) * 4u);
      for (uint r = 0; r < ROWS; ++r) {
        const float pk = ps[sg][r][kk];
        if (pk != 0.0f) {
          for (uint i = 0; i < 4; ++i) acc[r][i] += pk * vv[i];
        }
      }
    }
    simdgroup_barrier(mem_flags::mem_threadgroup);
  }
  for (uint r = 0; r < ROWS; ++r) {
    device float *pp = part + (ulong(g * ROWS + r) * p[3] + split) * (D + 2u);
    for (uint i = 0; i < 4; ++i) pp[lane * 4u + i] = acc[r][i];
    if (lane == 0u) { pp[D] = m[r]; pp[D + 1u] = l[r]; }
  }
}

// ikatp1q: ikatp1 reading the 8 bit caches. p as ikatp1's (p[1] the kv width, p[2] the ring)
kernel void ikatp1q(device const float *qm [[buffer(0)]], device const uchar *kq [[buffer(1)]],
                    device const uchar *vq [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device const float *sink [[buffer(4)]], device float *part [[buffer(5)]],
                    device const float *rr [[buffer(6)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  uint sg = lid / 32u, lane = lid % 32u, g = tg.y, h = g * p[7] + sg, blk = tg.x, B = p[6], KT = p[4], E = p[5];
  float sd = as_type<float>(p[8]);
  float q[4], o[4] = {0, 0, 0, 0};
  const device float *qp = qm + ulong(g * 8u + sg) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) q[i] = qp[i] * sd;
  float mx = -3.0e38f, sm = 0;
  if (blk == 0) { mx = sink[p[9] + h]; sm = 1.0f; }
  float rv = lane < p[11] ? rr[h * p[11] + lane] : 0.0f;
  const ulong rs = ulong(p[1]) + ulong(p[1] / 64u) * 4u;
  ulong rw = ulong(p[2]) * rs, sb = ulong(B % p[2]) * rs, gl = g * 128u + lane * 4u, gs = ulong(p[1]) + (g * 2u + lane / 16u) * 4u;
  ulong rb = ulong((p[3] + blk) % p[2]) * rs;
  uint c = blk;
  for (; c + 3u * B < KT; c += 4u * B) {
    float4 kr[4], vr[4];
    for (uint t = 0; t < 4; t++) {
      kr[t] = ikq8x4(kq + rb + gl, kq + rb + gs);
      vr[t] = ikq8x4(vq + rb + gl, vq + rb + gs);
      rb += sb; if (rb >= rw) rb -= rw;
    }
    for (uint t = 0; t < 4; t++) {
      float s = q[0] * kr[t][0] + q[1] * kr[t][1] + q[2] * kr[t][2] + q[3] * kr[t][3];
      s = simd_sum(s);
      uint e = KT - 1u - (c + t * B);
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vr[t][i];
    }
  }
  for (; c < KT; c += B) {
    const float4 kv = ikq8x4(kq + rb + gl, kq + rb + gs);
    const float4 vv = ikq8x4(vq + rb + gl, vq + rb + gs);
    rb += sb; if (rb >= rw) rb -= rw;
    float s = q[0] * kv[0] + q[1] * kv[1] + q[2] * kv[2] + q[3] * kv[3];
    s = simd_sum(s);
    uint e = KT - 1u - c;
    if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
    float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
    mx = nm; sm = sm * f + x;
    for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vv[i];
  }
  ulong H = p[10];
  device float *op = part + (ulong(h) * B + blk) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) op[i] = o[i];
  if (lane == 0) {
    part[H * B * 128u + ulong(h) * B + blk] = sm;
    part[H * B * 128u + H * B + ulong(h) * B + blk] = mx;
  }
}

// Multi-row (nb = 2..8) 8-bit KV cache verify attention (XO_INK_KV8=1, task #1054): ikatpr1 reading 8-bit kq/vq
// with ikq8x4, matching ikatp1q bit-for-bit per row.
// p: P0, kv width, ring, slide, window, E, B, per, scale/sqrt(D) bits, sink offset, heads, d_rel, proj row
// stride, kv heads, queries' row stride (heads * D), rel row stride (heads * d_rel)
kernel void ikatpr1q(device const float *qc [[buffer(0)]], device const uchar *kq [[buffer(1)]],
                     device const uchar *vq [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                     device const float *sink [[buffer(4)]], device float *part [[buffer(5)]],
                     device const float *rr [[buffer(6)]], constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                     uint lid [[thread_index_in_threadgroup]]) {
  uint sg = lid / 32u, lane = lid % 32u, row = tg.y / p[13], g = tg.y % p[13], h = g * p[7] + sg, blk = tg.x, B = p[6], E = p[5];
  uint P0 = p[0], split = p[16];
  bool is_b = split != 0u && row >= split;
  uint pos = is_b ? (P0 + 1u + (row - split)) : (P0 + row);
  uint J0 = (p[3] != 0u && pos + 1u > p[4]) ? pos + 1u - p[4] : 0u;
  uint KT = pos - J0 + 1u;
  float sd = as_type<float>(p[8]);
  float q[4], o[4] = {0, 0, 0, 0};
  const device float *qp = qc + ulong(row) * p[14] + ulong(h) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) q[i] = qp[i] * sd;
  float mx = -3.0e38f, sm = 0;
  if (blk == 0) { mx = sink[ulong(row) * p[12] + p[9] + h]; sm = 1.0f; }
  const device float *rrow = rr + ulong(row) * p[15];
  float rv = lane < p[11] ? rrow[h * p[11] + lane] : 0.0f;
  const ulong rs = ulong(p[1]) + ulong(p[1] / 64u) * 4u;
  ulong gl = g * 128u + lane * 4u, gs = ulong(p[1]) + (g * 2u + lane / 16u) * 4u;
  if (is_b) {
    for (uint c = blk; c < KT; c += B) {
      uint kp = J0 + c;
      uint slot = kp <= P0 ? (kp % p[2]) : ((P0 + split + (kp - P0 - 1u)) % p[2]);
      ulong rbo = ulong(slot) * rs;
      const float4 kv = ikq8x4(kq + rbo + gl, kq + rbo + gs);
      const float4 vv = ikq8x4(vq + rbo + gl, vq + rbo + gs);
      float s = q[0] * kv[0] + q[1] * kv[1] + q[2] * kv[2] + q[3] * kv[3];
      s = simd_sum(s);
      uint e = KT - 1u - c;
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vv[i];
    }
  } else {
    ulong rw = ulong(p[2]) * rs, sb = ulong(B % p[2]) * rs;
    ulong rb = ulong((J0 + blk) % p[2]) * rs;
    uint c = blk;
    for (; c + 3u * B < KT; c += 4u * B) {
      float4 kr[4], vr[4];
      for (uint t = 0; t < 4; t++) {
        kr[t] = ikq8x4(kq + rb + gl, kq + rb + gs);
        vr[t] = ikq8x4(vq + rb + gl, vq + rb + gs);
        rb += sb; if (rb >= rw) rb -= rw;
      }
      for (uint t = 0; t < 4; t++) {
        float s = q[0] * kr[t][0] + q[1] * kr[t][1] + q[2] * kr[t][2] + q[3] * kr[t][3];
        s = simd_sum(s);
        uint e = KT - 1u - (c + t * B);
        if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
        float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
        mx = nm; sm = sm * f + x;
        for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vr[t][i];
      }
    }
    for (; c < KT; c += B) {
      const float4 kv = ikq8x4(kq + rb + gl, kq + rb + gs);
      const float4 vv = ikq8x4(vq + rb + gl, vq + rb + gs);
      rb += sb; if (rb >= rw) rb -= rw;
      float s = q[0] * kv[0] + q[1] * kv[1] + q[2] * kv[2] + q[3] * kv[3];
      s = simd_sum(s);
      uint e = KT - 1u - c;
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vv[i];
    }
  }
  ulong H = p[10];
  device float *pb = part + ulong(row) * H * B * 130u;
  device float *op = pb + (ulong(h) * B + blk) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) op[i] = o[i];
  if (lane == 0) {
    pb[H * B * 128u + ulong(h) * B + blk] = sm;
    pb[H * B * 128u + H * B + ulong(h) * B + blk] = mx;
  }
}

// Compact winning Branch B KV cache rows from (P0 + split + j) % ring down to (P0 + 1 + j) % ring (task #1054).
// Grid: count * kvw threads. p: P0, split, ring, kvw, count
kernel void ikkvcopy(device IKKV *kc [[buffer(0)]], device IKKV *vc [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint P0 = p[0], split = p[1], ring = p[2], kvw = p[3], count = p[4];
  uint j = g / kvw, c = g % kvw;
  if (j >= count) return;
  ulong src = ulong((P0 + split + j) % ring) * kvw + c;
  ulong dst = ulong((P0 + 1u + j) % ring) * kvw + c;
  kc[dst] = kc[src];
  vc[dst] = vc[src];
}

// 8-bit KV cache compaction for winning Branch B rows (rs = kvw + (kvw / 64) * 4 bytes per row).
// Grid: count * rs threads. p: P0, split, ring, rs, count
kernel void ikkvcopyq(device uchar *kq [[buffer(0)]], device uchar *vq [[buffer(1)]],
                      constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint P0 = p[0], split = p[1], ring = p[2], rs = p[3], count = p[4];
  uint j = g / rs, c = g % rs;
  if (j >= count) return;
  ulong src = ulong((P0 + split + j) % ring) * rs + c;
  ulong dst = ulong((P0 + 1u + j) % ring) * rs + c;
  kq[dst] = kq[src];
  vq[dst] = vq[src];
}

// The experts' product as mlx's gather_qmm_rhs_nax does it (task #1051, XO_INK_FUSE bit 1152921504606846976): ikxqfn, a threadgroup of
// kernel takes an expert's rows in tiles of up to 64, the last one partial (no separate kernel for the
// leftover units). From mlx 0.32.5: mlx/backend/metal/kernels/fp_quantized_nax.h (fp_gather_qmm_rhs_nax, 1263
// to 1482: the tile's bounds, the loops' order, the barriers, the store of the rows in bounds),
// kernels/utils.h (schedule_row_tile, 501 to 542) and kernels/steel/gemm/nax.h (BaseNAXFrag: get_coord, load,
// store, mma; NAXTile; tile_matmad_nax), under mlx's MIT license, Copyright (c) 2023 Apple Inc., whose notice
// is printed in full above ikattfa and covers these kernels too; their text for transpose = true, BM = BN =
// BK = 64, WM = WN = 2 (the header's defaults for its other products; the host code that instantiates this one
// is not in the wheel: unverified), K and N multiples of 64, with Inkling's inputs substituted: the slots of
// ikxslots (an expert's rows padded to IKXM), their starts from ikxslotsn with one entry past the last expert
// (schedule_row_tile's M), the weights' decode as ikxqfh's (the same 4 bit codes and E4M3 scales mlx's
// QuantizedBlockLoader reads, into a tile with mlx's padded stride), float32 sums stored as float32.
// ikxslotsn: ikxslotsp's slots with no padding (task #1051): an expert's users follow the last one's, slotof[user]
// = the slot, slotb[slot] = the user, slote[slot] = the expert, offs[e] = its first slot and offs[experts] = the
// slots used; the slots past the last hold ~0 up to p[1]. A SIMD group an expert. p: experts, slots (the buffers' room)
kernel void ikxslotsn(device const uint *users [[buffer(0)]], device uint *slotof [[buffer(1)]],
                      device uint *slotb [[buffer(2)]], device uint *slote [[buffer(3)]],
                      device uint *offs [[buffer(4)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]]) {
  uint e = t.y, lane = t.x;
  uint n = users[e * IKU], part = 0;
  for (uint f = lane; f < e; f += 32) part += users[f * IKU];
  uint base = simd_sum(part);
  for (uint k = lane; k < n; k += 32) {
    uint us = users[e * IKU + 1 + k];
    slotof[us] = base + k;
    slotb[base + k] = us;
    slote[base + k] = e;
  }
  if (lane == 0) offs[e] = base;
  if (e + 1 == p[0]) {
    if (lane == 0) offs[e + 1] = base + n;
    for (uint sl = base + n + lane; sl < p[1]; sl += 32) { slotb[sl] = 0xffffffffu; slote[sl] = 0xffffffffu; }
  }
}

// ikxactn: ikxacth's activation with the expert of each slot from slote (slots with no padding), 0 for a slot past the last
kernel void ikxactn(device const float *c [[buffer(0)]], device const float *gs [[buffer(1)]],
                    device const uint *slote [[buffer(2)]], device IKH16 *h [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint I = p[0], sl = t / I, i = t % I, e = slote[sl];
  if (e == 0xffffffffu) { h[t] = IKH16(0.0f); return; }
  float k = p[1] != 0u ? gs[e] / 2688.0f : 1.0f;
  h[t] = IKH16(iksitu(c[ulong(sl) * 2 * I + 2 * i] * k, c[ulong(sl) * 2 * I + 2 * i + 1] * k));
}

// (schedule_row_tile<64>: the threadgroup row's expert, first slot and rows; each lane takes an expert)
static inline bool ikxn_schedule(const device uint *offsets, const int num_groups, const int tile,
                                 const uint simd_lane_id, thread int &row, thread int &group, thread short &rows) {
  constexpr int BM = 64;
  const int M = int(offsets[num_groups]);
  int tiles_before = 0;
  for (int e = 0; e < num_groups; e += 32) {
    const int g = e + int(simd_lane_id);
    int start = M;
    int end = M;
    if (g < num_groups) {
      start = int(offsets[g]);
      end = int(offsets[g + 1]);
    }
    const int n = (end - start + BM - 1) / BM;
    const int tiles_through = tiles_before + simd_prefix_inclusive_sum(n);
    const ushort owner_lane = ushort(simd_sum(int(tiles_through <= tile)));
    if (owner_lane < 32) {
      group = e + owner_lane;
      row = simd_shuffle(start, owner_lane) + (tile - simd_shuffle(tiles_through - n, owner_lane)) * BM;
      rows = short(min(BM, simd_shuffle(end, owner_lane) - row));
      return true;
    }
    tiles_before = simd_shuffle(tiles_through, ushort(31));
  }
  return false;
}

// (BaseNAXFrag::mma, the overload with one left fragment and two right ones, transpose_b = true)
template <typename AT, typename BT>
static inline void ikxn_mma(thread vec<float, 8> &c0, thread vec<float, 8> &c1, const thread vec<AT, 8> &a,
                            const thread vec<BT, 8> &b0, const thread vec<BT, 8> &b1) {
  constexpr auto desc = mpp::tensor_ops::matmul2d_descriptor(16, 32, 16, false, true, true, mpp::tensor_ops::matmul2d_descriptor::mode::multiply_accumulate);
  mpp::tensor_ops::matmul2d<desc, metal::execution_simdgroup> op;
  auto ca = op.template get_left_input_cooperative_tensor<AT, BT, float>();
  auto cb = op.template get_right_input_cooperative_tensor<AT, BT, float>();
  auto cc = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(ca)>, metal::remove_addrspace_t<decltype(cb)>, float>();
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

// (BaseNAXFrag::load: a lane's 8 elements of a 16 x 16 fragment, rows fm and fm + 8, columns fn .. fn + 3;
// with rows_ok below 16 the rows past it are 0, as load_safe)
template <typename PT, typename ET>
static inline vec<ET, 8> ikxn_load(PT src, const int ld, const short fm, const short fn, const short rows_ok) {
  vec<ET, 8> f;
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    const short r = fm + i * 8;
    #pragma clang loop unroll(full)
    for (short j = 0; j < 4; j++) { f[i * 4 + j] = (rows_ok >= 16 || r < rows_ok) ? ET(src[r * ld + fn + j]) : ET(0); }
  }
  return f;
}

// (task #1051) The 8 codes of a 32 bit word as ikxn_fp4 and es * decode give them, two a half2 operation as mlx's dequantize_fp_x4 forms them (the code's low 3 bits in half's exponent and mantissa, the sign moved to bit 15, then times 2^14): the same values, the product es * value still in float32.
static inline void ikxn_dec8(uint v, float es, threadgroup IKH16 *o) {
  #pragma clang loop unroll(full)
  for (uint g = 0; g < 2; g++) {
    uint q = (v >> (16 * g)) & 0xffffu;
    uint lo = (q & 0x000fu) | ((q & 0x00f0u) << 12);
    uint hi = ((q >> 8) & 0x000fu) | ((q & 0xf000u) << 4);
    half2 a = as_type<half2>(((lo & 0x00070007u) << 9) | ((lo & 0x00080008u) << 12)) * half2(16384.0h);
    half2 b = as_type<half2>(((hi & 0x00070007u) << 9) | ((hi & 0x00080008u) << 12)) * half2(16384.0h);
    o[4 * g] = static_cast<IKH16>(es * float(a.x));
    o[4 * g + 1] = static_cast<IKH16>(es * float(a.y));
    o[4 * g + 2] = static_cast<IKH16>(es * float(b.x));
    o[4 * g + 3] = static_cast<IKH16>(es * float(b.y));
  }
}

// p: k (inputs), rows (outputs), the slots' capacity, experts. Threadgroups: rows / 64 by capacity / 64 +
// experts, 128 threads.
kernel void ikxqfn(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  if (!ikxn_schedule(offsets, int(p[3]), int(tid.y), simd_lane_id, y_row, group, tgp_bm)) {
    return;
  }
  const int y_col = tid.x * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, half a row of the 64 x 64 tile)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 8 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 4 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (Dtile.store_slice: the rows of this SIMD group that are the expert's)
  device float *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = D[mm][nn][i * 4 + j]; }
        }
      }
    }
  }
}

// (task #1051, XO_INK_FUSE bit 2^34) mlx's method: the w2 product's outputs rounded to bf16 (expert_states in x's dtype), then the picks' weighted sum in float32 in the pick order.
kernel void ikxqfnb(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device IKH16 *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  if (!ikxn_schedule(offsets, int(p[3]), int(tid.y), simd_lane_id, y_row, group, tgp_bm)) {
    return;
  }
  const int y_col = tid.x * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, half a row of the 64 x 64 tile)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 8 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 4 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (Dtile.store_slice: the rows of this SIMD group that are the expert's)
  device IKH16 *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = IKH16(D[mm][nn][i * 4 + j]); }
        }
      }
    }
  }
}
kernel void ikxsumsb(device const IKH16 *part [[buffer(0)]], device const float *gs [[buffer(1)]],
                    device const uint *idx [[buffer(2)]], device const float *wt [[buffer(3)]],
                    device const uint *slotof [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint t [[thread_position_in_grid]]) {
  uint H = p[0], NP = p[1], bi = t / H, r = t % H;
  float tot = 0;
  for (uint pick = 0; pick < NP; pick++) tot += wt[bi * 32 + pick];
  float sc = as_type<float>(p[2]) / (tot + 1e-20f);
  float acc = 0;
  for (uint pick = 0; pick < NP; pick++) {
    float d = float(part[ulong(slotof[bi * 32 + pick]) * H + r]);
    if (p[3] != 0u) acc += ikpick(wt[bi * 32 + pick], sc, gs[idx[bi * 32 + pick]], d);
    else acc += wt[bi * 32 + pick] * sc * d;
  }
  out[t] = acc;
}

// (task #1051) The dense 8 bit affine product as ikxqfn computes it (mlx's qmm_t_nax tile: 64 positions by 64 rows by 64 k, four
// simdgroups of 32 by 32): the same loop with one group, the decode of 8 bit codes (code * scale + bias, the group of 64 is one BK step).
// ikqmm8h's parameters: p: positions (a multiple of 32), rows (a multiple of 64, the stride of c), k, first row, rows.
// Threadgroups: r64 / 64 by positions / 64, 128 threads. c: positions by r64, float32.
kernel void ikqdn(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint3 tid [[threadgroup_position_in_grid]],
                  uint simd_group_id [[simdgroup_index_in_threadgroup]],
                  uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded];
  const int K = int(p[2]), N = int(p[1]), M = int(p[0]);
  const int K_it = K / BK;
  const int y_row = int(tid.y) * 64;
  const short tgp_bm = short(min(64, M - y_row));
  const int y_col = tid.x * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    {
      // (a thread decodes 8 consecutive words of one row of the tile: one scale and bias, two 16 byte loads)
      uint r = thread_idx / 2, wc0 = (thread_idx % 2) * 8;
      threadgroup IKH16 *o = Ws + r * BK_padded + wc0 * 4;
      if (uint(y_col) + r < p[4]) {
        ulong row = ulong(p[3]) + y_col + r;
        ulong grp = row * (K / 64) + k;
        float sc = ikbf(s[grp]), bs = ikbf(b[grp]);
        device const uint4 *wv = (device const uint4 *)(w + row * (K / 4) + k * 16 + wc0);
        #pragma clang loop unroll(full)
        for (uint h = 0; h < 2; h++) {
          uint4 v4 = wv[h];
          #pragma clang loop unroll(full)
          for (uint j = 0; j < 4; j++) {
            uint v = v4[j];
            threadgroup IKH16 *oo = o + (h * 4 + j) * 4;
            oo[0] = IKH16(float(v & 255u) * sc + bs); oo[1] = IKH16(float((v >> 8) & 255u) * sc + bs);
            oo[2] = IKH16(float((v >> 16) & 255u) * sc + bs); oo[3] = IKH16(float(v >> 24) * sc + bs);
          }
        }
      } else {
        #pragma clang loop unroll(full)
        for (uint j = 0; j < 32; j++) { o[j] = 0; }
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (Dtile.store_slice: the rows of this SIMD group that are the expert's)
  device float *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = D[mm][nn][i * 4 + j]; }
        }
      }
    }
  }
}


// (task #1051) The dense 8 bit affine product as mlx's qmm_t_nax_staged_impl does it (WN == 1): four simdgroups of 16 positions by all 64 rows
// of the tile, two threadgroup buffers of weights with one barrier a k step, the next step's words fetched into registers before the products
// and the next activation fragments loaded before them. ikqmm8h's parameters; threadgroups: r64 / 64 by positions / 64, 128 threads.
kernel void ikqds(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint3 tid [[threadgroup_position_in_grid]],
                  uint simd_group_id [[simdgroup_index_in_threadgroup]],
                  uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64;
  constexpr int BK_padded = BK + 8;
  constexpr int tile_size = BN * BK_padded;
  threadgroup IKH16 Ws[2 * tile_size];
  const int K = int(p[2]), N = int(p[1]), M = int(p[0]);
  const int K_it = K / BK;
  const int y_row = int(tid.y) * 64;
  const int y_col = int(tid.x) * BN;
  const int tile_rows = min(64, M - y_row);
  const int sm = 16 * int(simd_group_id);
  const bool active = sm < tile_rows;
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  const uint lr = thread_idx / 2, lc0 = (thread_idx % 2) * 8;
  const bool lvalid = uint(y_col) + lr < p[4];
  const ulong lrow = ulong(p[3]) + y_col + lr;
  device const uint4 *lw = (device const uint4 *)(w + lrow * (K / 4) + lc0);
  uint4 raw0 = uint4(0), raw1 = uint4(0);
  float sc = 0.0f, bs = 0.0f;
  // (fetch of step kq)
  #define IKQDS_FETCH(kq) { if (lvalid) { raw0 = lw[(kq) * 4]; raw1 = lw[(kq) * 4 + 1]; ulong g = lrow * (K / 64) + (kq); sc = ikbf(s[g]); bs = ikbf(b[g]); } }
  #define IKQDS_STORE(dst) { threadgroup IKH16 *o = (dst) + lr * BK_padded + lc0 * 4; \
    _Pragma("clang loop unroll(full)") for (uint h = 0; h < 2; h++) { uint4 v4 = h == 0 ? raw0 : raw1; \
      _Pragma("clang loop unroll(full)") for (uint j = 0; j < 4; j++) { uint v = v4[j]; threadgroup IKH16 *oo = o + (h * 4 + j) * 4; \
        oo[0] = IKH16(float(v & 255u) * sc + bs); oo[1] = IKH16(float((v >> 8) & 255u) * sc + bs); \
        oo[2] = IKH16(float((v >> 16) & 255u) * sc + bs); oo[3] = IKH16(float(v >> 24) * sc + bs); } } }
  vec<float, 8> D[4];
  #pragma clang loop unroll(full)
  for (short j = 0; j < 4; j++) { D[j] = vec<float, 8>(0); }
  const device IKH16 *xn = x + ulong(y_row + sm) * K;
  vec<IKH16, 8> Ac[4];
  vec<IKH16, 8> An[4];
  IKQDS_FETCH(0)
  IKQDS_STORE(Ws)
  if (active) {
    #pragma clang loop unroll(full)
    for (short t = 0; t < 4; t++) { Ac[t] = ikxn_load<const device IKH16 *, IKH16>(xn + t * 16, K, fm, fn, short(16)); }
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (int k = 0; k < K_it; k++) {
    const bool more = k + 1 < K_it;
    if (more) { IKQDS_FETCH(k + 1) }
    if (active) {
      const int kn = (more ? k + 1 : k) * BK;
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) { An[t] = ikxn_load<const device IKH16 *, IKH16>(xn + kn + t * 16, K, fm, fn, short(16)); }
      const threadgroup IKH16 *ws = Ws + (k & 1) * tile_size;
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j += 2) {
          vec<IKH16, 8> B0 = ikxn_load<const threadgroup IKH16 *, IKH16>(ws + (j * 16) * BK_padded + t * 16, BK_padded, fm, fn, short(16));
          vec<IKH16, 8> B1 = ikxn_load<const threadgroup IKH16 *, IKH16>(ws + ((j + 1) * 16) * BK_padded + t * 16, BK_padded, fm, fn, short(16));
          ikxn_mma(D[j], D[j + 1], Ac[t], B0, B1);
        }
      }
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) { Ac[t] = An[t]; }
    }
    if (more) { IKQDS_STORE(Ws + ((k + 1) & 1) * tile_size) }
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  if (!active) { return; }
  device float *yo = y + ulong(y_row + sm) * N + y_col;
  #pragma clang loop unroll(full)
  for (short nn = 0; nn < 4; nn++) {
    #pragma clang loop unroll(full)
    for (short i = 0; i < 2; i++) {
      const short r = fm + i * 8;
      #pragma clang loop unroll(full)
      for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = D[nn][i * 4 + j]; }
    }
  }
}

// (task #1051) ikqds storing its product into out (offset p[8], row stride p[9]) for the positions below p[5] and the columns below p[4], as ikcopy does: no ikcopy after it. (The float32 input read in place was tried: 1,176 against 474 ms.)
kernel void ikqdso(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                  device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                  device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint3 tid [[threadgroup_position_in_grid]],
                  uint simd_group_id [[simdgroup_index_in_threadgroup]],
                  uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64;
  constexpr int BK_padded = BK + 8;
  constexpr int tile_size = BN * BK_padded;
  threadgroup IKH16 Ws[2 * tile_size];
  const int K = int(p[2]), N = int(p[1]), M = int(p[0]);
  const int K_it = K / BK;
  const int y_row = int(tid.y) * 64;
  const int y_col = int(tid.x) * BN;
  const int tile_rows = min(64, M - y_row);
  const int sm = 16 * int(simd_group_id);
  const bool active = sm < tile_rows;
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  const uint lr = thread_idx / 2, lc0 = (thread_idx % 2) * 8;
  const bool lvalid = uint(y_col) + lr < p[4];
  const ulong lrow = ulong(p[3]) + y_col + lr;
  device const uint4 *lw = (device const uint4 *)(w + lrow * (K / 4) + lc0);
  uint4 raw0 = uint4(0), raw1 = uint4(0);
  float sc = 0.0f, bs = 0.0f;
  // (fetch of step kq)
  #define IKQDS_FETCH(kq) { if (lvalid) { raw0 = lw[(kq) * 4]; raw1 = lw[(kq) * 4 + 1]; ulong g = lrow * (K / 64) + (kq); sc = ikbf(s[g]); bs = ikbf(b[g]); } }
  #define IKQDS_STORE(dst) { threadgroup IKH16 *o = (dst) + lr * BK_padded + lc0 * 4; \
    _Pragma("clang loop unroll(full)") for (uint h = 0; h < 2; h++) { uint4 v4 = h == 0 ? raw0 : raw1; \
      _Pragma("clang loop unroll(full)") for (uint j = 0; j < 4; j++) { uint v = v4[j]; threadgroup IKH16 *oo = o + (h * 4 + j) * 4; \
        oo[0] = IKH16(float(v & 255u) * sc + bs); oo[1] = IKH16(float((v >> 8) & 255u) * sc + bs); \
        oo[2] = IKH16(float((v >> 16) & 255u) * sc + bs); oo[3] = IKH16(float(v >> 24) * sc + bs); } } }
  vec<float, 8> D[4];
  #pragma clang loop unroll(full)
  for (short j = 0; j < 4; j++) { D[j] = vec<float, 8>(0); }
  const device IKH16 *xn = x + ulong(y_row + sm) * K;
  vec<IKH16, 8> Ac[4];
  vec<IKH16, 8> An[4];
  IKQDS_FETCH(0)
  IKQDS_STORE(Ws)
  if (active) {
    #pragma clang loop unroll(full)
    for (short t = 0; t < 4; t++) { Ac[t] = ikxn_load<const device IKH16 *, IKH16>(xn + t * 16, K, fm, fn, short(16)); }
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (int k = 0; k < K_it; k++) {
    const bool more = k + 1 < K_it;
    if (more) { IKQDS_FETCH(k + 1) }
    if (active) {
      const int kn = (more ? k + 1 : k) * BK;
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) { An[t] = ikxn_load<const device IKH16 *, IKH16>(xn + kn + t * 16, K, fm, fn, short(16)); }
      const threadgroup IKH16 *ws = Ws + (k & 1) * tile_size;
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) {
        #pragma clang loop unroll(full)
        for (short j = 0; j < 4; j += 2) {
          vec<IKH16, 8> B0 = ikxn_load<const threadgroup IKH16 *, IKH16>(ws + (j * 16) * BK_padded + t * 16, BK_padded, fm, fn, short(16));
          vec<IKH16, 8> B1 = ikxn_load<const threadgroup IKH16 *, IKH16>(ws + ((j + 1) * 16) * BK_padded + t * 16, BK_padded, fm, fn, short(16));
          ikxn_mma(D[j], D[j + 1], Ac[t], B0, B1);
        }
      }
      #pragma clang loop unroll(full)
      for (short t = 0; t < 4; t++) { Ac[t] = An[t]; }
    }
    if (more) { IKQDS_STORE(Ws + ((k + 1) & 1) * tile_size) }
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  if (!active) { return; }
  device float *yo = y + p[8] + ulong(y_row + sm) * p[9] + y_col;
  #pragma clang loop unroll(full)
  for (short nn = 0; nn < 4; nn++) {
    #pragma clang loop unroll(full)
    for (short i = 0; i < 2; i++) {
      const short r = fm + i * 8;
      #pragma clang loop unroll(full)
      for (short j = 0; j < 4; j++) { if (y_row + sm + r < int(p[5]) && uint(y_col + nn * 16 + fn + j) < p[4]) { yo[ulong(r) * p[9] + nn * 16 + fn + j] = D[nn][i * 4 + j]; } }
    }
  }
}

// (task #1051) ikxqfn with ikxactn as its epilogue: the w13 product writes the activation (bfloat), not the float32 c.
kernel void ikxqfa(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device IKH16 *y [[buffer(4)]], device const float *gs [[buffer(5)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  if (!ikxn_schedule(offsets, int(p[3]), int(tid.y), simd_lane_id, y_row, group, tgp_bm)) {
    return;
  }
  const int y_col = tid.x * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, half a row of the 64 x 64 tile)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 8 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 4 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (the epilogue is ikxactn's: gate and up are adjacent columns, a thread holds 4 columns of a row, so the pair is in this thread;
  // y rows are N / 2 wide, the expert of the tile is group: the same floats as ikxactn read back from the float32 c, no c)
  threadgroup volatile float ikxa_s[256];
  const uint ti = simd_group_id * 32 + simd_lane_id;
  const float kx = p[4] != 0u ? gs[group] / 2688.0f : 1.0f;
  device IKH16 *yo = y + ulong(y_row + tm) * (N / 2) + (y_col + tn) / 2;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j += 2) {
            // (the raw sums pass through threadgroup memory: the compiler then sees ikxactn's opaque inputs and takes its instructions)
            ikxa_s[2 * ti] = D[mm][nn][i * 4 + j];
            ikxa_s[2 * ti + 1] = D[mm][nn][i * 4 + j + 1];
            yo[ulong(r) * (N / 2) + (nn * 16 + fn + j) / 2] = IKH16(iksitu(ikxa_s[2 * ti] * kx, ikxa_s[2 * ti + 1] * kx));
          }
        }
      }
    }
  }
}

// (task #1051) ikxqfa reading the activation through the slots (slotb: position * 32 + pick) from the layer input as bfloat: ikxgathh is gone.
kernel void ikxqfg(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device IKH16 *y [[buffer(4)]], device const float *gs [[buffer(5)]], device const uint *slotb [[buffer(6)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 64, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  if (!ikxn_schedule(offsets, int(p[3]), int(tid.y), simd_lane_id, y_row, group, tgp_bm)) {
    return;
  }
  const int y_col = tid.x * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  // (the activation rows through the slots' positions, as mlx's gather_qmm_rhs reads x through its sorted index: no gathered copy)
  const device IKH16 *arow[2][2];
  bool aok[2][2];
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short ii = 0; ii < 2; ii++) {
      const short r = mm * 16 + fm + ii * 8;
      uint us = r < sgp_sm ? slotb[y_row + tm + r] : 0xffffffffu;
      aok[mm][ii] = us != 0xffffffffu;
      arow[mm][ii] = x + ulong(aok[mm][ii] ? us / 32 : 0u) * K + fn;
    }
  }
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, half a row of the 64 x 64 tile)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 8 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 4 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            {
              vec<IKH16, 8> f;
              #pragma clang loop unroll(full)
              for (short ii = 0; ii < 2; ii++) {
                uint2 q = aok[i][ii] ? *(const device uint2 *)(arow[i][ii] + k * BK + kk1 + j * 16) : uint2(0);
                vec<IKH16, 4> v4 = as_type<vec<IKH16, 4>>(q);
                #pragma clang loop unroll(full)
                for (short jj = 0; jj < 4; jj++) { f[ii * 4 + jj] = v4[jj]; }
              }
              A[i][j] = f;
            }
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (the epilogue is ikxactn's: gate and up are adjacent columns, a thread holds 4 columns of a row, so the pair is in this thread;
  // y rows are N / 2 wide, the expert of the tile is group: the same floats as ikxactn read back from the float32 c, no c)
  threadgroup volatile float ikxa_s[256];
  const uint ti = simd_group_id * 32 + simd_lane_id;
  const float kx = p[4] != 0u ? gs[group] / 2688.0f : 1.0f;
  device IKH16 *yo = y + ulong(y_row + tm) * (N / 2) + (y_col + tn) / 2;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          IKH16 o2[2];
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j += 2) {
            // (the raw sums pass through threadgroup memory: the compiler then sees ikxactn's opaque inputs and takes its instructions)
            ikxa_s[2 * ti] = D[mm][nn][i * 4 + j];
            ikxa_s[2 * ti + 1] = D[mm][nn][i * 4 + j + 1];
            o2[j / 2] = IKH16(iksitu(ikxa_s[2 * ti] * kx, ikxa_s[2 * ti + 1] * kx));
          }
          // (the two neighbouring outputs of a thread as one 4 byte store: fn is a multiple of 4, so the pair is 4 byte aligned)
          *(device uint *)(yo + ulong(r) * (N / 2) + (nn * 16 + fn) / 2) = as_type<uint>(vec<IKH16, 2>(o2[0], o2[1]));
        }
      }
    }
  }
}

// (task #1051, XO_INK_FUSE bit 32768) the experts' products as oMLX's m5_gather_qmm_nax plans 96+ rows an expert (K >= 1024):
// 128 row tiles (eight simdgroups), 128 deep K steps, the tile index on grid x in groups of 32 and (group, column) on y. The sums keep their K order.
// (the tile scan of m5_gather_qmm_nax's omlx_gqmm_tile_scan: one threadgroup cuts the offsets into (first slot, expert, rows, 0) tiles of
// 128 rows, expert-major; p[0] = experts, p[1] = most tiles; the count goes to tcount[0])
kernel void ikxtiles128(device const uint *offsets [[buffer(0)]], device uint4 *tiles [[buffer(1)]], device uint *tcount [[buffer(2)]],
                        constant uint *p [[buffer(30)]], uint lid [[thread_position_in_threadgroup]],
                        uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  threadgroup uint simd_tot[32];
  const uint E = p[0], max_tiles = p[1];
  uint running = 0;
  for (uint base = 0; base < E; base += 128) {
    const uint e = base + lid;
    uint start = 0, cnt = 0;
    if (e < E) {
      start = offsets[e];
      cnt = offsets[e + 1] - start;
    }
    const uint nt = (cnt + 127) / 128;
    const uint local = simd_prefix_exclusive_sum(nt);
    const uint stot = simd_sum(nt);
    if (lane == 0) {
      simd_tot[sg] = stot;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    uint prefix = 0, total = 0;
    for (uint k = 0; k < 4; k++) {
      const uint v = simd_tot[k];
      prefix += (k < sg) ? v : 0;
      total += v;
    }
    const uint off = running + prefix + local;
    for (uint j = 0; j < nt && off + j < max_tiles; j++) {
      const uint r = start + j * 128;
      tiles[off + j] = uint4(r, e, min(128u, start + cnt - r), 0);
    }
    running += total;
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  if (lid == 0) {
    tcount[0] = min(running, max_tiles);
  }
}

kernel void ikxqfg128(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device IKH16 *y [[buffer(4)]], device const float *gs [[buffer(5)]], device const uint *slotb [[buffer(6)]], device const uint4 *tiles [[buffer(7)]], device const uint *tcount [[buffer(8)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 128, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded + 4096];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  {
    const uint t = (tid.y / (uint(N) / 64u)) * 32u + tid.x;
    if (t >= tcount[0]) {
      return;
    }
    const uint4 d = tiles[t];
    y_row = int(d.x);
    group = int(d.y);
    tgp_bm = short(d.z);
  }
  const int y_col = int(tid.y % (uint(N) / 64u)) * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  // (the activation rows through the slots' positions, as mlx's gather_qmm_rhs reads x through its sorted index: no gathered copy)
  const device IKH16 *arow[2][2];
  bool aok[2][2];
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short ii = 0; ii < 2; ii++) {
      const short r = mm * 16 + fm + ii * 8;
      uint us = r < sgp_sm ? slotb[y_row + tm + r] : 0xffffffffu;
      aok[mm][ii] = us != 0xffffffffu;
      arow[mm][ii] = x + ulong(aok[mm][ii] ? us / 32 : 0u) * K + fn;
    }
  }
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, a quarter of a row of the 64 x 128 tile; 256 threads)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 16, wc = wi % 16;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 16 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 8 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            {
              vec<IKH16, 8> f;
              #pragma clang loop unroll(full)
              for (short ii = 0; ii < 2; ii++) {
                uint2 q = aok[i][ii] ? *(const device uint2 *)(arow[i][ii] + k * BK + kk1 + j * 16) : uint2(0);
                vec<IKH16, 4> v4 = as_type<vec<IKH16, 4>>(q);
                #pragma clang loop unroll(full)
                for (short jj = 0; jj < 4; jj++) { f[ii * 4 + jj] = v4[jj]; }
              }
              A[i][j] = f;
            }
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (the epilogue is ikxactn's: gate and up are adjacent columns, a thread holds 4 columns of a row, so the pair is in this thread;
  // y rows are N / 2 wide, the expert of the tile is group: the same floats as ikxactn read back from the float32 c, no c)
  threadgroup volatile float ikxa_s[512];
  const uint ti = simd_group_id * 32 + simd_lane_id;
  const float kx = p[4] != 0u ? gs[group] / 2688.0f : 1.0f;
  device IKH16 *yo = y + ulong(y_row + tm) * (N / 2) + (y_col + tn) / 2;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          IKH16 o2[2];
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j += 2) {
            // (the raw sums pass through threadgroup memory: the compiler then sees ikxactn's opaque inputs and takes its instructions)
            ikxa_s[2 * ti] = D[mm][nn][i * 4 + j];
            ikxa_s[2 * ti + 1] = D[mm][nn][i * 4 + j + 1];
            o2[j / 2] = IKH16(iksitu(ikxa_s[2 * ti] * kx, ikxa_s[2 * ti + 1] * kx));
          }
          // (the two neighbouring outputs of a thread as one 4 byte store: fn is a multiple of 4, so the pair is 4 byte aligned)
          *(device uint *)(yo + ulong(r) * (N / 2) + (nn * 16 + fn) / 2) = as_type<uint>(vec<IKH16, 2>(o2[0], o2[1]));
        }
      }
    }
  }
}

kernel void ikxqfn128(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device float *y [[buffer(4)]], device const uint4 *tiles [[buffer(5)]], device const uint *tcount [[buffer(6)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 128, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded + 4096];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  {
    const uint t = (tid.y / (uint(N) / 64u)) * 32u + tid.x;
    if (t >= tcount[0]) {
      return;
    }
    const uint4 d = tiles[t];
    y_row = int(d.x);
    group = int(d.y);
    tgp_bm = short(d.z);
  }
  const int y_col = int(tid.y % (uint(N) / 64u)) * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, a quarter of a row of the 64 x 128 tile; 256 threads)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 16, wc = wi % 16;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 16 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 8 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (Dtile.store_slice: the rows of this SIMD group that are the expert's)
  device float *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = D[mm][nn][i * 4 + j]; }
        }
      }
    }
  }
}

kernel void ikxqfnb128(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device IKH16 *y [[buffer(4)]], device const uint4 *tiles [[buffer(5)]], device const uint *tcount [[buffer(6)]], constant uint *p [[buffer(30)]],
                   uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_group_id [[simdgroup_index_in_threadgroup]],
                   uint simd_lane_id [[thread_index_in_simdgroup]]) {
  constexpr int BN = 64, BK = 128, WN = 2;
  constexpr int BK_padded = BK + 8;
  constexpr short SM = 32, SN = 32, SK = 32;
  threadgroup IKH16 Ws[BN * BK_padded + 4096];
  const int K = int(p[0]), N = int(p[1]), M = int(p[2]);
  const int K_it = K / BK;
  int y_row;
  int group;
  short tgp_bm;
  {
    const uint t = (tid.y / (uint(N) / 64u)) * 32u + tid.x;
    if (t >= tcount[0]) {
      return;
    }
    const uint4 d = tiles[t];
    y_row = int(d.x);
    group = int(d.y);
    tgp_bm = short(d.z);
  }
  const int y_col = int(tid.y % (uint(N) / 64u)) * BN;
  const short tm = SM * short(simd_group_id / WN);
  const short tn = SN * short(simd_group_id % WN);
  const short sgp_sm = short(clamp(int(tgp_bm) - tm, 0, int(SM)));
  const bool rows_in_bounds = y_row + tm + SM <= M;
  const bool sg_active = sgp_sm > 0;
  // (BaseNAXFrag::get_coord)
  const short qid = simd_lane_id >> 2;
  const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
  const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
  // (NAXTile<float, 2, 2> Dtile)
  vec<float, 8> D[2][2];
  #pragma clang loop unroll(full)
  for (short i = 0; i < 2; i++) {
    #pragma clang loop unroll(full)
    for (short j = 0; j < 2; j++) { D[i][j] = vec<float, 8>(0); }
  }
  const device IKH16 *xn = x + ulong(y_row + tm) * K;
  const uint thread_idx = simd_group_id * 32 + simd_lane_id;
  for (int k = 0; k < K_it; k++) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    // (the loader: 32 codes a thread, a quarter of a row of the 64 x 128 tile; 256 threads)
    for (uint q = 0; q < 4; q++) {
      uint wi = thread_idx * 4 + q, r = wi / 16, wc = wi % 16;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 16 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 8 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      ikxn_dec8(*(const device uint *)wb, es, o);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active) {
        // (NAXTile<T, 2, 2> Atile; NAXTile<Wtype, 2, 2> Btile)
        vec<IKH16, 8> A[2][2];
        vec<IKH16, 8> B[2][2];
        volatile int compiler_barrier;
        #pragma clang loop unroll(full)
        for (short i = 0; i < 2; i++) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 2; j++) {
            A[i][j] = rows_in_bounds ? ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(16)) : ikxn_load<const device IKH16 *, IKH16>(xn + i * 16 * K + kk1 + j * 16, K, fm, fn, short(sgp_sm - i * 16));
            B[i][j] = ikxn_load<const threadgroup IKH16 *, IKH16>(Ws + (tn + i * 16) * BK_padded + kk1 + j * 16, BK_padded, fm, fn, short(16));
          }
        }
        // (tile_matmad_nax, TN even, transpose_b: C(mm, 0), C(mm, 1) += A(mm, kk) by B(0, kk), B(1, kk))
        #pragma clang loop unroll(full)
        for (short mm = 0; mm < 2; ++mm) {
          #pragma clang loop unroll(full)
          for (short kk = 0; kk < 2; ++kk) {
            ikxn_mma(D[mm][0], D[mm][1], A[mm][kk], B[0][kk], B[1][kk]);
          }
        }
        (void)compiler_barrier;
      }
    }
    xn += BK;
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  // (Dtile.store_slice: the rows of this SIMD group that are the expert's)
  device IKH16 *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = IKH16(D[mm][nn][i * 4 + j]); }
        }
      }
    }
  }
}

// SPDX-License-Identifier: Apache-2.0
//
// The attention kernel below (omlx_nax::attention_nax_bdv) is oMLX's banded sink form of MLX's NAX flash
// attention kernel: oMLX omlx/utils/nax_attention.py (Apache-2.0), itself
// mlx/backend/metal/kernels/steel/attn/kernels/steel_attention_nax.h (Copyright (c) 2024-25 Apple Inc., MIT
// License, https://github.com/ml-explore/mlx). Task #1050: used verbatim, to time it on our tables (XO_INK_NAX=1).

#ifdef IKNAX
// (mlx's utils.h Limits, which the kernel's source takes from mx.fast.metal_kernel's header)
template <typename U> struct Limits {};
template <> struct Limits<float> { static constexpr constant float finite_min = -3.4028234663852886e+38f; static constexpr constant float finite_max = 3.4028234663852886e+38f; };
template <> struct Limits<half> { static constexpr constant half finite_min = -65504.0h; static constexpr constant half finite_max = 65504.0h; };
#endif
#ifdef IKNAX
#include <metal_simdgroup>
#include <metal_simdgroup_matrix>
#include <metal_stdlib>

#include <MetalPerformancePrimitives/MetalPerformancePrimitives.h>

#ifndef OMLX_NAX_TILES
#define OMLX_NAX_TILES

#define OMLX_NAX_CONST static constant constexpr const
#define OMLX_NAX_UNROLL _Pragma("clang loop unroll(full)")
#define OMLX_NAX_NO_UNROLL _Pragma("clang loop unroll(disable)")

namespace omlx_nax {

using namespace metal;

template <typename T>
struct pointer_element {};
template <typename T>
struct pointer_element<thread T*> {
  using type = remove_cv_t<T>;
};
template <typename T>
struct pointer_element<device T*> {
  using type = remove_cv_t<T>;
};
template <typename T>
struct pointer_element<constant T*> {
  using type = remove_cv_t<T>;
};
template <typename T>
struct pointer_element<threadgroup T*> {
  using type = remove_cv_t<T>;
};
template <typename T>
using pointer_element_t = typename pointer_element<remove_cv_t<T>>::type;

template <typename T, T v>
struct integral_constant {
  static constexpr constant T value = v;
  using value_type = T;
  using type = integral_constant;

  METAL_FUNC constexpr operator value_type() const thread noexcept {
    return value;
  }
};

template <bool B>
using bool_constant = integral_constant<bool, B>;
using true_type = bool_constant<true>;
using false_type = bool_constant<false>;

template <int val>
using Int = integral_constant<int, val>;

#define OMLX_NAX_CONST_BINOP(__op__, __operator__)          \
  template <typename T, T tv, typename U, U uv>             \
  METAL_FUNC constexpr auto __operator__(                   \
      integral_constant<T, tv>, integral_constant<U, uv>) { \
    constexpr auto res = tv __op__ uv;                      \
    using res_t = metal::remove_addrspace_t<decltype(res)>; \
    return integral_constant<res_t, res>{};                 \
  }

OMLX_NAX_CONST_BINOP(+, operator+);
OMLX_NAX_CONST_BINOP(-, operator-);
OMLX_NAX_CONST_BINOP(*, operator*);
OMLX_NAX_CONST_BINOP(/, operator/);

#undef OMLX_NAX_CONST_BINOP

template <typename F>
void dispatch_bool(bool v, F f) {
  if (v) {
    f(true_type{});
  } else {
    f(false_type{});
  }
}

template <int start, int stop, int step, typename F>
constexpr void const_for_loop(F f) {
  if constexpr (start < stop) {
    constexpr auto idx = Int<start>{};
    f(idx);
    const_for_loop<start + step, stop, step, F>(f);
  }
}

struct BaseNAXFrag {
  OMLX_NAX_CONST short kFragRows = 16;
  OMLX_NAX_CONST short kFragCols = 16;

  OMLX_NAX_CONST short kElemsPerFrag = (kFragRows * kFragCols) / 32;

  OMLX_NAX_CONST short kElemRows = 2;
  OMLX_NAX_CONST short kElemCols = 4;

  OMLX_NAX_CONST short kElemRowsJump = 8;

  template <typename U>
  using dtype_frag_t = typename metal::vec<U, kElemsPerFrag>;

  METAL_FUNC static short2 get_coord() {
    const ushort simd_lane_id = __metal_get_thread_index_in_simdgroup(ushort());
    const short qid = simd_lane_id >> 2;
    const short fm = ((qid & 4) | ((simd_lane_id >> 1) & 3));
    const short fn = ((qid & 2) | (simd_lane_id & 1)) * 4;
    return short2{fn, fm};
  }

  template <
      typename T,
      typename SrcPtrType,
      typename StrX,
      typename StrY,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void load(
      thread dtype_frag_t<T>& dst,
      SrcPtrType src,
      StrX str_x,
      StrY str_y,
      OffX off_x = {},
      OffY off_y = {}) {
    const short2 sc = get_coord();
    src += sc.y * str_x + sc.x * str_y;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;

      if constexpr (metal::is_same_v<StrY, Int<1>>) {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          dst[i * kElemCols + j] = static_cast<T>(src[r * str_x + c + j]);
        }
      } else {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          dst[i * kElemCols + j] =
              static_cast<T>(src[r * str_x + (c + j) * str_y]);
        }
      }
    }
  }

  template <
      typename T,
      typename SrcPtrType,
      typename StrX,
      typename StrY,
      typename LimX,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void load_rows(
      thread dtype_frag_t<T>& dst,
      SrcPtrType src,
      StrX str_x,
      StrY str_y,
      LimX lim_x,
      OffX off_x = {},
      OffY off_y = {}) {
    const short2 sc = get_coord();
    src += sc.y * str_x + sc.x * str_y;
    auto lx = lim_x - sc.y;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;

      if (r < lx) {
        if constexpr (metal::is_same_v<StrY, Int<1>>) {
          OMLX_NAX_UNROLL
          for (short j = 0; j < kElemCols; j++) {
            dst[i * kElemCols + j] = static_cast<T>(src[r * str_x + (c + j)]);
          }
        } else {
          OMLX_NAX_UNROLL
          for (short j = 0; j < kElemCols; j++) {
            dst[i * kElemCols + j] =
                static_cast<T>(src[r * str_x + (c + j) * str_y]);
          }
        }

      } else {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          dst[i * kElemCols + j] = T(0);
        }
      }
    }
  }

  template <
      typename T,
      typename SrcPtrType,
      typename StrX,
      typename StrY,
      typename LimX,
      typename LimY,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void load_safe(
      thread dtype_frag_t<T>& dst,
      SrcPtrType src,
      StrX str_x,
      StrY str_y,
      LimX lim_x,
      LimY lim_y,
      OffX off_x = {},
      OffY off_y = {}) {
    const short2 sc = get_coord();
    src += sc.y * str_x + sc.x * str_y;
    auto lx = lim_x - sc.y;
    auto ly = lim_y - sc.x;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;
      OMLX_NAX_UNROLL
      for (short j = 0; j < kElemCols; j++) {
        if ((r < lx) && ((c + j) < ly)) {
          dst[i * kElemCols + j] =
              static_cast<T>(src[r * str_x + (c + j) * str_y]);
        } else {
          dst[i * kElemCols + j] = T(0);
        }
      }
    }
  }

  template <
      typename T,
      typename DstPtrType,
      typename StrX,
      typename StrY,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void store(
      const thread dtype_frag_t<T>& src,
      DstPtrType dst,
      StrX str_x,
      StrY str_y,
      OffX off_x = {},
      OffY off_y = {}) {
    using U = pointer_element_t<DstPtrType>;

    const short2 sc = get_coord();
    dst += sc.y * str_x + sc.x * str_y;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;

      if constexpr (metal::is_same_v<StrY, Int<1>>) {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          dst[r * str_x + c + j] = static_cast<U>(src[i * kElemCols + j]);
        }
      } else {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          dst[r * str_x + (c + j) * str_y] =
              static_cast<U>(src[i * kElemCols + j]);
        }
      }
    }
  }

  template <
      typename T,
      typename DstPtrType,
      typename StrX,
      typename StrY,
      typename LimX,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void store_rows(
      const thread dtype_frag_t<T>& src,
      DstPtrType dst,
      StrX str_x,
      StrY str_y,
      LimX lim_x,
      OffX off_x = {},
      OffY off_y = {}) {
    using U = pointer_element_t<DstPtrType>;

    const short2 sc = get_coord();
    dst += sc.y * str_x + sc.x * str_y;
    auto lx = lim_x - sc.y;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;

      if (r < lx) {
        if constexpr (metal::is_same_v<StrY, Int<1>>) {
          OMLX_NAX_UNROLL
          for (short j = 0; j < kElemCols; j++) {
            dst[r * str_x + c + j] = static_cast<U>(src[i * kElemCols + j]);
          }
        } else {
          OMLX_NAX_UNROLL
          for (short j = 0; j < kElemCols; j++) {
            dst[r * str_x + (c + j) * str_y] =
                static_cast<U>(src[i * kElemCols + j]);
          }
        }
      }
    }
  }

  // iknax: store with the engine's output gate, dst = src / (1 + exp(-g)), g at the same row and column of a
  // float array with its own row stride (task #1050)
  template <typename T, typename DstPtrType, typename StrX, typename LimX, typename OffX, typename OffY>
  METAL_FUNC static void store_gated(
      const thread dtype_frag_t<T>& src, DstPtrType dst, const device float* g, int gld, StrX str_x,
      LimX lim_x, OffX off_x, OffY off_y) {
    using U = pointer_element_t<DstPtrType>;
    const short2 sc = get_coord();
    dst += sc.y * str_x + sc.x;
    g += sc.y * gld + sc.x;
    auto lx = lim_x - sc.y;
    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      if (r < lx) {
        OMLX_NAX_UNROLL
        for (short j = 0; j < kElemCols; j++) {
          const float v = static_cast<float>(src[i * kElemCols + j]);
          dst[r * str_x + off_y + j] = static_cast<U>(v / (1.0f + metal::exp(-g[r * gld + off_y + j])));
        }
      }
    }
  }

  template <
      typename T,
      typename DstPtrType,
      typename StrX,
      typename StrY,
      typename LimX,
      typename LimY,
      typename OffX = Int<0>,
      typename OffY = Int<0>>
  METAL_FUNC static constexpr void store_safe(
      const thread dtype_frag_t<T>& src,
      DstPtrType dst,
      StrX str_x,
      StrY str_y,
      LimX lim_x,
      LimY lim_y,
      OffX off_x = {},
      OffY off_y = {}) {
    using U = pointer_element_t<DstPtrType>;

    const short2 sc = get_coord();
    dst += sc.y * str_x + sc.x * str_y;
    auto lx = lim_x - sc.y;
    auto ly = lim_y - sc.x;

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      const auto r = off_x + i * kElemRowsJump;
      const auto c = off_y;

      OMLX_NAX_UNROLL
      for (short j = 0; j < kElemCols; j++) {
        if (r < lx && (c + j) < ly) {
          dst[r * str_x + (c + j) * str_y] =
              static_cast<U>(src[i * kElemCols + j]);
        }
      }
    }
  }

  template <typename Op, typename T>
  METAL_FUNC static constexpr void row_reduce(
      thread const dtype_frag_t<T>& inp_vals,
      thread T* reduced_vals) {
    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      T thr_reduce = Op::apply(
          Op::apply(inp_vals[i * kElemCols + 0], inp_vals[i * kElemCols + 1]),
          Op::apply(inp_vals[i * kElemCols + 2], inp_vals[i * kElemCols + 3]));

      T qgr_reduce = simd_shuffle_xor(thr_reduce, ushort(1));
      qgr_reduce = Op::apply(thr_reduce, qgr_reduce);

      T sgr_reduce = simd_shuffle_xor(qgr_reduce, ushort(8));
      sgr_reduce = Op::apply(qgr_reduce, sgr_reduce);

      reduced_vals[i] = Op::apply(reduced_vals[i], sgr_reduce);
    }
  }

  template <typename Op, typename T>
  METAL_FUNC static constexpr void row_bin_op(
      thread dtype_frag_t<T>& inp_vals,
      thread T* row_vals) {
    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemRows; i++) {
      OMLX_NAX_UNROLL
      for (short j = 0; j < kElemCols; j++) {
        inp_vals[i * kElemCols + j] =
            Op::apply(inp_vals[i * kElemCols + j], row_vals[i]);
      }
    }
  }

  template <
      typename CType,
      typename AType,
      typename BType,
      bool transpose_a = false,
      bool transpose_b = false>
  METAL_FUNC static constexpr void mma(
      thread dtype_frag_t<CType>& Cn0,
      thread dtype_frag_t<CType>& Cn1,
      const thread dtype_frag_t<AType>& A,
      metal::bool_constant<transpose_a>,
      const thread dtype_frag_t<BType>& Bn0,
      const thread dtype_frag_t<BType>& Bn1,
      metal::bool_constant<transpose_b>) {
    constexpr auto desc = mpp::tensor_ops::matmul2d_descriptor(
        16,
        32,
        16,
        transpose_a,
        transpose_b,
        true,
        mpp::tensor_ops::matmul2d_descriptor::mode::multiply_accumulate);

    mpp::tensor_ops::matmul2d<desc, metal::execution_simdgroup> gemm_op;

    auto ct_a =
        gemm_op
            .template get_left_input_cooperative_tensor<AType, BType, CType>();
    auto ct_b =
        gemm_op
            .template get_right_input_cooperative_tensor<AType, BType, CType>();

    auto ct_c = gemm_op.template get_destination_cooperative_tensor<
        metal::remove_addrspace_t<decltype(ct_a)>,
        metal::remove_addrspace_t<decltype(ct_b)>,
        CType>();

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_a[i] = A[i];
    }

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_b[i] = Bn0[i];
      ct_b[kElemsPerFrag + i] = Bn1[i];
    }

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_c[i] = Cn0[i];
      ct_c[kElemsPerFrag + i] = Cn1[i];
    }

    gemm_op.run(ct_a, ct_b, ct_c);

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      Cn0[i] = ct_c[i];
      Cn1[i] = ct_c[kElemsPerFrag + i];
    }
  }

  template <
      typename CType,
      typename AType,
      typename BType,
      bool transpose_a = false,
      bool transpose_b = false>
  METAL_FUNC static constexpr void mma(
      thread dtype_frag_t<CType>& Cm0,
      thread dtype_frag_t<CType>& Cm1,
      const thread dtype_frag_t<AType>& Am0,
      const thread dtype_frag_t<AType>& Am1,
      metal::bool_constant<transpose_a>,
      const thread dtype_frag_t<BType>& B,
      metal::bool_constant<transpose_b>) {
    constexpr auto desc = mpp::tensor_ops::matmul2d_descriptor(
        16,
        32,
        16,
        transpose_a,
        transpose_b,
        true,
        mpp::tensor_ops::matmul2d_descriptor::mode::multiply_accumulate);

    mpp::tensor_ops::matmul2d<desc, metal::execution_simdgroup> gemm_op;

    auto ct_a =
        gemm_op
            .template get_left_input_cooperative_tensor<AType, BType, CType>();
    auto ct_b =
        gemm_op
            .template get_right_input_cooperative_tensor<AType, BType, CType>();

    auto ct_c = gemm_op.template get_destination_cooperative_tensor<
        metal::remove_addrspace_t<decltype(ct_a)>,
        metal::remove_addrspace_t<decltype(ct_b)>,
        CType>();

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_a[i] = Am0[i];
      ct_a[kElemsPerFrag + i] = Am1[i];
    }

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_b[i] = B[i];
    }

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      ct_c[i] = Cm0[i];
      ct_c[kElemsPerFrag + i] = Cm1[i];
    }

    gemm_op.run(ct_a, ct_b, ct_c);

    OMLX_NAX_UNROLL
    for (short i = 0; i < kElemsPerFrag; i++) {
      Cm0[i] = ct_c[i];
      Cm1[i] = ct_c[kElemsPerFrag + i];
    }
  }
};

template <
    typename T,
    short kTileRows_,
    short kTileCols_,
    class NAXFrag_ = BaseNAXFrag>
struct NAXTile {
  using NAXFrag_t = NAXFrag_;
  using elem_type = T;

  OMLX_NAX_CONST short kFragRows = NAXFrag_t::kFragRows;
  OMLX_NAX_CONST short kFragCols = NAXFrag_t::kFragCols;
  OMLX_NAX_CONST short kElemsPerFrag = NAXFrag_t::kElemsPerFrag;

  OMLX_NAX_CONST short kTileRows = kTileRows_;
  OMLX_NAX_CONST short kTileCols = kTileCols_;

  OMLX_NAX_CONST short kRows = kTileRows * kFragRows;
  OMLX_NAX_CONST short kCols = kTileCols * kFragCols;

  OMLX_NAX_CONST short kNumFrags = kTileRows * kTileCols;
  OMLX_NAX_CONST short kElemsPerTile = kNumFrags * kElemsPerFrag;

  OMLX_NAX_CONST short kFragThrRows = NAXFrag_t::kElemRows;
  OMLX_NAX_CONST short kFragThrCols = NAXFrag_t::kElemCols;
  OMLX_NAX_CONST short kFragRowsJump = NAXFrag_t::kElemRowsJump;

  OMLX_NAX_CONST short kRowsPerThread = kTileRows * NAXFrag_t::kElemRows;
  OMLX_NAX_CONST short kColsPerThread = kTileCols * NAXFrag_t::kElemCols;

  typedef typename NAXFrag_t::template dtype_frag_t<T> frag_type;

  frag_type val_frags[kNumFrags];

  METAL_FUNC NAXTile() thread {}

  METAL_FUNC constexpr void clear() thread {
    OMLX_NAX_UNROLL
    for (short i = 0; i < kNumFrags; ++i) {
      val_frags[i] = frag_type(0);
    }
  }

  METAL_FUNC constexpr thread frag_type& frag_at(const short i, const short j)
      thread {
    return val_frags[i * kTileCols + j];
  }

  METAL_FUNC constexpr const thread frag_type& frag_at(
      const short i,
      const short j) const thread {
    return val_frags[i * kTileCols + j];
  }

  template <int i, int j>
  METAL_FUNC constexpr thread frag_type& frag_at() thread {
    return val_frags[i * kTileCols + j];
  }

  template <int i, int j>
  METAL_FUNC constexpr const thread frag_type& frag_at() const thread {
    return val_frags[i * kTileCols + j];
  }

  template <bool transpose>
  METAL_FUNC constexpr thread frag_type& frag_at(
      const short i,
      const short j,
      metal::bool_constant<transpose>) thread {
    if constexpr (transpose) {
      return frag_at(j, i);
    } else {
      return frag_at(i, j);
    }
  }

  template <bool transpose>
  METAL_FUNC constexpr const thread frag_type& frag_at(
      const short i,
      const short j,
      metal::bool_constant<transpose>) const thread {
    if constexpr (transpose) {
      return frag_at(j, i);
    } else {
      return frag_at(i, j);
    }
  }

  METAL_FUNC thread elem_type* elems() thread {
    return reinterpret_cast<thread elem_type*>(val_frags);
  }

  METAL_FUNC const thread elem_type* elems() const thread {
    return reinterpret_cast<const thread elem_type*>(val_frags);
  }

  template <typename Op>
  METAL_FUNC void row_reduce(
      thread metal::vec<T, kRowsPerThread>& vals) const thread {
    auto vptr = (thread T*)(&vals);
    OMLX_NAX_UNROLL
    for (short i = 0; i < kTileRows; ++i) {
      OMLX_NAX_UNROLL
      for (short j = 0; j < kTileCols; ++j) {
        NAXFrag_t::template row_reduce<Op>(
            frag_at(i, j), &vptr[i * kFragThrRows]);
      }
    }
  }

  template <typename Op>
  METAL_FUNC void row_bin_op(
      thread metal::vec<T, kRowsPerThread>& vals) thread {
    auto vptr = (thread T*)(&vals);
    OMLX_NAX_UNROLL
    for (short i = 0; i < kTileRows; ++i) {
      OMLX_NAX_UNROLL
      for (short j = 0; j < kTileCols; ++j) {
        NAXFrag_t::template row_bin_op<Op>(
            frag_at(i, j), &vptr[i * kFragThrRows]);
      }
    }
  }

  template <typename U, int str_x, int str_y>
  METAL_FUNC void load(const threadgroup U* src) thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::load(
            frag_at<idx_row.value, idx_col.value>(),
            src,
            Int<str_x>{},
            Int<str_y>{},
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void load(const device U* src, const int ld) thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::load(
            frag_at<idx_row.value, idx_col.value>(),
            src,
            ld,
            Int<1>{},
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void store(device U* dst, const int ld) const thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::store(
            frag_at<idx_row.value, idx_col.value>(),
            dst,
            ld,
            Int<1>{},
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void
  load_rows(const device U* src, const int ld, const short n_rows) thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::load_rows(
            frag_at<idx_row.value, idx_col.value>(),
            src,
            ld,
            Int<1>{},
            n_rows,
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void load_safe(
      const device U* src,
      const int ld,
      const short2 src_tile_dims) thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::load_safe(
            frag_at<idx_row.value, idx_col.value>(),
            src,
            ld,
            Int<1>{},
            src_tile_dims.y,
            src_tile_dims.x,
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void store_gated(device U* dst, const int ld, const device float* g, const int gld, const short n_rows)
      const thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::store_gated(
            frag_at<idx_row.value, idx_col.value>(),
            dst,
            g,
            gld,
            ld,
            n_rows,
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void store_rows(device U* dst, const int ld, const short n_rows)
      const thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::store_rows(
            frag_at<idx_row.value, idx_col.value>(),
            dst,
            ld,
            Int<1>{},
            n_rows,
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }

  template <typename U>
  METAL_FUNC void store_safe(
      device U* dst,
      const int ld,
      const short2 dst_tile_dims) const thread {
    const_for_loop<0, kTileRows, 1>([&](auto idx_row) {
      const_for_loop<0, kTileCols, 1>([&](auto idx_col) {
        NAXFrag_t::store_safe(
            frag_at<idx_row.value, idx_col.value>(),
            dst,
            ld,
            Int<1>{},
            dst_tile_dims.y,
            dst_tile_dims.x,
            idx_row * Int<kFragRows>{},
            idx_col * Int<kFragCols>{});
      });
    });
  }
};

template <
    class CTile,
    class ATile,
    class BTile,
    bool transpose_a,
    bool transpose_b>
METAL_FUNC void tile_matmad_nax(
    thread CTile& C,
    thread ATile& A,
    metal::bool_constant<transpose_a>,
    thread BTile& B,
    metal::bool_constant<transpose_b>) {
  constexpr short TMa = transpose_a ? ATile::kTileCols : ATile::kTileRows;
  constexpr short TM = CTile::kTileRows;
  static_assert(TMa == TM, "MXU tile matmul: M dimensions do not match");

  constexpr short TNb = transpose_b ? BTile::kTileRows : BTile::kTileCols;
  constexpr short TN = CTile::kTileCols;
  static_assert(TNb == TN, "MXU tile matmul: N dimensions do not match");

  constexpr short TKa = transpose_a ? ATile::kTileRows : ATile::kTileCols;
  constexpr short TK = transpose_b ? BTile::kTileCols : BTile::kTileRows;
  static_assert(TKa == TK, "MXU tile matmul: K dimensions do not match");

  constexpr auto ta = metal::bool_constant<transpose_a>{};
  constexpr auto tb = metal::bool_constant<transpose_b>{};

  if constexpr (TN == 1 && TM % 2 == 0) {
    OMLX_NAX_UNROLL
    for (short mm = 0; mm < TM; mm += 2) {
      OMLX_NAX_UNROLL
      for (short nn = 0; nn < TN; ++nn) {
        OMLX_NAX_UNROLL
        for (short kk = 0; kk < TK; ++kk) {
          CTile::NAXFrag_t::mma(
              C.frag_at(mm, nn),
              C.frag_at(mm + 1, nn),
              A.frag_at(mm, kk, ta),
              A.frag_at(mm + 1, kk, ta),
              metal::bool_constant<transpose_a>{},
              B.frag_at(kk, nn, tb),
              metal::bool_constant<transpose_b>{});
        }
      }
    }
  } else if constexpr (TN % 2 == 0) {
    OMLX_NAX_UNROLL
    for (short mm = 0; mm < TM; ++mm) {
      OMLX_NAX_UNROLL
      for (short nn = 0; nn < TN; nn += 2) {
        OMLX_NAX_UNROLL
        for (short kk = 0; kk < TK; ++kk) {
          CTile::NAXFrag_t::mma(
              C.frag_at(mm, nn),
              C.frag_at(mm, nn + 1),
              A.frag_at(mm, kk, ta),
              metal::bool_constant<transpose_a>{},
              B.frag_at(kk, nn, tb),
              B.frag_at(kk, nn + 1, tb),
              metal::bool_constant<transpose_b>{});
        }
      }
    }
  }
}

} // namespace omlx_nax

#endif // OMLX_NAX_TILES

namespace omlx_nax {

// Scalar parameters of one attention call (MLX's AttnParams without the
// strides, which the kernel reads from the inputs' own stride vectors).
struct AttnParams {
  int B;
  int H;
  int D;
  int qL;
  int kL;
  int gqa_factor;
  float scale;
  int NQ;
  int NK;
  int NQ_aligned;
  int NK_aligned;
  int qL_rem;
  int kL_rem;
  int qL_off;
  // Key blocks [kb_begin, kb_end) of this dispatch (key-range passes).
  int kb_begin;
  int kb_end;
  // Extent of the relative bias band (has_band), in key positions.
  int band;
  int window;
};

struct MaxOp {
  template <typename T>
  METAL_FUNC static constexpr T apply(T x, T y) {
    return metal::max(x, y);
  }
};

struct SumOp {
  template <typename T>
  METAL_FUNC static constexpr T apply(T x, T y) {
    return x + y;
  }
};

struct MulOp {
  template <typename T>
  METAL_FUNC static constexpr T apply(T x, T y) {
    return x * y;
  }
};

struct ExpSubOp {
  template <typename T>
  METAL_FUNC static constexpr T apply(T x, T y) {
    return fast::exp2(x - y);
  }
};

// MLX's attention_nax with a value head dim BDV <= BD. The plumbing
// differs: strides come from the inputs, the output is written as
// [B, qL, H, BDV] rows (MLX's SDPA output layout), function constants are
// template arguments, and the mask column stride is honoured. Beyond that:
//
// * Key-range passes. One dispatch covers key blocks [kb_begin, kb_end).
//   Unless FIRST, the online-softmax state of every query row (fp32 O
//   accumulator, running max, running sum) is loaded from Sin; unless LAST it
//   is stored to Sout instead of normalising and writing the output. Every
//   row thus runs exactly the operations of one full dispatch, in the same
//   order (bit-identical output). Within a dispatch the threadgroups in
//   flight only stream one key slice of their KV head, which stays on chip;
//   over one long dispatch they drift apart and, once the KV head no longer
//   fits in the caches, each re-streams it from DRAM.
// * The query tile stays in registers instead of being re-read from
//   memory for every key block, and each row max is reduced over all of the
//   row's score fragments before the cross-lane shuffles (max is exact, so
//   the grouping does not matter).
// * WN = 2 splits the head dims over simdgroup pairs, as MLX's
//   attention_nax_dsplit does for 256-wide heads: each simdgroup of a pair
//   computes Q @ K.T over half of the query/key dims and P @ V for half of
//   the value dims, the pair adds its partial scores through threadgroup
//   memory, and both run the softmax on the full score tile. Half the O
//   accumulator and query registers per thread; the scores become the sum
//   of two fp32 partial dot products (a summation-order change).
template <
    typename T,
    int BQ,
    int BK,
    int BD,
    int BDV,
    int WM,
    int WN,
    bool align_Q,
    bool align_K,
    bool has_mask,
    bool do_causal,
    bool has_sinks,
    bool has_band,
    bool row_sinks,
    bool FIRST,
    bool LAST,
    typename MaskType,
    typename AccumType,
    typename OT,
    typename StridePtr,
    typename MaskPtr,
    typename SinkPtr,
    typename StatePtr>
METAL_FUNC void attention_nax_bdv(
    const device T* Q,
    const device T* K,
    const device T* V,
    device OT* O,
    const device AttnParams* params,
    StridePtr q_str,
    StridePtr k_str,
    StridePtr v_str,
    StridePtr m_str,
    MaskPtr mask,
    SinkPtr sinks,
    StatePtr Sin,
    device float* Sout,
    threadgroup AccumType* xchg,
    uint simd_group_id,
    uint simd_lane_id,
    uint3 tid,
    const device float* G = nullptr,
    int gld = 0) {
  ulong3 tidl{tid.x, tid.y, tid.z};

  const int64_t Q_strides[3] = {q_str[0], q_str[1], q_str[2]};
  const int64_t K_strides[3] = {k_str[0], k_str[1], k_str[2]};
  const int64_t V_strides[3] = {v_str[0], v_str[1], v_str[2]};
  const int64_t O_strides[3] = {
      int64_t(params->qL) * params->H * BDV, BDV, int64_t(params->H) * BDV};

  Q += tidl.z * Q_strides[0] + // Batch
      tidl.y * Q_strides[1] + // Head
      tidl.x * BQ * Q_strides[2]; // Sequence

  ulong kv_head_idx = int(tid.y) / params->gqa_factor;
  K += tidl.z * K_strides[0] + // Batch
      kv_head_idx * K_strides[1]; // Head

  V += tidl.z * V_strides[0] + // Batch
      kv_head_idx * V_strides[1]; // Head

  O += tidl.z * O_strides[0] + // Batch
      tidl.y * O_strides[1] + // Head
      tidl.x * BQ * O_strides[2]; // Sequence
  if (G) { G += tidl.y * BDV + tidl.x * BQ * int64_t(gld); }

  if (has_mask) {
    mask += tidl.z * m_str[0] + // Batch
        tidl.y * m_str[1]; // Head
  }

  const metal::uniform<float> scale2 =
      make_uniform(params->scale) * make_uniform(1.44269504089f);

  // Prepare MMA tiles
  constexpr short kU = 16;

  // WM groups of 16 query rows; each group's WN simdgroups split the head
  // dims (WN = 2: MLX's attention_nax_dsplit scheme; see the note above).
  static_assert(BQ == WM * kU, "One 16-row fragment per row group");
  static_assert(WN == 1 || WN == 2, "Head dims split over 1 or 2 simdgroups");

  // Q seq frags per warp
  constexpr int TQ = 1;
  // HeadDim frags of this simdgroup
  constexpr int TD = BD / kU / WN;
  // Value head dim frags of this simdgroup
  constexpr int TDV = BDV / kU / WN;
  // KV seq frags per warp
  constexpr short TK = BK / kU;

  static_assert(TD * kU * WN == BD, "The head dim must split evenly");
  static_assert(TDV % 2 == 0, "P@V accumulates output fragments in pairs");
  using otile_t = NAXTile<AccumType, TQ, TDV>;
  otile_t Otile;

  Otile.clear();

  // Prepare mma tile offsets: rows of this row group, columns of this
  // simdgroup's share of the head dims.
  const short row_group = simd_group_id / WN;
  const short d_part = simd_group_id % WN;
  const short tm = kU * TQ * row_group;
  Q += tm * int(Q_strides[2]) + d_part * (BD / WN);
  K += d_part * (BD / WN);
  V += d_part * (BDV / WN);
  O += d_part * (BDV / WN);
  if (G) { G += d_part * (BDV / WN); }

  const short2 simd_coord = otile_t::NAXFrag_t::get_coord();
  const short sm = simd_coord.y;
  const short sn = simd_coord.x;

  // Init row reduction variables
  constexpr short kRowsPT = otile_t::kRowsPerThread;

  metal::vec<AccumType, kRowsPT> max_score;
  metal::vec<AccumType, kRowsPT> sum_score{0};

  // Online-softmax state rows of this simdgroup in the pass buffers:
  // [B, H, NQ * BQ] rows of BDV + 2 floats (O accumulator, max, sum).
  constexpr int kSW = BDV + 2;
  const int64_t srow0 = (int64_t(tid.z) * params->H + tid.y) *
          (int64_t(params->NQ) * BQ) +
      int64_t(tid.x) * BQ + tm;

  if constexpr (FIRST) {
    // Init to -Inf
    OMLX_NAX_UNROLL
    for (short i = 0; i < kRowsPT; ++i) {
      max_score[i] = Limits<AccumType>::finite_min;
    }

    if (has_sinks) {
      OMLX_NAX_UNROLL
      for (short i = 0; i < kRowsPT; ++i) {
        int64_t sink_at = tidl.y;
        if (row_sinks) {
          // One sink per query row: [B, qL, H]. Rows past a query tail
          // read the last row's and are never output.
          const int row = min(
              int(tid.x) * BQ + tm + sm + i * otile_t::kFragRowsJump,
              params->qL - 1);
          sink_at = (int64_t(tid.z) * params->qL + row) * params->H + tid.y;
        }
        max_score[i] = M_LOG2E_F * static_cast<AccumType>(sinks[sink_at]);
        sum_score[i] = 1;
      }
    }
  } else {
    // Resume the previous pass (rows past a query tail are never output).
    Otile.load(Sin + srow0 * kSW + d_part * (BDV / WN), kSW);
    OMLX_NAX_UNROLL
    for (short i = 0; i < kRowsPT; ++i) {
      const int64_t r = srow0 + sm + i * otile_t::kFragRowsJump;
      max_score[i] = Sin[r * kSW + BDV];
      sum_score[i] = Sin[r * kSW + BDV + 1];
    }
  }

  int kb_lim = params->NK;
  int kb_min_causal = params->NK;

  if (do_causal) {
    int q_max = (tid.x + 1) * BQ + params->qL_off;
    kb_lim = (q_max + BK - 1) / BK;
    kb_lim = min(params->NK, kb_lim);

    int q_min = tid.x * BQ + params->qL_off;
    q_min = max(0, q_min);
    kb_min_causal = (q_min / BK);
  }

  const bool is_last_bq = int(tid.x) == (params->NQ_aligned);
  const bool is_last_q = is_last_bq;

  const short lim_rows_q = params->qL_rem - tm;
  const short lim_rows_k = params->kL_rem;

  // This dispatch's key blocks.
  const int kb_lo = params->kb_begin;
  const int kb_hi = min(kb_lim, params->kb_end);
  const int kb_start = params->window > 0
      ? max(kb_lo, max(0, int(tid.x) * BQ + params->qL_off - params->window + 1) / BK)
      : kb_lo;
  K += int64_t(kb_start) * BK * K_strides[2];
  V += int64_t(kb_start) * BK * V_strides[2];

  // Query fragments, loaded once and kept in registers.
  NAXTile<T, TQ, TD> Qreg;
  if (!align_Q && is_last_q) {
    Qreg.load_rows(Q, int(Q_strides[2]), lim_rows_q);
  } else {
    Qreg.load(Q, int(Q_strides[2]));
  }

  // Loop over KV seq length
  for (int kb = kb_start; kb < kb_hi; kb++) {
    const int is_last_k = (kb == (params->NK_aligned));

    // Do S = Q @ K.T
    using stile_t = NAXTile<AccumType, TQ, TK>;
    stile_t Stile;

    Stile.clear();

    OMLX_NAX_UNROLL
    for (short iq = 0; iq < TQ; iq++) {
      OMLX_NAX_UNROLL
      for (short ik = 0; ik < TK; ik += 2) {
        auto qk_step = [&](short id) {
          NAXTile<T, 1, 1> Qtile;
          NAXTile<T, 2, 1> Ktile;

          const int K_load_off = ik * kU * int(K_strides[2]) + id * kU;

          Qtile.frag_at(0, 0) = Qreg.frag_at(iq, id);

          if (!align_K && is_last_k) {
            Ktile.load_rows(
                K + K_load_off, int(K_strides[2]), lim_rows_k - ik * kU);
          } else {
            Ktile.load(K + K_load_off, int(K_strides[2]));
          }

          stile_t::NAXFrag_t::mma(
              Stile.frag_at(iq, ik),
              Stile.frag_at(iq, ik + 1),
              Qtile.frag_at(0, 0),
              metal::false_type{},
              Ktile.frag_at(0, 0),
              Ktile.frag_at(1, 0),
              metal::true_type{});
        };
        if constexpr (WN == 2) {
          // The head-dim split kernel keeps static fragment indices.
          OMLX_NAX_UNROLL
          for (short id = 0; id < TD; id++) {
            qk_step(id);
          }
        } else {
#pragma clang loop unroll_count(4)
          for (short id = 0; id < TD; id++) {
            qk_step(id);
          }
        }

        if constexpr (WN == 2) {
          // Add the peer's partial scores (its half of the head dims).
          constexpr short kEPF = stile_t::NAXFrag_t::kElemsPerFrag;
          threadgroup AccumType* slot =
              xchg + (row_group * WN + d_part) * (2 * kEPF * 32);
          const threadgroup AccumType* peer =
              xchg + (row_group * WN + 1 - d_part) * (2 * kEPF * 32);
          thread auto& s0 = Stile.frag_at(iq, ik);
          thread auto& s1 = Stile.frag_at(iq, ik + 1);
          const short base = short(simd_lane_id) * (2 * kEPF);
          OMLX_NAX_UNROLL
          for (short i = 0; i < kEPF; i++) {
            slot[base + i] = s0[i];
            slot[base + kEPF + i] = s1[i];
          }
          threadgroup_barrier(mem_flags::mem_threadgroup);
          OMLX_NAX_UNROLL
          for (short i = 0; i < kEPF; i++) {
            s0[i] += peer[base + i];
            s1[i] += peer[base + kEPF + i];
          }
          threadgroup_barrier(mem_flags::mem_threadgroup);
        }
      }
    }

    // Scale S
    OMLX_NAX_UNROLL
    for (short ii = 0; ii < stile_t::kElemsPerTile; ii++) {
      Stile.elems()[ii] *= float(scale2);
    }

    // Mask out length sequence
    if (!align_K && is_last_k) {
      constexpr auto neg_inf = Limits<AccumType>::finite_min;

      OMLX_NAX_UNROLL
      for (short iq = 0; iq < TQ; iq++) {
        OMLX_NAX_UNROLL
        for (short ik = 0; ik < TK; ik++) {
          const short col_pos = ik * kU + sn;

          thread auto& fg = Stile.frag_at(iq, ik);

          OMLX_NAX_UNROLL
          for (short ii = 0; ii < stile_t::kFragThrRows; ii++) {
            OMLX_NAX_UNROLL
            for (short jj = 0; jj < stile_t::kFragThrCols; jj++) {
              const auto loc = ii * stile_t::kFragThrCols + jj;
              fg[loc] = ((col_pos + jj) < params->kL_rem) ? fg[loc] : neg_inf;
            }
          }
        }
      }
    }

    // Mask out if causal
    if (do_causal && kb >= kb_min_causal) {
      constexpr auto neg_inf = Limits<AccumType>::finite_min;

      const int base_row = tid.x * BQ + params->qL_off + tm;
      const int base_col = kb * BK;

      OMLX_NAX_UNROLL
      for (short iq = 0; iq < TQ; iq++) {
        OMLX_NAX_UNROLL
        for (short ik = 0; ik < TK; ik++) {
          thread auto& fg = Stile.frag_at(iq, ik);

          OMLX_NAX_UNROLL
          for (short ii = 0; ii < stile_t::kFragThrRows; ii++) {
            OMLX_NAX_UNROLL
            for (short jj = 0; jj < stile_t::kFragThrCols; jj++) {
              const auto r =
                  base_row + iq * kU + ii * stile_t::kFragRowsJump + sm;
              const auto c = base_col + ik * kU + jj + sn;
              const auto loc = ii * stile_t::kFragThrCols + jj;
              fg[loc] = (r < c) ? neg_inf : fg[loc];
            }
          }
        }
      }
    }

    // Relative bias band: a query at key position p adds rel[p - c] to its
    // score of key c for 0 <= p - c < band. ``mask`` holds rel as
    // [B, qL, H, band], read in place of a [qL, kL] additive mask. The
    // first left_pad keys of a batch row are padding (one int per row
    // follows the parameter struct).
    if (has_band) {
      constexpr auto neg_inf = Limits<AccumType>::finite_min;

      const int base_row = tid.x * BQ + tm;
      const int base_col = kb * BK;
      const int left_pad =
          reinterpret_cast<const device int*>(params + 1)[tid.z];

      if (params->window > 0 ||
          base_col + BK + params->band > base_row + params->qL_off + 1 ||
          base_col < left_pad) {
        OMLX_NAX_UNROLL
        for (short iq = 0; iq < TQ; iq++) {
          OMLX_NAX_UNROLL
          for (short ik = 0; ik < TK; ik++) {
            thread auto& fg = Stile.frag_at(iq, ik);

            OMLX_NAX_UNROLL
            for (short ii = 0; ii < stile_t::kFragThrRows; ii++) {
              OMLX_NAX_UNROLL
              for (short jj = 0; jj < stile_t::kFragThrCols; jj++) {
                const int r =
                    base_row + iq * kU + ii * stile_t::kFragRowsJump + sm;
                const int c = base_col + ik * kU + jj + sn;
                const int d = r + params->qL_off - c;
                const int64_t at =
                    ((int64_t(tid.z) * params->qL + min(r, params->qL - 1)) *
                            params->H +
                        tid.y) *
                        params->band +
                    clamp(d, 0, params->band - 1);
                const auto loc = ii * stile_t::kFragThrCols + jj;
                const AccumType bias = M_LOG2E_F * AccumType(mask[at]);
                fg[loc] += (d >= 0 && d < params->band) ? bias : AccumType(0);
                fg[loc] = (c < left_pad || (params->window > 0 && d >= params->window))
                    ? neg_inf : fg[loc];
              }
            }
          }
        }
      }
    }

    // Other masking as needed
    if (has_mask) {
      constexpr auto neg_inf = Limits<AccumType>::finite_min;

      const int base_row = tid.x * BQ + tm;
      const int base_col = kb * BK;

      constexpr bool is_bool = is_same_v<MaskType, bool>;
      using melem_t = typename metal::conditional_t<is_bool, bool, AccumType>;
      using mtile_t = NAXTile<melem_t, TQ, TK>;
      using mfrag_t = typename mtile_t::frag_type;

      if (base_row + BQ <= params->qL && base_col + BK <= params->kL) {
        for (short iq = 0; iq < TQ; iq++) {
          OMLX_NAX_UNROLL
          for (short ik = 0; ik < TK; ik++) {
            const int row_pos = base_row + iq * kU;
            const int col_pos = base_col + ik * kU;

            mfrag_t mfrag;
            mtile_t::NAXFrag_t::load(
                mfrag,
                mask,
                int64_t(m_str[2]),
                int64_t(m_str[3]),
                row_pos,
                col_pos);

            thread auto& fg = Stile.frag_at(iq, ik);

            OMLX_NAX_UNROLL
            for (short jj = 0; jj < mtile_t::kElemsPerFrag; jj++) {
              if constexpr (is_bool) {
                fg[jj] = mfrag[jj] ? fg[jj] : neg_inf;
              } else {
                fg[jj] += M_LOG2E_F * AccumType(mfrag[jj]);
              }
            }
          }
        }
      } else {
        OMLX_NAX_UNROLL
        for (short iq = 0; iq < TQ; iq++) {
          OMLX_NAX_UNROLL
          for (short ik = 0; ik < TK; ik++) {
            const int row_pos = base_row + iq * kU;
            const int col_pos = base_col + ik * kU;

            mfrag_t mfrag;
            mtile_t::NAXFrag_t::load_safe(
                mfrag,
                mask,
                int64_t(m_str[2]),
                int64_t(m_str[3]),
                params->qL,
                params->kL,
                row_pos,
                col_pos);

            thread auto& fg = Stile.frag_at(iq, ik);

            OMLX_NAX_UNROLL
            for (short jj = 0; jj < mtile_t::kElemsPerFrag; jj++) {
              if constexpr (is_bool) {
                fg[jj] = mfrag[jj] ? fg[jj] : neg_inf;
              } else {
                fg[jj] += M_LOG2E_F * AccumType(mfrag[jj]);
              }
            }
          }
        }
      }
    }

    // Do softmax

    // Temp variables
    metal::vec<AccumType, kRowsPT> new_max;
    metal::vec<AccumType, kRowsPT> factor;
    OMLX_NAX_UNROLL
    for (short i = 0; i < kRowsPT; ++i) {
      new_max[i] = max_score[i];
    }

    // Row max: all of a row's fragments first, then across lanes (the
    // grouping is free, max is exact).
    OMLX_NAX_UNROLL
    for (short iq = 0; iq < TQ; ++iq) {
      OMLX_NAX_UNROLL
      for (short ii = 0; ii < stile_t::kFragThrRows; ++ii) {
        const short loc0 = ii * stile_t::kFragThrCols;
        AccumType m = Stile.frag_at(iq, 0)[loc0];
        OMLX_NAX_UNROLL
        for (short ik = 0; ik < TK; ++ik) {
          OMLX_NAX_UNROLL
          for (short jj = 0; jj < stile_t::kFragThrCols; ++jj) {
            m = metal::max(m, Stile.frag_at(iq, ik)[loc0 + jj]);
          }
        }
        m = metal::max(m, simd_shuffle_xor(m, ushort(1)));
        m = metal::max(m, simd_shuffle_xor(m, ushort(8)));
        const short r = iq * stile_t::kFragThrRows + ii;
        new_max[r] = metal::max(new_max[r], m);
      }
    }

    // exp(Si - rowmax(Si))
    Stile.template row_bin_op<ExpSubOp>(new_max);

    // Factor exp(rowmax(Si) - rowmax(Si-1))
    OMLX_NAX_UNROLL
    for (short i = 0; i < kRowsPT; ++i) {
      factor[i] = fast::exp2(max_score[i] - new_max[i]);
      max_score[i] = new_max[i];
    }

    // Row Sum
    OMLX_NAX_UNROLL
    for (short i = 0; i < kRowsPT; ++i) {
      sum_score[i] = sum_score[i] * factor[i];
    }

    Stile.template row_reduce<SumOp>(sum_score);

    // Update O
    Otile.template row_bin_op<MulOp>(factor);

    simdgroup_barrier(mem_flags::mem_none);

    // Do O = P @ V
    OMLX_NAX_UNROLL
    for (short iq = 0; iq < TQ; iq++) {
      OMLX_NAX_UNROLL
      for (short id = 0; id < TDV; id += 2) {
        if constexpr (BDV == 128 && WN == 1) {
          if (id == 4) {
            threadgroup_barrier(mem_flags::mem_none);
          }
        }

        OMLX_NAX_UNROLL
        for (short ik = 0; ik < TK; ik++) {
          NAXTile<T, 1, 2> Vtile;

          const int V_load_off = ik * kU * int(V_strides[2]) + id * kU;

          if (!align_K && is_last_k) {
            Vtile.load_rows(
                V + V_load_off, int(V_strides[2]), lim_rows_k - ik * kU);
          } else {
            Vtile.load(V + V_load_off, int(V_strides[2]));
          }

          otile_t::NAXFrag_t::mma(
              Otile.frag_at(iq, id),
              Otile.frag_at(iq, id + 1),
              Stile.frag_at(iq, ik),
              metal::false_type{},
              Vtile.frag_at(0, 0),
              Vtile.frag_at(0, 1),
              metal::false_type{});
        }
      }
    }

    // Prepare for next iteration
    K += BK * int(K_strides[2]);
    V += BK * int(V_strides[2]);
  }

  threadgroup_barrier(mem_flags::mem_none);

  if constexpr (!LAST) {
    // Hand the row state to the next pass.
    Otile.store(Sout + srow0 * kSW + d_part * (BDV / WN), kSW);
    if (sn == 0 && d_part == 0) {
      OMLX_NAX_UNROLL
      for (short i = 0; i < kRowsPT; ++i) {
        const int64_t r = srow0 + sm + i * otile_t::kFragRowsJump;
        Sout[r * kSW + BDV] = max_score[i];
        Sout[r * kSW + BDV + 1] = sum_score[i];
      }
    }
    return;
  }

  // Normalize output

  metal::vec<AccumType, kRowsPT> rcp;
  OMLX_NAX_UNROLL
  for (short i = 0; i < kRowsPT; ++i) {
    rcp[i] = 1.f / sum_score[i];
  }

  Otile.template row_bin_op<MulOp>(rcp);

  // Store results
  O += tm * int(O_strides[2]);

  if (G) {
    // (the gate: every row, up to the batch's last)
    G += tm * int64_t(gld);
    const short lim = (!align_Q && is_last_q) ? lim_rows_q : short(BQ);
    if (lim <= 0)
      return;
    Otile.store_gated(O, int(O_strides[2]), G, gld, lim);
    return;
  }

  if (!align_Q && is_last_q) {
    if (lim_rows_q <= 0)
      return;

    Otile.store_rows(O, int(O_strides[2]), lim_rows_q);
  } else {
    Otile.store(O, int(O_strides[2]));
  }
}

} // namespace omlx_nax

#endif
// ---- the engine's wrappers (ours) ----
// iknaxprep: our float32 queries as bfloat [row][head][d], the sinks (proj's per row logits) as bfloat
// [row][head], and the kernel's AttnParams (then the left padding, 0) for the sliding layers.
kernel void iknaxprep(device const float *qc [[buffer(0)]], device const float *proj [[buffer(1)]],
                      device bfloat *qh [[buffer(2)]], device bfloat *sk [[buffer(3)]],
                      device int *prm [[buffer(4)]], constant uint *p [[buffer(30)]],
                      uint gid [[thread_position_in_grid]]) {
  const uint HQ = p[1], L = p[4], sb0 = p[3];
  const uint per = HQ * 128u;
  // (four values a thread: per is a multiple of 128, so a group of four stays in one row and one head)
  // (p[19] != 0: ikqkv already wrote qh and sk, as XO_INK_FUSE bit 262144 asks; only the parameters are made here)
  if (p[19] == 0u && gid * 4u < L * per) {
    const uint e = gid * 4u;
    const uint row = e / per, rem = e % per;
    const float4 v = *(device const float4 *)(qc + ulong(sb0 + row) * per + rem);
    qh[e] = bfloat(v.x); qh[e + 1u] = bfloat(v.y); qh[e + 2u] = bfloat(v.z); qh[e + 3u] = bfloat(v.w);
    if ((rem & 127u) == 0u) {
      sk[row * HQ + rem / 128u] = bfloat(proj[ulong(sb0 + row) * p[11] + p[12] + rem / 128u]);
    }
  }
  if (gid == 0u) {
    // (the host's key span: p[17] keys counted from the 32 aligned start of the first slot, p[18] of them left padding)
    const int win = p[6] != 0u ? int(p[7]) : 0;
    const int kL = int(p[17]);
#ifdef IKNW2
    const int bq = 32, bk = 32;
#else
    const int bq = 64, bk = 32;
#endif
    prm[0] = 1; prm[1] = int(HQ); prm[2] = 128; prm[3] = int(L); prm[4] = kL; prm[5] = int(p[2]);
    ((device float *)prm)[6] = rsqrt(128.0f);
    prm[7] = (int(L) + bq - 1) / bq; prm[8] = (kL + bk - 1) / bk;
    prm[9] = int(L) / bq; prm[10] = kL / bk;
    prm[11] = int(L) - prm[9] * bq; prm[12] = kL - prm[10] * bk; prm[13] = kL - int(L);
    prm[14] = 0; prm[15] = prm[8]; prm[16] = int(p[10]); prm[17] = win; prm[18] = int(p[18]);
  }
}


// Multi-conversation batched 1-token-per-slot causal convolution with in-place per-slot state update (XO_INK_SLOTS > 1).
// Grid: nb * C threads. p: C, lag, has_res, xoff, doff, grp, ooff, xstride, dstride, rstride, ostride, total
kernel void ikconvb(device const float *x [[buffer(0)]], device float *st [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device const float *dyn [[buffer(3)]],
                    device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                    device const uint *bslot [[buffer(6)]], constant uint *p [[buffer(30)]],
                    uint g [[thread_position_in_grid]]) {
  if (g >= p[11]) return;
  uint C = p[0], bi = g / C, c = g % C;
  bool lag = p[1] != 0u;
  uint sl = bslot[bi];
  device float *ss = st + ulong(sl) * 4u * C;
  float cur = x[ulong(bi) * p[7] + p[3] + c];
  float h2 = ss[2u * C + c];
  float h1 = ss[C + c];
  float h0 = ss[c];
  float k0, k1, k2, k3;
  if (lag) {
    uint d = p[4] + bi * p[8] + (c / p[5]) * 4u;
    k0 = ikbf(w[c]) + dyn[d];
    k1 = ikbf(w[C + c]) + dyn[d + 1u];
    k2 = ikbf(w[2u * C + c]) + dyn[d + 2u];
    k3 = ikbf(w[3u * C + c]) + dyn[d + 3u];
  } else {
    k0 = ikbf(w[c * 4u + 3u]);
    k1 = ikbf(w[c * 4u + 2u]);
    k2 = ikbf(w[c * 4u + 1u]);
    k3 = ikbf(w[c * 4u]);
  }
  float s = cur + k0 * cur + k1 * h2 + k2 * h1 + k3 * h0;
  s = s * (lag ? (1.0f / 3.0f) : rsqrt(5.0f));
  out[ulong(bi) * p[10] + p[6] + c] = p[2] != 0u ? s + res[ulong(bi) * p[9] + c] : s;
  ss[3u * C + c] = h0;
  ss[c] = h1;
  ss[C + c] = h2;
  ss[2u * C + c] = cur;
}

// Multi-conversation batched QKV clip/norm + slot-indexed KV cache write (XO_INK_SLOTS > 1).
// Grid: 32 x (nb * (2 * NH + 2 * KH)), TG: 32.
// p: D, DR, NH, KH, roff, kv_cap, ring, eps, qk_thr, r_thr, use_tau, pstride, kvw
kernel void ikqkvb(device const float *proj [[buffer(0)]], device const float *kcv [[buffer(1)]],
                   device const float *vcv [[buffer(2)]], device const ushort *qs [[buffer(3)]],
                   device const ushort *rs [[buffer(4)]], device float *qc [[buffer(5)]],
                   device float *rc [[buffer(6)]], device IKKV *kc [[buffer(7)]], device IKKV *vc [[buffer(8)]],
                   device const uint *bslot [[buffer(9)]], device const uint *bpos [[buffer(10)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint D = p[0], DR = p[1], NH = p[2], KH = p[3], G = 2u * NH + 2u * KH;
  uint bi = t.y / G, y = t.y % G;
  uint sl = bslot[bi], pos = bpos[bi], kvw = p[12];
  float tau = p[10] != 0u ? 1.0f + 0.1f * log(max(float(pos + 1u) / 8192.0f, 1.0f)) : 1.0f;
  const device float *pr = proj + ulong(bi) * p[11];
  ulong ko = (ulong(sl) * p[5] + ulong(pos % p[6])) * kvw;
  if (y < NH) {
    uint at = y * D;
    float ss = 0.0f;
    for (uint i = t.x; i < D; i += 32u) { float v = pr[at + i] * ikbf(qs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < D; i += 32u) qc[ulong(bi) * NH * D + at + i] = pr[at + i] * ikbf(qs[at + i]) * k;
  } else if (y < 2u * NH) {
    uint at = (y - NH) * DR;
    float ss = 0.0f;
    for (uint i = t.x; i < DR; i += 32u) { float v = pr[p[4] + at + i] * ikbf(rs[at + i]); ss += v * v; }
    float k = min(as_type<float>(p[9]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f) * tau;
    for (uint i = t.x; i < DR; i += 32u) rc[ulong(bi) * NH * DR + at + i] = pr[p[4] + at + i] * ikbf(rs[at + i]) * k;
  } else if (y < 2u * NH + KH) {
    uint at = (y - 2u * NH) * D;
    const device float *kr = kcv + ulong(bi) * kvw;
    float ss = 0.0f;
    for (uint i = t.x; i < D; i += 32u) ss += kr[at + i] * kr[at + i];
    float k = min(as_type<float>(p[8]) / (sqrt(simd_sum(ss)) + 1e-6f), 1.0f);
    for (uint i = t.x; i < D; i += 32u) kc[ko + at + i] = IKKV(kr[at + i] * k);
  } else {
    uint at = (y - 2u * NH - KH) * D;
    const device float *vr = vcv + ulong(bi) * kvw;
    float ss = 0.0f;
    for (uint i = t.x; i < D; i += 32u) ss += vr[at + i] * vr[at + i];
    float r = rsqrt(simd_sum(ss) / float(D) + as_type<float>(p[7]));
    for (uint i = t.x; i < D; i += 32u) vc[ko + at + i] = IKKV(vr[at + i] * r);
  }
}

// Multi-conversation batched 2-pass decode attention (XO_INK_SLOTS > 1, paired with ikatpr2).
// Grid: (32 * per * B) x (kv_heads * nb), TG: 32 * per.
// p: kv_cap, kvw, ring, slide, window, E, B, per, sd_bits, sink_off, heads, d_rel, pstride, kv_heads, qstride, rstride
kernel void ikatpb1(device const float *qc [[buffer(0)]], device const IKKV *kc [[buffer(1)]],
                    device const IKKV *vc [[buffer(2)]], device const ushort *rel [[buffer(3)]],
                    device const float *sink [[buffer(4)]], device float *part [[buffer(5)]],
                    device const float *rr [[buffer(6)]], device const uint *bslot [[buffer(7)]],
                    device const uint *bpos [[buffer(8)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  uint sg = lid / 32u, lane = lid % 32u, row = tg.y / p[13], g = tg.y % p[13], h = g * p[7] + sg;
  uint blk = tg.x, B = p[6], E = p[5];
  uint sl = bslot[row], pos = bpos[row];
  uint J0 = (p[3] != 0u && pos + 1u > p[4]) ? pos + 1u - p[4] : 0u;
  uint KT = pos - J0 + 1u;
  float sd = as_type<float>(p[8]);
  float q[4], o[4] = {0, 0, 0, 0};
  const device float *qp = qc + ulong(row) * p[14] + ulong(h) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) q[i] = qp[i] * sd;
  float mx = -3.0e38f, sm = 0.0f;
  if (blk == 0u) { mx = sink[ulong(row) * p[12] + p[9] + h]; sm = 1.0f; }
  const device float *rrow = rr + ulong(row) * p[15];
  float rv = lane < p[11] ? rrow[h * p[11] + lane] : 0.0f;
  const device IKKV *kcs = kc + ulong(sl) * p[0] * p[1];
  const device IKKV *vcs = vc + ulong(sl) * p[0] * p[1];
  ulong gl = g * 128u + lane * 4u;
  ulong rw = ulong(p[2]) * p[1], sb = ulong(B % p[2]) * p[1];
  ulong rb = ulong((J0 + blk) % p[2]) * p[1];
  uint c = blk;
  for (; c + 3u * B < KT; c += 4u * B) {
    float kr[4][4], vr[4][4];
    for (uint t = 0; t < 4; t++) {
      ulong ro = rb + gl;
      rb += sb; if (rb >= rw) rb -= rw;
      for (uint i = 0; i < 4; i++) { kr[t][i] = float(kcs[ro + i]); vr[t][i] = float(vcs[ro + i]); }
    }
    for (uint t = 0; t < 4; t++) {
      float s = q[0] * kr[t][0] + q[1] * kr[t][1] + q[2] * kr[t][2] + q[3] * kr[t][3];
      s = simd_sum(s);
      uint e = KT - 1u - (c + t * B);
      if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
      float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
      mx = nm; sm = sm * f + x;
      for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * vr[t][i];
    }
  }
  for (; c < KT; c += B) {
    ulong ro = rb + gl;
    rb += sb; if (rb >= rw) rb -= rw;
    float s = 0.0f;
    for (uint i = 0; i < 4; i++) s += q[i] * float(kcs[ro + i]);
    s = simd_sum(s);
    uint e = KT - 1u - c;
    if (e < E) s += simd_sum(rv * (lane < p[11] ? ikbf(rel[lane * E + e]) : 0.0f));
    float nm = max(mx, s), f = exp(mx - nm), x = exp(s - nm);
    mx = nm; sm = sm * f + x;
    for (uint i = 0; i < 4; i++) o[i] = o[i] * f + x * float(vcs[ro + i]);
  }
  ulong H = p[10];
  device float *pb = part + ulong(row) * H * B * 130u;
  device float *op = pb + (ulong(h) * B + blk) * 128u + lane * 4u;
  for (uint i = 0; i < 4; i++) op[i] = o[i];
  if (lane == 0u) {
    pb[H * B * 128u + ulong(h) * B + blk] = sm;
    pb[H * B * 128u + H * B + ulong(h) * B + blk] = mx;
  }
}

// Multi-row GPU argmax stage 1 (XO_INK_SLOTS > 1): grid 256 x (nb * chunks), TG 256. p: vocab, chunks
kernel void ikargpb(device const float *lg [[buffer(0)]], device uint *part [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                    uint tid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                    uint li [[thread_index_in_simdgroup]]) {
  threadgroup float pv[8];
  threadgroup uint pi[8];
  uint V = p[0], ch = p[1], g = gt.y, row = g / ch, c = g % ch;
  uint cl = (V + ch - 1u) / ch;
  uint lo = c * cl, hi = min(V, lo + cl);
  const device float *lr = lg + ulong(row) * V;
  float best = -INFINITY;
  uint bi = 0xFFFFFFFFu;
  for (uint j = lo + tid; j < hi; j += 256u) {
    float v = lr[j];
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

// Multi-row GPU argmax stage 2: grid 32 x nb, TG 32. p: chunks
kernel void ikargrb(device const uint *part [[buffer(0)]], device uint *out [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                    uint t [[thread_index_in_threadgroup]]) {
  uint ch = p[0], row = gt.y;
  float v = -INFINITY;
  uint j = 0xFFFFFFFFu;
  if (t < ch) {
    v = as_type<float>(part[(row * ch + t) * 2u]);
    j = part[(row * ch + t) * 2u + 1u];
  }
  float mv = simd_max(v);
  uint mi = simd_min(v == mv ? j : 0xFFFFFFFFu);
  if (t == 0u) out[row] = mi == 0xFFFFFFFFu ? 0u : mi;
}

// Low-rank adapter (XO_INK_LORA=DIR): tv[t, j] = sum_i x[xoff + t * xstride + i] * a[i * r + j].
// Grid: 32 x (nb * r), TG: 32. p: K, r, xoff, xstride
kernel void iklora_a(device const float *xs [[buffer(0)]], device const float *a [[buffer(1)]],
                     device float *tv [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint k = p[0], r = p[1], tt = t.y / r, j = t.y % r;
  const device float *x = xs + ulong(tt) * p[3] + p[2];
  float acc = 0.0f;
  for (uint i = t.x; i < k; i += 32u) acc += x[i] * a[ulong(i) * r + j];
  acc = simd_sum(acc);
  if (t.x == 0u) tv[t.y] = acc;
}

// Low-rank adapter: out[ooff + t * ostride + row] += scale * sum_j tv[t * r + j] * b[j * bcols + broff + row].
// Grid: nb * rows. p: rows, r, scale_bits, ostride, ooff, bcols, broff, total
kernel void iklora_b(device const float *tv [[buffer(0)]], device const float *b [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint g [[thread_position_in_grid]]) {
  if (g >= p[7]) return;
  uint rows = p[0], r = p[1], tt = g / rows, row = g % rows;
  uint bcols = p[5], broff = p[6];
  float s = 0.0f;
  for (uint j = 0u; j < r; j++) s += tv[ulong(tt) * r + j] * b[ulong(j) * bcols + broff + row];
  out[ulong(tt) * p[3] + p[4] + row] += as_type<float>(p[2]) * s;
}

#ifdef IKNAX
#ifndef IKNFIRST
#define IKNFIRST true
#endif
#ifndef IKNLAST
#define IKNLAST true
#endif
// (task #1050: one pass's key blocks: [p[14], p[15]) of the call's key blocks; oMLX's _BANDED_PASS_KEYS passes)
kernel void iknaxedge(device int *prm [[buffer(6)]], constant uint *p [[buffer(30)]]) {
  prm[14] = int(p[14]); prm[15] = int(p[15]);
}
kernel void iknax(device const bfloat *q [[buffer(0)]], device const bfloat *kc [[buffer(1)]],
                  device const bfloat *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                  device const bfloat *sk [[buffer(4)]], device float *out [[buffer(5)]],
                  device const int *prm [[buffer(6)]], device float *st [[buffer(7)]],
                  device const float *gate [[buffer(8)]], constant uint *p [[buffer(30)]],
                  uint3 tgp [[threadgroup_position_in_grid]],
                  uint sg [[simdgroup_index_in_threadgroup]],
                  uint lane [[thread_index_in_simdgroup]]) {
#ifdef IKNW2
  threadgroup float xchg[2 * 2 * 16 * 32];
#else
  threadgroup float xchg[1];
#endif
  const ulong kvw = p[0];
  const int HQ = int(p[1]);
  // (the pass's first key row in the ring: p[16] is that row plus the ring, so it needs no sign)
  const int64_t rowb = int64_t(p[16]) - int64_t(p[8]);
  const int64_t qs[3] = {0, 128, int64_t(HQ) * 128};
  const int64_t ks[3] = {0, 128, int64_t(kvw)};
  const int64_t ms[3] = {0, 0, 0};
  device const half *mask = bt + ulong(p[3]) * HQ * p[10];
  #ifdef IKNW2
  omlx_nax::attention_nax_bdv<bfloat, 32, 32, 128, 128, 2, 2, false, false, false, true, true, true, true, IKNFIRST, IKNLAST,
#else
  omlx_nax::attention_nax_bdv<bfloat, 64, 32, 128, 128, 4, 1, false, false, false, true, true, true, true, IKNFIRST, IKNLAST,
#endif
                              bool, float>(
      q, kc + rowb * int64_t(kvw), vc + rowb * int64_t(kvw), out + ulong(p[3]) * HQ * 128u, (const device omlx_nax::AttnParams *)prm,
      qs, ks, ks, ms, mask, sk, (device const float *)st, st, xchg, sg, lane, tgp,
      gate + ulong(p[3]) * p[11] + p[13], int(p[11]));
}

#else
kernel void iknax(device const bfloat *q [[buffer(0)]], device const bfloat *kc [[buffer(1)]],
                  device const bfloat *vc [[buffer(2)]], device const half *bt [[buffer(3)]],
                  device const bfloat *sk [[buffer(4)]], device float *out [[buffer(5)]],
                  device const int *prm [[buffer(6)]], device float *st [[buffer(7)]],
                  device const float *gate [[buffer(8)]], constant uint *p [[buffer(30)]]) {}
#endif
