// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package syscall

import "sync/atomic"

// origRlimitNofile parallels the generic unix version in rlimit.go.
// Redox's relibc does not implement getrlimit for RLIMIT_NOFILE (logs
// `TODO: getrlimit(7, ...): not implemented` and returns ENOSYS), so the
// init() that bumps the soft limit is a no-op on Redox. Keep the
// variable defined so exec.go and other code compiles.
var origRlimitNofile atomic.Pointer[Rlimit]

// Setrlimit is provided so callers that change RLIMIT_NOFILE still
// clear origRlimitNofile (same semantics as the generic version).
func Setrlimit(resource int, rlim *Rlimit) error {
	if resource == RLIMIT_NOFILE {
		origRlimitNofile.Store(nil)
	}
	return setrlimit(resource, rlim)
}
