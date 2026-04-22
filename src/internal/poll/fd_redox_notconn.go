// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package poll

import (
	"io"
	"syscall"
)

// redoxRetryENOTCONN reports whether a Read loop on Redox should retry
// via pollWait on this error. Redox's tcp scheme returns ENOTCONN both
// for sockets that haven't fully established yet and for sockets whose
// peer has closed. Before we've gone through pollWait once, we assume
// "not yet established" and retry so the deadline has a chance to fire.
func redoxRetryENOTCONN(err error, sawPollEvent bool) bool {
	return !sawPollEvent && err == syscall.ENOTCONN
}

// redoxENOTCONNtoEOF turns an (n=0, err=ENOTCONN) pair into (0, io.EOF)
// for stream sockets. This is called from eofError after the Read loop
// has exhausted its retry path; at that point, ENOTCONN means the peer
// actually closed (we've already been through pollWait at least once
// and got an event, which is how we got back here).
func redoxENOTCONNtoEOF(fd *FD, n int, err error) error {
	if n == 0 && err == syscall.ENOTCONN && fd.ZeroReadIsEOF {
		return io.EOF
	}
	return err
}
