// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package unix

// Redox relibc does not export faccessat. The Solaris-cloned body of
// this file tried to `//go:linkname procFaccessat libc_faccessat` and
// call it via sysvicall6 — but since there's no cgo_import_dynamic
// binding, the variable ended up in .bss as a GOT GLOB_DAT and
// `CALL *&procFaccessat` jumped into data, segfaulting. Route the
// lowercase (package-private) `faccessat` called from eaccess.go
// through the uppercase `Faccessat` emulation in at_redox.go, which
// falls back to path-based access() for AT_FDCWD callers.

func faccessat(dirfd int, path string, mode uint32, flags int) error {
	return Faccessat(dirfd, path, mode, flags)
}
