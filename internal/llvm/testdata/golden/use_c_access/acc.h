#include <stdint.h>

struct acc_point {
	int16_t x;
	int16_t y;
};

union acc_word {
	uint32_t u;
	float f;
};

/* A variable sized record, as Toolhelp32 entries and kinfo_proc are:
   nested structs, a named union, fixed arrays and a char array. */
struct acc_rec {
	uint32_t cb;
	char name[12];
	struct acc_point pts[3];
	union acc_word w;
	int32_t grid[2][3];
	const int64_t id;
	_Bool flag;
	double ratio;
	void *opaque;
};

typedef struct {
	uint8_t tag;
	uint64_t big;
} acc_pair;

/* Fills a record the caller passes as a buffer of n bytes; returns the
   bytes it needs. */
int64_t acc_fill(void *buf, int64_t n);
/* Sums what a record holds (the caller sets it through the setters). */
int64_t acc_sum(const void *buf, int64_t n);
