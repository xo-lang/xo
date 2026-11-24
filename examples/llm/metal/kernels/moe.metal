// The Gemma 4 26B mixture of experts kernels (decision 0766, task #819):
// the router, the expert runs, the 8 bit and 4 bit linear runs, the
// grouped products and the merged layer kernels. Built after gemma's
// kernels and kv_defs (the KV cache element: XO_KV16 float or 2 byte
// cache), whose helpers (bf, ld4, sq, nib4, ...) these use.
// Kernels that differ only by a constant are one int template with a
// host_name instantiation for each name the host loads.
// xo:metal (built after gemma.metal and kv_defs)

// score[e] = W8[e] . (x * scale) * r * root, r x's RMS scale: the
// router's projection. Its weights are 8 bits (a byte a weight,
// four a word, a scale and a bias a group of 64). p: experts, k,
// eps, root
kernel void router8(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                    device const ushort *b [[buffer(2)]], device const float *xs [[buffer(3)]],
                    device const ushort *sc [[buffer(4)]], device float *out [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint k = p[1], e = t.y % p[0], words = k / 4, grp = k / 64;
  const device float *x = xs + (t.y / p[0]) * k;
  float r = rsqrt(simd_sum(sq(x, k, t.x)) / float(k) + as_type<float>(p[2]));
  float acc = 0;
  for (uint i = t.x; i < words; i += 32) {
    uint v = w[e * words + i];
    float4 q = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
    float4 y = ld4(x + 4 * i) * bf4(sc + 4 * i);
    uint g = e * grp + i / 16;
    acc += bf(s[g]) * dot(q, y) + bf(b[g]) * sum4(y);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc * r * as_type<float>(p[3]);
}
// the p[1] best of p[0] scores: their experts in idx and, in wt,
// the softmax over those scores times each expert's own scale. A
// thread an expert counts the scores above its own (its rank) and
// the best p[1] write themselves down (rank); then one SIMD group
// makes the softmax over those (soft8). (As one thread's loop over
// device memory this was 0.2 ms a layer, half the token.)
kernel void rank(device const float *score [[buffer(0)]], device uint *idx [[buffer(1)]],
                 device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint g [[thread_position_in_grid]]) {
  uint e = g % p[0], tt = g / p[0];
  const device float *sc = score + tt * p[0];
  float mine = sc[e];
  uint above = 0;
  for (uint o = 0; o < p[0]; o++) { float v = sc[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; }
  if (above < p[1]) { idx[tt * p[1] + above] = e; wt[tt * p[1] + above] = mine; }
}
// The kernels this model adds to gemma.xo's.
kernel void soft8(device const ushort *pes [[buffer(0)]], device const uint *idx [[buffer(1)]],
                  device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  bool in = t.x < p[1];
  uint at = t.y * p[1] + t.x;
  float v = in ? wt[at] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  if (in) wt[at] = ex / sum * bf(pes[idx[at]]);
}
// the picked experts' gate and up rows against y: out[j][r] =
// gelu(gate_e[r] . y) * (up_e[r] . y), e = idx[j]. Only those
// experts' rows are read. p: rows an expert, k
kernel void xmlp(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                 device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device const uint *idx [[buffer(7)]], device float *out [[buffer(8)]],
                 device const ushort *nw [[buffer(9)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], words = k / 8, grp = k / 64;
  uint row = idx[t.y / rows] * rows + t.y % rows;
  const device float *y = ys + (t.y / (rows * p[3])) * k;
  float r = rsqrt(simd_sum(sq(y, k, t.x)) / float(k) + as_type<float>(p[2]));
  float a = simd_sum(qndot(wg + row * words, sg + row * grp, bg + row * grp, y, nw, words, t.x)) * r;
  float c = simd_sum(qndot(wu + row * words, su + row * grp, bu + row * grp, y, nw, words, t.x)) * r;
  if (t.x == 0) out[t.y] = gelu(a) * c;
}
// the layer's end in one run: h1 = norm1(the dense MLP's down, its
// 4 parts added), h2 = norm2(the experts' sum), then x = (x1 +
// norm3(h1 + h2)) * scalar. A SIMD group makes the three norms'
// sums together and writes 32 values, a lane each. p: H, eps
kernel void xfinal(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                   device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                   device const ushort *w3 [[buffer(4)]], device const float *x1 [[buffer(5)]],
                   device const ushort *scalar [[buffer(6)]], device float *out [[buffer(7)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x, per = H / 32, tt = t.y / per, g = (t.y % per) * 32 + lane;
  parts += tt * H * 4; raw2 += tt * H; x1 += tt * H; out += tt * H;
  float eps = as_type<float>(p[1]);
  float s1 = 0, s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 a = raw4p(parts, i); s1 += dot(a, a); float4 c = ld4(raw2 + i); s2 += dot(c, c); }
  float r1 = rsqrt(simd_sum(s1) / float(H) + eps), r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  float s3 = 0;
  for (uint i = lane * 4; i < H; i += 128) {
    float4 v = raw4p(parts, i) * r1 * bf4(w1 + i) + ld4(raw2 + i) * r2 * bf4(w2 + i);
    s3 += dot(v, v);
  }
  float r3 = rsqrt(simd_sum(s3) / float(H) + eps);
  float v = rawp(parts + 4 * g) * r1 * bf(w1[g]) + raw2[g] * r2 * bf(w2[g]);
  out[g] = (x1[g] + v * r3 * bf(w3[g])) * bf(scalar[0]);
}
// out[g] = sum over the picked experts of wt[j] * (down_e[g] . ff[j])
// p: rows (the hidden width), k (an expert's width), experts picked
kernel void xdown(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                  device const float *ff [[buffer(3)]], device const uint *idx [[buffer(4)]],
                  device const float *wt [[buffer(5)]], device float *out [[buffer(6)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], words = k / 8, grp = k / 64, tt = t.y / rows, g = t.y % rows;
  float acc = 0;
  for (uint j = 0; j < p[2]; j++) {
    uint at = tt * p[2] + j, row = idx[at] * rows + g;
    acc += wt[at] * qdot(w + row * words, s + row * grp, b + row * grp, ff + at * k, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}
// The kernels this model adds to gemma.xo's.
kernel void add2(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                 device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint g [[thread_position_in_grid]]) {
  out[g] = a[g] + b[g];
}
// This model's keys and values lie a key head a block (key head
// kh's row for position s at (kh * MP + s) * hd), where gemma.xo's
// lie a position a row: a batch's attention is then a product a key
// head on the cache itself (step 66). The four kernels that touch
// the cache, as gemma.xo's but for that; MP is the last p.
kernel void xqkvnorm(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                    device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                    device KVT *keys [[buffer(4)]], device KVT *values [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, qw = p[1] * hd, kw = p[7] * hd, per = qw + (p[3] ? 2 * kw : 0);
  uint inper = p[3] == 2 ? qw + kw : per;
  uint tt = t.y / per, e = t.y % per, j = e % hd, i = j % hf;
  uint src = (p[3] == 2 && e >= qw + kw) ? e - kw : e;
  const device float *v = in + tt * inper + (src - j);
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  if (t.x != 0) return;
  uint pos = p[4] + tt;
  if (e >= qw + kw) { kvs(values + (((e - qw - kw) / hd) * p[8] + pos) * hd + j, v[j] * r); return; }
  bool isq = e < qw;
  float a = v[i] * r, b = v[i + hf] * r;
  if (isq) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
  float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
  float c = cos(ang), sn = sin(ang);
  float val = j < hf ? a * c - b * sn : a * sn + b * c;
  if (isq) q[tt * qw + e] = val; else kvs(keys + (((e - qw) / hd) * p[8] + pos) * hd + j, val);
}
kernel void xvapply(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device const float *rs [[buffer(2)]], device float *out [[buffer(3)]],
                   device KVT *kout [[buffer(5)]],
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
  if (flags & 4) kvs(kout + ((e / hd) * p[7] + pos) * hd + j, val); else out[g] = val;
}
kernel void xscores(device const float *q [[buffer(0)]], device const KVT *k [[buffer(1)]],
                   device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint sr = t.y % p[0], hq = t.y / p[0], pos = p[3] + hq / p[1];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * p[2];
  const device KVT *kr = k + (((hq % p[1]) / (p[1] / p[5])) * p[6] + s) * p[2];
  float d = 0;
  for (uint i = t.x; i < p[2]; i += 32) d += qh[i] * kvl(kr + i);
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
kernel void xattend(device const float *sc [[buffer(0)]], device const KVT *v [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], hq = t.y / hd, d = t.y % hd, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  const device KVT *vh = v + (((hq % p[1]) / (p[1] / p[5])) * p[6] + lo) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0, acc = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    acc += e * kvl(vh + i * hd);
  }
  sum = simd_sum(sum);
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc / sum;
}
// xattend8 (XO_MOE_AT=8, the default; task #889): xattend with a SIMD
// group 8 of a head's values (xattend: one), so a key's exponential is
// made for 8 values at once (xattend made it for each: 1.0 ms of a
// token at 384 positions held). Each value's terms are added in
// xattend's order: the same output. p as xattend.
kernel void xattend8(device const float *sc [[buffer(0)]], device const KVT *v [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  const device KVT *vh = v + (((hq % p[1]) / (p[1] / p[5])) * p[6] + lo) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    a0 += e * kvl4(vh + i * hd);
    a1 += e * kvl4(vh + i * hd + 4);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) { *(device packed_float4 *)(out + hq * hd + d) = a0 / sum; *(device packed_float4 *)(out + hq * hd + d + 4) = a1 / sum; }
}
// xqkvnormm, xscoresm and xattend8m (task #902): xqkvnorm, xscores and
// xattend8 for a batch whose rows are different conversations' next
// positions: row t's slot's start (the positions of the slots before
// it), position and slot's positions follow the kernel's own p (a
// slot's key head kh lies at (start * kvh + kh * MP + position) * hd of
// the whole cache, MP the slot's own positions). The same arithmetic a
// row.
kernel void xqkvnormm(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                     device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                     device KVT *keys [[buffer(4)]], device KVT *values [[buffer(5)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, qw = p[1] * hd, kw = p[7] * hd, per = qw + (p[3] ? 2 * kw : 0);
  uint inper = p[3] == 2 ? qw + kw : per;
  uint tt = t.y / per, e = t.y % per, j = e % hd, i = j % hf;
  uint src = (p[3] == 2 && e >= qw + kw) ? e - kw : e;
  const device float *v = in + tt * inper + (src - j);
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  if (t.x != 0) return;
  uint slot = p[9 + 3 * tt], pos = p[10 + 3 * tt], mp = p[11 + 3 * tt];
  if (e >= qw + kw) { kvs(values + (slot * p[7] + ((e - qw - kw) / hd) * mp + pos) * hd + j, v[j] * r); return; }
  bool isq = e < qw;
  float a = v[i] * r, b = v[i + hf] * r;
  if (isq) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
  float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
  float c = cos(ang), sn = sin(ang);
  float val = j < hf ? a * c - b * sn : a * sn + b * c;
  if (isq) q[tt * qw + e] = val; else kvs(keys + (slot * p[7] + ((e - qw) / hd) * mp + pos) * hd + j, val);
}
kernel void xscoresm(device const float *q [[buffer(0)]], device const KVT *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint sr = t.y % p[0], hq = t.y / p[0], tq = hq / p[1];
  uint slot = p[7 + 3 * tq], pos = p[8 + 3 * tq], mp = p[9 + 3 * tq];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * p[2];
  const device KVT *kr = k + (slot * p[5] + ((hq % p[1]) / (p[1] / p[5])) * mp + s) * p[2];
  float d = 0;
  for (uint i = t.x; i < p[2]; i += 32) d += qh[i] * kvl(kr + i);
  d = simd_sum(d);
  if (t.x == 0) sc[t.y] = d;
}
kernel void xattend8m(device const float *sc [[buffer(0)]], device const KVT *v [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], q8 = hd / 8, hq = t.y / q8, d = (t.y % q8) * 8, tq = hq / p[1];
  uint slot = p[7 + 3 * tq], pos = p[8 + 3 * tq], mp = p[9 + 3 * tq];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0;
  const device float *row = sc + hq * p[0];
  const device KVT *vh = v + (slot * p[5] + ((hq % p[1]) / (p[1] / p[5])) * mp + lo) * hd + d;
  float m = -INFINITY;
  for (uint i = t.x; lo + i <= pos; i += 32) m = max(m, row[i]);
  m = simd_max(m);
  float sum = 0;
  float4 a0 = 0, a1 = 0;
  for (uint i = t.x; lo + i <= pos; i += 32) {
    float e = exp(row[i] - m);
    sum += e;
    a0 += e * kvl4(vh + i * hd);
    a1 += e * kvl4(vh + i * hd + 4);
  }
  sum = simd_sum(sum);
  a0 = float4(simd_sum(a0.x), simd_sum(a0.y), simd_sum(a0.z), simd_sum(a0.w));
  a1 = float4(simd_sum(a1.x), simd_sum(a1.y), simd_sum(a1.z), simd_sum(a1.w));
  if (t.x == 0) { *(device packed_float4 *)(out + hq * hd + d) = a0 / sum; *(device packed_float4 *)(out + hq * hd + d + 4) = a1 / sum; }
}
// xscores4m, xssoftm and xattend3m (task #904): the long path's kernels
// (from the position the attention changes kernels at) for rows of
// different conversations, as xscoresm: xscores4, xssoft and xattend3
// with a row's slot and position after their own p. A row with fewer
// keys than the batch's longest leaves its last chunks 0.
kernel void xscores4m(device const float *q [[buffer(0)]], device const KVT *k [[buffer(1)]],
                     device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint G = (p[0] + 31) / 32, hq = t.y / G, sr = (t.y % G) * 32 + t.x, hd = p[2], tq = hq / p[1];
  uint slot = p[7 + 3 * tq], pos = p[8 + 3 * tq], mp = p[9 + 3 * tq];
  if (sr >= p[0]) return;
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * hd;
  const device KVT *kr = k + (slot * p[5] + ((hq % p[1]) / (p[1] / p[5])) * mp + s) * hd;
  float4 acc = 0;
  for (uint j = 0; j < hd; j += 4) acc += ld4(qh + j) * kvl4(kr + j);
  sc[hq * p[0] + sr] = (acc.x + acc.y) + (acc.z + acc.w);
}
kernel void xssoftm(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                    uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                    uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float part[8];
  uint row_i = tg.y, pos = p[8 + 3 * (row_i / p[1])];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  device float *row = sc + row_i * p[0];
  float m = -INFINITY;
  for (uint c = lid; c < cnt; c += 256) m = max(m, row[c]);
  m = simd_max(m);
  if (lid % 32 == 0) part[sg] = m;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  m = part[0];
  for (uint i = 1; i < 8; i++) m = max(m, part[i]);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float sum = 0;
  for (uint c = lid; c < cnt; c += 256) { float e = exp(row[c] - m); row[c] = e; sum += e; }
  sum = simd_sum(sum);
  if (lid % 32 == 0) part[sg] = sum;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  sum = part[0];
  for (uint i = 1; i < 8; i++) sum += part[i];
  for (uint c = lid; c < cnt; c += 256) row[c] = row[c] / sum;
}
kernel void xattend3m(device const float *sc [[buffer(0)]], device const KVT *v [[buffer(1)]],
                     device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], C = p[7], per = p[8], hq = p[9] + t.y / C, ch = t.y % C, tq = hq / p[1];
  uint slot = p[10 + 3 * tq], pos = p[11 + 3 * tq], mp = p[12 + 3 * tq];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  const device float *row = sc + hq * p[0];
  uint nd = hd / 32;
  const device KVT *vh = v + (slot * p[5] + ((hq % p[1]) / (p[1] / p[5])) * mp + lo) * hd + t.x * nd;
  float4 acc[4] = {float4(0), float4(0), float4(0), float4(0)};
  uint r1 = min(ch * per + per, cnt);
  for (uint r = ch * per; r < r1; r++) {
    float w = row[r];
    const device KVT *vr = vh + r * hd;
    for (uint j = 0; j < nd / 4; j++) acc[j] += w * kvl4(vr + 4 * j);
  }
  device float *o = part + t.y * hd + t.x * nd;
  for (uint j = 0; j < nd / 4; j++) { o[4 * j] = acc[j].x; o[4 * j + 1] = acc[j].y; o[4 * j + 2] = acc[j].z; o[4 * j + 3] = acc[j].w; }
}
// gemma.xo's attend3 on this cache: the values read a key's row at
// a time, a SIMD group p[8] keys of a head and each lane hd / 32
// of the head's values, after ssoft made the scores probabilities;
// asum adds the chunks. p as xscores, then chunks a head, keys a chunk
kernel void xattend3(device const float *sc [[buffer(0)]], device const KVT *v [[buffer(1)]],
                    device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], C = p[7], per = p[8], hq = p[9] + t.y / C, ch = t.y % C, pos = p[3] + hq / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  const device float *row = sc + hq * p[0];
  uint nd = hd / 32;
  const device KVT *vh = v + (((hq % p[1]) / (p[1] / p[5])) * p[6] + lo) * hd + t.x * nd;
  float4 acc[4] = {float4(0), float4(0), float4(0), float4(0)};
  uint r1 = min(ch * per + per, cnt);
  for (uint r = ch * per; r < r1; r++) {
    float w = row[r];
    const device KVT *vr = vh + r * hd;
    for (uint j = 0; j < nd / 4; j++) acc[j] += w * kvl4(vr + 4 * j);
  }
  device float *o = part + t.y * hd + t.x * nd;
  for (uint j = 0; j < nd / 4; j++) { o[4 * j] = acc[j].x; o[4 * j + 1] = acc[j].y; o[4 * j + 2] = acc[j].z; o[4 * j + 3] = acc[j].w; }
}
// rank and soft8 in one run (a run a layer fewer): an expert among
// the top_k makes the softmax over them itself, the others in
// expert order. p: experts, top_k
kernel void ranksoft(device const float *score [[buffer(0)]], device uint *idx [[buffer(1)]],
                     device float *wt [[buffer(2)]], device const ushort *pes [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint E = p[0], K = p[1], e = g % E, tt = g / E;
  const device float *sc = score + tt * E;
  float mine = sc[e];
  uint above = 0;
  float m = -INFINITY;
  for (uint o = 0; o < E; o++) { float v = sc[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; m = max(m, v); }
  if (above >= K) return;
  float sum = 0;
  for (uint o = 0; o < E; o++) {
    float v = sc[o];
    uint ab = 0;
    for (uint q = 0; q < E; q++) { float u = sc[q]; ab += (u > v || (u == v && q < o)) ? 1 : 0; }
    if (ab < K) sum += exp(v - m);
  }
  idx[tt * K + above] = e;
  wt[tt * K + above] = exp(mine - m) / sum * bf(pes[e]);
}
// gemma.xo's ssoft with a threadgroup of 8 SIMD groups a row (a
// lane's loop is an eighth as long: 250 keys a lane at 8,000 held
// was 1 ms of a token) and each exp made once. p as xscores.
kernel void xssoft(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                   uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float part[8];
  uint row_i = tg.y, pos = p[3] + row_i / p[1];
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  device float *row = sc + row_i * p[0];
  float m = -INFINITY;
  for (uint c = lid; c < cnt; c += 256) m = max(m, row[c]);
  m = simd_max(m);
  if (lid % 32 == 0) part[sg] = m;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  m = part[0];
  for (uint i = 1; i < 8; i++) m = max(m, part[i]);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float sum = 0;
  for (uint c = lid; c < cnt; c += 256) { float e = exp(row[c] - m); row[c] = e; sum += e; }
  sum = simd_sum(sum);
  if (lid % 32 == 0) part[sg] = sum;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  sum = part[0];
  for (uint i = 1; i < 8; i++) sum += part[i];
  for (uint c = lid; c < cnt; c += 256) row[c] = row[c] / sum;
}
// xscores4 with a key's dot over L lanes (p[7]: 1, 2 or 4), 32 / L
// keys a SIMD group
kernel void xscoresl(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint L = p[7], per = 32 / L, G = (p[0] + per - 1) / per, hq = t.y / G;
  uint sr = (t.y % G) * per + t.x / L, lane = t.x % L, pos = p[3] + hq / p[1], hd = p[2];
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  bool live = sr < p[0] && s <= pos;
  const device float *qh = q + hq * hd;
  const device float *kr = k + (((hq % p[1]) / (p[1] / p[5])) * p[6] + (live ? s : 0)) * hd;
  float4 acc = 0;
  for (uint j = lane * 4; j < hd; j += 4 * L) acc += ld4(qh + j) * ld4(kr + j);
  float d = (acc.x + acc.y) + (acc.z + acc.w);
  if (L >= 2) d += simd_shuffle_down(d, 1);
  if (L >= 4) d += simd_shuffle_down(d, 2);
  if (live && lane == 0) sc[hq * p[0] + sr] = d;
}
// rank with an expert's 128 comparisons over 32 lanes (a thread
// looping alone takes about 35 ns a turn: 128 turns were 4 us a
// layer). The same picks.
kernel void rank32(device const float *score [[buffer(0)]], device uint *idx [[buffer(1)]],
                   device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint e = t.y % p[0], tt = t.y / p[0];
  const device float *sc = score + tt * p[0];
  float mine = sc[e];
  uint above = 0;
  for (uint o = t.x; o < p[0]; o += 32) { float v = sc[o]; above += (v > mine || (v == mine && o < e)) ? 1 : 0; }
  above = simd_sum(above);
  if (t.x == 0 && above < p[1]) { idx[tt * p[1] + above] = e; wt[tt * p[1] + above] = mine; }
}
// asum for the head rows from p[2] (part holds those rows only)
kernel void xasum(device const float *part [[buffer(0)]], device float *out [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint hd = p[0], C = p[1], hq = i / hd, d = i % hd;
  float s = 0;
  for (uint c = 0; c < C; c++) s += part[(hq * C + c) * hd + d];
  out[p[2] * hd + i] = s;
}
// xscores with a lane a key: a SIMD group takes 32 keys of a head,
// each lane the whole dot (xscores gives a dot 32 lanes: 32 times
// the threads). The same p.
kernel void xscores4(device const float *q [[buffer(0)]], device const KVT *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint G = (p[0] + 31) / 32, hq = t.y / G, sr = (t.y % G) * 32 + t.x, pos = p[3] + hq / p[1], hd = p[2];
  if (sr >= p[0]) return;
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  const device float *qh = q + hq * hd;
  const device KVT *kr = k + (((hq % p[1]) / (p[1] / p[5])) * p[6] + s) * hd;
  float4 acc = 0;
  for (uint j = 0; j < hd; j += 4) acc += ld4(qh + j) * kvl4(kr + j);
  sc[hq * p[0] + sr] = (acc.x + acc.y) + (acc.z + acc.w);
}
// xscores4 and xattend3 a key head at a time: the heads that share
// a key head (2 here, 8 in the full layers) take a key's or a
// value's row from one read, each head's terms added in the order
// xscores4 and xattend3 add them.
kernel void xscoresg(device const float *q [[buffer(0)]], device const float *k [[buffer(1)]],
                    device float *sc [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint G = (p[0] + 31) / 32, hd = p[2], kvh = p[5], hpg = p[1] / kvh;
  uint tk = t.y / G, sr = (t.y % G) * 32 + t.x, tt = tk / kvh, kh = tk % kvh, pos = p[3] + tt;
  if (sr >= p[0]) return;
  uint s = ((p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0) + sr;
  if (s > pos) return;
  uint hq0 = tt * p[1] + kh * hpg;
  const device float *qh = q + hq0 * hd;
  const device float *kr = k + (kh * p[6] + s) * hd;
  float4 acc[8];
  for (uint h = 0; h < hpg; h++) acc[h] = 0;
  for (uint j = 0; j < hd; j += 4) {
    float4 k4 = ld4(kr + j);
    for (uint h = 0; h < hpg; h++) acc[h] += ld4(qh + h * hd + j) * k4;
  }
  for (uint h = 0; h < hpg; h++) sc[(hq0 + h) * p[0] + sr] = (acc[h].x + acc[h].y) + (acc[h].z + acc[h].w);
}
kernel void xattend3g(device const float *sc [[buffer(0)]], device const float *v [[buffer(1)]],
                     device float *part [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint hd = p[2], C = p[7], per = p[8], kvh = p[5], hpg = p[1] / kvh, nd = hd / 32, nq = nd / 4;
  uint tk = t.y / C, ch = t.y % C, tl = tk / kvh, kh = tk % kvh;
  uint tt = p[9] / p[1] + tl, pos = p[3] + tt;
  uint lo = (p[4] > 0 && pos + 1 > p[4]) ? pos + 1 - p[4] : 0, cnt = pos - lo + 1;
  uint hq0 = tt * p[1] + kh * hpg;
  const device float *vh = v + (kh * p[6] + lo) * hd + t.x * nd;
  float4 acc[8][4];
  for (uint h = 0; h < hpg; h++) for (uint j = 0; j < 4; j++) acc[h][j] = 0;
  uint r1 = min(ch * per + per, cnt);
  for (uint r = ch * per; r < r1; r++) {
    const device float *vr = vh + r * hd;
    float4 v4[4];
    for (uint j = 0; j < nq; j++) v4[j] = ld4(vr + 4 * j);
    for (uint h = 0; h < hpg; h++) {
      float w = sc[(hq0 + h) * p[0] + r];
      for (uint j = 0; j < nq; j++) acc[h][j] += w * v4[j];
    }
  }
  for (uint h = 0; h < hpg; h++) {
    device float *o = part + ((hq0 + h - p[9]) * C + ch) * hd + t.x * nd;
    for (uint j = 0; j < nq; j++) { o[4 * j] = acc[h][j].x; o[4 * j + 1] = acc[h][j].y; o[4 * j + 2] = acc[h][j].z; o[4 * j + 3] = acc[h][j].w; }
  }
}
// a batch's scores (a product a key head: rows the queries in key
// head order, column c key p[5] + c) made probabilities in place:
// a row keeps the keys its position may see, the rest become 0.
// p: columns, heads a key head, first position, window, n, first key
kernel void xsoft(device float *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hpg = p[1], blk = p[4] * hpg, pos = p[2] + (t.y % blk) / hpg;
  uint lo = (p[3] > 0 && pos + 1 > p[3]) ? pos + 1 - p[3] : 0;
  uint c0 = lo - p[5], c1 = pos - p[5];
  device float *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = c0 + t.x; c <= c1; c += 32) m = max(m, row[c]);
  m = simd_max(m);
  float sum = 0;
  for (uint c = c0 + t.x; c <= c1; c += 32) sum += exp(row[c] - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < S; c += 32) row[c] = (c >= c0 && c <= c1) ? exp(row[c] - m) / sum : 0.0f;
}
// row p[0] (p[1] wide) of src to dst's start
kernel void row1(device const float *src [[buffer(0)]], device float *dst [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  dst[g] = src[p[0] * p[1] + g];
}
// amax's first round on the values from element p[2]
kernel void xamax0(device const float *v [[buffer(0)]], device float *ov [[buffer(1)]], device uint *oi [[buffer(2)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint at = t.y * 32 + t.x;
  bool in = at < p[0];
  float x = in ? v[p[2] + at] : -INFINITY;
  uint i = in ? at : 0xffffffffu;
  float m = simd_max(x);
  uint w = simd_min((in && x == m) ? i : 0xffffffffu);
  if (t.x == 0) { ov[t.y] = m; oi[t.y] = w; }
}
kernel void put1(device const uint *src [[buffer(0)]], device uint *dst [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  dst[p[0]] = src[0];
}
kernel void p4(device const float *in [[buffer(0)]], device float *out [[buffer(1)]],
               constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  out[4 * g] = in[g]; out[4 * g + 1] = 0; out[4 * g + 2] = 0; out[4 * g + 3] = 0;
}
// the picked experts' gate and up for a batch: a (position, expert)
// pair a threadgroup column, 8 lanes a row and 4 rows a SIMD group
// (wq1's layout), on the input normed once a position (xmlp makes
// the norm in every row's group). p: rows, k, pairs, top_k
kernel void xmlpw(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                  device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const uint *idx [[buffer(7)]], device float *out [[buffer(8)]],
                  constant uint *p [[buffer(30)]], uint3 tid [[threadgroup_position_in_grid]],
                  uint simd_gid [[simdgroup_index_in_threadgroup]], uint simd_lid [[thread_index_in_simdgroup]]) {
  const int rows = p[0], in_size = p[1], pairs = p[2];
  const int k_lane = simd_lid % 8, sg_row = simd_lid / 8;
  const int out_row = tid.y * 8 + 4 * simd_gid + sg_row;
  const int pair = min(int(tid.x), pairs - 1);
  const int row = int(idx[pair]) * rows + min(out_row, rows - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *ga = (const device uchar *)wg + row * in_w;
  const device uchar *ua = (const device uchar *)wu + row * in_w;
  const device float *xv = x + (pair / int(p[3])) * in_size;
  float ra = 0, rb = 0;
  for (int g = k_lane; g < in_g; g += 8) {
    float s1 = bf(sg[row * in_g + g]), b1 = bf(bg[row * in_g + g]);
    float s2 = bf(su[row * in_g + g]), b2 = bf(bu[row * in_g + g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *c1 = ga + k0 / 2;
      const device uchar *c2 = ua + k0 / 2;
      const device float *xc = xv + k0;
      float a1 = 0, a2 = 0, xs = 0;
      for (int i = 0; i < 4; i++) {
        float x0 = xc[2 * i], x1 = xc[2 * i + 1];
        a1 += x0 * float(c1[i] & 0x0f) + x1 * float(c1[i] >> 4);
        a2 += x0 * float(c2[i] & 0x0f) + x1 * float(c2[i] >> 4);
        xs += x0 + x1;
      }
      ra += s1 * a1 + b1 * xs;
      rb += s2 * a2 + b2 * xs;
    }
  }
  ra += simd_shuffle_down(ra, 4); ra += simd_shuffle_down(ra, 2); ra += simd_shuffle_down(ra, 1);
  rb += simd_shuffle_down(rb, 4); rb += simd_shuffle_down(rb, 2); rb += simd_shuffle_down(rb, 1);
  if (k_lane == 0 && out_row < rows && int(tid.x) < pairs) out[pair * rows + out_row] = gelu(ra) * rb;
}
// the picked experts' down for a batch, the top_k added with their
// weights: a position a threadgroup column. p: rows, k, top_k, n
kernel void xdownw(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                   device const float *ff [[buffer(3)]], device const uint *idx [[buffer(4)]], device const float *wt [[buffer(5)]],
                   device float *out [[buffer(6)]], constant uint *p [[buffer(30)]], uint3 tid [[threadgroup_position_in_grid]],
                   uint simd_gid [[simdgroup_index_in_threadgroup]], uint simd_lid [[thread_index_in_simdgroup]]) {
  const int rows = p[0], in_size = p[1], topk = p[2], n = p[3];
  const int k_lane = simd_lid % 8, sg_row = simd_lid / 8;
  const int out_row = tid.y * 8 + 4 * simd_gid + sg_row;
  const int t = min(int(tid.x), n - 1), r = min(out_row, rows - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  float total = 0;
  for (int j = 0; j < topk; j++) {
    const int at = t * topk + j;
    const int row = int(idx[at]) * rows + r;
    const device uchar *wr = (const device uchar *)w + row * in_w;
    const device float *xv = ff + at * in_size;
    float acc = 0;
    for (int g = k_lane; g < in_g; g += 8) {
      float s1 = bf(s[row * in_g + g]), b1 = bf(b[row * in_g + g]);
      for (int sc = 0; sc < 8; sc++) {
        const int k0 = g * 64 + sc * 8;
        const device uchar *c1 = wr + k0 / 2;
        const device float *xc = xv + k0;
        float a1 = 0, xs = 0;
        for (int i = 0; i < 4; i++) {
          float x0 = xc[2 * i], x1 = xc[2 * i + 1];
          a1 += x0 * float(c1[i] & 0x0f) + x1 * float(c1[i] >> 4);
          xs += x0 + x1;
        }
        acc += s1 * a1 + b1 * xs;
      }
    }
    total += wt[at] * acc;
  }
  total += simd_shuffle_down(total, 4); total += simd_shuffle_down(total, 2); total += simd_shuffle_down(total, 1);
  if (k_lane == 0 && out_row < rows && int(tid.x) < n) out[t * rows + out_row] = total;
}

// The step's dense products for V positions a thread (step 64): a
// weight is read and unpacked once for V positions, and each
// position's terms are added in the order the step's kernel adds
// them, so a batch's numbers stay those of a token at a time. A
// batch of 32 through the step's kernels read each weight 32 times
// and was bound by that.
// qlin3r4 (queries, keys, values with the input's norm inside).
template <int T0>
kernel void qlinv_n(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  const uint V = T0;
  uint tot = p[0] + p[1] + p[2], k = p[3], n = p[5], per = tot / 4, tg = t.y / per, g0 = (t.y % per) * 4, lane = t.x;
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; uint e0 = g0;
  if (g0 >= p[0] + p[1]) { w = w2; s = s2; b = b2; e0 = g0 - p[0] - p[1]; }
  else if (g0 >= p[0]) { w = w1; s = s1; b = b1; e0 = g0 - p[0]; }
  float ra[V][4]; float ss[V];
  for (uint v = 0; v < V; v++) { ss[v] = 0; for (uint r = 0; r < 4; r++) ra[v][r] = 0; }
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xs[V][4]; float sum[V];
    for (uint v = 0; v < V; v++) {
      const device float *y = ys + min(tg * V + v, n - 1) * k;
      sum[v] = 0;
      for (uint j = 0; j < 4; j++) {
        float4 raw = ld4(y + base + 4 * j);
        ss[v] += dot(raw, raw);
        float4 vv = raw * bf4(nw + base + 4 * j);
        sum[v] += sum4(vv);
        xs[v][j] = vv * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
      }
    }
    for (uint r = 0; r < 4; r++) {
      uint gi = (e0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(w + (e0 + r) * (k / 8) + base / 8);
      float4 wq[4];
      for (uint q = 0; q < 4; q++) wq[q] = float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000));
      float sc = bf(s[gi]), bi = bf(b[gi]);
      for (uint v = 0; v < V; v++) {
        float da = 0;
        for (uint q = 0; q < 4; q++) da += dot4(xs[v][q], wq[q]);
        ra[v][r] += sc * da + bi * sum[v];
      }
    }
  }
  for (uint v = 0; v < V; v++) {
    float rr = rsqrt(simd_sum(ss[v]) / float(k) + as_type<float>(p[4]));
    for (uint r = 0; r < 4; r++) {
      float val = simd_sum(ra[v][r]);
      if (lane == 0 && tg * V + v < n) out[(tg * V + v) * tot + g0 + r] = val * rr;
    }
  }
}
template [[host_name("qlin3v2")]] kernel void qlinv_n<2>(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("qlin3v4")]] kernel void qlinv_n<4>(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("qlin3v8")]] kernel void qlinv_n<8>(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                   device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                   device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                   device const float *ys [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *out [[buffer(11)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
// qlinp (a plain product in P parts a row; P 1 is qlin's plain mode).
template <int T0>
kernel void qlinpv_n(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                  device float *parts [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  const uint V = T0;
  uint rows = p[0], k = p[1], P = p[2], n = p[3], words = k / 8, grp = k / 64, per = rows * P;
  uint tg = t.y / per, e = t.y % per, g = e / P, part = e % P;
  const device uint *row = w + g * words;
  float acc[V];
  for (uint v = 0; v < V; v++) acc[v] = 0;
  for (uint i = t.x + 32 * part; i < words; i += 32 * P) {
    uint wv = row[i];
    float4 n0 = nib4(wv), n1 = nib4(wv >> 16);
    float sc = bf(s[g * grp + i / 8]), bi = bf(b[g * grp + i / 8]);
    for (uint v = 0; v < V; v++) {
      const device float *y = ys + min(tg * V + v, n - 1) * k;
      float4 y0 = ld4(y + i * 8), y1 = ld4(y + i * 8 + 4);
      float d = dot4(n0, y0) + dot4(n1, y1);
      acc[v] += sc * d + bi * (sum4(y0) + sum4(y1));
    }
  }
  for (uint v = 0; v < V; v++) {
    float a = simd_sum(acc[v]);
    if (t.x == 0 && tg * V + v < n) parts[(tg * V + v) * per + e] = a;
  }
}
template [[host_name("qlinpv2")]] kernel void qlinpv_n<2>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                  device float *parts [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]);
template [[host_name("qlinpv4")]] kernel void qlinpv_n<4>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                  device float *parts [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]);
template [[host_name("qlinpv8")]] kernel void qlinpv_n<8>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                  device const ushort *b [[buffer(2)]], device const float *ys [[buffer(3)]],
                  device float *parts [[buffer(4)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]);
// mlp8n (the attention's residual, the MLP's input norm, its gate and
// up), 4 rows a SIMD group.
template <int T0>
kernel void mlpv_n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  const uint V = T0;
  uint rows = p[0], k = p[1], n = p[3], per = rows / 4, tg = t.y / per, gy = t.y % per, g0 = gy * 4, lane = t.x;
  float eps = as_type<float>(p[2]);
  float r1[V]; float r2[V]; float ra[V][4]; float rb[V][4];
  for (uint v = 0; v < V; v++) {
    uint pos = min(tg * V + v, n - 1);
    const device float *x = xs + pos * k;
    const device float *raw = raws + pos * k;
    r1[v] = rsqrt(simd_sum(sq(raw, k, lane)) / float(k) + eps);
    float s2 = 0;
    for (uint i = lane * 4; i < k; i += 128) { float4 q = res4(x, raw, na, r1[v], i); s2 += dot(q, q); }
    r2[v] = rsqrt(simd_sum(s2) / float(k) + eps);
    if (gy < k / 32 && tg * V + v < n) { uint g = gy * 32 + lane; x1[pos * k + g] = res(x, raw, na, r1[v], g); }
    for (uint r = 0; r < 4; r++) { ra[v][r] = 0; rb[v][r] = 0; }
  }
  for (uint base = lane * 16; base < k; base += 512) {
    float4 xv[V][4]; float sum[V];
    for (uint v = 0; v < V; v++) {
      uint pos = min(tg * V + v, n - 1);
      const device float *x = xs + pos * k;
      const device float *raw = raws + pos * k;
      sum[v] = 0;
      for (uint j = 0; j < 4; j++) {
        float4 q = res4(x, raw, na, r1[v], base + 4 * j) * bf4(nf + base + 4 * j) * r2[v];
        sum[v] += sum4(q);
        xv[v][j] = q * float4(1.0f, 0.0625f, 0.00390625f, 0.000244140625f);
      }
    }
    for (uint r = 0; r < 4; r++) {
      uint gi = (g0 + r) * (k / 64) + base / 64;
      const device ushort *qa = (const device ushort *)(wa + (g0 + r) * (k / 8) + base / 8);
      const device ushort *qb = (const device ushort *)(wb + (g0 + r) * (k / 8) + base / 8);
      float4 fa[4]; float4 fb[4];
      for (uint q = 0; q < 4; q++) {
        fa[q] = float4(uint4(qa[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000));
        fb[q] = float4(uint4(qb[q]) & uint4(0xf, 0xf0, 0xf00, 0xf000));
      }
      float sca = bf(sa[gi]), bia = bf(ba[gi]), scb = bf(sb[gi]), bib = bf(bb[gi]);
      for (uint v = 0; v < V; v++) {
        float da = 0;
        for (uint q = 0; q < 4; q++) da += dot4(xv[v][q], fa[q]);
        ra[v][r] += sca * da + bia * sum[v];
        float db = 0;
        for (uint q = 0; q < 4; q++) db += dot4(xv[v][q], fb[q]);
        rb[v][r] += scb * db + bib * sum[v];
      }
    }
  }
  for (uint v = 0; v < V; v++) {
    for (uint r = 0; r < 4; r++) {
      float va = simd_sum(ra[v][r]), vb = simd_sum(rb[v][r]);
      if (lane == 0 && tg * V + v < n) out[(tg * V + v) * rows + g0 + r] = gelu(va) * vb;
    }
  }
}
template [[host_name("mlp8v2")]] kernel void mlpv_n<2>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlp8v4")]] kernel void mlpv_n<4>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlp8v8")]] kernel void mlpv_n<8>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *xs [[buffer(6)]], device const float *raws [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
// router8 with the input's scale read (rms1 made it once a
// position; router8 makes it in each of the 128 experts' groups)
kernel void router8b(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                     device const ushort *b [[buffer(2)]], device const float *xs [[buffer(3)]],
                     device const ushort *sc [[buffer(4)]], device float *out [[buffer(5)]],
                     device const float *rs [[buffer(6)]], constant uint *p [[buffer(30)]],
                     uint2 t [[thread_position_in_grid]]) {
  uint k = p[1], e = t.y % p[0], words = k / 4, grp = k / 64;
  const device float *x = xs + (t.y / p[0]) * k;
  float acc = 0;
  for (uint i = t.x; i < words; i += 32) {
    uint v = w[e * words + i];
    float4 q = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
    float4 y = ld4(x + 4 * i) * bf4(sc + 4 * i);
    uint g = e * grp + i / 16;
    acc += bf(s[g]) * dot(q, y) + bf(b[g]) * sum4(y);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc * rs[t.y / p[0]] * as_type<float>(p[3]);
}
// xfinal in three runs for a batch: the two norms' scales a
// position (xfa), the third's (xfb), then a thread a value (xfc);
// xfinal makes all three in every 32 values' group
kernel void xfa(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                device float *r [[buffer(2)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H * 4; raw2 += t.y * H;
  float s1 = 0, s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 a = raw4p(parts, i); s1 += dot(a, a); float4 c = ld4(raw2 + i); s2 += dot(c, c); }
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(s1) / float(H) + eps), r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  if (lane == 0) { r[3 * t.y] = r1; r[3 * t.y + 1] = r2; }
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xfb(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                device float *r [[buffer(4)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H * 4; raw2 += t.y * H;
  float r1 = r[3 * t.y], r2 = r[3 * t.y + 1];
  float s3 = 0;
  for (uint i = lane * 4; i < H; i += 128) {
    float4 v = raw4p(parts, i) * r1 * bf4(w1 + i) + ld4(raw2 + i) * r2 * bf4(w2 + i);
    s3 += dot(v, v);
  }
  float r3 = rsqrt(simd_sum(s3) / float(H) + as_type<float>(p[1]));
  if (lane == 0) r[3 * t.y + 2] = r3;
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xfc(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                device const ushort *w3 [[buffer(4)]], device const float *x1 [[buffer(5)]],
                device const ushort *scalar [[buffer(6)]], device float *out [[buffer(7)]],
                device const float *r [[buffer(8)]], constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0], tt = i / H, g = i % H;
  float v = rawp(parts + 4 * i) * r[3 * tt] * bf(w1[g]) + raw2[i] * r[3 * tt + 1] * bf(w2[g]);
  out[i] = (x1[i] + v * r[3 * tt + 2] * bf(w3[g])) * bf(scalar[0]);
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xcnt(device const uint *idx [[buffer(0)]], device uint *cnt [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint c = 0;
  for (uint q = t.x; q < p[0]; q += 32) c += idx[q] == t.y ? 1 : 0;
  c = simd_sum(c);
  if (t.x == 0) cnt[t.y] = c;
}
// xcsave (XO_MOE_TSTAT=1, task #811): a layer's expert counts kept,
// stat[layer * experts + e], for moetimes to count tiles. p: layer, experts
kernel void xcsave(device const uint *cnt [[buffer(0)]], device uint *stat [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  stat[p[0] * p[1] + e] = cnt[e];
}
// p: experts, tile rows
kernel void xoff(device const uint *cnt [[buffer(0)]], device uint *poff [[buffer(1)]],
                 device uint *texp [[buffer(2)]], device uint *ptot [[buffer(3)]],
                 constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint bm = p[1], off = 0;
  for (uint o = 0; o < e; o++) off += ((cnt[o] + bm - 1) / bm) * bm;
  uint mine = ((cnt[e] + bm - 1) / bm) * bm;
  poff[e] = off;
  for (uint i = 0; i < mine / bm; i++) texp[off / bm + i] = e;
  if (e + 1 == p[0]) ptot[0] = off + mine;
}
// xoff for tiles of two sizes (p[2] rows and p[1], its half): each
// expert's run padded to p[1] rows; its whole tiles of p[2] go to
// tb (row, expert), a last half to ts; the counts to ptot[1], [2]
kernel void xtiles(device const uint *cnt [[buffer(0)]], device uint *poff [[buffer(1)]],
                   device uint *tb [[buffer(2)]], device uint *ptot [[buffer(3)]],
                   device uint *ts [[buffer(4)]],
                   constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint bs = p[1], big = p[2], off = 0, nb0 = 0, ns0 = 0;
  for (uint o = 0; o < e; o++) { uint r = ((cnt[o] + bs - 1) / bs) * bs; off += r; nb0 += r / big; ns0 += (r % big) ? 1 : 0; }
  uint mine = ((cnt[e] + bs - 1) / bs) * bs, nb = mine / big;
  poff[e] = off;
  for (uint i = 0; i < nb; i++) { tb[2 * (nb0 + i)] = off + i * big; tb[2 * (nb0 + i) + 1] = e; }
  if (mine % big) { ts[2 * ns0] = off + nb * big; ts[2 * ns0 + 1] = e; }
  if (e + 1 == p[0]) { ptot[0] = off + mine; ptot[1] = nb0 + nb; ptot[2] = ns0 + ((mine % big) ? 1 : 0); }
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xslot(device const uint *idx [[buffer(0)]], device const uint *poff [[buffer(1)]],
                  device uint *inv [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint e = idx[t.y], r = 0;
  for (uint q = t.x; q < t.y; q += 32) r += idx[q] == e ? 1 : 0;
  r = simd_sum(r);
  if (t.x == 0) inv[t.y] = poff[e] + r;
}
// the same slots in time linear in the pairs (xslot compares each
// pair with every earlier one: 33 million steps a layer at 1024
// positions). xbits: a word of 32 positions an expert, the bit set
// where the position picked it; xpre: the count before each word;
// xslot2: the slot from both. p: words, top_k, positions
kernel void xbits(device const uint *idx [[buffer(0)]], device uint *bits [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint e = g / p[0], w = g % p[0], b = 0;
  for (uint i = 0; i < 32; i++) {
    uint t = w * 32 + i;
    if (t >= p[2]) break;
    for (uint j = 0; j < p[1]; j++) b |= idx[t * p[1] + j] == e ? (1u << i) : 0u;
  }
  bits[g] = b;
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xpre(device const uint *bits [[buffer(0)]], device uint *pre [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint e [[thread_position_in_grid]]) {
  uint acc = 0;
  for (uint w = 0; w < p[0]; w++) { pre[e * p[0] + w] = acc; acc += popcount(bits[e * p[0] + w]); }
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xslot2(device const uint *idx [[buffer(0)]], device const uint *poff [[buffer(1)]],
                   device uint *inv [[buffer(2)]], device const uint *bits [[buffer(3)]],
                   device const uint *pre [[buffer(4)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  uint e = idx[g], t = g / p[1], w = t / 32, i = t % 32;
  uint at = e * p[0] + w;
  inv[g] = poff[e] + pre[at] + popcount(bits[at] & ((1u << i) - 1u));
}
// geglu, xgather and xcomb 4 values a thread (the same arithmetic)
kernel void geglu4(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                   device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  float4 x = ld4(a + 4 * g);
  float4 y = 0.5f * x * (1.0f + tanh(clamp(0.7978845608028654f * (x + 0.044715f * x * x * x), -15.0f, 15.0f)));
  *(device packed_float4 *)(out + 4 * g) = y * ld4(b + 4 * g);
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xgather4(device const float *hb [[buffer(0)]], device const uint *inv [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint g [[thread_position_in_grid]]) {
  uint q = p[0] / 4, pr = g / q, j = g % q;
  *(device packed_float4 *)(out + inv[pr] * p[0] + 4 * j) = ld4(hb + (pr / p[1]) * p[0] + 4 * j);
}
// The experts for a batch, the way mlx-lm's switch layer and MLX's
// gather_qmm_rhs do it (step 70): the (position, expert) pairs put in
// expert order, each expert's run padded to whole tiles of 16 rows,
// and one tile product (gemma.xo's qmm16: the tile's 64 rows of W
// unpacked into threadgroup memory, matmul2d on it) over all the
// tiles, each reading its expert from a table. The pairs are sorted
// on the GPU: an expert's count (xcnt), its first row and its tiles
// (xoff), a pair's row (xslot), the inputs moved to their rows
// (xgather), and after the down product the top_k added a position
// (xcomb).
kernel void xcomb4(device const float *d [[buffer(0)]], device const uint *inv [[buffer(1)]],
                   device const float *wt [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint q = p[0] / 4, tt = g / q, c = g % q;
  float4 acc = 0;
  for (uint j = 0; j < p[1]; j++) { uint at = tt * p[1] + j; acc += wt[at] * ld4(d + inv[at] * p[0] + 4 * c); }
  *(device packed_float4 *)(out + 4 * g) = acc;
}
// p: k, top_k
kernel void xgather(device const float *hb [[buffer(0)]], device const uint *inv [[buffer(1)]],
                    device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                    uint g [[thread_position_in_grid]]) {
  uint pr = g / p[0], j = g % p[0];
  out[inv[pr] * p[0] + j] = hb[(pr / p[1]) * p[0] + j];
}
// p: rows, top_k
kernel void xcomb(device const float *d [[buffer(0)]], device const uint *inv [[buffer(1)]],
                  device const float *wt [[buffer(2)]], device float *out [[buffer(3)]],
                  constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint tt = g / p[0], c = g % p[0];
  float acc = 0;
  for (uint j = 0; j < p[1]; j++) { uint at = tt * p[1] + j; acc += wt[at] * d[inv[at] * p[0] + c]; }
  out[g] = acc;
}
// a batch's passes between its products, a norm and its use in one
// run (XO_MOE_FUSE): a SIMD group a vector, the sum as vrms and rms1
// make it (sq, then the lanes' sum), then each lane scales the
// values it summed. xvnt1 is vrms then xvapplyt (p as theirs, p[2]
// eps); nrm1 and nrm1b are rms1 then nscale and nscaleb (p: width, eps).
kernel void xvnt1(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], device const float *tab [[buffer(3)]],
                  device KVT *kout [[buffer(4)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, vecs = p[1];
  const device float *v = in + t.y * hd;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  uint tt = t.y / vecs, vh = t.y % vecs, pos = p[4] + tt;
  for (uint j0 = t.x * 4; j0 < hd; j0 += 128) for (uint q = 0; q < 4; q++) {
    uint j = j0 + q, i = j % hf;
    float val;
    if (flags & 2) {
      float a = v[i] * r, b = v[i + hf] * r;
      if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
      float c = tab[2 * (tt * hf + i)], sn = tab[2 * (tt * hf + i) + 1];
      val = j < hf ? a * c - b * sn : a * sn + b * c;
    } else {
      val = v[j] * r;
      if (flags & 1) val *= bf(w[j]);
    }
    if (flags & 4) kvs(kout + (vh * p[7] + pos) * hd + j, val); else out[t.y * hd + j] = val;
  }
}
// xvnt8 (XO_MOE_VN=1, the default; task #833): xvnt1 with 8 vectors a threadgroup of
// 256 and 4 values a lane from vector loads (p[8]: positions), the same
// arithmetic (the rotary pairs as xvnt8p's).
kernel void xvnt8(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                  device float *out [[buffer(2)]], device const float *tab [[buffer(3)]],
                  device KVT *kout [[buffer(4)]],
                  constant uint *p [[buffer(30)]], uint2 g [[threadgroup_position_in_grid]],
                  uint lid [[thread_index_in_threadgroup]]) {
  uint2 t = uint2(lid % 32, g.y * 8 + lid / 32);
  if (t.y >= p[8] * p[1]) return;
  uint hd = p[0], flags = p[3], hf = hd / 2, vecs = p[1];
  const device float *v = in + t.y * hd;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  uint tt = t.y / vecs, vh = t.y % vecs, pos = p[4] + tt;
  device KVT *ko = kout + (vh * p[7] + pos) * hd;
  device float *fo = out + t.y * hd;
  if (flags & 2) {
    for (uint i0 = t.x * 4; i0 < hf; i0 += 128) {
      float4 a = ld4(v + i0) * r, b = ld4(v + i0 + hf) * r;
      if (flags & 1) { a *= bf4(w + i0); b *= bf4(w + i0 + hf); }
      const device float4 *tq = (const device float4 *)(tab + 2 * (tt * hf + i0));
      float4 t0 = tq[0], t1 = tq[1];
      float4 c = float4(t0.x, t0.z, t1.x, t1.z), sn = float4(t0.y, t0.w, t1.y, t1.w);
      float4 lo = fma(a, c, -(b * sn)), hi = fma(a, sn, b * c);
      if (flags & 4) {
        for (uint q = 0; q < 4; q++) { kvs(ko + i0 + q, lo[q]); kvs(ko + i0 + hf + q, hi[q]); }
      } else {
        *(device packed_float4 *)(fo + i0) = packed_float4(lo);
        *(device packed_float4 *)(fo + i0 + hf) = packed_float4(hi);
      }
    }
  } else {
    for (uint j0 = t.x * 4; j0 < hd; j0 += 128) {
      float4 val = ld4(v + j0) * r;
      if (flags & 1) val *= bf4(w + j0);
      if (flags & 4) { for (uint q = 0; q < 4; q++) kvs(ko + j0 + q, val[q]); }
      else *(device packed_float4 *)(fo + j0) = packed_float4(val);
    }
  }
}
// nrm8 (XO_MOE_SG8=1, the default; task #836): nrm1 with 8 rows a threadgroup of 256
// and float4 stores (p[2]: rows), the same products in the same order.
kernel void nrm8(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]], device float *h [[buffer(2)]],
                 constant uint *p [[buffer(30)]], uint2 g [[threadgroup_position_in_grid]],
                 uint lid [[thread_index_in_threadgroup]]) {
  uint2 t = uint2(lid % 32, g.y * 8 + lid / 32);
  if (t.y >= p[2]) return;
  uint H = p[0];
  const device float *v = x + t.y * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < H; i += 128) *(device packed_float4 *)(h + t.y * H + i) = packed_float4(ld4(v + i) * r * bf4(w + i));
}
// xcnt8 (XO_MOE_SG8=1, the default; task #836): xcnt with a threadgroup of 256 an
// expert (xcnt: one SIMD group), the 8 SIMD groups' counts summed.
kernel void xcnt8(device const uint *idx [[buffer(0)]], device uint *cnt [[buffer(1)]],
                  constant uint *p [[buffer(30)]], uint2 g [[threadgroup_position_in_grid]],
                  uint lid [[thread_index_in_threadgroup]], uint sg [[simdgroup_index_in_threadgroup]],
                  uint lane [[thread_index_in_simdgroup]]) {
  threadgroup uint part[8];
  uint c = 0;
  for (uint q = lid; q < p[0]; q += 256) c += idx[q] == g.y ? 1 : 0;
  c = simd_sum(c);
  if (lane == 0) part[sg] = c;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid == 0) { uint s = 0; for (uint j = 0; j < 8; j++) s += part[j]; cnt[g.y] = s; }
}
kernel void nrm1(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]], device float *h [[buffer(2)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  const device float *v = x + t.y * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < H; i += 128) for (uint q = 0; q < 4; q++) h[t.y * H + i + q] = v[i + q] * r * bf(w[i + q]);
}
kernel void nrm1b(device const float *x [[buffer(0)]], device const ushort *w [[buffer(1)]], device ushort *h [[buffer(2)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0];
  const device float *v = x + t.y * H;
  float r = rsqrt(simd_sum(sq(v, H, t.x)) / float(H) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < H; i += 128) for (uint q = 0; q < 4; q++) { float val = v[i + q] * r * bf(w[i + q]); h[t.y * H + i + q] = ushort((as_type<uint>(val) + 0x8000u) >> 16); }
}
kernel void xnr1(device const float *x [[buffer(0)]], device const float *raw [[buffer(1)]],
                 device const ushort *na [[buffer(2)]], device const ushort *nf [[buffer(3)]],
                 device float *x1 [[buffer(4)]], device float *hb [[buffer(5)]], device float *nr [[buffer(6)]],
                 device const ushort *nx [[buffer(7)]], device float *hx [[buffer(8)]],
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
  for (uint q = 0; q < 3; q++) { uint e = lid + 1024 * q; if (e < H) { x1[e] = xv[q]; hb[e] = xv[q] * bf(nf[e]) * r2; hx[e] = xv[q] * bf(nx[e]) * r2; } }
  if (lid == 0) nr[0] = r2;
}
// xqkvnorm for one position, a SIMD group a head's vector (XO_MOE_MG
// bit 256): the lanes share one norm and each writes hd / 32
// values. xqkvnorm is a SIMD group a value, every one summing its
// vector again: 262,144 threads a layer for 8,192 values.
// p as xqkvnorm's
kernel void xqkvn1(device const float *in [[buffer(0)]], device const ushort *wq [[buffer(1)]],
                   device const ushort *wk [[buffer(2)]], device float *q [[buffer(3)]],
                   device KVT *keys [[buffer(4)]], device KVT *values [[buffer(5)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, H = p[1], G = p[7], qw = H * hd, kw = G * hd, per = hd / 32, vi = t.y, pos = p[4];
  uint kind = vi < H ? 0 : (vi < H + G ? 1 : 2);
  uint kh = kind == 0 ? vi : (kind == 1 ? vi - H : vi - H - G);
  uint src = kind == 0 ? vi * hd : (kind == 1 ? qw + kh * hd : (p[3] == 2 ? qw + kh * hd : qw + kw + kh * hd));
  const device float *v = in + src;
  float s = 0;
  for (uint j = t.x * per; j < t.x * per + per; j++) s += v[j] * v[j];
  float r = rsqrt(simd_sum(s) / float(hd) + as_type<float>(p[2]));
  for (uint j = t.x * per; j < t.x * per + per; j++) {
    if (kind == 2) { kvs(values + (kh * p[8] + pos) * hd + j, v[j] * r); continue; }
    uint i = j % hf;
    float a = v[i] * r, b = v[i + hf] * r;
    if (kind == 0) { a *= bf(wq[i]); b *= bf(wq[i + hf]); } else { a *= bf(wk[i]); b *= bf(wk[i + hf]); }
    float ang = (2 * i < p[5]) ? float(pos) * pow(as_type<float>(p[6]), -2.0f * float(i) / float(hd)) : 0.0f;
    float c = cos(ang), sn = sin(ang);
    float val = j < hf ? a * c - b * sn : a * sn + b * c;
    if (kind == 0) q[vi * hd + j] = val; else kvs(keys + (kh * p[8] + pos) * hd + j, val);
  }
}

// mlp8n with `r` rows a SIMD group, and the router's scores in the
// same grid (XO_MOE_MG bit 8): the first p[3] groups are the dense
// gate and up with the residual, as mlp8n; group p[3] + e is expert
// e's score as router8 makes it, on x1 made in place (x + norm(raw)).
// p: rows, k, eps, the dense groups, experts, 1/sqrt(hidden)
template <int T0>
kernel void mlphr_n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *y [[buffer(6)]], device float *out [[buffer(7)]],
                  device const uint *rw [[buffer(8)]], device const ushort *rs [[buffer(9)]],
                  device const ushort *rb [[buffer(10)]], device const float *x1 [[buffer(11)]],
                  device const ushort *rsc [[buffer(12)]], device float *rout [[buffer(13)]],
                  device const float *nr [[buffer(14)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], lane = t.x;
  if (t.y >= p[2]) {
    uint e = t.y - p[2], words = k / 4, grp = k / 64;
    float acc = 0;
    for (uint i = lane; i < words; i += 32) {
      uint v = rw[e * words + i];
      float4 q = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
      float4 yy = ld4(x1 + 4 * i) * bf4(rsc + 4 * i);
      uint g = e * grp + i / 16;
      acc += bf(rs[g]) * dot(q, yy) + bf(rb[g]) * sum4(yy);
    }
    acc = simd_sum(acc);
    if (lane == 0) rout[e] = acc * nr[0] * as_type<float>(p[4]);
    return;
  }
  uint g0 = t.y * T0;
  float ra[T0] = {0};
  float rbv[T0] = {0};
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
      rbv[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < T0; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rbv[r]);
    if (lane == 0) out[g0 + r] = gelu(va) * vb;
  }
}
template [[host_name("mlphr8")]] kernel void mlphr_n<8>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *y [[buffer(6)]], device float *out [[buffer(7)]],
                  device const uint *rw [[buffer(8)]], device const ushort *rs [[buffer(9)]],
                  device const ushort *rb [[buffer(10)]], device const float *x1 [[buffer(11)]],
                  device const ushort *rsc [[buffer(12)]], device float *rout [[buffer(13)]],
                  device const float *nr [[buffer(14)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlphr4")]] kernel void mlphr_n<4>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *y [[buffer(6)]], device float *out [[buffer(7)]],
                  device const uint *rw [[buffer(8)]], device const ushort *rs [[buffer(9)]],
                  device const ushort *rb [[buffer(10)]], device const float *x1 [[buffer(11)]],
                  device const ushort *rsc [[buffer(12)]], device float *rout [[buffer(13)]],
                  device const float *nr [[buffer(14)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlphr2")]] kernel void mlphr_n<2>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *y [[buffer(6)]], device float *out [[buffer(7)]],
                  device const uint *rw [[buffer(8)]], device const ushort *rs [[buffer(9)]],
                  device const ushort *rb [[buffer(10)]], device const float *x1 [[buffer(11)]],
                  device const ushort *rsc [[buffer(12)]], device float *rout [[buffer(13)]],
                  device const float *nr [[buffer(14)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlphr1")]] kernel void mlphr_n<1>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *y [[buffer(6)]], device float *out [[buffer(7)]],
                  device const uint *rw [[buffer(8)]], device const ushort *rs [[buffer(9)]],
                  device const ushort *rb [[buffer(10)]], device const float *x1 [[buffer(11)]],
                  device const ushort *rsc [[buffer(12)]], device float *rout [[buffer(13)]],
                  device const float *nr [[buffer(14)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmfb(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                device bfloat *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[1]) : p[1];
  if (p[14] != 0 && (tg.x * 64 >= k1 || tg.x * 64 + 64 <= k0)) return;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}
// gmmfs (XO_MOE_ASG=1, task #811): gmmfb with each simdgroup running its
// own 16 x 32 quarter of the 32 x 64 tile (execution_simdgroup).
kernel void gmmfs(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                device bfloat *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(16, 32, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroup> op;
  uint tm = 16 * (sg / 2), tn = 32 * (sg % 2);
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[1]) : p[1];
  if (p[14] != 0 && (tg.x * 64 >= k1 || tg.x * 64 + 64 <= k0)) return;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32 + tm);
  auto mB = B.slice(0, tg.x * 64 + tn);
  auto mC = C.slice(tg.x * 64 + tn, ty * 32 + tm);
  op.run(mA, mB, mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmnb(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}
// xasum for the fast step: the chunks of 4 values summed across a
// SIMD group's lanes (xasum is a thread a value walking every
// chunk: 0.40 ms of a 7.1 ms token at 2000 positions held).
// p: hd, chunks, the first head
kernel void xasum4(device const float *part [[buffer(0)]], device float *out [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], C = p[1], i = t.y * 4, hq = i / hd, d = i % hd;
  float4 s = 0;
  for (uint c = t.x; c < C; c += 32) s += ld4(part + (hq * C + c) * hd + d);
  s = float4(simd_sum(s.x), simd_sum(s.y), simd_sum(s.z), simd_sum(s.w));
  if (t.x == 0) *(device packed_float4 *)(out + p[2] * hd + i) = s;
}
// xasum16 (XO_MOE_AS=16, the default; task #894): xasum4 with a SIMD group 16 of a
// head's values (a quarter of the groups); each value's chunks are
// added in xasum4's order. hd a multiple of 16.
kernel void xasum16(device const float *part [[buffer(0)]], device float *out [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], C = p[1], i = t.y * 16, hq = i / hd, d = i % hd;
  float4 s[4] = {float4(0), float4(0), float4(0), float4(0)};
  for (uint c = t.x; c < C; c += 32) {
    const device float *r = part + (hq * C + c) * hd + d;
    for (uint j = 0; j < 4; j++) s[j] += ld4(r + 4 * j);
  }
  for (uint j = 0; j < 4; j++) {
    float4 v = float4(simd_sum(s[j].x), simd_sum(s[j].y), simd_sum(s[j].z), simd_sum(s[j].w));
    if (t.x == 0) *(device packed_float4 *)(out + p[2] * hd + i + 4 * j) = v;
  }
}
// xfinal for one position in one threadgroup of 1024 (XO_MOE_MG
// bit 64): each thread takes up to three values, the sums of a
// norm go across the group through its memory, and the scales are
// made once. xfinal's lanes walk every value three times, each
// SIMD group for itself: 23 us a run by the GPU's own stamps for a
// kernel that reads no weights (step 85). p: hidden, eps
kernel void xfin1(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                  device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                  device const ushort *w3 [[buffer(4)]], device const float *x1 [[buffer(5)]],
                  device const ushort *scalar [[buffer(6)]], device float *out [[buffer(7)]],
                  constant uint *p [[buffer(30)]], uint lid [[thread_index_in_threadgroup]],
                  uint lane [[thread_index_in_simdgroup]], uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float ta[32];
  threadgroup float tb[32];
  uint H = p[0];
  float eps = as_type<float>(p[1]);
  float a[3], c[3], v[3];
  float s1 = 0, s2 = 0;
  for (uint q = 0; q < 3; q++) {
    uint e = lid + 1024 * q;
    a[q] = e < H ? rawp(parts + 4 * e) : 0.0f;
    c[q] = e >= H ? 0.0f : (p[2] == 4 ? rawp(raw2 + 4 * e) : (p[2] == 2 ? raw2[2 * e] + raw2[2 * e + 1] : raw2[e]));
    s1 += a[q] * a[q]; s2 += c[q] * c[q];
  }
  s1 = simd_sum(s1); s2 = simd_sum(s2);
  if (lane == 0) { ta[sg] = s1; tb[sg] = s2; }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t1 = 0, t2 = 0;
  for (uint j = 0; j < 32; j++) { t1 += ta[j]; t2 += tb[j]; }
  float r1 = rsqrt(t1 / float(H) + eps), r2 = rsqrt(t2 / float(H) + eps);
  float s3 = 0;
  for (uint q = 0; q < 3; q++) {
    uint e = lid + 1024 * q;
    v[q] = e < H ? a[q] * r1 * bf(w1[e]) + c[q] * r2 * bf(w2[e]) : 0.0f;
    s3 += v[q] * v[q];
  }
  s3 = simd_sum(s3);
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lane == 0) ta[sg] = s3;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  float t3 = 0;
  for (uint j = 0; j < 32; j++) t3 += ta[j];
  float r3 = rsqrt(t3 / float(H) + eps), sc = bf(scalar[0]);
  for (uint q = 0; q < 3; q++) {
    uint e = lid + 1024 * q;
    if (e < H) out[e] = (x1[e] + v[q] * r3 * bf(w3[e])) * sc;
  }
}
// xmd on the experts' input normed beforehand (xnr1's hx: x1 times
// its second norm's weights and the norm's scale, which is the
// router's and the dense input's scale too), with soft8 as one
// more group of the grid: xmd made that norm again in each of its
// 5,632 expert groups and xdowns the softmax in each of its 2,816
// (XO_MOE_MG bit 512). p: rows, k, top_k, the experts' groups;
// qlinp's rows, k, parts
kernel void xmdh(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                 device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                 device const float *ys [[buffer(6)]], device const uint *idx [[buffer(7)]], device float *out [[buffer(8)]],
                 device const uint *wd [[buffer(9)]], device const ushort *sd [[buffer(10)]],
                 device const ushort *bd [[buffer(11)]], device const float *yd [[buffer(12)]], device float *parts [[buffer(13)]],
                 device float *wt [[buffer(14)]], device const ushort *pes [[buffer(15)]],
                 constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (t.y < p[3]) {
    uint rows = p[0], k = p[1], words = k / 8, grp = k / 64;
    for (uint r = 0; r < p[7]; r++) {
      uint y = t.y * p[7] + r;
      uint row = idx[y / rows] * rows + y % rows;
      float a = simd_sum(qdot(wg + row * words, sg + row * grp, bg + row * grp, ys, words, t.x));
      float c = simd_sum(qdot(wu + row * words, su + row * grp, bu + row * grp, ys, words, t.x));
      if (t.x == 0) out[y] = gelu(a) * c;
    }
  } else if (t.y < p[3] + p[4] * p[6]) {
    uint ty = t.y - p[3];
    uint k = p[5], P = p[6], words = k / 8, grp = k / 64;
    uint g = ty / P, part = ty % P;
    const device uint *row = wd + g * words;
    float acc = 0;
    for (uint i = t.x + 32 * part; i < words; i += 32 * P) {
      uint v = row[i];
      float4 y0 = ld4(yd + i * 8), y1 = ld4(yd + i * 8 + 4);
      float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
      acc += bf(sd[g * grp + i / 8]) * d + bf(bd[g * grp + i / 8]) * (sum4(y0) + sum4(y1));
    }
    acc = simd_sum(acc);
    if (t.x == 0) parts[ty] = acc;
  } else {
    bool in = t.x < p[2];
    float v = in ? wt[t.x] : -INFINITY;
    float m = simd_max(v);
    float ex = in ? exp(v - m) : 0.0f;
    float sum = simd_sum(ex);
    if (in) wt[t.x] = ex / sum * bf(pes[idx[t.x]]);
  }
}
// xdown with a row's experts over p[3] SIMD groups, a part each
// (XO_MOE_XR's ones digit, 2 or 4; more rows a group, the first
// form of this, was slower at every count: step 87)
kernel void xdownr(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                   device const float *ff [[buffer(3)]], device const uint *idx [[buffer(4)]],
                   device const float *wt [[buffer(5)]], device float *out [[buffer(6)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint k = p[1], words = k / 8, grp = k / 64;
  uint g = t.y / p[3];
  float acc = 0;
  for (uint j = t.y % p[3]; j < p[2]; j += p[3]) {
    uint row = idx[j] * p[0] + g;
    acc += wt[j] * qdot(w + row * words, s + row * grp, b + row * grp, ff + j * k, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}
// p: xmlp's rows, k, eps, top_k; its row count; qlinp's rows, k, parts
kernel void xmd(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                device const float *ys [[buffer(6)]], device const uint *idx [[buffer(7)]], device float *out [[buffer(8)]],
                device const ushort *nw [[buffer(9)]], device const uint *wd [[buffer(10)]], device const ushort *sd [[buffer(11)]],
                device const ushort *bd [[buffer(12)]], device const float *yd [[buffer(13)]], device float *parts [[buffer(14)]],
                constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (t.y < p[4]) {
    uint rows = p[0], k = p[1], words = k / 8, grp = k / 64;
    uint row = idx[t.y / rows] * rows + t.y % rows;
    const device float *y = ys;
    float r = rsqrt(simd_sum(sq(y, k, t.x)) / float(k) + as_type<float>(p[2]));
    float a = simd_sum(qndot(wg + row * words, sg + row * grp, bg + row * grp, y, nw, words, t.x)) * r;
    float c = simd_sum(qndot(wu + row * words, su + row * grp, bu + row * grp, y, nw, words, t.x)) * r;
    if (t.x == 0) out[t.y] = gelu(a) * c;
  } else {
    uint ty = t.y - p[4];
    uint rows = p[5], k = p[6], P = p[7], words = k / 8, grp = k / 64;
    uint g = ty / P, part = ty % P;
    const device uint *row = wd + g * words;
    float acc = 0;
    for (uint i = t.x + 32 * part; i < words; i += 32 * P) {
      uint v = row[i];
      float4 y0 = ld4(yd + i * 8), y1 = ld4(yd + i * 8 + 4);
      float d = dot4(nib4(v), y0) + dot4(nib4(v >> 16), y1);
      acc += bf(sd[g * grp + i / 8]) * d + bf(bd[g * grp + i / 8]) * (sum4(y0) + sum4(y1));
    }
    acc = simd_sum(acc);
    if (t.x == 0) parts[ty] = acc;
  }
}
// xdown with soft8's weights made in each thread from the ranked
// scores (wt holds rank32's values, the largest first): no soft8 run
kernel void xdowns(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]], device const ushort *b [[buffer(2)]],
                   device const float *ff [[buffer(3)]], device const uint *idx [[buffer(4)]],
                   device const float *wt [[buffer(5)]], device float *out [[buffer(6)]],
                   device const ushort *pes [[buffer(7)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], words = k / 8, grp = k / 64, g = t.y % rows;
  float ex[16];
  float sum = 0, top = wt[0];
  for (uint j = 0; j < p[2]; j++) { ex[j] = exp(wt[j] - top); sum += ex[j]; }
  float acc = 0;
  for (uint j = 0; j < p[2]; j++) {
    uint row = idx[j] * rows + g;
    acc += ex[j] / sum * bf(pes[idx[j]]) * qdot(w + row * words, s + row * grp, b + row * grp, ff + j * k, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = acc;
}

// mlp8n with `r` rows a SIMD group, and the router's scores in the
// same grid (XO_MOE_MG bit 8): the first p[3] groups are the dense
// gate and up with the residual, as mlp8n; group p[3] + e is expert
// e's score as router8 makes it, on x1 made in place (x + norm(raw)).
// p: rows, k, eps, the dense groups, experts, 1/sqrt(hidden)
template <int T0>
kernel void mlpnr_n(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const float *raw [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  device const uint *rw [[buffer(12)]], device const ushort *rs [[buffer(13)]],
                  device const ushort *rb [[buffer(14)]], device const ushort *rsc [[buffer(15)]],
                  device float *rout [[buffer(16)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint rows = p[0], k = p[1], lane = t.x;
  float eps = as_type<float>(p[2]);
  float r1 = rsqrt(simd_sum(sq(raw, k, lane)) / float(k) + eps);
  float s2 = 0;
  for (uint i = lane * 4; i < k; i += 128) { float4 v = res4(x, raw, na, r1, i); s2 += dot(v, v); }
  float r2 = rsqrt(simd_sum(s2) / float(k) + eps);
  if (t.y >= p[3]) {
    uint e = t.y - p[3], words = k / 4, grp = k / 64;
    float acc = 0;
    for (uint i = lane; i < words; i += 32) {
      uint v = rw[e * words + i];
      float4 q = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24));
      float4 y = res4(x, raw, na, r1, 4 * i) * bf4(rsc + 4 * i);
      uint g = e * grp + i / 16;
      acc += bf(rs[g]) * dot(q, y) + bf(rb[g]) * sum4(y);
    }
    acc = simd_sum(acc);
    if (lane == 0) rout[e] = acc * r2 * as_type<float>(p[5]);
    return;
  }
  uint gy = t.y, g0 = gy * T0;
  if (gy < k / 32) { uint g = gy * 32 + lane; x1[g] = res(x, raw, na, r1, g); }
  float ra[T0] = {0};
  float rbv[T0] = {0};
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
      rbv[r] += bf(sb[gi]) * db + bf(bb[gi]) * sum;
    }
  }
  for (uint r = 0; r < T0; r++) {
    float va = simd_sum(ra[r]), vb = simd_sum(rbv[r]);
    if (lane == 0) out[g0 + r] = gelu(va) * vb;
  }
}
template [[host_name("mlpnr8")]] kernel void mlpnr_n<8>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const float *raw [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  device const uint *rw [[buffer(12)]], device const ushort *rs [[buffer(13)]],
                  device const ushort *rb [[buffer(14)]], device const ushort *rsc [[buffer(15)]],
                  device float *rout [[buffer(16)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlpnr4")]] kernel void mlpnr_n<4>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const float *raw [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  device const uint *rw [[buffer(12)]], device const ushort *rs [[buffer(13)]],
                  device const ushort *rb [[buffer(14)]], device const ushort *rsc [[buffer(15)]],
                  device float *rout [[buffer(16)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlpnr2")]] kernel void mlpnr_n<2>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const float *raw [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  device const uint *rw [[buffer(12)]], device const ushort *rs [[buffer(13)]],
                  device const ushort *rb [[buffer(14)]], device const ushort *rsc [[buffer(15)]],
                  device float *rout [[buffer(16)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);
template [[host_name("mlpnr1")]] kernel void mlpnr_n<1>(device const uint *wa [[buffer(0)]], device const ushort *sa [[buffer(1)]], device const ushort *ba [[buffer(2)]],
                  device const uint *wb [[buffer(3)]], device const ushort *sb [[buffer(4)]], device const ushort *bb [[buffer(5)]],
                  device const float *x [[buffer(6)]], device const float *raw [[buffer(7)]],
                  device const ushort *na [[buffer(8)]], device const ushort *nf [[buffer(9)]],
                  device float *x1 [[buffer(10)]], device float *out [[buffer(11)]],
                  device const uint *rw [[buffer(12)]], device const ushort *rs [[buffer(13)]],
                  device const ushort *rb [[buffer(14)]], device const ushort *rsc [[buffer(15)]],
                  device float *rout [[buffer(16)]],
                  constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0>
kernel void xv_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  if (tg.y >= ptot[p[3]]) return;
  uint r0 = texp[2 * tg.y], ex = texp[2 * tg.y + 1];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xv32")]] kernel void xv_n<32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xv16")]] kernel void xv_n<16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void xvt_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  if (tg.y >= ptot[p[3]]) return;
  uint r0 = texp[2 * tg.y], ex = texp[2 * tg.y + 1];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xv64t")]] kernel void xvt_n<64, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xv32t")]] kernel void xvt_n<32, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0>
kernel void xvh_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  if (tg.y >= ptot[p[3]]) return;
  uint r0 = texp[2 * tg.y], ex = texp[2 * tg.y + 1];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xv64h")]] kernel void xvh_n<64>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xv32h")]] kernel void xvh_n<32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0>
kernel void xvhb_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  if (tg.y >= ptot[p[3]]) return;
  uint r0 = texp[2 * tg.y], ex = texp[2 * tg.y + 1];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xv64hb")]] kernel void xvhb_n<64>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xv32hb")]] kernel void xvhb_n<32>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
static inline ushort tob(float v) { return ushort((as_type<uint>(v) + 0x8000u) >> 16); }
static inline ushort4 tob4(float4 v) { return ushort4((as_type<uint4>(v) + 0x8000u) >> 16); }
// xsoftb8 (XO_MOE_SB8=1; 3, the default, below; task #836): xsoftb2 with 8 rows a threadgroup
// of 256 (p[8]: rows), each lane the same columns in the same order.
// XO_MOE_SB8=2: each lane 4 columns side by side (packed_ushort4), so
// the row's sum adds in another order.
kernel void xsoftb8(device ushort *sc [[buffer(0)]], device float *sums [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 g [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort chunk[1024];
  uint2 t = uint2(lid % 32, g.y * 8 + lid / 32);
  if (t.y >= p[8]) return;
  uint S = p[0], hpg = p[1], blk = p[4] * hpg, pos = p[2] + (t.y % blk) / hpg;
  uint lo = (p[3] > 0 && pos + 1 > p[3]) ? pos + 1 - p[3] : 0;
  uint c0 = lo - p[5], c1 = pos - p[5];
  device ushort *row = sc + t.y * S;
  float m = -INFINITY;
  float sum = 0;
  if (p[9] == 3) {
    // the row's sum in xsoftb2's order: a 128 column chunk's values go
    // through threadgroup memory so each lane adds columns lane, lane +
    // 32, lane + 64, lane + 96 as the scalar loop does.
    threadgroup ushort *ch = chunk + (lid / 32) * 128;
    for (uint c = c0 / 4 * 4 + t.x * 4; c <= c1; c += 128) {
      float4 v = bf4(row + c);
      for (uint q = 0; q < 4; q++) if (c + q >= c0 && c + q <= c1) m = max(m, v[q]);
    }
    m = simd_max(m);
    for (uint c = 0; c < S; c += 128) {
      uint cc = c + t.x * 4;
      if (cc < S) {
        float4 v = bf4(row + cc);
        ushort4 e;
        for (uint q = 0; q < 4; q++) e[q] = (cc + q >= c0 && cc + q <= c1) ? tob(exp(v[q] - m)) : ushort(0);
        *(device packed_ushort4 *)(row + cc) = packed_ushort4(e);
        *(threadgroup packed_ushort4 *)(ch + t.x * 4) = packed_ushort4(e);
      }
      simdgroup_barrier(mem_flags::mem_threadgroup);
      for (uint j = 0; j < 4; j++) if (c + t.x + 32 * j < S) sum += bf(ch[t.x + 32 * j]);
      simdgroup_barrier(mem_flags::mem_threadgroup);
    }
  } else if (p[9] == 2) {
    for (uint c = c0 / 4 * 4 + t.x * 4; c <= c1; c += 128) {
      float4 v = bf4(row + c);
      for (uint q = 0; q < 4; q++) if (c + q >= c0 && c + q <= c1) m = max(m, v[q]);
    }
    m = simd_max(m);
    for (uint c = t.x * 4; c < S; c += 128) {
      float4 v = bf4(row + c);
      ushort4 e;
      for (uint q = 0; q < 4; q++) { e[q] = (c + q >= c0 && c + q <= c1) ? tob(exp(v[q] - m)) : ushort(0); sum += bf(e[q]); }
      *(device packed_ushort4 *)(row + c) = packed_ushort4(e);
    }
  } else {
    for (uint c = c0 + t.x; c <= c1; c += 32) m = max(m, bf(row[c]));
    m = simd_max(m);
    for (uint c = t.x; c < S; c += 32) {
      ushort e = (c >= c0 && c <= c1) ? tob(exp(bf(row[c]) - m)) : ushort(0);
      row[c] = e;
      sum += bf(e);
    }
  }
  sum = simd_sum(sum);
  if (t.x == 0) sums[(t.y / blk) * p[7] + p[6] + t.y % blk] = sum;
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void nscaleb(device const float *x [[buffer(0)]], device const float *r [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device ushort *h [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  h[g] = tob(x[g] * r[g / p[0]] * bf(w[g % p[0]]));
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void reshb(device const float *x [[buffer(0)]], device const float *raw [[buffer(1)]],
                  device const ushort *wa [[buffer(2)]], device const ushort *wf [[buffer(3)]],
                  device const float *r [[buffer(4)]], device float *x1 [[buffer(5)]],
                  device ushort *h [[buffer(6)]], constant uint *p [[buffer(30)]],
                  uint g [[thread_position_in_grid]]) {
  uint tt = g / p[0], j = g % p[0];
  float v = x[g] + raw[g] * r[2 * tt] * bf(wa[j]);
  x1[g] = v;
  h[g] = tob(v * bf(wf[j]) * r[2 * tt + 1]);
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void geglub(device const ushort *a [[buffer(0)]], device const ushort *b [[buffer(1)]],
                   device ushort *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint g [[thread_position_in_grid]]) {
  float4 x = bf4(a + 4 * g);
  float4 y = 0.5f * x * (1.0f + tanh(clamp(0.7978845608028654f * (x + 0.044715f * x * x * x), -15.0f, 15.0f)));
  *(device packed_ushort4 *)(out + 4 * g) = tob4(y * bf4(b + 4 * g));
}
// gmmnbp (XO_MOE_NP=1, task #811): gmmnb with qpermbs in its epilogue:
// each value of the mix (a float, as gmmnb stores it) divided by its
// row's softmax sum and rounded to bfloat at the row's place in
// position order, where qpermbs would put it. p[15]: heads, p[16]: the
// batch's positions, p[17]: the sub-block's first (t0).
kernel void gmmnbp(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                   device ushort *att [[buffer(2)]], device const float *sums [[buffer(3)]],
                   constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, metal::remove_addrspace_t<decltype(mB)>, float>();
  op.run(mA, mB, ct);
  uint hd = p[1], H = p[15], nb = p[16], t0 = p[17], blk = nb * hpg;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (!ct.is_valid_element(i)) continue;
    auto ix = ct.get_multidimensional_index(i);
    uint col = tg.x * 64 + uint(ix[0]), row = r0 + uint(ix[1]);
    if (row >= p[0] || col >= hd) continue;
    uint from = gi * blk + t0 * hpg + row;
    uint t = t0 + row / hpg, h = gi * hpg + row % hpg;
    att[(t * H + h) * hd + col] = tob(ct[i] / sums[from]);
  }
}
// gmmnbs (XO_MOE_ASG=1, task #811): gmmnbp with each simdgroup running
// its own 16 x 32 quarter of the 32 x 64 tile (execution_simdgroup).
kernel void gmmnbs(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                   device ushort *att [[buffer(2)]], device const float *sums [[buffer(3)]],
                   constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(16, 32, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroup> op;
  uint tm = 16 * (sg / 2), tn = 32 * (sg % 2);
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  auto mA = A.slice(0, ty * 32 + tm);
  auto mB = B.slice(tg.x * 64 + tn, 0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, metal::remove_addrspace_t<decltype(mB)>, float>();
  op.run(mA, mB, ct);
  uint hd = p[1], H = p[15], nb = p[16], t0 = p[17], blk = nb * hpg;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (!ct.is_valid_element(i)) continue;
    auto ix = ct.get_multidimensional_index(i);
    uint col = tg.x * 64 + tn + uint(ix[0]), row = r0 + tm + uint(ix[1]);
    if (row >= p[0] || col >= hd) continue;
    uint from = gi * blk + t0 * hpg + row;
    uint t = t0 + row / hpg, h = gi * hpg + row % hpg;
    att[(t * H + h) * hd + col] = tob(ct[i] / sums[from]);
  }
}
// gmmnb2 (XO_MOE_NB2=1, task #833): gmmnbs over 128 of hd a tile (each
// simdgroup 16 x 64), the scores read half as often.
kernel void gmmnb2(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                   device ushort *att [[buffer(2)]], device const float *sums [[buffer(3)]],
                   constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(16, 64, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroup> op;
  uint tm = 16 * (sg / 2), tn = 64 * (sg % 2);
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  auto mA = A.slice(0, ty * 32 + tm);
  auto mB = B.slice(tg.x * 128 + tn, 0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, metal::remove_addrspace_t<decltype(mB)>, float>();
  op.run(mA, mB, ct);
  uint hd = p[1], H = p[15], nb = p[16], t0 = p[17], blk = nb * hpg;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (!ct.is_valid_element(i)) continue;
    auto ix = ct.get_multidimensional_index(i);
    uint col = tg.x * 128 + tn + uint(ix[0]), row = r0 + tm + uint(ix[1]);
    if (row >= p[0] || col >= hd) continue;
    uint from = gi * blk + t0 * hpg + row;
    uint t = t0 + row / hpg, h = gi * hpg + row % hpg;
    att[(t * H + h) * hd + col] = tob(ct[i] / sums[from]);
  }
}
// gmmnb4 (XO_MOE_NB2=2, the default; task #833): gmmnb2 over 256 of hd a tile.
kernel void gmmnb4(device bfloat *a [[buffer(0)]], device bfloat *w [[buffer(1)]],
                   device ushort *att [[buffer(2)]], device const float *sums [[buffer(3)]],
                   constant uint *p [[buffer(30)]],
                   uint3 tg [[threadgroup_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(16, 128, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroup> op;
  uint tm = 16 * (sg / 2), tn = 128 * (sg % 2);
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  auto mA = A.slice(0, ty * 32 + tm);
  auto mB = B.slice(tg.x * 256 + tn, 0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mA)>, metal::remove_addrspace_t<decltype(mB)>, float>();
  op.run(mA, mB, ct);
  uint hd = p[1], H = p[15], nb = p[16], t0 = p[17], blk = nb * hpg;
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (!ct.is_valid_element(i)) continue;
    auto ix = ct.get_multidimensional_index(i);
    uint col = tg.x * 256 + tn + uint(ix[0]), row = r0 + tm + uint(ix[1]);
    if (row >= p[0] || col >= hd) continue;
    uint from = gi * blk + t0 * hpg + row;
    uint t = t0 + row / hpg, h = gi * hpg + row % hpg;
    att[(t * H + h) * hd + col] = tob(ct[i] / sums[from]);
  }
}
// xfattb (XO_MOE_FA=1, task #811): the bf16 batch attention in one run
// a tile of 32 query rows of a key head (8 SIMD groups): scores for 64
// keys at a time (rounded to bfloat as gmmfb's), the row's running max
// and sum (online softmax), the exponentials rounded to bfloat into the
// mix, the output divided by the sum and stored in position order (as
// qpermbs). The queries in key head order (xvnt1p). Not the rounding of
// gmmfb, xsoftb2 and gmmnb: a row's exponentials are taken against its
// running max and rescaled. p: rows (positions x heads a key head), hd,
// cols, a key head's queries stride, the cache's stride a key head, the
// first key's offset, tiles a key head, the first position, window,
// lo0, heads a key head, heads, positions.
template <int HD>
kernel void xfattb_n(device bfloat *q [[buffer(0)]], device bfloat *keys [[buffer(1)]],
                     device bfloat *vals [[buffer(2)]], device ushort *att [[buffer(3)]],
                     constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  threadgroup float sS[32 * 64];
  threadgroup ushort sP[32 * 64];
  threadgroup float rm[32], rl[32], rsc[32];
  uint gi = tg.y / p[6], ty = tg.y % p[6];
  uint bb = p[0], hpg = p[10], r0 = ty * 32, r1 = min(r0 + 31, bb - 1);
  uint pmin = p[7] + r0 / hpg, pmax = p[7] + r1 / hpg;
  uint lmin = (p[8] > 0 && pmin + 1 > p[8]) ? pmin + 1 - p[8] : 0;
  uint k0 = lmin > p[9] ? lmin - p[9] : 0;
  uint k1 = min(pmax + 1 - p[9], p[2]);
  if (lid < 32) { rm[lid] = -INFINITY; rl[lid] = 0; rsc[lid] = 1; }
  // (p[13] != 0, exact: the rows' maxima first, then the exponentials
  // against them and each lane's sum over the keys xsoftb2's lane takes,
  // in its order; the sub-block's first key (p[14] positions a
  // sub-block) sets the lanes)
  bool ex = p[13] != 0;
  uint tq = r0 / hpg, sb0 = p[14] > 0 ? (tq / p[14]) * p[14] : 0, pb = p[7] + sb0;
  uint lob = (p[8] > 0 && pb + 1 > p[8]) ? pb + 1 - p[8] : 0;
  float lsum[4] = {0, 0, 0, 0};
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> Q(q + gi * p[3], dextents<int32_t, 2>(HD, bb));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> K(keys + gi * p[4] + p[5], dextents<int32_t, 2>(HD, p[2]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> V(vals + gi * p[4] + p[5], dextents<int32_t, 2>(HD, p[2]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> P((threadgroup bfloat *)sP, dextents<int32_t, 2>(64, 32));
  constexpr auto dqk = matmul2d_descriptor(32, 64, HD, false, true, true);
  matmul2d<dqk, execution_simdgroups<8>> oqk;
  constexpr auto dpv = matmul2d_descriptor(32, HD, 64, false, false, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<dpv, execution_simdgroups<8>> opv;
  auto mQ = Q.slice(0, r0);
  auto mK0 = K.slice(0, 0);
  auto mV0 = V.slice(0, 0);
  auto O = opv.template get_destination_cooperative_tensor<decltype(P), metal::remove_addrspace_t<decltype(mV0)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < O.get_capacity(); ++i) { if (O.is_valid_element(i)) O[i] = 0; }
  if (ex) {
    for (uint kk = k0; kk < k1; kk += 64) {
      auto mK = K.slice(0, kk);
      auto S = oqk.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mQ)>, metal::remove_addrspace_t<decltype(mK)>, float>();
      oqk.run(mQ, mK, S);
      threadgroup_barrier(mem_flags::mem_threadgroup);
      #pragma clang loop unroll(full)
      for (uint16_t i = 0; i < S.get_capacity(); ++i) {
        if (!S.is_valid_element(i)) continue;
        auto ix = S.get_multidimensional_index(i);
        sS[uint(ix[1]) * 64 + uint(ix[0])] = float(bfloat(S[i]));
      }
      threadgroup_barrier(mem_flags::mem_threadgroup);
      for (uint rr = 0; rr < 4; rr++) {
        uint r = sg * 4 + rr, R = r0 + r;
        uint pos = p[7] + R / hpg;
        uint lo = (p[8] > 0 && pos + 1 > p[8]) ? pos + 1 - p[8] : 0;
        float tm = -INFINITY;
        for (uint e = 0; e < 2; e++) {
          uint c = lane + 32 * e, kp = kk + c;
          if (R < bb && kp >= lo && kp <= pos && kp < p[2]) tm = max(tm, sS[r * 64 + c]);
        }
        tm = simd_max(tm);
        if (lane == 0) rm[r] = max(rm[r], tm);
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  for (uint kk = k0; kk < k1; kk += 64) {
    auto mK = K.slice(0, kk);
    auto S = oqk.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(mQ)>, metal::remove_addrspace_t<decltype(mK)>, float>();
    oqk.run(mQ, mK, S);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < S.get_capacity(); ++i) {
      if (!S.is_valid_element(i)) continue;
      auto ix = S.get_multidimensional_index(i);
      sS[uint(ix[1]) * 64 + uint(ix[0])] = float(bfloat(S[i]));
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint rr = 0; rr < 4; rr++) {
      uint r = sg * 4 + rr, R = r0 + r;
      uint pos = p[7] + R / hpg;
      uint lo = (p[8] > 0 && pos + 1 > p[8]) ? pos + 1 - p[8] : 0;
      float sv[2]; bool vis[2]; uint cc[2];
      float tm = -INFINITY;
      for (uint e = 0; e < 2; e++) {
        uint c = ex ? ((lane + lob - kk) & 31) + 32 * e : lane + 32 * e, kp = p[9] + kk + c;
        cc[e] = c;
        vis[e] = R < bb && kp >= lo && kp <= pos && kk + c < p[2];
        sv[e] = sS[r * 64 + c];
        if (vis[e]) tm = max(tm, sv[e]);
      }
      if (ex) {
        float mn = rm[r];
        for (uint e = 0; e < 2; e++) {
          ushort pv = vis[e] ? tob(exp(sv[e] - mn)) : ushort(0);
          sP[r * 64 + cc[e]] = pv;
          lsum[rr] += bf(pv);
        }
      } else {
        tm = simd_max(tm);
        float mo = rm[r], mn = max(mo, tm);
        float scl = (mn == -INFINITY) ? 1.0f : exp(mo - mn);
        float ps = 0;
        for (uint e = 0; e < 2; e++) {
          ushort pv = vis[e] ? tob(exp(sv[e] - mn)) : ushort(0);
          sP[r * 64 + cc[e]] = pv;
          ps += bf(pv);
        }
        ps = simd_sum(ps);
        if (lane == 0) { rl[r] = rl[r] * scl + ps; rm[r] = mn; rsc[r] = scl; }
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    if (!ex) {
      #pragma clang loop unroll(full)
      for (uint16_t i = 0; i < O.get_capacity(); ++i) {
        if (!O.is_valid_element(i)) continue;
        auto ix = O.get_multidimensional_index(i);
        O[i] *= rsc[uint(ix[1])];
      }
    }
    auto mV = V.slice(0, kk);
    opv.run(P, mV, O);
  }
  if (ex) {
    for (uint rr = 0; rr < 4; rr++) {
      float t = simd_sum(lsum[rr]);
      if (lane == 0) rl[sg * 4 + rr] = t;
    }
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  uint H = p[11];
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < O.get_capacity(); ++i) {
    if (!O.is_valid_element(i)) continue;
    auto ix = O.get_multidimensional_index(i);
    uint col = uint(ix[0]), r = uint(ix[1]), R = r0 + r;
    if (R >= bb || col >= HD) continue;
    uint t = R / hpg, h = gi * hpg + R % hpg;
    att[(t * H + h) * HD + col] = tob(O[i] / rl[r]);
  }
}
template [[host_name("xfattb256")]] kernel void xfattb_n<256>(device bfloat *q [[buffer(0)]], device bfloat *keys [[buffer(1)]],
                     device bfloat *vals [[buffer(2)]], device ushort *att [[buffer(3)]],
                     constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
template [[host_name("xfattb512")]] kernel void xfattb_n<512>(device bfloat *q [[buffer(0)]], device bfloat *keys [[buffer(1)]],
                     device bfloat *vals [[buffer(2)]], device ushort *att [[buffer(3)]],
                     constant uint *p [[buffer(30)]],
                     uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                     uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
// xvnt1p (XO_MOE_QP=1, task #811): xvnt1 for the queries of a long
// batch's bf16 attention, its values rounded to bfloat and stored in
// key head order, where qpermfb would put them (p[8]: positions, p[9]:
// heads a key head), so the float queries and qpermfb's pass go away.
kernel void xvnt1p(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device ushort *out [[buffer(2)]], device const float *tab [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], flags = p[3], hf = hd / 2, vecs = p[1], hpg = p[9];
  const device float *v = in + t.y * hd;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  uint tt = t.y / vecs, vh = t.y % vecs;
  device ushort *o = out + ((vh / hpg) * p[8] * hpg + tt * hpg + vh % hpg) * hd;
  for (uint j0 = t.x * 4; j0 < hd; j0 += 128) for (uint q = 0; q < 4; q++) {
    uint j = j0 + q, i = j % hf;
    float val;
    if (flags & 2) {
      float a = v[i] * r, b = v[i + hf] * r;
      if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
      float c = tab[2 * (tt * hf + i)], sn = tab[2 * (tt * hf + i) + 1];
      val = j < hf ? a * c - b * sn : a * sn + b * c;
    } else {
      val = v[j] * r;
      if (flags & 1) val *= bf(w[j]);
    }
    o[j] = tob(val);
  }
}
// xvnt8p (XO_MOE_VN=1, the default; task #833): xvnt1p with 8 vectors a threadgroup of
// 256 (xvnt1p: a threadgroup of 32 a vector), the same arithmetic.
kernel void xvnt8p(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device ushort *out [[buffer(2)]], device const float *tab [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint2 g [[threadgroup_position_in_grid]],
                   uint lid [[thread_index_in_threadgroup]]) {
  uint2 t = uint2(lid % 32, g.y * 8 + lid / 32);
  if (t.y >= p[8] * p[1]) return;
  uint hd = p[0], flags = p[3], hf = hd / 2, vecs = p[1], hpg = p[9];
  const device float *v = in + t.y * hd;
  float r = rsqrt(simd_sum(sq(v, hd, t.x)) / float(hd) + as_type<float>(p[2]));
  uint tt = t.y / vecs, vh = t.y % vecs;
  device ushort *o = out + ((vh / hpg) * p[8] * hpg + tt * hpg + vh % hpg) * hd;
  if (flags == 3 && hf % 4 == 0) {
    // (4 pairs a lane: i and i + hf from the same loads, as below)
    for (uint i0 = t.x * 4; i0 < hf; i0 += 128) {
      float4 a = ld4(v + i0) * r, b = ld4(v + i0 + hf) * r;
      a *= bf4(w + i0); b *= bf4(w + i0 + hf);
      const device float4 *tq = (const device float4 *)(tab + 2 * (tt * hf + i0));
      float4 t0 = tq[0], t1 = tq[1];
      float4 c = float4(t0.x, t0.z, t1.x, t1.z), sn = float4(t0.y, t0.w, t1.y, t1.w);
      // (the scalar loop's contraction: fma(-b, sn, a * c) gave other ids, s357)
      float4 lo = fma(a, c, -(b * sn)), hi = fma(a, sn, b * c);
      *(device packed_ushort4 *)(o + i0) = packed_ushort4(tob(lo.x), tob(lo.y), tob(lo.z), tob(lo.w));
      *(device packed_ushort4 *)(o + i0 + hf) = packed_ushort4(tob(hi.x), tob(hi.y), tob(hi.z), tob(hi.w));
    }
    return;
  }
  for (uint j0 = t.x * 4; j0 < hd; j0 += 128) for (uint q = 0; q < 4; q++) {
    uint j = j0 + q, i = j % hf;
    float val;
    if (flags & 2) {
      float a = v[i] * r, b = v[i + hf] * r;
      if (flags & 1) { a *= bf(w[i]); b *= bf(w[i + hf]); }
      float c = tab[2 * (tt * hf + i)], sn = tab[2 * (tt * hf + i) + 1];
      val = j < hf ? a * c - b * sn : a * sn + b * c;
    } else {
      val = v[j] * r;
      if (flags & 1) val *= bf(w[j]);
    }
    o[j] = tob(val);
  }
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void p4b(device const ushort *in [[buffer(0)]], device float *out [[buffer(1)]],
                constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  out[4 * g] = bf(in[g]); out[4 * g + 1] = 0; out[4 * g + 2] = 0; out[4 * g + 3] = 0;
}
// qperm's way back (p[4] = 1) with a bfloat store: o's input
kernel void qpermb(device const float *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                   constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], H = p[1], G = p[2], hd = p[3], hpg = H / G, d = i % hd, r = i / hd;
  uint t = r / H, h = r % H;
  uint from = (h / hpg) * n * hpg + t * hpg + h % hpg;
  dst[i] = tob(src[from * hd + d]);
}
// xfa, xfb and xfc on the dense down product's bfloat output itself
// (no p4 copy to 4 floats a value in between)
kernel void xfab(device const ushort *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device float *r [[buffer(2)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H; raw2 += t.y * H;
  float s1 = 0, s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 a = bf4(parts + i); s1 += dot(a, a); float4 c = ld4(raw2 + i); s2 += dot(c, c); }
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(s1) / float(H) + eps), r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  if (lane == 0) { r[3 * t.y] = r1; r[3 * t.y + 1] = r2; }
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xfbb(device const ushort *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                 device float *r [[buffer(4)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H; raw2 += t.y * H;
  float r1 = r[3 * t.y], r2 = r[3 * t.y + 1];
  float s3 = 0;
  for (uint i = lane * 4; i < H; i += 128) {
    float4 v = bf4(parts + i) * r1 * bf4(w1 + i) + ld4(raw2 + i) * r2 * bf4(w2 + i);
    s3 += dot(v, v);
  }
  float r3 = rsqrt(simd_sum(s3) / float(H) + as_type<float>(p[1]));
  if (lane == 0) r[3 * t.y + 2] = r3;
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xfcb(device const ushort *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                 device const ushort *w3 [[buffer(4)]], device const float *x1 [[buffer(5)]],
                 device const ushort *scalar [[buffer(6)]], device float *out [[buffer(7)]],
                 device const float *r [[buffer(8)]], constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0], tt = i / H, g = i % H;
  float v = bf(parts[i]) * r[3 * tt] * bf(w1[g]) + raw2[i] * r[3 * tt + 1] * bf(w2[g]);
  out[i] = (x1[i] + v * r[3 * tt + 2] * bf(w3[g])) * bf(scalar[0]);
}
// the same on float values one a place (the exact tiles: no p4 copy)
kernel void xfaf(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device float *r [[buffer(2)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H; raw2 += t.y * H;
  float s1 = 0, s2 = 0;
  for (uint i = lane * 4; i < H; i += 128) { float4 a = ld4(parts + i); s1 += dot(a, a); float4 c = ld4(raw2 + i); s2 += dot(c, c); }
  float eps = as_type<float>(p[1]);
  float r1 = rsqrt(simd_sum(s1) / float(H) + eps), r2 = rsqrt(simd_sum(s2) / float(H) + eps);
  if (lane == 0) { r[3 * t.y] = r1; r[3 * t.y + 1] = r2; }
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xfbf(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                 device float *r [[buffer(4)]], constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint H = p[0], lane = t.x;
  parts += t.y * H; raw2 += t.y * H;
  float r1 = r[3 * t.y], r2 = r[3 * t.y + 1];
  float s3 = 0;
  for (uint i = lane * 4; i < H; i += 128) {
    float4 v = ld4(parts + i) * r1 * bf4(w1 + i) + ld4(raw2 + i) * r2 * bf4(w2 + i);
    s3 += dot(v, v);
  }
  float r3 = rsqrt(simd_sum(s3) / float(H) + as_type<float>(p[1]));
  if (lane == 0) r[3 * t.y + 2] = r3;
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xfcf(device const float *parts [[buffer(0)]], device const float *raw2 [[buffer(1)]],
                 device const ushort *w1 [[buffer(2)]], device const ushort *w2 [[buffer(3)]],
                 device const ushort *w3 [[buffer(4)]], device const float *x1 [[buffer(5)]],
                 device const ushort *scalar [[buffer(6)]], device float *out [[buffer(7)]],
                 device const float *r [[buffer(8)]], constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint H = p[0], tt = i / H, g = i % H;
  float v = parts[i] * r[3 * tt] * bf(w1[g]) + raw2[i] * r[3 * tt + 1] * bf(w2[g]);
  out[i] = (x1[i] + v * r[3 * tt + 2] * bf(w3[g])) * bf(scalar[0]);
}
// qperm's way out (p[4] = 0) with a bfloat store, and xsoft on
// bfloat scores: the batch attention's queries and scores in 2 bytes
kernel void qpermfb(device const float *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], H = p[1], G = p[2], hd = p[3], hpg = H / G, d = i % hd, r = i / hd;
  uint g = r / (n * hpg), rem = r % (n * hpg);
  uint from = (rem / hpg) * H + g * hpg + rem % hpg;
  dst[i] = tob(src[from * hd + d]);
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xsoftb(device ushort *sc [[buffer(0)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hpg = p[1], blk = p[4] * hpg, pos = p[2] + (t.y % blk) / hpg;
  uint lo = (p[3] > 0 && pos + 1 > p[3]) ? pos + 1 - p[3] : 0;
  uint c0 = lo - p[5], c1 = pos - p[5];
  device ushort *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = c0 + t.x; c <= c1; c += 32) m = max(m, bf(row[c]));
  m = simd_max(m);
  float sum = 0;
  for (uint c = c0 + t.x; c <= c1; c += 32) sum += exp(bf(row[c]) - m);
  sum = simd_sum(sum);
  for (uint c = t.x; c < S; c += 32) row[c] = (c >= c0 && c <= c1) ? tob(exp(bf(row[c]) - m) / sum) : ushort(0);
}
// xsoftb in two passes over a row for three: the largest, then
// exp(x - largest) left in the row unscaled with its sum in
// sums[p[7] * (row's key head) + p[6] + (row in the head)]; qpermbs
// (qpermb with the row's sum divided out) scales the mix after.
kernel void xsoftb2(device ushort *sc [[buffer(0)]], device float *sums [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint S = p[0], hpg = p[1], blk = p[4] * hpg, pos = p[2] + (t.y % blk) / hpg;
  uint lo = (p[3] > 0 && pos + 1 > p[3]) ? pos + 1 - p[3] : 0;
  uint c0 = lo - p[5], c1 = pos - p[5];
  device ushort *row = sc + t.y * S;
  float m = -INFINITY;
  for (uint c = c0 + t.x; c <= c1; c += 32) m = max(m, bf(row[c]));
  m = simd_max(m);
  float sum = 0;
  for (uint c = t.x; c < S; c += 32) {
    ushort e = (c >= c0 && c <= c1) ? tob(exp(bf(row[c]) - m)) : ushort(0);
    row[c] = e;
    sum += bf(e);
  }
  sum = simd_sum(sum);
  if (t.x == 0) sums[(t.y / blk) * p[7] + p[6] + t.y % blk] = sum;
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void qpermbs(device const float *src [[buffer(0)]], device ushort *dst [[buffer(1)]],
                    device const float *sums [[buffer(2)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint n = p[0], H = p[1], G = p[2], hd = p[3], hpg = H / G, d = i % hd, r = i / hd;
  uint t = r / H, h = r % H;
  uint from = (h / hpg) * n * hpg + t * hpg + h % hpg;
  dst[i] = tob(src[from * hd + d] / sums[from]);
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xgatherb(device const float *hb [[buffer(0)]], device const uint *inv [[buffer(1)]],
                     device ushort *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint g [[thread_position_in_grid]]) {
  uint q = p[0] / 4, pr = g / q, j = g % q;
  *(device packed_ushort4 *)(out + inv[pr] * p[0] + 4 * j) = tob4(ld4(hb + (pr / p[1]) * p[0] + 4 * j));
}
// The batch path's values in 2 bytes (XO_MOE_W bit 32768, with bit
// 8192, from 512 positions): what the products read and write as
// bfloat (the tile makes 70 TFLOPS that way for 58, and the passes
// between them move half the bytes). The same arithmetic as nscale,
// resh, geglu, p4, xgather and xcomb, rounded to bfloat on a store.
kernel void xcombb(device const ushort *d [[buffer(0)]], device const uint *inv [[buffer(1)]],
                   device const float *wt [[buffer(2)]], device float *out [[buffer(3)]],
                   constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint q = p[0] / 4, tt = g / q, c = g % q;
  float4 acc = 0;
  for (uint j = 0; j < p[1]; j++) { uint at = tt * p[1] + j; acc += wt[at] * bf4(d + inv[at] * p[0] + 4 * c); }
  *(device packed_float4 *)(out + 4 * g) = acc;
}

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0>
kernel void xqmmhb_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  if (tg.y * T0 >= ptot[0]) return;
  uint r0 = tg.y * T0, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xqmm64hb")]] kernel void xqmmhb_n<64>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmm32hb")]] kernel void xqmmhb_n<32>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// xqmm64hg (XO_MOE_GU=2, task #811): the experts' up product, xqmm64hb,
// with geglub in its epilogue: the gate's finished tile (g_a, bfloat, the
// same layout) loaded into a second cooperative tensor, gelu of it times
// the up's, rounded as tob, stored to g_ff. One W tile, as xqmm64hb.
kernel void xqmm64hg(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device bfloat *gin [[buffer(7)]],
                constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  if (tg.y * 64 >= ptot[0]) return;
  uint r0 = tg.y * 64, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> G(gin, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto mG = G.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  auto cg = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  cg.load(mG);
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) {
    if (ct.is_valid_element(i)) {
      float x = float(cg[i]);
      float y = 0.5f * x * (1.0f + tanh(clamp(0.7978845608028654f * (x + 0.044715f * x * x * x), -15.0f, 15.0f)));
      ct[i] = as_type<bfloat>(tob(y * float(ct[i])));
    }
  }
  ct.store(mC);
}
// xqmm64gu (XO_MOE_GU=1, task #811): the experts' gate and up products
// in one run, two W tiles a step and two accumulators over the same A
// tile, with geglub's arithmetic in the epilogue (gelu of the gate's
// bfloat times the up's, rounded as tob): no g_a, g_b or geglub pass.
kernel void xqmm64gu(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device const uint *w2 [[buffer(4)]], device const ushort *s2 [[buffer(5)]],
                device const ushort *b2 [[buffer(6)]], device bfloat *c [[buffer(7)]],
                device const uint *texp [[buffer(8)]], device const uint *ptot [[buffer(9)]],
                constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[2 * 64 * 64];
  if (tg.y * 64 >= ptot[0]) return;
  uint r0 = tg.y * 64, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> BG((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> BU((threadgroup bfloat *)(wt + 64 * 64), dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto cg = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(BG)>, bfloat>();
  auto cu = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(BU)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < cg.get_capacity(); ++i) { if (cg.is_valid_element(i)) { cg[i] = 0; cu[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint at = (wrow0 + r) * (k / 8) + kk / 8 + wc;
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      uint v = w[at], v2 = w2[at];
      float sc = bf(s[grp]), bi = bf(b[grp]), sc2 = bf(s2[grp]), bi2 = bf(b2[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
      threadgroup packed_ushort4 *o2 = (threadgroup packed_ushort4 *)(wt + 64 * 64 + r * 64 + wc * 8);
      o2[0] = ushort4((as_type<uint4>(nib4(v2) * sc2 + bi2) + 0x8000u) >> 16);
      o2[1] = ushort4((as_type<uint4>(nib4(v2 >> 16) * sc2 + bi2) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, BG, cg);
    op.run(mA, BU, cu);
  }
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < cg.get_capacity(); ++i) {
    if (cg.is_valid_element(i)) {
      float x = float(cg[i]);
      float y = 0.5f * x * (1.0f + tanh(clamp(0.7978845608028654f * (x + 0.044715f * x * x * x), -15.0f, 15.0f)));
      cg[i] = as_type<bfloat>(tob(y * float(cu[i])));
    }
  }
  cg.store(mC);
}
// xqmm64h2 (XO_MOE_W2=1, task #811): xqmm64hb over two tiles of 64
// positions a group (tiles 2y and 2y+1): when both are one expert's, a W
// tile is unpacked once for both; else the second's W is unpacked after
// the first's product. Each tile's arithmetic is xqmm64hb's.
static inline void xw_unpack(threadgroup ushort *wt, device const uint *w, device const ushort *s,
                             device const ushort *b, uint wrow0, uint k, uint kk, uint lid) {
  for (uint q = 0; q < 4; q++) {
    uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
    uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
    uint grp = (wrow0 + r) * (k / 64) + kk / 64;
    float sc = bf(s[grp]), bi = bf(b[grp]);
    threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
    o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
    o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
  }
}
kernel void xqmm64h2(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint r0 = t0 * 64, r1 = r0 + 64;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto a0 = A.slice(0, r0);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpack(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    op.run(m0, B, c0);
    if (two) {
      if (!same) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        xw_unpack(wt, w, s, b, e1 * p[1] + row0, k, kk, lid);
        threadgroup_barrier(mem_flags::mem_threadgroup);
      }
      auto m1 = A.slice(kk, r1);
      op.run(m1, B, c1);
    }
  }
  auto o0 = C.slice(row0, r0);
  c0.store(o0);
  if (two) { auto o1 = C.slice(row0, r1); c1.store(o1); }
}
// xqmm64h5 (XO_MOE_W2=5, task #811): xqmm64h2 where a tile whose
// expert's rows end in its first 32 (poff + cnt) runs a 32 row product
// on the same W tile: half the padded work of an expert's tail.
kernel void xqmm64h5(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device const uint *poff [[buffer(7)]],
                device const uint *cnt [[buffer(8)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint r0 = t0 * 64, r1 = r0 + 64;
  bool h0 = poff[e0] + cnt[e0] <= r0 + 32;
  bool h1 = poff[e1] + cnt[e1] <= r1 + 32;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  constexpr auto dsh = matmul2d_descriptor(32, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  matmul2d<dsh, execution_simdgroups<4>> oph;
  auto a0 = A.slice(0, r0);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto d0 = oph.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto d1 = oph.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < d0.get_capacity(); ++i) { if (d0.is_valid_element(i)) { d0[i] = 0; d1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpack(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    if (h0) oph.run(m0, B, d0); else op.run(m0, B, c0);
    if (two) {
      if (!same) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        xw_unpack(wt, w, s, b, e1 * p[1] + row0, k, kk, lid);
        threadgroup_barrier(mem_flags::mem_threadgroup);
      }
      auto m1 = A.slice(kk, r1);
      if (h1) oph.run(m1, B, d1); else op.run(m1, B, c1);
    }
  }
  auto o0 = C.slice(row0, r0);
  if (h0) d0.store(o0); else c0.store(o0);
  if (two) { auto o1 = C.slice(row0, r1); if (h1) d1.store(o1); else c1.store(o1); }
}
// xqmm64h7 (XO_MOE_W2=7, task #811): xqmm64h5 with the W tile's rows
// 72 wide (mlx's BK + 8 padding against bank conflicts); same arithmetic.
static inline void xw_unpackp(threadgroup ushort *wt, device const uint *w, device const ushort *s,
                             device const ushort *b, uint wrow0, uint k, uint kk, uint lid) {
  for (uint q = 0; q < 4; q++) {
    uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
    uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
    uint grp = (wrow0 + r) * (k / 64) + kk / 64;
    float sc = bf(s[grp]), bi = bf(b[grp]);
    threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 72 + wc * 8);
    o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
    o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
  }
}
kernel void xqmm64h7(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device const uint *poff [[buffer(7)]],
                device const uint *cnt [[buffer(8)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 72];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint r0 = t0 * 64, r1 = r0 + 64;
  bool h0 = poff[e0] + cnt[e0] <= r0 + 32;
  bool h1 = poff[e1] + cnt[e1] <= r1 + 32;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  constexpr auto dsh = matmul2d_descriptor(32, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  matmul2d<dsh, execution_simdgroups<4>> oph;
  auto a0 = A.slice(0, r0);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto d0 = oph.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  auto d1 = oph.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < d0.get_capacity(); ++i) { if (d0.is_valid_element(i)) { d0[i] = 0; d1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpackp(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    if (h0) oph.run(m0, B, d0); else op.run(m0, B, c0);
    if (two) {
      if (!same) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        xw_unpackp(wt, w, s, b, e1 * p[1] + row0, k, kk, lid);
        threadgroup_barrier(mem_flags::mem_threadgroup);
      }
      auto m1 = A.slice(kk, r1);
      if (h1) oph.run(m1, B, d1); else op.run(m1, B, c1);
    }
  }
  auto o0 = C.slice(row0, r0);
  if (h0) d0.store(o0); else c0.store(o0);
  if (two) { auto o1 = C.slice(row0, r1); if (h1) d1.store(o1); else c1.store(o1); }
}
// xqmm64h8 (XO_MOE_W2=8, task #811): xqmm64h7 with each simdgroup
// running its own 32 x 32 quarter (execution_simdgroup, as mlx's NAX
// tiles); a simdgroup whose 32 rows are past the expert's end skips.
kernel void xqmm64h8(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device const uint *poff [[buffer(7)]],
                device const uint *cnt [[buffer(8)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 72];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint tm = 32 * (sg / 2), tn = 32 * (sg % 2);
  uint r0 = t0 * 64 + tm, r1 = r0 + 64;
  bool v0 = poff[e0] + cnt[e0] > r0;
  bool v1 = two && poff[e1] + cnt[e1] > r1;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 32, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto a0 = A.slice(0, r0);
  auto bq = B.slice(0, tn);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpackp(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    if (v0) op.run(m0, bq, c0);
    if (two) {
      if (!same) {
        threadgroup_barrier(mem_flags::mem_threadgroup);
        xw_unpackp(wt, w, s, b, e1 * p[1] + row0, k, kk, lid);
        threadgroup_barrier(mem_flags::mem_threadgroup);
      }
      auto m1 = A.slice(kk, r1);
      if (v1) op.run(m1, bq, c1);
    }
  }
  if (v0) { auto o0 = C.slice(row0 + tn, r0); c0.store(o0); }
  if (v1) { auto o1 = C.slice(row0 + tn, r1); c1.store(o1); }
}
// xqmm64ha (XO_MOE_W2=10, task #811): xqmm64h8 with a W tile for each of
// its two experts, both unpacked between one pair of barriers a step.
kernel void xqmm64ha(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device const uint *poff [[buffer(7)]],
                device const uint *cnt [[buffer(8)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup ushort wt[2 * 64 * 72];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint tm = 32 * (sg / 2), tn = 32 * (sg % 2);
  uint r0 = t0 * 64 + tm, r1 = r0 + 64;
  bool v0 = poff[e0] + cnt[e0] > r0;
  bool v1 = two && poff[e1] + cnt[e1] > r1;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B1((threadgroup bfloat *)(wt + (same ? 0 : 64 * 72)), dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  auto bq1 = B1.slice(0, tn);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 32, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto a0 = A.slice(0, r0);
  auto bq = B.slice(0, tn);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpackp(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    if (two && !same) xw_unpackp(wt + 64 * 72, w, s, b, e1 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    if (v0) op.run(m0, bq, c0);
    auto m1 = A.slice(kk, r1);
    if (v1) op.run(m1, bq1, c1);
  }
  if (v0) { auto o0 = C.slice(row0 + tn, r0); c0.store(o0); }
  if (v1) { auto o1 = C.slice(row0 + tn, r1); c1.store(o1); }
}
// xqmm64hau (XO_MOE_UQ=1, the default; task #861): xqmm64ha with xw_unpackq: a
// thread's 4 words are one row's, so its scale and bias are read once.
// The same arithmetic.
static inline void xw_unpackq(threadgroup ushort *wt, device const uint *w, device const ushort *s,
                             device const ushort *b, uint wrow0, uint k, uint kk, uint lid) {
  uint r = lid / 2, wc0 = (lid % 2) * 4;
  uint grp = (wrow0 + r) * (k / 64) + kk / 64;
  float sc = bf(s[grp]), bi = bf(b[grp]);
  uint4 v = *(device const packed_uint4 *)(w + (wrow0 + r) * (k / 8) + kk / 8 + wc0);
  threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 72 + wc0 * 8);
  o[0] = ushort4((as_type<uint4>(nib4(v.x) * sc + bi) + 0x8000u) >> 16);
  o[1] = ushort4((as_type<uint4>(nib4(v.x >> 16) * sc + bi) + 0x8000u) >> 16);
  o[2] = ushort4((as_type<uint4>(nib4(v.y) * sc + bi) + 0x8000u) >> 16);
  o[3] = ushort4((as_type<uint4>(nib4(v.y >> 16) * sc + bi) + 0x8000u) >> 16);
  o[4] = ushort4((as_type<uint4>(nib4(v.z) * sc + bi) + 0x8000u) >> 16);
  o[5] = ushort4((as_type<uint4>(nib4(v.z >> 16) * sc + bi) + 0x8000u) >> 16);
  o[6] = ushort4((as_type<uint4>(nib4(v.w) * sc + bi) + 0x8000u) >> 16);
  o[7] = ushort4((as_type<uint4>(nib4(v.w >> 16) * sc + bi) + 0x8000u) >> 16);
}
kernel void xqmm64hau(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], device const uint *poff [[buffer(7)]],
                device const uint *cnt [[buffer(8)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup ushort wt[2 * 64 * 72];
  uint t0 = tg.y * 2;
  if (t0 * 64 >= ptot[0]) return;
  bool two = (t0 + 1) * 64 < ptot[0];
  uint e0 = texp[t0], e1 = two ? texp[t0 + 1] : e0;
  bool same = e0 == e1;
  uint tm = 32 * (sg / 2), tn = 32 * (sg % 2);
  uint r0 = t0 * 64 + tm, r1 = r0 + 64;
  bool v0 = poff[e0] + cnt[e0] > r0;
  bool v1 = two && poff[e1] + cnt[e1] > r1;
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B1((threadgroup bfloat *)(wt + (same ? 0 : 64 * 72)), dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  auto bq1 = B1.slice(0, tn);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 32, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  auto a0 = A.slice(0, r0);
  auto bq = B.slice(0, tn);
  auto c0 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  auto c1 = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < c0.get_capacity(); ++i) { if (c0.is_valid_element(i)) { c0[i] = 0; c1[i] = 0; } }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    xw_unpackq(wt, w, s, b, e0 * p[1] + row0, k, kk, lid);
    if (two && !same) xw_unpackq(wt + 64 * 72, w, s, b, e1 * p[1] + row0, k, kk, lid);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto m0 = A.slice(kk, r0);
    if (v0) op.run(m0, bq, c0);
    auto m1 = A.slice(kk, r1);
    if (v1) op.run(m1, bq1, c1);
  }
  if (v0) { auto o0 = C.slice(row0 + tn, r0); c0.store(o0); }
  if (v1) { auto o1 = C.slice(row0 + tn, r1); c1.store(o1); }
}
// xqmm64hd (XO_MOE_DB=1, task #811): xqmm64hb with two W tiles: the
// next step's 4 bit words read before this step's product and unpacked
// into the other tile after it, one barrier a step. The same arithmetic.
kernel void xqmm64hd(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[2 * 64 * 64];
  if (tg.y * 64 >= ptot[0]) return;
  uint r0 = tg.y * 64, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B0((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B1((threadgroup bfloat *)(wt + 64 * 64), dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B0)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  uint v[4]; float sc[4], bi[4];
  uint r_[4], wc_[4];
  for (uint q = 0; q < 4; q++) { uint wi = lid * 4 + q; r_[q] = wi / 8; wc_[q] = wi % 8; }
  for (uint q = 0; q < 4; q++) {
    uint r = r_[q], grp = (wrow0 + r) * (k / 64);
    v[q] = w[(wrow0 + r) * (k / 8) + wc_[q]]; sc[q] = bf(s[grp]); bi[q] = bf(b[grp]);
  }
  for (uint q = 0; q < 4; q++) {
    threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r_[q] * 64 + wc_[q] * 8);
    o[0] = ushort4((as_type<uint4>(nib4(v[q]) * sc[q] + bi[q]) + 0x8000u) >> 16);
    o[1] = ushort4((as_type<uint4>(nib4(v[q] >> 16) * sc[q] + bi[q]) + 0x8000u) >> 16);
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  for (uint kk = 0; kk < k; kk += 64) {
    uint cur = (kk / 64) & 1;
    bool more = kk + 64 < k;
    if (more) {
      for (uint q = 0; q < 4; q++) {
        uint r = r_[q], grp = (wrow0 + r) * (k / 64) + kk / 64 + 1;
        v[q] = w[(wrow0 + r) * (k / 8) + (kk + 64) / 8 + wc_[q]]; sc[q] = bf(s[grp]); bi[q] = bf(b[grp]);
      }
    }
    auto mA = A.slice(kk, r0);
    if (cur == 0) op.run(mA, B0, ct); else op.run(mA, B1, ct);
    if (more) {
      threadgroup ushort *nt = wt + (cur ^ 1) * 64 * 64;
      for (uint q = 0; q < 4; q++) {
        threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(nt + r_[q] * 64 + wc_[q] * 8);
        o[0] = ushort4((as_type<uint4>(nib4(v[q]) * sc[q] + bi[q]) + 0x8000u) >> 16);
        o[1] = ushort4((as_type<uint4>(nib4(v[q] >> 16) * sc[q] + bi[q]) + 0x8000u) >> 16);
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
  }
  ct.store(mC);
}

// The router for a long batch as a tile product (router8b is a SIMD
// group a position and expert: 4 million threads a layer at 1024
// positions for a third of a million products a position): W's 8 bit
// values unpacked a tile of 64 rows and 64 columns, 64 positions a
// tile, exact float (the picks rest on it). The input is the normed
// state times the router's scale (nscale), the output times
// 1/sqrt(hidden) (rsk). rank8: the top_k of a position in one SIMD
// group, in rank32's order (higher score, then lower index).
kernel void rq8(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(64, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<8>> op;
  auto mC = C.slice(row0, tg.y * 64);
  auto a0 = A.slice(0, tg.y * 64);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 16, wc = wi % 16;
      uint v = w[(row0 + r) * (k / 4) + kk / 4 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 4);
      o[0] = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24)) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 64);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
// rq8t (XO_MOE_RQ=1, task #811): rq8 over 32 positions a tile and 4
// SIMD groups (rq8: 64 and 8, 80 threadgroups at 2560 positions).
kernel void rq8t(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
      uint v = w[(row0 + r) * (k / 4) + kk / 4 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 4);
      o[0] = float4(float(v & 255u), float((v >> 8) & 255u), float((v >> 16) & 255u), float(v >> 24)) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 32);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
// The rotary angles of a batch once, not a value a layer: xvapply
// takes pow, cos and sin for every value of every query and key in
// every layer (129 million of each for 700 positions). xrtab: cos
// and sin for position p[1] + t and pair i of p[0] / 2 (p[2] the
// rotated width, p[3] theta); xvapplyt reads them.
kernel void xrtab(device float *tab [[buffer(0)]], constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  uint hd = p[0], hf = hd / 2, tt = g / hf, i = g % hf;
  uint pos = p[1] + tt;
  float ang = (2 * i < p[2]) ? float(pos) * pow(as_type<float>(p[3]), -2.0f * float(i) / float(hd)) : 0.0f;
  tab[2 * g] = cos(ang); tab[2 * g + 1] = sin(ang);
}
// The router for a long batch as a tile product (router8b is a SIMD
// group a position and expert: 4 million threads a layer at 1024
// positions for a third of a million products a position): W's 8 bit
// values unpacked a tile of 64 rows and 64 columns, 64 positions a
// tile, exact float (the picks rest on it). The input is the normed
// state times the router's scale (nscale), the output times
// 1/sqrt(hidden) (rsk). rank8: the top_k of a position in one SIMD
// group, in rank32's order (higher score, then lower index).
kernel void xvapplyt(device const float *in [[buffer(0)]], device const ushort *w [[buffer(1)]],
                   device const float *rs [[buffer(2)]], device float *out [[buffer(3)]],
                   device const float *tab [[buffer(4)]],
                   device KVT *kout [[buffer(5)]],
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
    float c = tab[2 * (tt * hf + i)], sn = tab[2 * (tt * hf + i) + 1];
    val = j < hf ? a * c - b * sn : a * sn + b * c;
  } else {
    val = v[j] * r;
    if (flags & 1) val *= bf(w[j]);
  }
  if (flags & 4) kvs(kout + ((e / hd) * p[7] + pos) * hd + j, val); else out[g] = val;
}
// The router for a long batch as a tile product (router8b is a SIMD
// group a position and expert: 4 million threads a layer at 1024
// positions for a third of a million products a position): W's 8 bit
// values unpacked a tile of 64 rows and 64 columns, 64 positions a
// tile, exact float (the picks rest on it). The input is the normed
// state times the router's scale (nscale), the output times
// 1/sqrt(hidden) (rsk). rank8: the top_k of a position in one SIMD
// group, in rank32's order (higher score, then lower index).
kernel void rsk(device float *x [[buffer(0)]], constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  x[g] *= as_type<float>(p[0]);
}
// p: experts, top_k
kernel void rank8(device const float *score [[buffer(0)]], device uint *idx [[buffer(1)]],
                  device float *wt [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  const device float *sc = score + t.y * p[0];
  uint taken = 0;
  for (uint r = 0; r < p[1]; r++) {
    float v = -INFINITY; uint at = 0xffffffffu;
    for (uint j = 0; t.x + 32 * j < p[0]; j++) {
      uint e = t.x + 32 * j;
      if (((taken >> j) & 1u) == 0 && (at == 0xffffffffu || sc[e] > v)) { v = sc[e]; at = e; }
    }
    float m = simd_max(v);
    uint win = simd_min((at != 0xffffffffu && v == m) ? at : 0xffffffffu);
    if (win == at && at != 0xffffffffu) taken |= 1u << (at / 32);
    if (t.x == 0) { idx[t.y * p[1] + r] = win; wt[t.y * p[1] + r] = m; }
  }
}
// llama.xo's matmul2d kernel with a tile of `m` positions (its own is
// 32): one position's attention has 2 or 8 query rows a key head.
kernel void pmmfr(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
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
// llama.xo's matmul2d kernel with a tile of `m` positions (its own is
// 32): one position's attention has 2 or 8 query rows a key head.
kernel void pmmnr(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 32);
  op.run(mA, mB, mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmf(device float *a [[buffer(0)]], device KVB *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[1]) : p[1];
  if (p[14] != 0 && (tg.x * 64 >= k1 || tg.x * 64 + 64 <= k0)) return;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device KVB, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmn(device float *a [[buffer(0)]], device KVB *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device KVB, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmfr(device float *a [[buffer(0)]], device KVB *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, true, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[1]) : p[1];
  if (p[14] != 0 && (tg.x * 64 >= k1 || tg.x * 64 + 64 <= k0)) return;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device KVB, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void gmmnr(device float *a [[buffer(0)]], device KVB *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  uint gi = tg.y / p[9], ty = tg.y % p[9];
  constexpr auto desc = matmul2d_descriptor(32, 64, static_cast<int>(dynamic_extent), false, false, true);
  matmul2d<desc, execution_simdgroups<4>> op;
  uint r0 = ty * 32, r1 = min(r0 + 31, p[0] - 1), hpg = max(p[13], 1u);
  uint pmin = p[10] + r0 / hpg, pmax = p[10] + r1 / hpg;
  uint lmin = (p[11] > 0 && pmin + 1 > p[11]) ? pmin + 1 - p[11] : 0;
  uint k0 = (p[14] != 0 && lmin > p[12]) ? lmin - p[12] : 0;
  uint k1 = (p[14] != 0) ? min(pmax + 1 - p[12], p[2]) : p[2];
  int kn = int(k1) - int(k0);
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[7] + gi * p[4] + k0, dextents<int32_t, 2>(kn, p[0]), array<int32_t, 2>{1, int(p[2])});
  tensor<device KVB, dextents<int32_t, 2>, tensor_inline> B(w + p[8] + gi * p[5] + k0 * p[1], dextents<int32_t, 2>(p[1], kn));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[6] + gi * p[3], dextents<int32_t, 2>(p[1], p[0]));
  auto mA = A.slice(0, ty * 32);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, ty * 32);
  op.run(mA, mB, mC);
}

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void xqmm_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  if (tg.y * T0 >= ptot[0]) return;
  uint r0 = tg.y * T0, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xqmm32")]] kernel void xqmm_n<32, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmm")]] kernel void xqmm_n<16, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmm64")]] kernel void xqmm_n<64, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0>
kernel void xqmmh_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  if (tg.y * T0 >= ptot[0]) return;
  uint r0 = tg.y * T0, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xqmm32h")]] kernel void xqmmh_n<32>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmmh")]] kernel void xqmmh_n<16>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmm64h")]] kernel void xqmmh_n<64>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void xqmmt_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  if (tg.y * T0 >= ptot[0]) return;
  uint r0 = tg.y * T0, ex = texp[tg.y];
  uint k = p[2], row0 = tg.x * 64, wrow0 = ex * p[1] + row0;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, r0);
  auto a0 = A.slice(0, r0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(wrow0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (wrow0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("xqmm32t")]] kernel void xqmmt_n<32, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmmt")]] kernel void xqmmt_n<16, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("xqmm64t")]] kernel void xqmmt_n<64, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], device const uint *texp [[buffer(5)]],
                device const uint *ptot [[buffer(6)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void qmmh_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, tg.y * T0);
  auto a0 = A.slice(0, tg.y * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmm16h")]] kernel void qmmh_n<16, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm64h")]] kernel void qmmh_n<64, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm128h")]] kernel void qmmh_n<128, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void qmmha_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, tg.y * T0);
  auto a0 = A.slice(0, tg.y * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmm64ha")]] kernel void qmmha_n<64, 4, 4>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm128ha")]] kernel void qmmha_n<128, 8, 2>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
// qmms_n (XO_MOE_DSG=1, task #811): qmm128ha and qmm128hb with each of
// the 8 simdgroups running its own 32 x 32 quarter of the 128 x 64 tile
// (execution_simdgroup, as xqmm64h8); the W tile rows 72 wide.
template <typename CT>
kernel void qmms_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device CT *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 72];
  uint k = p[2], row0 = tg.x * 64;
  uint tm = 32 * (sg / 2), tn = 32 * (sg % 2);
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64), array<int32_t, 2>({1, 72}));
  tensor<device CT, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(32, 32, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroup> op;
  uint r0 = tg.y * 128 + tm;
  auto a0 = A.slice(0, r0);
  auto bq = B.slice(0, tn);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(bq)>, CT>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 2; q++) {
      uint wi = lid * 2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 72 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, r0);
    op.run(mA, bq, ct);
  }
  auto mC = C.slice(row0 + tn, r0);
  ct.store(mC);
}
template [[host_name("qmm128sa")]] kernel void qmms_n<float>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]);
template [[host_name("qmm128sb")]] kernel void qmms_n<bfloat>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]],
                uint sg [[simdgroup_index_in_threadgroup]]);
// qmmw (XO_MOE_QW=1, task #811): qmm128ha and qmm128hb with 128 rows of
// W a tile (A read half as often); rows past W's end unpacked as 0.
template <typename CT>
kernel void qmmw_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device CT *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[128 * 64];
  uint k = p[2], row0 = tg.x * 128;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 128));
  tensor<device CT, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(128, 128, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<8>> op;
  auto mC = C.slice(row0, tg.y * 128);
  auto a0 = A.slice(0, tg.y * 128);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, CT>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 4; q++) {
      uint wi = lid * 4 + q, r = wi / 8, wc = wi % 8;
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      if (row0 + r < p[1]) {
        uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
        uint grp = (row0 + r) * (k / 64) + kk / 64;
        float sc = bf(s[grp]), bi = bf(b[grp]);
        o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
        o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
      } else {
        o[0] = ushort4(0); o[1] = ushort4(0);
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 128);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmmwa")]] kernel void qmmw_n<float>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmmwb")]] kernel void qmmw_n<bfloat>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
kernel void qmm128(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(128, 64, 64, false, true, false, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<8>> op;
  auto mC = C.slice(row0, tg.y * 128);
  auto a0 = A.slice(0, tg.y * 128);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 2; q++) {
      uint wi = lid * 2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * 128);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void qmmhb_n(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup ushort wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup bfloat, dextents<int32_t, 2>, tensor_inline> B((threadgroup bfloat *)wt, dextents<int32_t, 2>(64, 64));
  tensor<device bfloat, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, tg.y * T0);
  auto a0 = A.slice(0, tg.y * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, bfloat>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_ushort4 *o = (threadgroup packed_ushort4 *)(wt + r * 64 + wc * 8);
      o[0] = ushort4((as_type<uint4>(nib4(v) * sc + bi) + 0x8000u) >> 16);
      o[1] = ushort4((as_type<uint4>(nib4(v >> 16) * sc + bi) + 0x8000u) >> 16);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmm128hb")]] kernel void qmmhb_n<128, 8, 2>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm64hb")]] kernel void qmmhb_n<64, 4, 4>(device bfloat *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device bfloat *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);

// mmg_src with the element types of a and c: bfloat for the queries
// and the scores of a long batch in the bf16 mode with the 2 byte
// cache (the scores are 16 MB a key head a sub-block at 8000 keys
// held, written, passed three times by the softmax and read again).
// (Tried, no gain: a tile of 64 rows of a over 8 SIMD groups, and the
// width as a constant: 330 to 337 and 393 to 405 ms a batch with each.)
// (wt: the cache's type, KVB, or bfloat by name for the kernels that
// run only with the 2 byte cache: the primitive does not take a
// bfloat a with a float w, so those must not follow a float cache)
// The batch attention's products (gmmfb: scores, rows true; gmmnb: the
// mix). p[10..14]: the block's first position, the window, lo0 (the
// first key's position), heads a key head, on. On, a row tile (32 rows,
// positions p[10] + row / hpg) leaves out keys it cannot see: gmmfb
// returns from a tile of only masked keys (xsoftb2 writes those as 0),
// gmmnb runs over the tile's visible keys only (the rest are 0).
template <int T0, int T1, int T2>
kernel void qmmt_n(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]) {
  threadgroup float wt[64 * 64];
  uint k = p[2], row0 = tg.x * 64;
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(k, p[0]));
  tensor<threadgroup float, dextents<int32_t, 2>, tensor_inline> B(wt, dextents<int32_t, 2>(64, 64));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(T0, 64, 64, false, true, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<desc, execution_simdgroups<T1>> op;
  auto mC = C.slice(row0, tg.y * T0);
  auto a0 = A.slice(0, tg.y * T0);
  auto ct = op.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(a0)>, metal::remove_addrspace_t<decltype(B)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < ct.get_capacity(); ++i) { if (ct.is_valid_element(i)) ct[i] = 0; }
  for (uint kk = 0; kk < k; kk += 64) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < T2; q++) {
      uint wi = lid * T2 + q, r = wi / 8, wc = wi % 8;
      uint v = w[(row0 + r) * (k / 8) + kk / 8 + wc];
      uint grp = (row0 + r) * (k / 64) + kk / 64;
      float sc = bf(s[grp]), bi = bf(b[grp]);
      threadgroup packed_float4 *o = (threadgroup packed_float4 *)(wt + r * 64 + wc * 8);
      o[0] = nib4(v) * sc + bi;
      o[1] = nib4(v >> 16) * sc + bi;
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, tg.y * T0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
template [[host_name("qmm128t")]] kernel void qmmt_n<128, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm16t")]] kernel void qmmt_n<16, 4, 4>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
template [[host_name("qmm64t")]] kernel void qmmt_n<64, 8, 2>(device float *a [[buffer(0)]], device const uint *w [[buffer(1)]],
                device const ushort *s [[buffer(2)]], device const ushort *b [[buffer(3)]],
                device float *c [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]], uint lid [[thread_index_in_threadgroup]]);
kernel void xw1(device const uint *w [[buffer(0)]], device const ushort *scales [[buffer(1)]],
                device const ushort *biases [[buffer(2)]], device const float *x [[buffer(3)]],
                device float *y [[buffer(4)]], constant uint *p [[buffer(30)]],
                uint3 tid [[threadgroup_position_in_grid]], uint simd_gid [[simdgroup_index_in_threadgroup]],
                uint simd_lid [[thread_index_in_simdgroup]]) {
  const int M = p[0], out_size = p[1], in_size = p[2];
  const int k_lane = simd_lid % 8, sg_row = simd_lid / 8, rps = 32 / 8;
  const int out_row = tid.y * (rps * 2) + rps * simd_gid + sg_row;
  const int vec0 = tid.x * 1;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uchar *wrow = (const device uchar *)w + row * in_w;
  const device ushort *srow = scales + row * in_g;
  const device ushort *brow = biases + row * in_g;
  const device float *xv[1];
  for (int v = 0; v < 1; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[1];
  for (int v = 0; v < 1; v++) result[v] = 0;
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
      for (int v = 0; v < 1; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0;
        for (int i = 0; i < 8; i++) acc += xc[i] * wd[i];
        result[v] += acc;
      }
    }
  }
  for (int v = 0; v < 1; v++) {
    result[v] += simd_shuffle_down(result[v], 4);
    result[v] += simd_shuffle_down(result[v], 2);
    result[v] += simd_shuffle_down(result[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < 1; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v];
    }
  }
}

// gemma.xo's wide product with the input's norm inside and up to three
// matrices' rows one after the other (queries, keys, values), `vecs`
// positions a thread: out[t][row] = W[row] . (x[t] * nw) * r[t]. The
// sum of squares for r is made by each row's 8 lanes. p: rows of each
// of the three, k, eps, n.
template <int T0>
kernel void qkvw_n(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                device const float *x [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *y [[buffer(11)]],
                constant uint *p [[buffer(30)]], uint3 tid [[threadgroup_position_in_grid]],
                uint simd_gid [[simdgroup_index_in_threadgroup]], uint simd_lid [[thread_index_in_simdgroup]]) {
  const int V = T0;
  const int r0 = p[0], r1 = p[1], r2 = p[2], out_size = r0 + r1 + r2, in_size = p[3], M = p[5];
  const int k_lane = simd_lid % 8, sg_row = simd_lid / 8;
  const int out_row = tid.y * 8 + 4 * simd_gid + sg_row;
  const int vec0 = tid.x * V;
  const int row = min(out_row, out_size - 1);
  const int in_w = in_size / 2, in_g = in_size / 64;
  const device uint *w = w0; const device ushort *s = s0; const device ushort *b = b0; int e = row;
  if (row >= r0 + r1) { w = w2; s = s2; b = b2; e = row - r0 - r1; }
  else if (row >= r0) { w = w1; s = s1; b = b1; e = row - r0; }
  const device uchar *wrow = (const device uchar *)w + e * in_w;
  const device ushort *srow = s + e * in_g;
  const device ushort *brow = b + e * in_g;
  const device float *xv[V];
  for (int v = 0; v < V; v++) xv[v] = x + min(vec0 + v, M - 1) * in_size;
  float result[V]; float ss[V];
  for (int v = 0; v < V; v++) { result[v] = 0; ss[v] = 0; }
  for (int g = k_lane; g < in_g; g += 8) {
    float scale = bf(srow[g]), bias = bf(brow[g]);
    for (int sc = 0; sc < 8; sc++) {
      const int k0 = g * 64 + sc * 8;
      const device uchar *wc = wrow + k0 / 2;
      float wd[8];
      for (int i = 0; i < 4; i++) {
        wd[2 * i] = (scale * float(wc[i] & 0x0f) + bias) * bf(nw[k0 + 2 * i]);
        wd[2 * i + 1] = (scale * float(wc[i] >> 4) + bias) * bf(nw[k0 + 2 * i + 1]);
      }
      for (int v = 0; v < V; v++) {
        const device float *xc = xv[v] + k0;
        float acc = 0, sq = 0;
        for (int i = 0; i < 8; i++) { acc += xc[i] * wd[i]; sq += xc[i] * xc[i]; }
        result[v] += acc;
        ss[v] += sq;
      }
    }
  }
  for (int v = 0; v < V; v++) {
    result[v] += simd_shuffle_down(result[v], 4); result[v] += simd_shuffle_down(result[v], 2); result[v] += simd_shuffle_down(result[v], 1);
    ss[v] += simd_shuffle_down(ss[v], 4); ss[v] += simd_shuffle_down(ss[v], 2); ss[v] += simd_shuffle_down(ss[v], 1);
  }
  if (k_lane == 0 && out_row < out_size) {
    for (int v = 0; v < V; v++) {
      if (vec0 + v < M) y[(vec0 + v) * out_size + out_row] = result[v] * rsqrt(ss[v] / float(in_size) + as_type<float>(p[4]));
    }
  }
}
template [[host_name("qkvw4")]] kernel void qkvw_n<4>(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                device const float *x [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *y [[buffer(11)]],
                constant uint *p [[buffer(30)]], uint3 tid [[threadgroup_position_in_grid]],
                uint simd_gid [[simdgroup_index_in_threadgroup]], uint simd_lid [[thread_index_in_simdgroup]]);
template [[host_name("qkvw1")]] kernel void qkvw_n<1>(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                device const float *x [[buffer(9)]], device const ushort *nw [[buffer(10)]], device float *y [[buffer(11)]],
                constant uint *p [[buffer(30)]], uint3 tid [[threadgroup_position_in_grid]],
                uint simd_gid [[simdgroup_index_in_threadgroup]], uint simd_lid [[thread_index_in_simdgroup]]);
// llama.xo's matmul2d kernel with a tile of `m` positions (its own is
// 32): one position's attention has 2 or 8 query rows a key head.
kernel void pmmf8(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[2], p[1]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(8, 64, static_cast<int>(dynamic_extent), false, true, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 8);
  auto mB = B.slice(0, tg.x * 64);
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  op.run(mA, mB, mC);
}
// llama.xo's matmul2d kernel with a tile of `m` positions (its own is
// 32): one position's attention has 2 or 8 query rows a key head.
kernel void pmmn8(device float *a [[buffer(0)]], device float *w [[buffer(1)]],
                device float *c [[buffer(2)]], constant uint *p [[buffer(30)]],
                uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a + p[4], dextents<int32_t, 2>(p[2], p[0]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(w + p[5], dextents<int32_t, 2>(p[1], p[2]));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c + p[3], dextents<int32_t, 2>(p[1], p[0]));
  constexpr auto desc = matmul2d_descriptor(8, 64, static_cast<int>(dynamic_extent), false, false, false);
  matmul2d<desc, execution_simdgroups<4>> op;
  auto mA = A.slice(0, tg.y * 8);
  auto mB = B.slice(tg.x * 64, 0);
  auto mC = C.slice(tg.x * 64, tg.y * 8);
  op.run(mA, mB, mC);
}
