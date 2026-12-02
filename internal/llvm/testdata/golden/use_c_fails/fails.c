#include <errno.h>
#include <string.h>
#include "fails.h"

struct fails_cell {
	int v;
};

static struct fails_cell cell;

int fails_open(const char *path) {
	if (strcmp(path, "missing") == 0) {
		errno = ENOENT;
		return -1;
	}
	return 3;
}

int fails_status(int code) {
	errno = 0;
	return code;
}

unsigned int fails_flags(int ok) {
	if (!ok) {
		errno = EACCES;
		return 0xFFFFFFFFu;
	}
	return 7;
}

int fails_div(int a, int b, int *q) {
	if (b == 0) {
		errno = EINVAL;
		return -1;
	}
	*q = a / b;
	return 0;
}

struct fails_cell *fails_alloc(int64_t n) {
	if (n < 0) {
		errno = EINVAL;
		return 0;
	}
	return &cell;
}

double fails_ratio(int a) {
	return a / 2.0;
}
