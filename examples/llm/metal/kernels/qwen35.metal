// Qwen3.5 mixture of experts (qwen35.xo, task #943): the kernels its
// layers need beside qwen.metal's. Three layers of four are a gated
// delta net (a linear attention with a state of fixed size): q, k and v
// through a depthwise convolution over the last four positions, a state
// matrix a value head updated by the delta rule, a gated norm. Every
// fourth is attention with a gate on its output and a rotation of the
// first quarter of a head. After mlx-lm's qwen3_5.py, qwen3_next.py and
// gated_delta.py (whose Metal kernel q35delta follows).

// The convolution over time, a channel a thread: st holds the three
// positions before (oldest first), w a channel's four weights (bf16).
// The output is SiLU of the sum; st moves on a position.
kernel void q35conv(device const float *qkv [[buffer(0)]], device float *st [[buffer(1)]],
                    device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                    device const uint *halt [[buffer(4)]],
                    constant uint *p [[buffer(30)]], uint c [[thread_position_in_grid]]) {
  // (a step halted at an earlier layer runs this layer again: its
  // positions before and its state stay as they are)
  if (halt[0] != 0) return;
  uint C = p[0];
  float x0 = st[c], x1 = st[C + c], x2 = st[2 * C + c], x3 = qkv[c];
  float v = bf(w[c * 4]) * x0 + bf(w[c * 4 + 1]) * x1 + bf(w[c * 4 + 2]) * x2 + bf(w[c * 4 + 3]) * x3;
  out[c] = v / (1.0f + exp(-v));
  st[c] = x1;
  st[C + c] = x2;
  st[2 * C + c] = x3;
}

// q and k a head, normalized (mlx-lm's normalize_qk): q by 1/Dk and k by
// 1/sqrt(Dk) times the head's RMS norm, eps p[2] scaled by 1/Dk. A SIMD
// group a head: p[1] heads of q, then p[1] of k.
kernel void q35qk(device const float *c [[buffer(0)]], device float *qn [[buffer(1)]],
                  device float *kn [[buffer(2)]], constant uint *p [[buffer(30)]],
                  uint2 t [[thread_position_in_grid]]) {
  uint Dk = p[0], Hk = p[1];
  bool isq = t.y < Hk;
  uint hi = isq ? t.y : t.y - Hk;
  const device float *v = c + (isq ? 0 : Hk * Dk) + hi * Dk;
  float ss = 0;
  for (uint i = t.x * 4; i < Dk; i += 128) { float4 a = ld4(v + i); ss += dot(a, a); }
  ss = simd_sum(ss);
  float inv = 1.0f / float(Dk);
  float r = rsqrt(ss / float(Dk) + as_type<float>(p[2]) * inv);
  float sc = isq ? inv * r : sqrt(inv) * r;
  device float *o = (isq ? qn : kn) + hi * Dk;
  for (uint i = t.x * 4; i < Dk; i += 128) *(device packed_float4 *)(o + i) = packed_float4(ld4(v + i) * sc);
}

// The delta rule for one position: a SIMD group a row of a value head's
// state (Dv rows of Dk). The state decays by g, the row's memory of k
// is taken from v, the row moves along k by the difference times beta,
// and its dot with q is the output. p: Dk, Hk, Hv, Dv, where v starts in c
kernel void q35delta(device const float *qn [[buffer(0)]], device const float *kn [[buffer(1)]],
                     device const float *c [[buffer(2)]], device const float *a [[buffer(3)]],
                     device const float *b [[buffer(4)]], device const float *alog [[buffer(5)]],
                     device const ushort *dtb [[buffer(6)]], device float *state [[buffer(7)]],
                     device float *y [[buffer(8)]], device const uint *halt [[buffer(9)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint Dk = p[0], Hk = p[1], Hv = p[2], Dv = p[3];
  uint hv = t.y / Dv, dv = t.y % Dv, hk = hv / (Hv / Hk);
  float sp = a[hv] + bf(dtb[hv]);
  sp = sp > 20.0f ? sp : log(1.0f + exp(sp));
  float g = exp(-exp(alog[hv]) * sp);
  float beta = 1.0f / (1.0f + exp(-b[hv]));
  device float *S = state + (hv * Dv + dv) * Dk;
  const device float *k = kn + hk * Dk, *q = qn + hk * Dk;
  float mem = 0;
  for (uint i = t.x * 4; i < Dk; i += 128) mem += dot(ld4(S + i) * g, ld4(k + i));
  mem = simd_sum(mem);
  float delta = (c[p[4] + hv * Dv + dv] - mem) * beta;
  float o = 0;
  for (uint i = t.x * 4; i < Dk; i += 128) {
    float4 s = ld4(S + i) * g + ld4(k + i) * delta;
    *(device packed_float4 *)(S + i) = packed_float4(s);
    o += dot(s, ld4(q + i));
  }
  o = simd_sum(o);
  if (t.x == 0) y[t.y] = o;
}

// The gated norm: a value head's output by its RMS norm and the norm's
// weights, times SiLU of z. A SIMD group a head. p: Dv, eps
kernel void q35gnorm(device const float *y [[buffer(0)]], device const float *z [[buffer(1)]],
                     device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint Dv = p[0];
  const device float *v = y + t.y * Dv, *zz = z + t.y * Dv;
  float ss = 0;
  for (uint i = t.x * 4; i < Dv; i += 128) { float4 a = ld4(v + i); ss += dot(a, a); }
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(Dv) + as_type<float>(p[1]));
  for (uint i = t.x * 4; i < Dv; i += 128) {
    float4 g = ld4(zz + i);
    g = g / (1.0f + exp(-g));
    *(device packed_float4 *)(out + t.y * Dv + i) = packed_float4(g * ld4(v + i) * r * qwbf4(w + i));
  }
}

// The attention layer's heads for one position: a query head's first hd
// values normalized, rotated and scaled, its second hd values the gate;
// a key head normalized, rotated and written to the cache; a value head
// written to the cache. The rotation is of the first R values of a head
// (R/2 pairs i, i + R/2). A SIMD group a head: heads of q, kvh of k, kvh
// of v. p: hd, heads, kvh, eps, pos, theta, max_pos, the scores' scale, R
kernel void q35qkv(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                   device const float *vraw [[buffer(2)]], device const ushort *wq [[buffer(3)]],
                   device const ushort *wk [[buffer(4)]], device float *q [[buffer(5)]],
                   device float *gate [[buffer(6)]],
                   device half *k16 [[buffer(7)]],
                   device half *v16 [[buffer(8)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], heads = p[1], kvh = p[2], R = p[8], hf = R / 2;
  if (t.y >= heads + kvh) {
    uint vh = t.y - heads - kvh;
    for (uint i = t.x; i < hd; i += 32) v16[(vh * p[6] + p[4]) * hd + i] = half(vraw[vh * hd + i]);
    return;
  }
  bool isq = t.y < heads;
  uint hi = isq ? t.y : t.y - heads;
  const device float *v = isq ? qraw + hi * 2 * hd : kraw + hi * hd;
  const device ushort *w = isq ? wq : wk;
  float ss = 0;
  for (uint i = t.x; i < hd; i += 32) ss += v[i] * v[i];
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(hd) + as_type<float>(p[3]));
  float pos = float(p[4]), scale = isq ? as_type<float>(p[7]) : 1.0f;
  for (uint i = t.x; i < hd; i += 32) {
    float x = v[i] * r * bf(w[i]);
    if (i < R) {
      uint lo = i < hf ? i : i - hf;
      float a = v[lo] * r * bf(w[lo]), b = v[lo + hf] * r * bf(w[lo + hf]);
      float ang = pos * pow(as_type<float>(p[5]), -float(lo) / float(hf));
      float cs = cos(ang), sn = sin(ang);
      x = i < hf ? a * cs - b * sn : a * sn + b * cs;
    }
    if (isq) q[hi * hd + i] = x * scale; else k16[(hi * p[6] + p[4]) * hd + i] = half(x);
    if (isq) gate[hi * hd + i] = v[hd + i];
  }
}

// The attention's output times the sigmoid of its gate.
kernel void q35agate(device float *att [[buffer(0)]], device const float *gate [[buffer(1)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  att[i] = att[i] / (1.0f + exp(-gate[i]));
}

// The shared expert: SiLU(gate) times up; and its output, by the sigmoid
// of the shared expert's own gate, added to the layer's output.
kernel void q35act(device const float *g [[buffer(0)]], device const float *u [[buffer(1)]],
                   device float *ff [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint i [[thread_position_in_grid]]) {
  float a = g[i];
  ff[i] = a / (1.0f + exp(-a)) * u[i];
}
kernel void q35shadd(device const float *d [[buffer(0)]], device const float *sg [[buffer(1)]],
                     device float *x [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint i [[thread_position_in_grid]]) {
  x[i] += d[i] / (1.0f + exp(-sg[0]));
}

// The batch (qwen35.xo q35_run_many): n positions at once. The
// projections are matmul2d on unpacked rows (qwen.metal's); these are the
// parts between them. A gated delta net's state runs through the
// positions in order: a SIMD group a row of the state walks all n.

// q35conv for n positions: a thread a position's channel. Positions
// before the batch come from st. p: C, n
kernel void q35convb(device const float *qkv [[buffer(0)]], device const float *st [[buffer(1)]],
                     device const ushort *w [[buffer(2)]], device float *out [[buffer(3)]],
                     constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint C = p[0], pp = i / C, c = i % C;
  float v = 0;
  for (uint j = 0; j < 4; j++) {
    int at = int(pp) - 3 + int(j);
    float x = at < 0 ? st[uint(3 + at) * C + c] : qkv[uint(at) * C + c];
    v += bf(w[c * 4 + j]) * x;
  }
  out[i] = v / (1.0f + exp(-v));
}
// The three positions the next batch's convolution starts from, into
// tmp (st is read here), and tmp back into st.
kernel void q35convst(device const float *qkv [[buffer(0)]], device const float *st [[buffer(1)]],
                      device float *tmp [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint i [[thread_position_in_grid]]) {
  uint C = p[0], r = i / C, c = i % C;
  int at = int(p[1]) - 3 + int(r);
  tmp[i] = at < 0 ? st[uint(3 + at) * C + c] : qkv[uint(at) * C + c];
}
kernel void q35copy(device const float *a [[buffer(0)]], device float *b [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  b[i] = a[i];
}
// q35qk for n positions: a SIMD group a position's head. p: Dk, Hk, eps, C
kernel void q35qkb(device const float *c [[buffer(0)]], device float *qn [[buffer(1)]],
                   device float *kn [[buffer(2)]], constant uint *p [[buffer(30)]],
                   uint2 t [[thread_position_in_grid]]) {
  uint Dk = p[0], Hk = p[1], pp = t.y / (2 * Hk), g = t.y % (2 * Hk);
  bool isq = g < Hk;
  uint hi = isq ? g : g - Hk;
  const device float *v = c + pp * p[3] + (isq ? 0 : Hk * Dk) + hi * Dk;
  float ss = 0;
  for (uint i = t.x * 4; i < Dk; i += 128) { float4 a = ld4(v + i); ss += dot(a, a); }
  ss = simd_sum(ss);
  float inv = 1.0f / float(Dk);
  float r = rsqrt(ss / float(Dk) + as_type<float>(p[2]) * inv);
  float sc = isq ? inv * r : sqrt(inv) * r;
  device float *o = (isq ? qn : kn) + (pp * Hk + hi) * Dk;
  for (uint i = t.x * 4; i < Dk; i += 128) *(device packed_float4 *)(o + i) = packed_float4(ld4(v + i) * sc);
}
// q35delta through n positions (Dk 128: a lane holds 4 of a row's
// values). p: Dk, Hk, Hv, Dv, where v starts in a position's c, n, C
kernel void q35deltab(device const float *qn [[buffer(0)]], device const float *kn [[buffer(1)]],
                      device const float *c [[buffer(2)]], device const float *a [[buffer(3)]],
                      device const float *b [[buffer(4)]], device const float *alog [[buffer(5)]],
                      device const ushort *dtb [[buffer(6)]], device float *state [[buffer(7)]],
                      device float *y [[buffer(8)]], constant uint *p [[buffer(30)]],
                      uint2 t [[thread_position_in_grid]]) {
  uint Dk = p[0], Hk = p[1], Hv = p[2], Dv = p[3], n = p[5], C = p[6];
  uint hv = t.y / Dv, dv = t.y % Dv, hk = hv / (Hv / Hk), i = t.x * 4;
  device float *S = state + (hv * Dv + dv) * Dk;
  float4 s = ld4(S + i);
  float ea = exp(alog[hv]), db = bf(dtb[hv]);
  for (uint pp = 0; pp < n; pp++) {
    float sp = a[pp * Hv + hv] + db;
    sp = sp > 20.0f ? sp : log(1.0f + exp(sp));
    float g = exp(-ea * sp);
    float beta = 1.0f / (1.0f + exp(-b[pp * Hv + hv]));
    float4 k = ld4(kn + (pp * Hk + hk) * Dk + i);
    s *= g;
    float mem = simd_sum(dot(s, k));
    float delta = (c[pp * C + p[4] + hv * Dv + dv] - mem) * beta;
    s += k * delta;
    float o = simd_sum(dot(s, ld4(qn + (pp * Hk + hk) * Dk + i)));
    if (t.x == 0) y[pp * Hv * Dv + t.y] = o;
  }
  *(device packed_float4 *)(S + i) = packed_float4(s);
}
// q35qkv for n positions from position p[4]: a SIMD group a position's
// head (heads of q, kvh of k, kvh of v).
kernel void q35qkvb(device const float *qraw [[buffer(0)]], device const float *kraw [[buffer(1)]],
                    device const float *vraw [[buffer(2)]], device const ushort *wq [[buffer(3)]],
                    device const ushort *wk [[buffer(4)]], device float *q [[buffer(5)]],
                    device float *gate [[buffer(6)]],
                    device half *k16 [[buffer(7)]],
                   device half *v16 [[buffer(8)]], constant uint *p [[buffer(30)]],
                    uint2 t [[thread_position_in_grid]]) {
  uint hd = p[0], heads = p[1], kvh = p[2], R = p[8], hf = R / 2, per = heads + 2 * kvh;
  uint pp = t.y / per, g = t.y % per, at = p[4] + pp;
  if (g >= heads + kvh) {
    uint vh = g - heads - kvh;
    for (uint i = t.x; i < hd; i += 32) v16[(vh * p[6] + at) * hd + i] = half(vraw[(pp * kvh + vh) * hd + i]);
    return;
  }
  bool isq = g < heads;
  uint hi = isq ? g : g - heads;
  const device float *v = isq ? qraw + (pp * heads + hi) * 2 * hd : kraw + (pp * kvh + hi) * hd;
  const device ushort *w = isq ? wq : wk;
  float ss = 0;
  for (uint i = t.x; i < hd; i += 32) ss += v[i] * v[i];
  ss = simd_sum(ss);
  float r = rsqrt(ss / float(hd) + as_type<float>(p[3]));
  float pos = float(at), scale = isq ? as_type<float>(p[7]) : 1.0f;
  for (uint i = t.x; i < hd; i += 32) {
    float x = v[i] * r * bf(w[i]);
    if (i < R) {
      uint lo = i < hf ? i : i - hf;
      float a = v[lo] * r * bf(w[lo]), b = v[lo + hf] * r * bf(w[lo + hf]);
      float ang = pos * pow(as_type<float>(p[5]), -float(lo) / float(hf));
      float cs = cos(ang), sn = sin(ang);
      x = i < hf ? a * cs - b * sn : a * sn + b * cs;
    }
    if (isq) q[(pp * heads + hi) * hd + i] = x * scale; else k16[(hi * p[6] + at) * hd + i] = half(x);
    if (isq) gate[(pp * heads + hi) * hd + i] = v[hd + i];
  }
}
// q35act with a half output (the shared expert's down product reads it),
// and q35shadd for n positions (p: H).
kernel void q35actbh(device const float *g [[buffer(0)]], device const float *u [[buffer(1)]],
                     device half *ff [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint i [[thread_position_in_grid]]) {
  float a = g[i];
  ff[i] = half(a / (1.0f + exp(-a)) * u[i]);
}
kernel void q35shaddb(device const float *d [[buffer(0)]], device const float *sg [[buffer(1)]],
                      device float *x [[buffer(2)]], constant uint *p [[buffer(30)]],
                      uint i [[thread_position_in_grid]]) {
  x[i] += d[i] / (1.0f + exp(-sg[i / p[0]]));
}

// The step's attention at a long context for heads of 256: qwen.metal's
// qwflseg, the scores' product over 256 values a key and the values'
// product in two halves of 128 (the tile qwflseg's is). qwflmerge joins
// the segments. q, k and v are half.
kernel void q35flseg(device half *q [[buffer(0)]], device half *k [[buffer(1)]],
                    device half *v [[buffer(2)]], device float *po [[buffer(3)]],
                    device float *pm [[buffer(4)]], device float *ps [[buffer(5)]],
                    constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  threadgroup half st[32 * 256];
  threadgroup float pmx[128];
  threadgroup float psm[128];
  threadgroup float fac[32];
  uint rows = p[0], hd = p[1], pos = p[2], seg = tg.x, kh = tg.y, KS = p[4];
  uint kb = seg * p[3];
  uint rounds = kb > pos ? 0 : min(p[3] / 256, (pos - kb) / 256 + 1);
  uint row = lid % 32, c0 = (lid / 32) * 64;
  bool live = row < rows;
  uint slot = (kh * p[5] + seg) * rows;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> Q(q + kh * rows * hd, dextents<int32_t, 2>(hd, rows));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> Out(po + slot * hd, dextents<int32_t, 2>(hd, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> S(st, dextents<int32_t, 2>(256, rows));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> V0(v + kh * KS, dextents<int32_t, 2>(hd, 256));
  // (a round's scores in one product, 32 rows by 256 keys, and its
  // values' in one, 32 by hd: with 64 by 64 tiles the products'
  // registers were a quarter full, q118)
  constexpr auto d1 = matmul2d_descriptor(32, 256, 256, false, true, true);
  constexpr auto d2 = matmul2d_descriptor(32, 128, 256, false, false, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<d1, execution_simdgroups<4>> op1;
  matmul2d<d2, execution_simdgroups<4>> op2;
  auto o0 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  auto o1 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) o0[i] = 0;
    if (o1.is_valid_element(i)) o1[i] = 0;
  }
  float mx = -INFINITY, sm = 0;
  threadgroup half *mine = st + row * 256 + c0;
  const float4 lane = float4(0, 1, 2, 3);
  for (uint kt = 0; kt < rounds; kt++) {
    uint k0 = kb + kt * 256;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    tensor<device half, dextents<int32_t, 2>, tensor_inline> K(k + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op1.run(Q, K, S);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float lm = -INFINITY;
    float lim = float(pos) - float(k0 + c0);
    if (live) {
      float4 m4 = float4(-INFINITY);
      for (uint c = 0; c < 64; c += 4) {
        float4 sv = float4(*(threadgroup packed_half4 *)(mine + c));
        m4 = max(m4, select(float4(-INFINITY), sv, (lane + float(c)) <= lim));
      }
      lm = max(max(m4.x, m4.y), max(m4.z, m4.w));
    }
    pmx[lid] = lm;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float nm = max(max(mx, pmx[row]), max(max(pmx[row + 32], pmx[row + 64]), pmx[row + 96]));
    float f = live ? exp(mx - nm) : 1.0f, add = 0;
    if (live) {
      float4 a4 = 0;
      for (uint c = 0; c < 64; c += 4) {
        threadgroup packed_half4 *sp = (threadgroup packed_half4 *)(mine + c);
        half4 e = half4(select(float4(0), exp(float4(*sp) - nm), (lane + float(c)) <= lim));
        *sp = packed_half4(e);
        a4 += float4(e);
      }
      add = (a4.x + a4.y) + (a4.z + a4.w);
    }
    psm[lid] = add;
    if (lid < 32) fac[lid] = f;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    sm = sm * f + ((psm[row] + psm[row + 32]) + (psm[row + 64] + psm[row + 96]));
    mx = nm;
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
      if (o0.is_valid_element(i)) {
        auto id = o0.get_multidimensional_index(i);
        o0[i] *= fac[id[1]];
      }
      if (o1.is_valid_element(i)) {
        auto id = o1.get_multidimensional_index(i);
        o1[i] *= fac[id[1]];
      }
    }
    tensor<device half, dextents<int32_t, 2>, tensor_inline> V(v + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op2.run(S, V, o0);
    auto V1 = V.slice(128, 0);
    op2.run(S, V1, o1);
  }
  if (lid < rows) { pm[slot + lid] = mx; ps[slot + lid] = sm; }
  o0.store(Out);
  auto Out1 = Out.slice(128, 0);
  o1.store(Out1);
}

// The batch's attention fused for heads of 256: qwen.metal's qwflash
// with q35flseg's two halves of the values' product.
kernel void q35flash(device half *q [[buffer(0)]], device half *k [[buffer(1)]],
                    device half *v [[buffer(2)]], device float *out [[buffer(3)]],
                    constant uint *p [[buffer(30)]], uint3 tg [[threadgroup_position_in_grid]],
                    uint lid [[thread_index_in_threadgroup]]) {
  // (32 rows a group, 256 keys a round, the scores held as half in
  // threadgroup memory; a row's four threads take 64 scores each, 4 at
  // a time, and share their maxima and sums through pmx and psm. The
  // output tile is a cooperative tensor: the values' product adds into
  // the threads' registers, a row's factor is applied there, and it is
  // stored once at the end. The queries, keys and values are half.)
  threadgroup half st[32 * 256];
  threadgroup float pmx[128];
  threadgroup float psm[128];
  threadgroup float fac[32];
  uint blk = p[0], hd = p[1], hpg = p[2], kh = tg.y / p[4], r0 = (tg.y % p[4]) * 32, KS = p[5];
  uint rows = min(32u, blk - r0);
  uint plast = p[3] + (r0 + rows - 1) / hpg, rounds = plast / 256 + 1;
  uint row = lid % 32, c0 = (lid / 32) * 64;
  bool live = row < rows;
  uint pos = p[3] + (r0 + min(row, rows - 1)) / hpg;
  tensor<device half, dextents<int32_t, 2>, tensor_inline> Q(q + (kh * blk + r0) * hd, dextents<int32_t, 2>(hd, rows));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> Out(out + (kh * blk + r0) * hd, dextents<int32_t, 2>(hd, rows));
  tensor<threadgroup half, dextents<int32_t, 2>, tensor_inline> S(st, dextents<int32_t, 2>(256, rows));
  tensor<device half, dextents<int32_t, 2>, tensor_inline> V0(v + kh * KS, dextents<int32_t, 2>(hd, 256));
  // (a round's scores in one product, 32 rows by 256 keys, and its
  // values' in one, 32 by hd: with 64 by 64 tiles the products'
  // registers were a quarter full, q118)
  constexpr auto d1 = matmul2d_descriptor(32, 256, 256, false, true, true);
  constexpr auto d2 = matmul2d_descriptor(32, 128, 256, false, false, true, matmul2d_descriptor::mode::multiply_accumulate);
  matmul2d<d1, execution_simdgroups<4>> op1;
  matmul2d<d2, execution_simdgroups<4>> op2;
  auto o0 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  auto o1 = op2.template get_destination_cooperative_tensor<metal::remove_addrspace_t<decltype(S)>, metal::remove_addrspace_t<decltype(V0)>, float>();
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) o0[i] = 0;
    if (o1.is_valid_element(i)) o1[i] = 0;
  }
  float mx = -INFINITY, sm = 0;
  threadgroup half *mine = st + row * 256 + c0;
  const float4 lane = float4(0, 1, 2, 3);
  for (uint kt = 0; kt < rounds; kt++) {
    uint k0 = kt * 256;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    tensor<device half, dextents<int32_t, 2>, tensor_inline> K(k + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op1.run(Q, K, S);
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float lm = -INFINITY;
    float lim = float(pos) - float(k0 + c0);
    if (live) {
      float4 m4 = float4(-INFINITY);
      for (uint c = 0; c < 64; c += 4) {
        float4 sv = float4(*(threadgroup packed_half4 *)(mine + c));
        m4 = max(m4, select(float4(-INFINITY), sv, (lane + float(c)) <= lim));
      }
      lm = max(max(m4.x, m4.y), max(m4.z, m4.w));
    }
    pmx[lid] = lm;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    float nm = max(max(mx, pmx[row]), max(max(pmx[row + 32], pmx[row + 64]), pmx[row + 96]));
    float f = live ? exp(mx - nm) : 1.0f, add = 0;
    if (live) {
      float4 a4 = 0;
      for (uint c = 0; c < 64; c += 4) {
        threadgroup packed_half4 *sp = (threadgroup packed_half4 *)(mine + c);
        half4 e = half4(select(float4(0), exp(float4(*sp) - nm), (lane + float(c)) <= lim));
        *sp = packed_half4(e);
        a4 += float4(e);
      }
      add = (a4.x + a4.y) + (a4.z + a4.w);
    }
    psm[lid] = add;
    if (lid < 32) fac[lid] = f;
    threadgroup_barrier(mem_flags::mem_threadgroup);
    sm = sm * f + ((psm[row] + psm[row + 32]) + (psm[row + 64] + psm[row + 96]));
    mx = nm;
    #pragma clang loop unroll(full)
    for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
      if (o0.is_valid_element(i)) {
        auto id = o0.get_multidimensional_index(i);
        o0[i] *= fac[id[1]];
      }
      if (o1.is_valid_element(i)) {
        auto id = o1.get_multidimensional_index(i);
        o1[i] *= fac[id[1]];
      }
    }
    tensor<device half, dextents<int32_t, 2>, tensor_inline> V(v + kh * KS + k0 * hd, dextents<int32_t, 2>(hd, 256));
    op2.run(S, V, o0);
    auto V1 = V.slice(128, 0);
    op2.run(S, V1, o1);
  }
  threadgroup_barrier(mem_flags::mem_threadgroup);
  if (lid < 32) fac[lid] = live ? sm : 1.0f;
  threadgroup_barrier(mem_flags::mem_threadgroup);
  #pragma clang loop unroll(full)
  for (uint16_t i = 0; i < o0.get_capacity(); ++i) {
    if (o0.is_valid_element(i)) {
      auto id = o0.get_multidimensional_index(i);
      o0[i] /= fac[id[1]];
    }
    if (o1.is_valid_element(i)) {
      auto id = o1.get_multidimensional_index(i);
      o1[i] /= fac[id[1]];
    }
  }
  o0.store(Out);
  auto Out1 = Out.slice(128, 0);
  o1.store(Out1);
}

// The experts' kernels for any number of picks a token (Qwen3.5-397B
// picks 10; qwen.metal's take 8). p[8]: the picks a token.
kernel void q35xdown(QW_POOL(0), device const uint *tab [[buffer(22)]], device const uint *idx [[buffer(23)]],
                     device const float *ff [[buffer(24)]], device const float *wt [[buffer(25)]],
                     device const float *h [[buffer(26)]], device float *out [[buffer(27)]],
                     device uint *halt [[buffer(28)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint H = p[0], I = p[1], K = p[8], words = I / 8, grp = I / 64, gw = H / 8, gg = H / 64;
  // (p[9] not 0: a pick the pool lacks is skipped, its weight as
  // q35softskip left it; 0: it halts the step)
  for (uint j = 0; j < K && p[9] == 0; j++) {
    if (tab[p[3] + idx[p[2] + j]] == 0xffffffffu) {
      if (t.x == 0 && t.y == 0) halt[0] = p[6] + 1;
      return;
    }
  }
  const device uint *cs[22] = QW_POOLS;
  // (p[7] not 0: the picks' scores as qwrank left them, their softmax
  // taken here; 0: qwsoft took it)
  float w8[16];
  if (p[7] != 0) {
    bool in = t.x < K;
    float v = in ? wt[t.x] : -INFINITY;
    float m = simd_max(v);
    float ex0 = in ? exp(v - m) : 0.0f;
    float sum = simd_sum(ex0);
    for (uint j = 0; j < K; j++) w8[j] = exp(wt[j] - m) / sum;
  } else {
    for (uint j = 0; j < K; j++) w8[j] = wt[j];
  }
  float acc = 0;
  for (uint j = 0; j < K; j++) {
    uint ex = idx[p[2] + j];
    uint slot = tab[p[3] + ex];
    if (slot == 0xffffffffu) continue;
    const device uint *w;
    const device ushort *s, *b;
    if (p[4] == 0) {
      w = c2 + ex * H * words;
      s = (const device ushort *)c7 + ex * H * grp;
      b = (const device ushort *)c8 + ex * H * grp;
    } else {
      w = cs[slot / p[4]] + (slot % p[4]) * p[5] + 2 * I * gw;
      s = (const device ushort *)(w + H * words) + 4 * I * gg;
      b = s + H * grp;
    }
    acc += w8[j] * qdot(w + t.y * words, s + t.y * grp, b + t.y * grp, ff + j * I, words, t.x);
  }
  acc = simd_sum(acc);
  if (t.x == 0) out[t.y] = h[t.y] + acc;
}
// qwxhas, qwxplace2, qwxgatherh and qwxscatter for K picks. p: E, K (H, K)
kernel void q35xhas(device const uint *sel [[buffer(0)]], device uchar *has [[buffer(1)]],
                    constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint pp = i / p[0], e = i % p[0];
  uchar h = 0;
  for (uint j = 0; j < p[1]; j++) h |= sel[pp * p[1] + j] == e ? 1 : 0;
  has[i] = h;
}
kernel void q35xplace(device const uint *sel [[buffer(0)]], device const uchar *has [[buffer(1)]],
                      device const uint *tabl [[buffer(2)]], device uint *ord [[buffer(3)]],
                      device uint *plc [[buffer(4)]], device const uint *blk [[buffer(5)]],
                      constant uint *p [[buffer(30)]], uint i [[thread_position_in_grid]]) {
  uint e = sel[i], pp = i / p[1], r = tabl[e] + blk[(pp / 64) * p[0] + e];
  for (uint o = (pp / 64) * 64; o < pp; o++) r += has[o * p[0] + e];
  ord[r] = i;
  plc[i] = r;
}
kernel void q35xgather(device const float *x [[buffer(0)]], device const uint *ord [[buffer(1)]],
                       device half *xg [[buffer(2)]], constant uint *p [[buffer(30)]],
                       uint i [[thread_position_in_grid]]) {
  uint H = p[0];
  xg[i] = half(x[(ord[i / H] / p[1]) * H + i % H]);
}
kernel void q35xscatter(device const float *dd [[buffer(0)]], device const uint *plc [[buffer(1)]],
                        device const float *wt [[buffer(2)]], device const float *h [[buffer(3)]],
                        device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                        uint i [[thread_position_in_grid]]) {
  uint H = p[0], K = p[1], pp = i / H, g = i % H;
  float acc = 0;
  // (a pick of weight 0 is one the pool lacks, skipped: its row of dd is not read)
  for (uint j = 0; j < K; j++) { float w = wt[pp * K + j]; if (w != 0.0f) acc += w * dd[plc[pp * K + j] * H + g]; }
  out[i] = h[i] + acc;
}

// Soft picks that skip (task #935, after HOBBIT's bands by the router's
// weight): wt holds the true picks' scores and has[j] whether the pool
// holds pick j. The softmax over the picks; the weight of those the
// pool lacks goes to shr[layer], and over p[1] of it halts the step at
// this layer (qwen35.xo reads the heaviest in and runs on). Under it a
// lacked pick's weight is 0 and the others' are as they were (p[3] 0)
// or scaled to sum to 1 (p[3] 1). p: K, the share that halts, the
// layer, renormalise
kernel void q35softskip(device float *wt [[buffer(0)]], device uint *halt [[buffer(1)]],
                        device const uint *has [[buffer(2)]], device float *shr [[buffer(3)]],
                        constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  bool in = t.x < p[0];
  float v = in ? wt[t.x] : -INFINITY;
  float m = simd_max(v);
  float ex = in ? exp(v - m) : 0.0f;
  float sum = simd_sum(ex);
  bool held = in && has[t.x] != 0;
  float lack = simd_sum((in && !held) ? ex : 0.0f) / sum;
  if (t.x == 0) shr[p[2]] = lack;
  // (p[4]: one lacked pick alone over this share halts too, the heavy band)
  float big = simd_max((in && !held) ? ex : 0.0f) / sum;
  if (lack > as_type<float>(p[1]) || big > as_type<float>(p[4])) {
    if (t.x == 0) halt[0] = p[2] + 1;
    return;
  }
  float den = p[3] != 0 ? sum * (1.0f - lack) : sum;
  if (in) wt[t.x] = held ? ex / den : 0.0f;
}

// The step's kernels fused (task #947): fewer runs a layer, as
// qwen.metal's qwlin3n and qwxmlp8 do for Qwen3.
// A delta net's four projections of the normed input in one run (the
// norm folded into the rows' products, qndots): rows of qkv, z, a, b.
// p: H, the rows of qkv, of z, of a (and b), eps
kernel void q35lin4n(device const uint *w0 [[buffer(0)]], device const ushort *s0 [[buffer(1)]], device const ushort *b0 [[buffer(2)]],
                     device const uint *w1 [[buffer(3)]], device const ushort *s1 [[buffer(4)]], device const ushort *b1 [[buffer(5)]],
                     device const uint *w2 [[buffer(6)]], device const ushort *s2 [[buffer(7)]], device const ushort *b2 [[buffer(8)]],
                     device const uint *w3 [[buffer(9)]], device const ushort *s3 [[buffer(10)]], device const ushort *b3 [[buffer(11)]],
                     device const float *x [[buffer(12)]], device float *o0 [[buffer(13)]], device float *o1 [[buffer(14)]],
                     device float *o2 [[buffer(15)]], device float *o3 [[buffer(16)]],
                     device const uint *halt [[buffer(17)]], device const ushort *nw [[buffer(18)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float ss = 0, a;
  uint which = 0;
  if (row < p[1]) {
    a = qndots(w0 + row * words, s0 + row * grp, b0 + row * grp, x, nw, words, t.x, ss);
  } else if (row < p[1] + p[2]) {
    row -= p[1]; which = 1;
    a = qndots(w1 + row * words, s1 + row * grp, b1 + row * grp, x, nw, words, t.x, ss);
  } else if (row < p[1] + p[2] + p[3]) {
    row -= p[1] + p[2]; which = 2;
    a = qndots(w2 + row * words, s2 + row * grp, b2 + row * grp, x, nw, words, t.x, ss);
  } else {
    row -= p[1] + p[2] + p[3]; which = 3;
    a = qndots(w3 + row * words, s3 + row * grp, b3 + row * grp, x, nw, words, t.x, ss);
  }
  a = simd_sum(a) * rsqrt(simd_sum(ss) / float(p[0]) + as_type<float>(p[4]));
  if (t.x == 0) {
    if (which == 0) o0[row] = a;
    else if (which == 1) o1[row] = a;
    else if (which == 2) o2[row] = a;
    else o3[row] = a;
  }
}
// The shared expert's gate and up rows and their activation in one run:
// ff[row] = silu(gate row . x) * (up row . x). p: H
kernel void q35shmlp(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                     device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                     device const float *x [[buffer(6)]], device float *ff [[buffer(7)]],
                     device const uint *halt [[buffer(8)]],
                     constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float a = simd_sum(qdot(wg + row * words, sg + row * grp, bg + row * grp, x, words, t.x));
  float c = simd_sum(qdot(wu + row * words, su + row * grp, bu + row * grp, x, words, t.x));
  if (t.x == 0) ff[row] = a / (1.0f + exp(-a)) * c;
}
// Its down rows added to the layer's output by the sigmoid of the
// shared expert's gate: x[row] += sigmoid(gate[0]) * (down row . ff). p: the rows' width
kernel void q35shdown(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                      device const ushort *b [[buffer(2)]], device const float *ff [[buffer(3)]],
                      device const float *gate [[buffer(4)]], device float *x [[buffer(5)]],
                      device const uint *halt [[buffer(6)]],
                      constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  if (halt[0] != 0) return;
  uint words = p[0] / 8, grp = p[0] / 64, row = t.y;
  float a = simd_sum(qdot(w + row * words, s + row * grp, b + row * grp, ff, words, t.x));
  if (t.x == 0) x[row] += a / (1.0f + exp(-gate[0]));
}

// Fast 4-SIMDgroup/TG single-pass dense SwiGLU gate+up (reads x ONCE per word, 4 rows/TG).
// Grid: 128 by (rows + 3) / 4, threadgroup 128. p: H, rows
kernel void q35shmlpf(device const uint *wg [[buffer(0)]], device const ushort *sg [[buffer(1)]], device const ushort *bg [[buffer(2)]],
                      device const uint *wu [[buffer(3)]], device const ushort *su [[buffer(4)]], device const ushort *bu [[buffer(5)]],
                      device const float *x [[buffer(6)]], device float *ff [[buffer(7)]],
                      constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                      uint sgi [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  uint H = p[0], rows = p[1];
  uint row = gt.y * 4u + sgi;
  if (row >= rows) return;
  uint words = H >> 3, grp = H >> 6;
  const device uint *wgr = wg + ulong(row) * words;
  const device ushort *sgr = sg + ulong(row) * grp;
  const device ushort *bgr = bg + ulong(row) * grp;
  const device uint *wur = wu + ulong(row) * words;
  const device ushort *sur = su + ulong(row) * grp;
  const device ushort *bur = bu + ulong(row) * grp;
  float ag = 0.0f, au = 0.0f;
  for (uint i = lane; i < words; i += 32u) {
    uint o = i << 3;
    float4 y0 = ld4(x + o), y1 = ld4(x + o + 4);
    float sy = sum4(y0) + sum4(y1);
    uint vg = wgr[i], vu = wur[i];
    uint g = i >> 3;
    ag += bf(sgr[g]) * (dot4(nib4(vg), y0) + dot4(nib4(vg >> 16), y1)) + bf(bgr[g]) * sy;
    au += bf(sur[g]) * (dot4(nib4(vu), y0) + dot4(nib4(vu >> 16), y1)) + bf(bur[g]) * sy;
  }
  ag = simd_sum(ag);
  au = simd_sum(au);
  if (lane == 0u) ff[row] = (ag / (1.0f + exp(-ag))) * au;
}

static inline half4 nib4h(uint v) {
  return half4(half(v & 15u), half((v >> 4) & 15u), half((v >> 8) & 15u), half((v >> 12) & 15u));
}

// Fast FP16-activation register-only 4-bit projection for nb <= NB (4, 6, or 8) verify tokens.
// Uses uint2 (64-bit) weight loads sharing one BF16 scale/bias per 16 weights and pure half4 FMA accumulators.
// Grid: 128 by (rows + 3) / 4, threadgroup 128. p: k, rows, nb (<= NB)
template <int NB>
kernel void q35linvh_n(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                       device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]],
                       device float *out [[buffer(4)]], constant uint *p [[buffer(30)]],
                       uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                       uint lane [[thread_index_in_simdgroup]]) {
  uint k = p[0], rows = p[1], nb = p[2];
  uint row = gt.y * 4u + sg;
  if (row >= rows) return;
  uint pairs = k >> 4, grp = k >> 6;
  const device uint2 *wr2 = (const device uint2 *)(w + ulong(row) * (k >> 3));
  const device ushort *sr = s + ulong(row) * grp;
  const device ushort *br = b + ulong(row) * grp;
  const device half *xb[NB];
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) xb[t] = x + ulong(uint(t) < nb ? uint(t) : 0u) * k;
  half4 acc[NB];
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) acc[t] = 0;
  for (uint i = lane; i < pairs; i += 32u) {
    uint2 v = wr2[i];
    uint g = i >> 2, o = i << 4;
    half sc = half(bf(sr[g])), bi = half(bf(br[g]));
    half4 w0 = fma(nib4h(v.x), sc, bi), w1 = fma(nib4h(v.x >> 16), sc, bi);
    half4 w2 = fma(nib4h(v.y), sc, bi), w3 = fma(nib4h(v.y >> 16), sc, bi);
    #pragma clang loop unroll(full)
    for (int t = 0; t < NB; t++) {
      const device half *xt = xb[t] + o;
      acc[t] = fma(w0, *(const device half4 *)(xt), acc[t]);
      acc[t] = fma(w1, *(const device half4 *)(xt + 4), acc[t]);
      acc[t] = fma(w2, *(const device half4 *)(xt + 8), acc[t]);
      acc[t] = fma(w3, *(const device half4 *)(xt + 12), acc[t]);
    }
  }
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) {
    if (uint(t) < nb) {
      float a = simd_sum(float((acc[t].x + acc[t].y) + (acc[t].z + acc[t].w)));
      if (lane == 0u) out[ulong(t) * rows + row] = a;
    }
  }
}
template [[host_name("q35linvh4")]] kernel void q35linvh_n<4>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device float *out [[buffer(4)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
template [[host_name("q35linvh6")]] kernel void q35linvh_n<6>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device float *out [[buffer(4)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
template [[host_name("q35linvh8")]] kernel void q35linvh_n<8>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device float *out [[buffer(4)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);

// Fast FP16-activation register-only 4-bit projection + residual add for nb <= NB (4, 6, or 8).
template <int NB>
kernel void q35linvaddh_n(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
                          device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]],
                          device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
                          constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]],
                          uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]) {
  uint k = p[0], rows = p[1], nb = p[2];
  uint row = gt.y * 4u + sg;
  if (row >= rows) return;
  uint pairs = k >> 4, grp = k >> 6;
  const device uint2 *wr2 = (const device uint2 *)(w + ulong(row) * (k >> 3));
  const device ushort *sr = s + ulong(row) * grp;
  const device ushort *br = b + ulong(row) * grp;
  const device half *xb[NB];
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) xb[t] = x + ulong(uint(t) < nb ? uint(t) : 0u) * k;
  half4 acc[NB];
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) acc[t] = 0;
  for (uint i = lane; i < pairs; i += 32u) {
    uint2 v = wr2[i];
    uint g = i >> 2, o = i << 4;
    half sc = half(bf(sr[g])), bi = half(bf(br[g]));
    half4 w0 = fma(nib4h(v.x), sc, bi), w1 = fma(nib4h(v.x >> 16), sc, bi);
    half4 w2 = fma(nib4h(v.y), sc, bi), w3 = fma(nib4h(v.y >> 16), sc, bi);
    #pragma clang loop unroll(full)
    for (int t = 0; t < NB; t++) {
      const device half *xt = xb[t] + o;
      acc[t] = fma(w0, *(const device half4 *)(xt), acc[t]);
      acc[t] = fma(w1, *(const device half4 *)(xt + 4), acc[t]);
      acc[t] = fma(w2, *(const device half4 *)(xt + 8), acc[t]);
      acc[t] = fma(w3, *(const device half4 *)(xt + 12), acc[t]);
    }
  }
  #pragma clang loop unroll(full)
  for (int t = 0; t < NB; t++) {
    if (uint(t) < nb) {
      float a = simd_sum(float((acc[t].x + acc[t].y) + (acc[t].z + acc[t].w)));
      if (lane == 0u) out[ulong(t) * rows + row] = res[ulong(t) * rows + row] + a;
    }
  }
}
template [[host_name("q35linvaddh4")]] kernel void q35linvaddh_n<4>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
template [[host_name("q35linvaddh6")]] kernel void q35linvaddh_n<6>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);
template [[host_name("q35linvaddh8")]] kernel void q35linvaddh_n<8>(device const uint *w [[buffer(0)]], device const ushort *s [[buffer(1)]],
    device const ushort *b [[buffer(2)]], device const half *x [[buffer(3)]], device const float *res [[buffer(4)]], device float *out [[buffer(5)]],
    constant uint *p [[buffer(30)]], uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]], uint lane [[thread_index_in_simdgroup]]);

// BF16 matvec: out[row] = sum_j bf(w[row, j]) * x[j] (for MTP fc [H, 2*H]).
// Grid: 128 by (rows + 3) / 4, threadgroup 128. p: k, rows
kernel void q35bflin(device const uint *w [[buffer(0)]], device const float *x [[buffer(1)]],
                     device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                     uint2 gt [[thread_position_in_grid]], uint sg [[simdgroup_index_in_threadgroup]],
                     uint lane [[thread_index_in_simdgroup]]) {
  uint k = p[0], rows = p[1];
  uint row = gt.y * 4u + sg;
  if (row >= rows) return;
  uint pairs = k >> 2;
  const device uint2 *wr = (const device uint2 *)(w + ulong(row) * (k >> 1));
  float acc = 0.0f;
  for (uint i = lane; i < pairs; i += 32u) {
    uint2 v = wr[i];
    float4 wf = float4(bf(v.x & 65535u), bf(v.x >> 16), bf(v.y & 65535u), bf(v.y >> 16));
    acc += dot4(wf, ld4(x + (i << 2)));
  }
  acc = simd_sum(acc);
  if (lane == 0u) out[row] = acc;
}

// Non-destructive Gated DeltaNet batch step for speculative verify: reads state_in (const),
// writes updated state after n positions to state_out (leaving state_in intact for partial-accept replay).
// p: Dk, Hk, Hv, Dv, where v starts in c, n, C
kernel void q35deltab_v(device const float *qn [[buffer(0)]], device const float *kn [[buffer(1)]],
                        device const float *c [[buffer(2)]], device const float *a [[buffer(3)]],
                        device const float *b [[buffer(4)]], device const float *alog [[buffer(5)]],
                        device const ushort *dtb [[buffer(6)]], device const float *state_in [[buffer(7)]],
                        device float *state_out [[buffer(8)]], device float *y [[buffer(9)]],
                        constant uint *p [[buffer(30)]], uint2 t [[thread_position_in_grid]]) {
  uint Dk = p[0], Hk = p[1], Hv = p[2], Dv = p[3], n = p[5], C = p[6];
  uint hv = t.y / Dv, dv = t.y % Dv, hk = hv / (Hv / Hk), i = t.x * 4;
  uint off = (hv * Dv + dv) * Dk + i;
  float4 s = ld4(state_in + off);
  float ea = exp(alog[hv]), db = bf(dtb[hv]);
  for (uint pp = 0; pp < n; pp++) {
    float sp = a[pp * Hv + hv] + db;
    sp = sp > 20.0f ? sp : log(1.0f + exp(sp));
    float g = exp(-ea * sp);
    float beta = 1.0f / (1.0f + exp(-b[pp * Hv + hv]));
    float4 k = ld4(kn + (pp * Hk + hk) * Dk + i);
    s *= g;
    float mem = simd_sum(dot(s, k));
    float delta = (c[pp * C + p[4] + hv * Dv + dv] - mem) * beta;
    s += k * delta;
    float o = simd_sum(dot(s, ld4(qn + (pp * Hk + hk) * Dk + i)));
    if (t.x == 0) y[pp * Hv * Dv + t.y] = o;
  }
  *(device packed_float4 *)(state_out + off) = packed_float4(s);
}
