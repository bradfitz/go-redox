// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import "syscall"

// Stub. The Solaris clone pulled in golang.org/x/net/lif for interface
// enumeration, but lif is Solaris-only (uses Solaris's ioctl-based
// GLIF / SIOCGLIFFLAGS machinery). Redox has no equivalent userspace
// facility yet. Returning ENOSYS is safe — the runtime and stdlib
// tolerate interfaceTable failing; they just can't list local
// interfaces. Dial/listen on specific addresses doesn't depend on this.

func interfaceTable(ifindex int) ([]Interface, error) {
	return nil, syscall.ENOSYS
}

func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, syscall.ENOSYS
}

func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, syscall.ENOSYS
}
