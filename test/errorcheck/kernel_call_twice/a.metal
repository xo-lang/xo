// One of two sources that both declare `amax` (decision 0770, XO1527).
kernel void amax(device const float *v [[buffer(0)]], device float *o [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  if (g < p[0]) o[g] = v[g] * float(p[1]);
}
kernel void same(device float *o [[buffer(0)]], uint g [[thread_position_in_grid]]) {
  o[g] = 1;
}
