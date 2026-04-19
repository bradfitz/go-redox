// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

import "unsafe"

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
