#include "ring.h"

// a ring of 64 eight byte slots at 64, its head (written by the
// producer) at 0 and its tail (written by the consumer) at 8
static _Alignas(64) unsigned char mem[64 + 64 * 8];

struct ring_win ring_get(void) {
  struct ring_win w = {mem, sizeof mem};
  return w;
}
