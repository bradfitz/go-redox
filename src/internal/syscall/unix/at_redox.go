// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix

import (
	"syscall"
	"unsafe"
)

// Implemented as sysvicall6 in runtime/syscall_redox.go.
func syscall6(trap, nargs, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

// Implemented as rawsysvicall6 in runtime/syscall_redox.go.
func rawSyscall6(trap, nargs, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

// Redox relibc ships a partial set of *at syscalls. Present:
//   fstatat, fchmodat, renameat, readlinkat, mkdirat, uname.
// Missing (as of 2026-04): faccessat, fchownat, linkat, openat,
// symlinkat, unlinkat. For the missing ones, emulate when
// dirfd == AT_FDCWD by calling the plain path-based libc function;
// return ENOSYS otherwise. All of Go's stdlib that uses *at at this
// writing passes AT_FDCWD for the dirfd, so the emulation covers
// real usage without pulling in a cross-directory-open dance.
//
//go:cgo_import_dynamic libc_fchmodat fchmodat "libc.so.6"
//go:cgo_import_dynamic libc_fstatat fstatat "libc.so.6"
//go:cgo_import_dynamic libc_renameat renameat "libc.so.6"
//go:cgo_import_dynamic libc_readlinkat readlinkat "libc.so.6"
//go:cgo_import_dynamic libc_mkdirat mkdirat "libc.so.6"
//go:cgo_import_dynamic libc_uname uname "libc.so.6"
//
// Plain non-*at variants used to emulate the missing ones:
//
//go:cgo_import_dynamic at_libc_unlink unlink "libc.so.6"
//go:cgo_import_dynamic at_libc_rmdir rmdir "libc.so.6"
//go:cgo_import_dynamic at_libc_open open "libc.so.6"
//go:cgo_import_dynamic libc_access access "libc.so.6"
//go:cgo_import_dynamic libc_chown chown "libc.so.6"
//go:cgo_import_dynamic libc_link link "libc.so.6"
//go:cgo_import_dynamic libc_symlink symlink "libc.so.6"

//go:linkname procFstatat libc_fstatat
//go:linkname procReadlinkat libc_readlinkat
//go:linkname procMkdirat libc_mkdirat
//go:linkname procFchmodat libc_fchmodat
//go:linkname procRenameat libc_renameat
//go:linkname procUnlink at_libc_unlink
//go:linkname procRmdir at_libc_rmdir
//go:linkname procOpen at_libc_open
//go:linkname procAccess libc_access
//go:linkname procChown libc_chown
//go:linkname procLink libc_link
//go:linkname procSymlink libc_symlink

var (
	procFstatat,
	procReadlinkat,
	procMkdirat,
	procFchmodat,
	procRenameat,
	procUnlink,
	procRmdir,
	procOpen,
	procAccess,
	procChown,
	procLink,
	procSymlink uintptr
)

const (
	// Values from relibc/src/header/fcntl/redox.rs. These differ from
	// both the Linux and the Solaris numbering. Using Linux values
	// (AT_SYMLINK_NOFOLLOW=0x100, AT_REMOVEDIR=0x200) caused fstatat
	// to silently *follow* symlinks on Lstat paths — reporting symlinks
	// as their targets — and unlinkat to try to unlink files as
	// directories.
	AT_EACCESS          = 0x4 // not defined in redox relibc; fallback value
	AT_FDCWD            = -100
	AT_REMOVEDIR        = 0x200
	AT_SYMLINK_NOFOLLOW = 0x200 // note: same numeric value as AT_REMOVEDIR in relibc

	UTIME_OMIT = -0x2
)

// emulateAT_FDCWD returns ENOSYS if dirfd != AT_FDCWD; otherwise nil.
// Caller should fall back to the plain path-based syscall.
func emulateAT_FDCWD(dirfd int) error {
	if dirfd == AT_FDCWD {
		return nil
	}
	return syscall.ENOSYS
}

// --- Full pass-through for *at calls that relibc has ---

func Fstatat(dirfd int, path string, stat *syscall.Stat_t, flags int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procFstatat)), 4,
		uintptr(dirfd), uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(stat)), uintptr(flags), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Readlinkat(dirfd int, path string, buf []byte) (int, error) {
	p0, err := syscall.BytePtrFromString(path)
	if err != nil {
		return 0, err
	}
	var p1 unsafe.Pointer
	if len(buf) > 0 {
		p1 = unsafe.Pointer(&buf[0])
	} else {
		p1 = unsafe.Pointer(&_zero)
	}
	n, _, errno := syscall6(uintptr(unsafe.Pointer(&procReadlinkat)), 4,
		uintptr(dirfd), uintptr(unsafe.Pointer(p0)),
		uintptr(p1), uintptr(len(buf)), 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return int(n), nil
}

func Mkdirat(dirfd int, path string, mode uint32) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procMkdirat)), 3,
		uintptr(dirfd), uintptr(unsafe.Pointer(p)),
		uintptr(mode), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Fchmodat(dirfd int, path string, mode uint32, flags int) error {
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procFchmodat)), 4,
		uintptr(dirfd), uintptr(unsafe.Pointer(p)),
		uintptr(mode), uintptr(flags), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) error {
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procRenameat)), 4,
		uintptr(olddirfd), uintptr(unsafe.Pointer(oldp)),
		uintptr(newdirfd), uintptr(unsafe.Pointer(newp)), 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

// --- Emulated *at calls (relibc is missing them) ---

// Unlinkat with AT_REMOVEDIR falls through to rmdir; otherwise unlink.
// The child tests' TempDir cleanup path calls unlinkat(AT_FDCWD, ..., 0)
// for files and unlinkat(AT_FDCWD, ..., AT_REMOVEDIR) for dirs.
func Unlinkat(dirfd int, path string, flags int) error {
	if err := emulateAT_FDCWD(dirfd); err != nil {
		return err
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	proc := &procUnlink
	if flags&AT_REMOVEDIR != 0 {
		proc = &procRmdir
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(proc)), 1,
		uintptr(unsafe.Pointer(p)), 0, 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Openat(dirfd int, path string, flags int, perm uint32) (int, error) {
	if err := emulateAT_FDCWD(dirfd); err != nil {
		return 0, err
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return 0, err
	}
	fd, _, errno := syscall6(uintptr(unsafe.Pointer(&procOpen)), 3,
		uintptr(unsafe.Pointer(p)), uintptr(flags), uintptr(perm), 0, 0, 0)
	if errno != 0 {
		return 0, errno
	}
	return int(fd), nil
}

func Faccessat(dirfd int, path string, mode uint32, flags int) error {
	if err := emulateAT_FDCWD(dirfd); err != nil {
		return err
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procAccess)), 2,
		uintptr(unsafe.Pointer(p)), uintptr(mode), 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Fchownat(dirfd int, path string, uid, gid int, flags int) error {
	if err := emulateAT_FDCWD(dirfd); err != nil {
		return err
	}
	p, err := syscall.BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procChown)), 3,
		uintptr(unsafe.Pointer(p)), uintptr(uid), uintptr(gid), 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Linkat(olddirfd int, oldpath string, newdirfd int, newpath string, flag int) error {
	if err := emulateAT_FDCWD(olddirfd); err != nil {
		return err
	}
	if err := emulateAT_FDCWD(newdirfd); err != nil {
		return err
	}
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procLink)), 2,
		uintptr(unsafe.Pointer(oldp)),
		uintptr(unsafe.Pointer(newp)), 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}

func Symlinkat(oldpath string, newdirfd int, newpath string) error {
	if err := emulateAT_FDCWD(newdirfd); err != nil {
		return err
	}
	oldp, err := syscall.BytePtrFromString(oldpath)
	if err != nil {
		return err
	}
	newp, err := syscall.BytePtrFromString(newpath)
	if err != nil {
		return err
	}
	_, _, errno := syscall6(uintptr(unsafe.Pointer(&procSymlink)), 2,
		uintptr(unsafe.Pointer(oldp)),
		uintptr(unsafe.Pointer(newp)), 0, 0, 0, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
