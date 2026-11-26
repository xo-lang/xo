#include <stdint.h>

// A window over a C buffer, and the sum of n of its bytes from at.
struct bnc_win {
  void *p;
  int64_t n;
};

struct bnc_win bnc_buf(void);
int64_t bnc_sum(int64_t at, int64_t n);
