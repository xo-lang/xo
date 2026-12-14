#include "winc.h"

// 0: 64 bytes; 1: 4 MiB (more than one write piece of the copied path)
static unsigned char small[64];
static unsigned char big[4 << 20];

struct winc_win winc_buf(int64_t which) {
  struct winc_win w = {small, sizeof small};
  if (which == 1) {
    w.p = big;
    w.n = sizeof big;
  }
  return w;
}

void winc_fill(int64_t which, int64_t at, int64_t n, int64_t seed) {
  unsigned char *b = which == 1 ? big : small;
  for (int64_t i = 0; i < n; i++) b[at + i] = (unsigned char)((i * 7 + seed) % 251);
}

int64_t winc_sum(int64_t which, int64_t at, int64_t n) {
  const unsigned char *b = which == 1 ? big : small;
  int64_t s = 0;
  for (int64_t i = 0; i < n; i++) s += b[at + i];
  return s;
}
