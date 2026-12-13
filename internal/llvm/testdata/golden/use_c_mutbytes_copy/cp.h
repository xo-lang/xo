#include <stdint.h>

// A window over C memory: a non-const pointer and a length (core 4.5).
struct cp_win {
  void *p;
  int64_t n;
};

struct cp_win cp_get(void);
int64_t cp_byte(int64_t i);
