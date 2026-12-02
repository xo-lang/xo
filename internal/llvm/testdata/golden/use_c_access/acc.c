#include "acc.h"
#include <string.h>

int64_t acc_fill(void *buf, int64_t n) {
	struct acc_rec r;
	memset(&r, 0, sizeof r);
	r.cb = (uint32_t)sizeof r;
	strcpy(r.name, "proc-7");
	for (int i = 0; i < 3; i++) {
		r.pts[i].x = (int16_t)(i * 10 + 1);
		r.pts[i].y = (int16_t)(-i);
	}
	r.w.u = 0xDEADBEEF;
	for (int i = 0; i < 2; i++) {
		for (int j = 0; j < 3; j++) {
			r.grid[i][j] = i * 3 + j;
		}
	}
	*(int64_t *)&r.id = 1234567890123LL;
	r.flag = 1;
	r.ratio = 2.5;
	if (n >= (int64_t)sizeof r) {
		memcpy(buf, &r, sizeof r);
	}
	return (int64_t)sizeof r;
}

int64_t acc_sum(const void *buf, int64_t n) {
	struct acc_rec r;
	if (n < (int64_t)sizeof r) {
		return -1;
	}
	memcpy(&r, buf, sizeof r);
	int64_t s = r.pts[2].x + r.grid[1][2] + (int64_t)strlen(r.name);
	return r.flag ? s : -s;
}
