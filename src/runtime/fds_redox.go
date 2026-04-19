// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package runtime

// Redox skips the generic checkfds pass for the initial port. Once
// fcntl/open through relibc is verified end-to-end, remove this stub and
// use the shared unix implementation.
func checkfds() {
}
