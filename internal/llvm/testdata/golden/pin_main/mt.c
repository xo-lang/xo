#include <stdint.h>
// Whether the caller runs on the process's main thread. macOS and FreeBSD
// ask pthread_main_np; Linux compares the thread id with the process id;
// Windows records the thread that ran the constructors (before main).
#if defined(_WIN32)
#include <windows.h>
static DWORD main_id;
__attribute__((constructor)) static void mt_init(void) { main_id = GetCurrentThreadId(); }
int64_t mt_on_main(void) { return main_id != 0 && GetCurrentThreadId() == main_id; }
#elif defined(__wasm__)
int64_t mt_on_main(void) { return 1; }
#elif defined(__linux__)
#include <unistd.h>
#include <sys/syscall.h>
int64_t mt_on_main(void) { return syscall(SYS_gettid) == getpid(); }
#else
#include <pthread.h>
#if defined(__FreeBSD__)
#include <pthread_np.h>
#endif
int64_t mt_on_main(void) { return pthread_main_np() == 1; }
#endif
