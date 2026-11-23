#include "vsum.h"
double vsum_f32(const float *p, int n) { double s = 0; for (int i = 0; i < n; i++) s += p[i]; return s; }
int64_t vsum_i16(const int16_t *p, int len) { int64_t s = 0; for (int i = 0; i < len; i++) s += p[i]; return s; }
double vsum_f64(const double *data, int64_t count) { double s = 0; for (int64_t i = 0; i < count; i++) s += data[i]; return s; }
