// The other source: its `amax` reads four parameter words, its `same`
// is the same.
kernel void amax(device const float *v [[buffer(0)]], device float *o [[buffer(1)]],
                 constant uint *p [[buffer(30)]], uint g [[thread_position_in_grid]]) {
  if (g < p[0]) o[g] = v[g] * float(p[1] + p[2] + p[3]);
}
kernel void same(device float *o [[buffer(0)]], uint g [[thread_position_in_grid]]) {
  o[g] = 1;
}
