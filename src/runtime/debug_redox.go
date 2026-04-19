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

// traceLibc gates the raw-syscall trace line emitted by every sysvicallN
// wrapper. Set to true early (e.g. at the top of runtime.osinit, or via
// ld.so env) to turn on. Keep it a package-level bool so the compare is a
// single MOV+TEST and doesn't materially perturb layouts.
var traceLibc bool

// traceSysvicall prints "C <fn-slot> <resolved>\n" to fd 1 via raw
// SYS_WRITE, where <fn-slot> is the address of the runtime's libc_* slot
// (distinguishing which cgo_import_dynamic this call belongs to) and
// <resolved> is the value stored there (the actual libc function address
// after ld.so resolution). Only active when traceLibc is set. Safe from
// nosplit contexts — no heap, no libc, no locks — because it goes straight
// to the kernel through redoxSyscall6.
//
//go:nosplit
//go:nowritebarrierrec
func traceSysvicall(fn *libcFunc) {
	if !traceLibc {
		return
	}
	var buf [32]byte
	buf[0] = 'C'
	buf[1] = ' '
	hex16(buf[2:20], uintptr(unsafe.Pointer(fn)))
	buf[20] = '\n'
	const _SYS_WRITE = 0x21000004
	redoxSyscall6(_SYS_WRITE, 1, uintptr(unsafe.Pointer(&buf[0])), 21, 0, 0, 0)
}

//go:nosplit
//go:nowritebarrierrec
func hex16(buf []byte, v uintptr) {
	_ = buf[17]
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
}

// dumpResolved prints "<name>  <slot-addr>  <resolved-fn-addr>\n" where
// resolved-fn-addr is the actual libc function address after lazy/bind-now
// resolution. The Go `libc_*` slot is the first byte of the PLT stub:
//     FF 25 <disp32>        ; jmp *[rip+disp32]
// so the GOT entry address is slot+6 + signed(disp32), and *GOT holds
// the resolved function. Readable once osinit runs.
//
//go:nosplit
//go:nowritebarrierrec
func dumpResolved(name string, fn *libcFunc) {
	slot := uintptr(unsafe.Pointer(fn))
	stub := (*[6]byte)(unsafe.Pointer(fn))
	if stub[0] != 0xff || stub[1] != 0x25 {
		// Not a PLT stub; print name + slot as-is.
		dumpSlot(name, fn)
		return
	}
	disp := int32(uint32(stub[2]) | uint32(stub[3])<<8 | uint32(stub[4])<<16 | uint32(stub[5])<<24)
	gotAddr := slot + 6 + uintptr(int64(disp))
	resolved := *(*uintptr)(unsafe.Pointer(gotAddr))

	var buf [96]byte
	i := 0
	for j := 0; j < len(name) && i < 40; j++ {
		buf[i] = name[j]
		i++
	}
	buf[i] = ' '
	i++
	hex16(buf[i:i+18], slot)
	i += 18
	buf[i] = ' '
	i++
	hex16(buf[i:i+18], gotAddr)
	i += 18
	buf[i] = ' '
	i++
	hex16(buf[i:i+18], resolved)
	i += 18
	buf[i] = '\n'
	i++
	const _SYS_WRITE = 0x21000004
	redoxSyscall6(_SYS_WRITE, 1, uintptr(unsafe.Pointer(&buf[0])), uintptr(i), 0, 0, 0)
}

// dumpSlot prints "<name>  <slot-addr>  <resolved-addr>\n" to fd 1 via
// raw SYS_WRITE. Called once per libc_* import during osinit so the
// trace output can map each <slot> back to its symbol name.
//
//go:nosplit
//go:nowritebarrierrec
func dumpSlot(name string, fn *libcFunc) {
	var buf [80]byte
	i := 0
	for j := 0; j < len(name) && i < 40; j++ {
		buf[i] = name[j]
		i++
	}
	buf[i] = ' '
	i++
	hex16(buf[i:i+18], uintptr(unsafe.Pointer(fn)))
	i += 18
	buf[i] = ' '
	i++
	hex16(buf[i:i+18], *(*uintptr)(unsafe.Pointer(fn)))
	i += 18
	buf[i] = '\n'
	i++
	const _SYS_WRITE = 0x21000004
	redoxSyscall6(_SYS_WRITE, 1, uintptr(unsafe.Pointer(&buf[0])), uintptr(i), 0, 0, 0)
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
