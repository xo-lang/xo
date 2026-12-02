#include <stddef.h>
struct inp_pt {
	int x;
	int y;
};
int inp_sum(int *xs, int n);
int inp_len(void *p, size_t n);
int inp_twice(int *v);
int inp_pt_sum(struct inp_pt *p);
int inp_out(int *v);
