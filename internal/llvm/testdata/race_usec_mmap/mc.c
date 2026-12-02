#include <pthread.h>
#include <sys/mman.h>
#include "mc.h"

/* C's own mmap still reaches ThreadSanitizer's interceptor (bound in the
   static link) though the FreeBSD race link does not export it, and its
   pthread mutexes are libthr's through the interceptors, not the static
   shim's (task #641). */
int64_t mc_map(int64_t n) {
  pthread_mutex_t mu;
  pthread_mutex_init(&mu, 0);
  pthread_mutex_lock(&mu);
  unsigned char *p = mmap(0, (size_t)n, PROT_READ | PROT_WRITE, MAP_ANON | MAP_PRIVATE, -1, 0);
  int64_t v = -1;
  if (p != MAP_FAILED) {
    p[0] = 7;
    v = p[0];
    munmap(p, (size_t)n);
  }
  pthread_mutex_unlock(&mu);
  pthread_mutex_destroy(&mu);
  return v;
}
