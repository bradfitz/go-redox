// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

import "unsafe"

// Redox futex syscall; SYS_FUTEX=240 with Linux-compatible op numbering
// (FUTEX_WAIT=0, FUTEX_WAKE=1). Relibc does not export a C `syscall(3)`
// helper, so we invoke the kernel directly via the x86_64 `syscall`
// instruction (see runtime·redoxSyscall6 in sys_redox_amd64.s). We
// switched Redox from lock_sema to lock_futex because relibc's sem_wait
// occasionally returned 0 without a matching sem_post, producing
// spurious wakeups that corrupted stoplockedm's invariant.
const (
	_SYS_FUTEX  = 240
	_FUTEX_WAIT = 0
	_FUTEX_WAKE = 1
)

func redoxSyscall6(nr, a1, a2, a3, a4, a5, a6 uintptr) (r1, errno uintptr)

//go:nosplit
func futexsleep(addr *uint32, val uint32, ns int64) {
	var tsPtr uintptr
	if ns >= 0 {
		var ts timespec
		ts.tv_sec = ns / 1000000000
		ts.tv_nsec = int64(ns % 1000000000)
		tsPtr = uintptr(unsafe.Pointer(&ts))
	}
	redoxSyscall6(_SYS_FUTEX, uintptr(unsafe.Pointer(addr)),
		_FUTEX_WAIT, uintptr(val), tsPtr, 0, 0)
}

//go:nosplit
func futexwakeup(addr *uint32, cnt uint32) {
	redoxSyscall6(_SYS_FUTEX, uintptr(unsafe.Pointer(addr)),
		_FUTEX_WAKE, uintptr(cnt), 0, 0, 0)
}
