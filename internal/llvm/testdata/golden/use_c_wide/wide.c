#include "wide.h"

/* "héllo 🌍": the globe is a surrogate pair */
static const char16_t greet[] = {'h', 0xE9, 'l', 'l', 'o', ' ', 0xD83C, 0xDF0D, 0};

int wide_units(LPCWSTR16 s) {
	int n = 0;
	while (s[n]) {
		n++;
	}
	return n;
}

int wide_sum(const char16_t *s, int len) {
	int t = 0;
	for (int i = 0; i < len; i++) {
		t += s[i];
	}
	return t;
}

size_t wide_len32(const wchar_t *s) {
	size_t n = 0;
	while (s[n]) {
		n++;
	}
	return n;
}

uint32_t wide_fill(LPWSTR16 buf, uint32_t nSize) {
	uint32_t n = 8;
	if (nSize < n + 1) {
		return n + 1;
	}
	for (uint32_t i = 0; i <= n; i++) {
		buf[i] = greet[i];
	}
	return n;
}

int wide_name(char16_t *buf, uint32_t *lpcchName) {
	/* "host世" */
	static const char16_t nm[] = {'h', 'o', 's', 't', 0x4E16, 0};
	uint32_t n = 5;
	if (*lpcchName < n + 1) {
		*lpcchName = n + 1;
		return 0;
	}
	for (uint32_t i = 0; i <= n; i++) {
		buf[i] = nm[i];
	}
	*lpcchName = n;
	return 1;
}

const char16_t *wide_hello(void) {
	return greet;
}

const wchar_t *wide_hello32(void) {
	return L"wide \U0001F30D";
}
