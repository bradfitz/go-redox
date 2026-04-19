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
	// heap allocation. Until that path is stable, pretend there is one CPU.
	// The runtime uses this value only to size P's, and 1 is always safe.
	return 1
}
