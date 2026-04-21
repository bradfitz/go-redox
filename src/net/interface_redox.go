// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

// Redox has no real userspace netif enumeration API yet — the Solaris
// clone used x/net/lif which is Solaris-only, and smolnetd doesn't
// expose an equivalent scheme. Hardcode the one interface we know
// always exists (loopback) so stdlib callers and tests that expect
// at least "lo" to be present work.
//
// When Redox grows a real interface-enumeration facility, the right
// fix is to dup out a /scheme/netcfg-style handle and parse it here.

const loIndex = 1

func redoxLo() Interface {
	return Interface{
		Index:        loIndex,
		MTU:          65536,
		Name:         "lo",
		HardwareAddr: nil,
		Flags:        FlagUp | FlagLoopback | FlagRunning,
	}
}

func interfaceTable(ifindex int) ([]Interface, error) {
	if ifindex == 0 || ifindex == loIndex {
		return []Interface{redoxLo()}, nil
	}
	return nil, nil
}

func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	if ifi != nil && ifi.Index != loIndex {
		return nil, nil
	}
	return []Addr{
		&IPNet{IP: IPv4(127, 0, 0, 1), Mask: CIDRMask(8, 32)},
		&IPNet{IP: IPv6loopback, Mask: CIDRMask(128, 128)},
	}, nil
}

func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
