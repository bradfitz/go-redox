// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (unix || (js && wasm) || wasip1) && !redox

package runtime

// On platforms other than Redox, raise(sig) is synchronous for
// default-terminate signals, so dieFromSignal's shared implementation
// kills the process without ever reaching the OS-specific fallback.
// Keep the hook as a no-op to preserve that path.
//
//go:nosplit
//go:nowritebarrierrec
func dieFromSignalOSFallback(sig uint32) {}
