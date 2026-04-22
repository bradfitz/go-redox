// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build (unix || (js && wasm) || wasip1 || windows) && !redox

package poll

// redoxRetryENOTCONN is a no-op on non-redox platforms; see
// fd_redox_notconn.go for the redox variant.
func redoxRetryENOTCONN(_ error, _ bool) bool {
	return false
}

// redoxENOTCONNtoEOF is a no-op on non-redox platforms.
func redoxENOTCONNtoEOF(_ *FD, _ int, err error) error {
	return err
}
