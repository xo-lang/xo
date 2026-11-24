// The matmul and linear kernels of main.xo's demo (decision 0766): the
// GPU from Xo with no ML framework. Each kernel's shape constants are
// template parameters; each shape main.xo runs is one instantiation.
#include <metal_stdlib>
#include <metal_simdgroup_matrix>
#include <metal_tensor>
#include <MetalPerformancePrimitives/MetalPerformancePrimitives.h>
using namespace metal;
using namespace mpp::tensor_ops;
struct P { uint n; uint m; uint k; uint pad; };

// c = a b, one output a thread (n by k times k by m).
kernel void matmul(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                   device float *c [[buffer(2)]], constant P &p [[buffer(4)]],
                   uint2 g [[thread_position_in_grid]]) {
  if (g.x >= p.m || g.y >= p.n) return;
  float s0 = 0, s1 = 0, s2 = 0, s3 = 0;
  uint ra = g.y * p.k;
  uint i = 0;
  for (; i + 4 <= p.k; i += 4) {
    s0 += a[ra + i] * b[i * p.m + g.x];
    s1 += a[ra + i + 1] * b[(i + 1) * p.m + g.x];
    s2 += a[ra + i + 2] * b[(i + 2) * p.m + g.x];
    s3 += a[ra + i + 3] * b[(i + 3) * p.m + g.x];
  }
  for (; i < p.k; i++) s0 += a[ra + i] * b[i * p.m + g.x];
  c[g.y * p.m + g.x] = (s0 + s1) + (s2 + s3);
}

// c = a b, a tile of R by 4 * Q outputs a thread: each step of k reads R
// values of a and Q float4 of b's row for R * Q * 4 products. n a
// multiple of R, m of 4 * Q.
template <int R, int Q>
kernel void matmul_tiled_n(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                           device float *c [[buffer(2)]], constant P &p [[buffer(4)]],
                           uint2 g [[thread_position_in_grid]]) {
  uint i0 = g.y * R, j0 = g.x * (Q * 4);
  if (i0 + R > p.n || j0 + Q * 4 > p.m) return;
  const device float *ap = a + i0 * p.k;
  const device packed_float4 *bp = (const device packed_float4 *)(b + j0);
  device packed_float4 *cp = (device packed_float4 *)(c + i0 * p.m + j0);
  uint step = p.m / 4;
  float4 s[R][Q];
  for (int r = 0; r < R; r++)
    for (int q = 0; q < Q; q++) s[r][q] = 0;
  for (uint k = 0; k < p.k; k++) {
    float4 bq[Q];
    for (int q = 0; q < Q; q++) bq[q] = bp[k * step + q];
    for (int r = 0; r < R; r++) {
      float ar = ap[r * p.k + k];
      for (int q = 0; q < Q; q++) s[r][q] += ar * bq[q];
    }
  }
  for (int r = 0; r < R; r++)
    for (int q = 0; q < Q; q++) cp[r * step + q] = s[r][q];
}
template [[host_name("matmul_tiled")]] kernel void matmul_tiled_n<4, 2>(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint2 g [[thread_position_in_grid]]);

// c = a b by Metal's simdgroup matrices, the route of MLX's steel gemm
// (mlx/backend/metal/kernels/steel/gemm): the 32 threads of one SIMD
// group hold 8 by 8 fragments together, and a threadgroup computes a
// tile of F by F fragments, 8 values of k a step. Run with
// xg_run_groups, 32 threads a group. n and m multiples of 8 * F, k of 8.
template <int F>
kernel void matmul_simd_n(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                          device float *c [[buffer(2)]], constant P &p [[buffer(4)]],
                          uint3 tg [[threadgroup_position_in_grid]]) {
  uint i0 = tg.y * (8 * F), j0 = tg.x * (8 * F);
  if (i0 + 8 * F > p.n || j0 + 8 * F > p.m) return;
  simdgroup_float8x8 A[F], B[F], C[F][F];
  for (int i = 0; i < F; i++)
    for (int j = 0; j < F; j++) C[i][j] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
  for (uint k = 0; k < p.k; k += 8) {
    for (int i = 0; i < F; i++) {
      simdgroup_load(A[i], a + (i0 + 8 * i) * p.k + k, p.k);
      simdgroup_load(B[i], b + k * p.m + j0 + 8 * i, p.m);
    }
    for (int i = 0; i < F; i++)
      for (int j = 0; j < F; j++) simdgroup_multiply_accumulate(C[i][j], A[i], B[j], C[i][j]);
  }
  for (int i = 0; i < F; i++)
    for (int j = 0; j < F; j++) simdgroup_store(C[i][j], c + (i0 + 8 * i) * p.m + j0 + 8 * j, p.m);
}
template [[host_name("matmul_simd")]] kernel void matmul_simd_n<4>(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);

// c = a b as MLX's steel gemm blocks it (gemm.h, loader.h, mma.h): a
// threadgroup of four SIMD groups (128 threads) owns a 64 by 64 tile.
// Each step of 16 in k, every thread copies 8 values of a's block and 8
// of b's into threadgroup memory, then each SIMD group multiplies its 32
// by 32 quarter from there as 8 by 8 fragments. Run with xg_run_groups,
// 128 threads a group. n and m multiples of 64, k of 16.
kernel void matmul_steel(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                         device float *c [[buffer(2)]], constant P &p [[buffer(4)]],
                         uint3 tg [[threadgroup_position_in_grid]],
                         uint lid [[thread_index_in_threadgroup]],
                         uint sg [[simdgroup_index_in_threadgroup]]) {
  threadgroup float As[64 * 16];
  threadgroup float Bs[16 * 64];
  uint i0 = tg.y * 64, j0 = tg.x * 64;
  uint sm = (sg / 2) * 32, sn = (sg % 2) * 32;
  uint e = lid * 8;
  const device float *ap = a + (i0 + e / 16) * p.k + e % 16;
  const device float *bp = b + (e / 64) * p.m + j0 + e % 64;
  simdgroup_float8x8 A[4], B[4], C[4][4];
  for (int i = 0; i < 4; i++)
    for (int j = 0; j < 4; j++) C[i][j] = make_filled_simdgroup_matrix<float, 8, 8>(0.0f);
  for (uint k = 0; k < p.k; k += 16) {
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint q = 0; q < 8; q++) {
      As[e + q] = ap[k + q];
      Bs[e + q] = bp[k * p.m + q];
    }
    threadgroup_barrier(mem_flags::mem_threadgroup);
    for (uint kk = 0; kk < 16; kk += 8) {
      for (int i = 0; i < 4; i++) {
        simdgroup_load(A[i], As + (sm + 8 * i) * 16 + kk, 16);
        simdgroup_load(B[i], Bs + kk * 64 + sn + 8 * i, 64);
      }
      for (int i = 0; i < 4; i++)
        for (int j = 0; j < 4; j++) simdgroup_multiply_accumulate(C[i][j], A[i], B[j], C[i][j]);
    }
  }
  for (int i = 0; i < 4; i++)
    for (int j = 0; j < 4; j++) simdgroup_store(C[i][j], c + (i0 + sm + 8 * i) * p.m + j0 + sn + 8 * j, p.m);
}

// c = a b by MetalPerformancePrimitives' matmul2d (Metal 4), the
// primitive under MLX's "nax" kernels: a threadgroup of G SIMD groups
// computes a TM row by TN column tile, the primitive walks k. It adds
// into c, so c starts at zero. Run with xg_run_groups, 32 * G threads a
// group, m / TN by n / TM groups. Named matmul_mpp_RELAXED_TM_TN_G.
template <bool RELAXED, int TM, int TN, int G>
kernel void matmul_mpp_n(device float *a [[buffer(0)]], device float *b [[buffer(1)]],
                         device float *c [[buffer(2)]], constant P &p [[buffer(4)]],
                         uint3 tg [[threadgroup_position_in_grid]]) {
  tensor<device float, dextents<int32_t, 2>, tensor_inline> A(a, dextents<int32_t, 2>(p.k, p.n));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> B(b, dextents<int32_t, 2>(p.m, p.k));
  tensor<device float, dextents<int32_t, 2>, tensor_inline> C(c, dextents<int32_t, 2>(p.m, p.n));
  constexpr auto desc = matmul2d_descriptor(TM, TN, static_cast<int>(dynamic_extent), false, false, RELAXED);
  matmul2d<desc, execution_simdgroups<G>> op;
  auto mA = A.slice(0, tg.y * TM);
  auto mB = B.slice(tg.x * TN, 0);
  auto mC = C.slice(tg.x * TN, tg.y * TM);
  op.run(mA, mB, mC);
}
template [[host_name("matmul_mpp_false_64_32_4")]] kernel void matmul_mpp_n<false, 64, 32, 4>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_64_32_4")]] kernel void matmul_mpp_n<true, 64, 32, 4>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_32_32_1")]] kernel void matmul_mpp_n<true, 32, 32, 1>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_64_64_4")]] kernel void matmul_mpp_n<true, 64, 64, 4>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_128_64_4")]] kernel void matmul_mpp_n<true, 128, 64, 4>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_128_128_8")]] kernel void matmul_mpp_n<true, 128, 128, 8>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);
template [[host_name("matmul_mpp_true_64_64_8")]] kernel void matmul_mpp_n<true, 64, 64, 8>(device float *a [[buffer(0)]], device float *b [[buffer(1)]], device float *c [[buffer(2)]], constant P &p [[buffer(4)]], uint3 tg [[threadgroup_position_in_grid]]);

// y = W x with W's n rows of k BFloat16 read as they are in the file (a
// bfloat16 is the high half of a float32).
kernel void linear_bf16(device const ushort *w [[buffer(0)]], device const float *x [[buffer(1)]],
                        device float *y [[buffer(2)]], constant P &p [[buffer(4)]],
                        uint g [[thread_position_in_grid]]) {
  if (g >= p.n) return;
  const device ushort *r = w + g * p.k;
  float s0 = 0, s1 = 0, s2 = 0, s3 = 0;
  uint i = 0;
  for (; i + 4 <= p.k; i += 4) {
    s0 += as_type<float>(uint(r[i]) << 16) * x[i];
    s1 += as_type<float>(uint(r[i + 1]) << 16) * x[i + 1];
    s2 += as_type<float>(uint(r[i + 2]) << 16) * x[i + 2];
    s3 += as_type<float>(uint(r[i + 3]) << 16) * x[i + 3];
  }
  for (; i < p.k; i++) s0 += as_type<float>(uint(r[i]) << 16) * x[i];
  y[g] = (s0 + s1) + (s2 + s3);
}
