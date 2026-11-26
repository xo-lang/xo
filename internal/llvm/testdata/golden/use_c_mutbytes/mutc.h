#include <stdint.h>

// A window over C memory: a non-const pointer and a length (core 4.5).
struct mutc_win {
  void *p;
  int64_t n;
};

struct mutc_win mutc_get(int64_t which);
int64_t mutc_sum(void);
