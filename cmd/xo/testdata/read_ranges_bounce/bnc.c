#include "bnc.h"

static unsigned char store[4 << 20];

struct bnc_win bnc_buf(void) {
  struct bnc_win w = {store, sizeof store};
  return w;
}

int64_t bnc_sum(int64_t at, int64_t n) {
  int64_t s = 0;
  for (int64_t i = 0; i < n; i++) s += store[at + i];
  return s;
}
