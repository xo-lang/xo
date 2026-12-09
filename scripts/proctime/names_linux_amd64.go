//go:build linux && amd64

package main

import "syscall"

// amd64 keeps the older calls arm64 never had
func init() {
	for nr, s := range map[int]string{
		syscall.SYS_POLL:       "poll",
		syscall.SYS_SELECT:     "select",
		syscall.SYS_EPOLL_WAIT: "epoll_wait",
		syscall.SYS_OPEN:       "open",
		syscall.SYS_STAT:       "stat",
		syscall.SYS_ACCEPT:     "accept",
	} {
		sysNames[nr] = s
	}
}
