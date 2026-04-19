// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

import (
	"internal/abi"
	"unsafe"
)

// redoxProbeThreadStart is the start_routine handed to pthread_create by
// the probe. Plain C ABI — no G, no Go runtime. Just writes a marker and
// returns.
func redoxProbeThreadStart()

// redoxProbeMaybe runs between relibc_start_v1's handoff and
// runtime.rt0_go. If argv[0] contains "_probe" it exercises just enough
// libc to answer: "does pthread_create from this exact process context
// work at all, without any of Go's scheduler/signal machinery involved?"
// After running the probe, the process exits, so the real Go runtime
// never starts.
//
// This isolates "is the bug in Go's runtime port" from "is the bug in
// how relibc creates threads for this class of binary."
//
//go:nosplit
//go:nowritebarrierrec
func redoxProbeMaybe(argc int32, argv **byte) {
	if argc == 0 || argv == nil {
		return
	}
	name := argv_index(argv, 0)
	if name == nil {
		return
	}
	if !pathContains(name, []byte("_probe")) {
		return
	}

	dprintRedox([]byte("probe: entered redoxProbeMaybe\n"))

	var attr pthreadattr
	if rc := pthread_attr_init(&attr); rc != 0 {
		dprintRedoxHex([]byte("probe: pthread_attr_init rc="), uintptr(rc))
		exit(1)
	}
	dprintRedox([]byte("probe: pthread_attr_init OK\n"))

	if rc := pthread_attr_setstacksize(&attr, 0x200000); rc != 0 {
		dprintRedoxHex([]byte("probe: setstacksize rc="), uintptr(rc))
		exit(2)
	}
	dprintRedox([]byte("probe: setstacksize OK\n"))

	if rc := pthread_attr_setdetachstate(&attr, _PTHREAD_CREATE_DETACHED); rc != 0 {
		dprintRedoxHex([]byte("probe: setdetachstate rc="), uintptr(rc))
		exit(3)
	}
	dprintRedox([]byte("probe: setdetachstate OK\n"))

	dprintRedox([]byte("probe: calling pthread_create\n"))
	var tid pthread
	rc := pthread_create(&tid, &attr, abi.FuncPCABI0(redoxProbeThreadStart), nil)
	dprintRedoxHex([]byte("probe: pthread_create rc="), uintptr(rc))
	if rc != 0 {
		exit(4)
	}
	dprintRedoxHex([]byte("probe: tid="), uintptr(tid))

	// Give the new thread room to run (we can't join a detached thread).
	// usleep(500_000) = 500ms — far longer than the probe needs.
	sysvicall1(&libc_usleep, 500000)

	dprintRedox([]byte("probe: main exit\n"))
	exit(0)
}

// pathContains reports whether the null-terminated C string at path
// contains needle.
//
//go:nosplit
//go:nowritebarrierrec
func pathContains(path *byte, needle []byte) bool {
	if len(needle) == 0 {
		return true
	}
	p := unsafe.Pointer(path)
	for {
		if *(*byte)(p) == 0 {
			return false
		}
		ok := true
		for i := 0; i < len(needle); i++ {
			c := *(*byte)(unsafe.Pointer(uintptr(p) + uintptr(i)))
			if c == 0 {
				return false
			}
			if c != needle[i] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
		p = unsafe.Pointer(uintptr(p) + 1)
	}
}
