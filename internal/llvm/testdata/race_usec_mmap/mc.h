// race_usec_mmap's C side (task #641): C that calls mmap and pthread's
// mutexes itself, built with --race for FreeBSD.
#ifndef MC_H
#define MC_H
#include <stdint.h>
int64_t mc_map(int64_t n);
#endif
