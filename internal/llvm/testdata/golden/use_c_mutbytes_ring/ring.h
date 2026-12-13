#include <stdint.h>

// A window over C memory: a non-const pointer and a length (core 4.5).
struct ring_win {
  void *p;
  int64_t n;
};

struct ring_win ring_get(void);
