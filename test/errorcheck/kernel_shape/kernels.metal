#include <metal_stdlib>
using namespace metal;

// xo:shape a: [M, K]
// xo:shape b: [K, N]
// xo:shape out: [M, N]
kernel void lora_gemm(
    device const float *a [[buffer(0)]],
    device const float *b [[buffer(1)]],
    device float *out [[buffer(2)]],
    constant uint *p [[buffer(30)]]) {
  uint M = p[0]; uint N = p[1]; uint K = p[2];
  out[0] = a[0] + b[0] + float(M + N + K);
}

// xo:shape logits: [T, V]
// xo:shape mask: [T]
// xo:shape loss: [T]
kernel void ce_loss_masked(
    device const float *logits [[buffer(0)]],
    device const float *mask [[buffer(1)]],
    device float *loss [[buffer(2)]],
    constant uint *p [[buffer(30)]]) {
  uint T = p[0]; uint V = p[1];
  loss[0] = logits[0] * mask[0] + float(T + V);
}
