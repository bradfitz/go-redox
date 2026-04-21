// Copyright 2019 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Redox code that doesn't also apply to illumos.

//go:build !illumos

package runtime

func getCPUCount() int32 {
	// sysconf(_SC_NPROCESSORS_ONLN) on Redox opens /scheme/sys/cpu, reads
	// it, and parses out a "CPUs:" line. That allocates (String::new) and
	// performs string I/O through relibc, which crashes somewhere deep in
	// the File/read_to_string path during early runtime bringup — long
	// before Go's signal/stack state is healthy enough to survive a relibc
	// heap allocation. Until that path is stable, return a constant.
	//
	// We intentionally return 4 rather than 1, even though the VM we run
	// under only has one physical CPU. GOMAXPROCS governs the number of
	// Ps the scheduler maintains, not CPU count; with 1 P, any goroutine
	// that blocks in a libc call blocks every other goroutine, because
	// our libc wrappers skip the entersyscallblock/exitsyscall handoff
	// (it wedges post-fork on Redox — see runtime/syscall_redox.go).
	// That manifests as exec.Cmd.Wait hanging while a sibling goroutine
	// can't run io.Copy, TestStdinClose etc. Four Ps on a single physical
	// CPU cost nothing measurable and restore concurrent progress.
	return 4
}
