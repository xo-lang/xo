// Probe kernels for task #1051 (a measurement, not loaded by the engine): variants of ikxqfn (ink.metal) and ikxqf64h. Appended to ink.metal's source by inkxbench_test.xo.
// probes of ikxqfn (task #1051): product only (no decode), decode only (no product)
kernel void ikxqfnmm(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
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
    for (uint q = 0; q < (K_it > 100000 ? 4u : 0u); q++) {
      uint wi = thread_idx * 4 + q, r = wi / 8, wc = wi % 8;
      ulong row = ulong(group) * N + y_col + r;
      // (dequantize_scale and dequantize<T, 4>)
      const device uchar *wb = (const device uchar *)w + (row * (K / 8) + k * 8 + wc) * 4;
      uchar sv = s[row * (K / 16) + k * 4 + wc / 2];
      float es = float(ikxn_e4m3(sv));
      threadgroup IKH16 *o = Ws + r * BK_padded + wc * 8;
      #pragma clang loop unroll(full)
      for (uint n = 0; n < 4; n++) {
        uchar lo = wb[n], hi = wb[n] >> 4;
        o[2 * n] = static_cast<IKH16>(es * float(ikxn_fp4(lo)));
        o[2 * n + 1] = static_cast<IKH16>(es * float(ikxn_fp4(hi)));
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

kernel void ikxqfndq(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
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
      #pragma clang loop unroll(full)
      for (uint n = 0; n < 4; n++) {
        uchar lo = wb[n], hi = wb[n] >> 4;
        o[2 * n] = static_cast<IKH16>(es * float(ikxn_fp4(lo)));
        o[2 * n + 1] = static_cast<IKH16>(es * float(ikxn_fp4(hi)));
      }
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    #pragma clang loop unroll(disable)
    for (int kk1 = 0; kk1 < BK; kk1 += SK) {
      if (sg_active && K_it > 100000) {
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

// ikxqfn with half outputs (mlx stores its output type, not float32): the store width test of task #1051
kernel void ikxqfnh(device const IKH16 *x [[buffer(0)]], device const uint *w [[buffer(1)]],
                   device const uchar *s [[buffer(2)]], device const uint *offsets [[buffer(3)]],
                   device half *y [[buffer(4)]], constant uint *p [[buffer(30)]],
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
      #pragma clang loop unroll(full)
      for (uint n = 0; n < 4; n++) {
        uchar lo = wb[n], hi = wb[n] >> 4;
        o[2 * n] = static_cast<IKH16>(es * float(ikxn_fp4(lo)));
        o[2 * n + 1] = static_cast<IKH16>(es * float(ikxn_fp4(hi)));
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
  device half *yo = y + ulong(y_row + tm) * N + y_col + tn;
  #pragma clang loop unroll(full)
  for (short mm = 0; mm < 2; mm++) {
    #pragma clang loop unroll(full)
    for (short nn = 0; nn < 2; nn++) {
      #pragma clang loop unroll(full)
      for (short i = 0; i < 2; i++) {
        const short r = mm * 16 + fm + i * 8;
        if (r < sgp_sm) {
          #pragma clang loop unroll(full)
          for (short j = 0; j < 4; j++) { yo[ulong(r) * N + nn * 16 + fn + j] = half(D[mm][nn][i * 4 + j]); }
        }
      }
    }
  }
}

// ikxqf64h with the product skipped (the decode and the tile loads only), and with the decode skipped (the product only): probes for #1051
kernel void ikxqf64dq(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
    if (kk == 0xfffffff0u) op.run(mA, B, ct);
  }
  ct.store(mC);
}

kernel void ikxqf64mm(device IKH16 *a [[buffer(0)]], device const uint *w [[buffer(1)]],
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
      if (v == 0x7fffffffu && es == 3.0f) o[0] = IKH16(es);
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    auto mA = A.slice(kk, sl0);
    op.run(mA, B, ct);
  }
  ct.store(mC);
}
