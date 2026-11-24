// C that needs more of libc than wasmc.xo's runtime file gives: each
// function here comes from wasi-libc (decision 0759 step 4), compiled by
// xo from std/native/wasilibc and linked member by member.
#include <errno.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <strings.h>
#include <time.h>
#include "wl.h"

int64_t wl_strftime(int64_t t) {
	time_t tt = (time_t)t;
	struct tm tm;
	char buf[64];
	if (!gmtime_r(&tt, &tm)) {
		return -1;
	}
	size_t n = strftime(buf, sizeof buf, "%Y-%m-%d %H:%M:%S %a %j", &tm);
	printf("strftime %s\n", buf);
	return (int64_t)n;
}

double wl_strtod(const char *s) {
	char *end = 0;
	double d = strtod(s, &end);
	return d + (double)(end - s) / 1000.0;
}

static int cmp(const void *a, const void *b) {
	int x = *(const int *)a, y = *(const int *)b;
	return (x > y) - (x < y);
}

int64_t wl_bsearch(int64_t k) {
	static const int v[] = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29};
	int key = (int)k;
	const int *p = bsearch(&key, v, sizeof v / sizeof v[0], sizeof v[0], cmp);
	return p ? (int64_t)(p - v) : -1;
}

int64_t wl_tokens(const char *s) {
	char buf[128];
	strncpy(buf, s, sizeof buf - 1);
	buf[sizeof buf - 1] = 0;
	char *save = 0;
	int64_t n = 0;
	for (char *t = strtok_r(buf, ", ", &save); t; t = strtok_r(0, ", ", &save)) {
		n = n * 10 + (int64_t)strlen(t);
	}
	return n;
}

int64_t wl_casecmp(const char *a, const char *b) {
	int r = strcasecmp(a, b);
	return (r > 0) - (r < 0);
}

int64_t wl_errno(void) {
	errno = 0;
	double r = strtod("1e999", 0);
	return (int64_t)(errno == ERANGE) * 10 + (int64_t)isinf(r);
}
