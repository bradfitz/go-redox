// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build redox

package os

// Redox relibc's fstatat mishandles AT_SYMLINK_NOFOLLOW: it injects
// O_SYMLINK | O_NOFOLLOW into the internal openat2 call, which then
// fails with EINVAL for regular files (nothing to "open as a symlink")
// — see relibc/src/platform/redox/path.rs:508-522. Without
// AT_SYMLINK_NOFOLLOW, fstatat silently follows links, giving us the
// target's stat on a symlink entry.
//
// Bypass the fd-relative path entirely and do a path-based Lstat. The
// Root fallback on redox already uses path joining (root_noopenat.go),
// so this matches the TOCTOU posture of the rest of the port.

func (f *File) lstatatNolog(name string) (FileInfo, error) {
	return Lstat(f.name + "/" + name)
}
