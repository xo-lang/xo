//go:build linux

package main

import "syscall"

// the syscalls a blocked thread is usually found in, numbered by Go's
// syscall package for this architecture (no hand-typed tables)
func init() {
	for nr, s := range map[int]string{
		syscall.SYS_READ:            "read",
		syscall.SYS_WRITE:           "write",
		syscall.SYS_READV:           "readv",
		syscall.SYS_WRITEV:          "writev",
		syscall.SYS_PREAD64:         "pread64",
		syscall.SYS_PWRITE64:        "pwrite64",
		syscall.SYS_OPENAT:          "openat",
		syscall.SYS_CLOSE:           "close",
		syscall.SYS_FSTAT:           "fstat",
		syscall.SYS_FSYNC:           "fsync",
		syscall.SYS_FUTEX:           "futex",
		syscall.SYS_NANOSLEEP:       "nanosleep",
		syscall.SYS_CLOCK_NANOSLEEP: "clock_nanosleep",
		syscall.SYS_EPOLL_PWAIT:     "epoll_pwait",
		syscall.SYS_EPOLL_CTL:       "epoll_ctl",
		syscall.SYS_PSELECT6:        "pselect6",
		syscall.SYS_PPOLL:           "ppoll",
		syscall.SYS_SCHED_YIELD:     "sched_yield",
		syscall.SYS_MMAP:            "mmap",
		syscall.SYS_MUNMAP:          "munmap",
		syscall.SYS_MPROTECT:        "mprotect",
		syscall.SYS_MADVISE:         "madvise",
		syscall.SYS_MREMAP:          "mremap",
		syscall.SYS_BRK:             "brk",
		syscall.SYS_WAIT4:           "wait4",
		syscall.SYS_WAITID:          "waitid",
		syscall.SYS_CLONE:           "clone",
		syscall.SYS_EXECVE:          "execve",
		syscall.SYS_EXIT_GROUP:      "exit_group",
		syscall.SYS_RT_SIGTIMEDWAIT: "rt_sigtimedwait",
		syscall.SYS_ACCEPT4:         "accept4",
		syscall.SYS_CONNECT:         "connect",
		syscall.SYS_SENDTO:          "sendto",
		syscall.SYS_RECVFROM:        "recvfrom",
		syscall.SYS_SENDMSG:         "sendmsg",
		syscall.SYS_RECVMSG:         "recvmsg",
		syscall.SYS_IOCTL:           "ioctl",
		syscall.SYS_GETDENTS64:      "getdents64",
	} {
		sysNames[nr] = s
	}
}
