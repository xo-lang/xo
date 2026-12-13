#include <stdint.h>

// A window over C memory: a non-const pointer and a length (core 4.5).
struct atc_win {
  void *p;
  int64_t n;
};

struct atc_win atc_get(int64_t at, int64_t n);
int64_t atc_byte(int64_t i);
