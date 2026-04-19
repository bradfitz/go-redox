// Copyright 2014 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package runtime

const (
	_SS_DISABLE  = 2
	_SIG_UNBLOCK = 2
	_SIG_SETMASK = 3
	// Redox relibc rejects sigaction for signals 0, 32, and >=65 with
	// EINVAL (relibc/redox-rt/src/signal.rs:448). Trim the Solaris-sized
	// 73 down to 65 so initsig stops making doomed calls; sigtable[65:]
	// is trimmed to match in signal_redox.go.
	_NSIG = 65 /* number of signals in sigtable array */
	_SI_USER     = 0
)
