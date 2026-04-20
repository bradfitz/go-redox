// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

import _ "unsafe" // for go:linkname

//go:cgo_import_dynamic libc_chdir chdir "libc.so.6"
//go:cgo_import_dynamic libc_chroot chroot "libc.so.6"
//go:cgo_import_dynamic libc_close close "libc.so.6"
//go:cgo_import_dynamic libc_dup2 dup2 "libc.so.6"
//go:cgo_import_dynamic libc_execve execve "libc.so.6"
//go:cgo_import_dynamic libc_fcntl fcntl "libc.so.6"
//go:cgo_import_dynamic libc_forkx fork "libc.so.6"
//go:cgo_import_dynamic libc_gethostname gethostname "libc.so.6"
//go:cgo_import_dynamic libc_getpid getpid "libc.so.6"
//go:cgo_import_dynamic libc_ioctl ioctl "libc.so.6"
//go:cgo_import_dynamic libc_setgid setgid "libc.so.6"
//go:cgo_import_dynamic libc_setgroups setgroups "libc.so.6"
//go:cgo_import_dynamic libc_setrlimit setrlimit "libc.so.6"
//go:cgo_import_dynamic libc_setsid setsid "libc.so.6"
//go:cgo_import_dynamic libc_setuid setuid "libc.so.6"
//go:cgo_import_dynamic libc_setpgid setpgid "libc.so.6"
//go:cgo_import_dynamic libc_syscall syscall "libc.so.6"
// Redox relibc exports waitpid (3 args: pid, *stat, options), not wait4.
// Keep the Go-side name libc_wait4 so syscall_wait4 / callers don't have
// to change; the extra rusage arg our wrapper passes is silently dropped
// — only the first three argument registers are consumed by relibc per
// the SysV ABI.
//go:cgo_import_dynamic libc_wait4 waitpid "libc.so.6"

//go:linkname libc_chdir libc_chdir
//go:linkname libc_chroot libc_chroot
//go:linkname libc_close libc_close
//go:linkname libc_dup2 libc_dup2
//go:linkname libc_execve libc_execve
//go:linkname libc_fcntl libc_fcntl
//go:linkname libc_forkx libc_forkx
//go:linkname libc_gethostname libc_gethostname
//go:linkname libc_getpid libc_getpid
//go:linkname libc_ioctl libc_ioctl
//go:linkname libc_setgid libc_setgid
//go:linkname libc_setgroups libc_setgroups
//go:linkname libc_setrlimit libc_setrlimit
//go:linkname libc_setsid libc_setsid
//go:linkname libc_setuid libc_setuid
//go:linkname libc_setpgid libc_setpgid
//go:linkname libc_syscall libc_syscall
//go:linkname libc_wait4 libc_wait4
