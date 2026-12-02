#include "outp.h"

int outp_divmod(int a, int b, int *rem) {
	*rem = a % b;
	return a / b;
}

void outp_swap(int64_t *x, int64_t *y) {
	int64_t t = *x;
	*x = *y;
	*y = t;
}

void outp_scale(double *v, double by) {
	*v *= by;
}

_Bool outp_parse(const char *s, int *out, unsigned char *digits) {
	int v = 0;
	unsigned char n = 0;
	for (; *s; s++) {
		if (*s < '0' || *s > '9') {
			return 0;
		}
		v = v * 10 + (*s - '0');
		n++;
	}
	*out = v;
	*digits = n;
	return n > 0;
}

void outp_bump(_Bool *flag, uint16_t *hits) {
	*flag = !*flag;
	*hits += 1;
}
