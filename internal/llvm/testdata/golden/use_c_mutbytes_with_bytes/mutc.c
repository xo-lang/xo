#include "mutc.h"

static unsigned char store[16] = {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16};

// 0: the 16 byte store; 1: NULL with a length (an empty window); 2: a
// negative length (empty).
struct mutc_win mutc_get(int64_t which) {
  struct mutc_win w = {store, 16};
  if (which == 1) {
    w.p = 0;
    w.n = 7;
  } else if (which == 2) {
    w.n = -3;
  }
  return w;
}

int64_t mutc_sum(void) {
  int64_t s = 0;
  for (int i = 0; i < 16; i++) s += store[i];
  return s;
}
