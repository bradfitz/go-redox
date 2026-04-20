// Copyright 2016 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package os

import (
	"syscall"
	_ "unsafe" // for linkname
)

//go:linkname executablePath
var executablePath string // unused on Redox; kept to satisfy linkname

var initCwd, initCwdErr = Getwd()

// redoxExePath is Redox's /proc/self/exe analog. Reading it returns the
// absolute path of the current process's executable. Defined as a scheme
// endpoint by the kernel; see redox-os/kernel's sys scheme.
const redoxExePath = "/scheme/sys/exe"

func executable() (string, error) {
	// Redox exposes /scheme/sys/exe as a per-process scheme endpoint
	// that returns the path as passed to execve — not a canonicalized
	// absolute path like Linux's /proc/self/exe. So we read it,
	// preferring it over argv[0] (because argv[0] can be forged), and
	// still absolutize against the cwd captured at os package init.
	//
	// The cwd-at-init capture is important: callers often Chdir before
	// calling os.Executable, and we must resolve against the original
	// cwd in that case.
	path := ""
	if b, err := ReadFile(redoxExePath); err == nil {
		for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == 0) {
			b = b[:len(b)-1]
		}
		if len(b) > 0 {
			path = string(b)
		}
	}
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
