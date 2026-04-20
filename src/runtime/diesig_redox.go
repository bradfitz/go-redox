// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

import "unsafe"

// dieFromSignalOSFallback terminates the current process with
// WIFSIGNALED + WTERMSIG == sig by making a direct ProcCall::Exit IPC
// to procmgr.
//
// Background: Go's generic dieFromSignal (signal_unix.go) tries
// raise(sig) + setsig(SIG_DFL) + raise(sig), expecting Linux's
// synchronous-signal-delivery semantics. On Redox, relibc's raise()
// is asynchronous (it posts an IPC to procmgr and returns), and the
// generic path falls through to exit(128+sig), which produces
// WIFEXITED exit-code 141. Tests that check ws.Signaled() &&
// ws.Signal() == SIGPIPE (TestStdPipe and friends) then fail.
//
// We bypass the race by calling ProcCall::Exit with `sig << 8` as the
// status — the exact bit pattern procmgr's on_exit_start
// (bootstrap/src/procmgr.rs:1344) interprets as a signal-terminated
// exit. Relibc's `_exit(status)` can't be used because its
// posix_exit truncates `status & 0xff`, which would collapse back to
// WIFEXITED.
//
// The call goes through two stable libredox ABI functions:
//   - redox_cur_procfd_v0() -> usize (the proc scheme fd)
//   - redox_sys_call_v0(fd, payload, payload_len, flags, metadata,
//                       metadata_len) -> RawResult
//
// On return from redox_sys_call_v0 the process should already be
// exiting; we never get here. If we somehow do, fall back to the
// shared code path that calls exit(128+sig).
//
//go:nosplit
//go:nowritebarrierrec
func dieFromSignalOSFallback(sig uint32) {
	// First argument: proc_fd
	procFd := sysvicall0(&libc_redox_cur_procfd_v0)

	// Metadata: [ProcCall::Exit=2, sig<<8]
	var md [2]uint64
	md[0] = 2 // ProcCall::Exit
	md[1] = uint64(sig) << 8

	// redox_sys_call_v0(fd, payload=nil, payload_len=0, flags=0,
	//                   metadata=&md[0], metadata_len=2)
	sysvicall6(&libc_redox_sys_call_v0,
		procFd,
		0, 0,
		0,
		uintptr(unsafe.Pointer(&md[0])), 2)
	// Not reached if the call succeeded — procmgr terminates us.
}
