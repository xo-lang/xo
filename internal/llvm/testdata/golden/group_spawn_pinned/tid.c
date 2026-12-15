#include <stdint.h>
#if defined(_WIN32)
#include <windows.h>
int64_t tid_self(void) { return (int64_t)GetCurrentThreadId(); }
#elif defined(__wasm__)
int64_t tid_self(void) { return 1; }
#else
#include <pthread.h>
int64_t tid_self(void) { return (int64_t)(uintptr_t)pthread_self(); }
#endif
