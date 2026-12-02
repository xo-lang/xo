#ifndef OUTP_H
#define OUTP_H
#include <stdint.h>
/* out and in-out pointer parameters (decision 0748 part 1) */
int outp_divmod(int a, int b, int *rem);
void outp_swap(int64_t *x, int64_t *y);
void outp_scale(double *v, double by);
_Bool outp_parse(const char *s, int *out, unsigned char *digits);
void outp_bump(_Bool *flag, uint16_t *hits);
#endif
