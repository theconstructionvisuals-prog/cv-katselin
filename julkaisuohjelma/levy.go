package main

import "syscall"

func vapaaTila(p string) int64 {
	var s syscall.Statfs_t
	if syscall.Statfs(p, &s) != nil {
		return 0
	}
	return int64(s.Bavail) * int64(s.Bsize)
}
