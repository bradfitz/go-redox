// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"syscall"
	_ "unsafe" // for linkname
)

//go:linkname executablePath
var executablePath string // set by sysauxv in ../runtime/os3_redox.go

var initCwd, initCwdErr = Getwd()

func executable() (string, error) {
	// Preferred: the AT_EXECFN auxv value (captured in os3_redox.go).
	// Fallback: argv[0], resolved against cwd if not absolute. Redox
	// relibc does not export getexecname, and our syscall stub returns
	// ENOSYS, so we don't bother calling it.
	path := executablePath
	if path == "" && len(Args) > 0 {
		path = Args[0]
	}
	if path == "" {
		return "", syscall.ENOSYS
	}
	if path[0] == '/' {
		return path, nil
	}
	if initCwdErr != nil {
		return path, initCwdErr
	}
	if len(path) > 2 && path[0:2] == "./" {
		path = path[2:]
	}
	return initCwd + "/" + path, nil
}
