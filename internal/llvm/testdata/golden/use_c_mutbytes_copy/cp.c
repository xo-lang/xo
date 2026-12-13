#include "cp.h"

static unsigned char mem[64];

struct cp_win cp_get(void) {
  struct cp_win w = {mem, sizeof mem};
  return w;
}

// what C sees at byte i of the window
int64_t cp_byte(int64_t i) { return mem[i]; }
