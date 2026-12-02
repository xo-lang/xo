#include <string.h>
#include "bufs.h"

long bufs_read(int which, void *buf, size_t cap) {
	const char *src = which == 0 ? "hello, buffer" : "";
	size_t n = strlen(src);
	if (n > cap) {
		n = cap;
	}
	memcpy(buf, src, n);
	return (long)n;
}

int bufs_name(char *buf, DWORD *len) {
	static const char name[] = "crosswalk-host";
	DWORD need = (DWORD)(sizeof name - 1);
	if (*len < need) {
		*len = need;
		return 0;
	}
	memcpy(buf, name, need);
	*len = need;
	return 1;
}

void bufs_squares(int32_t *out, int count) {
	for (int i = 0; i < count; i++) {
		out[i] = (int32_t)(i * i);
	}
}
