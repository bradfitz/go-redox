// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package syscall

// F_DUP2FD_CLOEXEC on Redox.
const F_DUP2FD_CLOEXEC = 0x30
