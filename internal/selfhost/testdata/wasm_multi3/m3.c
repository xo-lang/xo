#include "m3.h"

/* an __int128 product: clang calls compiler-rt's __multi3 for it on
   wasm32 (task #1252) */
int64_t m3_lo(int64_t a, int64_t b) {
	return (int64_t)((__int128)a * (__int128)b);
}

int64_t m3_hi(int64_t a, int64_t b) {
	return (int64_t)(((__int128)a * (__int128)b) >> 64);
}

/* sqlite3MulInt64's check */
int64_t m3_ovf(int64_t a, int64_t b) {
	int64_t r;
	return __builtin_mul_overflow(a, b, &r) ? 1 : 0;
}
