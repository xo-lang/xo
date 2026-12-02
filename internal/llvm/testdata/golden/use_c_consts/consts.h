#ifndef CONSTS_H
#define CONSTS_H
#include <stdint.h>
/* #define integer constants (decision 0748 part 5) */
typedef uint32_t DWORD;
enum consts_color { CONSTS_RED = 3, CONSTS_BLUE = 7 };
#define CONSTS_ONE 1
#define CONSTS_HEX 0x7fff
#define CONSTS_BIG 0xFFFFFFFFu
#define CONSTS_NEG (-42)
#define CONSTS_SHIFT (1 << 20)
#define CONSTS_SUM (CONSTS_ONE + CONSTS_HEX)
#define CONSTS_CAST ((DWORD)0x10)
#define CONSTS_KILL_ON_CLOSE 0x00002000
#define CONSTS_ENUM_REF (CONSTS_BLUE * 2)
#define CONSTS_SIZE sizeof(int64_t)
#define CONSTS_NAME "dropped: a string"
#define CONSTS_RATE 1.5
#define CONSTS_PTR ((void *)-1)
#define CONSTS_FN(x) ((x) + 1)
#define CONSTS_GONE 9
#undef CONSTS_GONE
#define CONSTS_UNDEFINED_REF (CONSTS_NOWHERE + 1)
int consts_twice(int x);
#endif
