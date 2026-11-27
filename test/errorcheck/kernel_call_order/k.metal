// Two kernels for the kernel_call error check (decision 0770).
kernel void add2(device const float *a [[buffer(0)]], device const float *b [[buffer(1)]],
                 device float *out [[buffer(2)]], constant uint *p [[buffer(30)]],
                 uint g [[thread_position_in_grid]]) {
  if (g < p[0]) out[g] = a[g] + b[g] * as_type<float>(p[1]);
}
kernel void fill(device float *out [[buffer(0)]], uint g [[thread_position_in_grid]]) {
  out[g] = 1;
}
kernel void scan(device const float *a [[buffer(0)]], device float *out [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  for (uint i = 0; i < 3; i++) out[g] += a[g] * float(p[i]);
}
kernel void gap(device const float *a [[buffer(0)]], device float *out [[buffer(2)]],
                uint g [[thread_position_in_grid]]) {
  out[g] = a[g];
}
#define ONE(NAME, V) \
kernel void NAME(device float *out [[buffer(0)]], uint g [[thread_position_in_grid]]) { \
  out[g] = V; \
}
ONE(one, 1)
ONE(two, 2)
