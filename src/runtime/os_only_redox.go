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
	// We return 1. Returning >1 (tried 4) made the signal-delivery /
	// dieFromSignal path race with TestStdPipe: with multiple Ps the
	// child process can be observed by the parent in a half-signalled
	// state that wedges stdout, even though dieFromSignalOSFallback
	// exits with the correct code. With 1 P the sequencing is
	// deterministic. wait4 uses entersyscallblock/exitsyscall so a
	// single P is still handed off during long blocks.
	return 1
}
