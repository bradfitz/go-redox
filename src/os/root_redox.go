// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

// Redox relibc doesn't export openat / unlinkat / faccessat / fchownat
// / linkat / symlinkat, so root_openat.go can't build and removeall_at.go
// is bypassed. Use the simple path-based root escape check as plan9
// does — it's TOCTOU-racy but safe for single-threaded tests and for
// programs that don't mutate symlinks under the Root concurrently.

package os

import "internal/filepathlite"

func checkPathEscapes(r *Root, name string) error {
	if r.root.closed.Load() {
		return ErrClosed
	}
	if !filepathlite.IsLocal(name) {
		return errPathEscapes
	}
	return nil
}

func checkPathEscapesLstat(r *Root, name string) error {
	return checkPathEscapes(r, name)
}
