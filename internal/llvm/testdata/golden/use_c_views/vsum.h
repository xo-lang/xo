#ifndef VSUM_H
#define VSUM_H
#include <stdint.h>
double vsum_f32(const float *p, int n);
int64_t vsum_i16(const int16_t *p, int len);
double vsum_f64(const double *data, int64_t count);
#endif
