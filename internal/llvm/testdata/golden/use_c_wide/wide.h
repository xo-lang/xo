#ifndef WIDE_H
#define WIDE_H
#include <stddef.h>
#include <stdint.h>
/* wide strings (decision 0748): UTF-16 through char16_t and Win32 style
   typedefs of it, UTF-32 through wchar_t (4 bytes on the Mac and Linux) */
typedef unsigned short char16_t;
typedef char16_t WCHAR16;
typedef const WCHAR16 *LPCWSTR16;
typedef WCHAR16 *LPWSTR16;

/* units before the NUL */
int wide_units(LPCWSTR16 s);
/* the sum of len units: a string with its length, no NUL needed */
int wide_sum(const char16_t *s, int len);
size_t wide_len32(const wchar_t *s);
/* GetModuleFileNameW's shape: the units written, or the size needed */
uint32_t wide_fill(LPWSTR16 buf, uint32_t nSize);
/* GetComputerNameW's shape: *lpcchName in is the capacity, out the
   units written, or the size needed with 0 returned */
int wide_name(char16_t *buf, uint32_t *lpcchName);
const char16_t *wide_hello(void);
const wchar_t *wide_hello32(void);
#endif
