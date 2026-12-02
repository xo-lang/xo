#include "inp.h"
int inp_sum(int *xs, int n) {
	int s = 0;
	for (int i = 0; i < n; i++) {
		s += xs[i];
	}
	return s;
}
int inp_len(void *p, size_t n) {
	if (!p) {
		return -1;
	}
	int s = 0;
	for (size_t i = 0; i < n; i++) {
		s += ((unsigned char *)p)[i];
	}
	return s;
}
int inp_twice(int *v) {
	return *v * 2;
}
int inp_pt_sum(struct inp_pt *p) {
	return p->x + p->y;
}
int inp_out(int *v) {
	*v = 7;
	return 1;
}
