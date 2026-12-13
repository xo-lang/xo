#include "atc.h"

// 32 bytes aligned to 8, so offset k of the window is aligned as k is.
static _Alignas(8) unsigned char store[32];

// The n bytes of store at at.
struct atc_win atc_get(int64_t at, int64_t n) {
  struct atc_win w = {store + at, n};
  return w;
}

int64_t atc_byte(int64_t i) { return store[i]; }
