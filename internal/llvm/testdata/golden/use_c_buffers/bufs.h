#ifndef BUFS_H
#define BUFS_H
#include <stddef.h>
#include <stdint.h>
/* buffers C fills (decision 0748 part 2) */
typedef uint32_t DWORD;
/* read style: fills up to cap bytes, returns how many */
long bufs_read(int which, void *buf, size_t cap);
/* Win32 style: *len is the capacity in, the length (or the size needed) out */
int bufs_name(char *buf, DWORD *len);
/* numbers, no C result: the whole capacity comes back */
void bufs_squares(int32_t *out, int count);
#endif
