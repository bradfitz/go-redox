// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

import "unsafe"

// dprintRaw writes b to fd via the raw Redox SYS_WRITE syscall. Useful
// from the sysvicall path itself, which dprintRedox recurses through.
//
//go:nosplit
//go:nowritebarrierrec
func dprintRaw(fd int, b []byte) {
	const _SYS_WRITE = 0x21000004
	if len(b) == 0 {
		return
	}
	redoxSyscall6(_SYS_WRITE, uintptr(fd), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)), 0, 0, 0)
}

// dprintRawDec writes v as decimal followed by suffix, to fd.
//
//go:nosplit
//go:nowritebarrierrec
func dprintRawDec(fd int, v uintptr, suffix []byte) {
	var buf [24]byte
	i := 23
	if v == 0 {
		buf[i] = '0'
	}
	for v > 0 && i >= 0 {
		buf[i] = byte('0' + v%10)
		v /= 10
		if v > 0 {
			i--
		}
	}
	const _SYS_WRITE = 0x21000004
	redoxSyscall6(_SYS_WRITE, uintptr(fd), uintptr(unsafe.Pointer(&buf[i])), uintptr(24-i), 0, 0, 0)
	if len(suffix) > 0 {
		redoxSyscall6(_SYS_WRITE, uintptr(fd), uintptr(unsafe.Pointer(&suffix[0])), uintptr(len(suffix)), 0, 0, 0)
	}
}

//go:nosplit
//go:nowritebarrierrec
func dprintRawHex(fd int, v uintptr) {
	var buf [19]byte
	buf[0] = '0'
	buf[1] = 'x'
	for i := 0; i < 16; i++ {
		nyb := byte((v >> uint(60-4*i)) & 0xf)
		if nyb < 10 {
			buf[2+i] = '0' + nyb
		} else {
			buf[2+i] = 'a' + (nyb - 10)
		}
	}
	buf[18] = '\n'
	const _SYS_WRITE = 0x21000004
	redoxSyscall6(_SYS_WRITE, uintptr(fd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0, 0, 0)
}

// dprintRedox writes b directly to fd 2 via libc_write, bypassing Go's
// printlock/buffered stderr path. Safe to call from contexts where getg()
// may not be valid (e.g. between relibc init and Go schedinit, inside
// sigtramp, from a newly-spawned OS thread before minit): asmsysvicall6
// detects g==nil and skips the errno dance. Best-effort — silently drops
// if libc_write has not yet been resolved by ld.so.
//
//go:nosplit
//go:nowritebarrierrec
func dprintRedox(b []byte) {
	if len(b) == 0 {
		return
	}
	sysvicall3(&libc_write, 2, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
}

// dprintRedoxHex prints label + 0xHEXHEX + \n. For tracing opaque scalars
// (fds, pointers, errno values) from contexts too early for runtime.print.
//
//go:nosplit
//go:nowritebarrierrec
func dprintRedoxHex(label []byte, v uintptr) {
	if len(label) > 0 {
		sysvicall3(&libc_write, 2, uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)))
	}
	var buf [19]byte
	buf[0] = '0'
	buf[1] = 'x'
	for i := 0; i < 16; i++ {
		nyb := byte((v >> uint(60-4*i)) & 0xf)
		if nyb < 10 {
			buf[2+i] = '0' + nyb
		} else {
			buf[2+i] = 'a' + (nyb - 10)
		}
	}
	buf[18] = '\n'
	sysvicall3(&libc_write, 2, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
}
