// Runtime constants and types for Redox OS (amd64).
// Cross-checked against Redox relibc source at
// /home/ubuntu/src/redox-os/relibc/ (branch as of 2026-04).

package runtime

const (
	// Redox errno values match Linux (relibc/src/header/errno/mod.rs).
	_EINTR       = 4
	_EBADF       = 9
	_EFAULT      = 14
	_EAGAIN      = 11
	_EBUSY       = 16
	_ENOSYS      = 38
	_ETIME       = 62
	_ETIMEDOUT   = 110
	_EWOULDBLOCK = 11
	_EINPROGRESS = 115

	// Redox-native mmap protection bits (relibc/src/header/sys_mman/redox.rs).
	// Note: READ and EXEC are swapped vs. Linux.
	_PROT_NONE  = 0x0
	_PROT_EXEC  = 0x1
	_PROT_WRITE = 0x2
	_PROT_READ  = 0x4

	// Redox mmap flag constants (relibc/src/header/sys_mman/*.rs).
	_MAP_ANON    = 0x20
	_MAP_PRIVATE = 0x2
	_MAP_FIXED   = 0x4

	_MADV_DONTNEED = 0x4
	_MADV_FREE     = 0x5

	// Redox-native SA_* flags (relibc/src/header/signal/redox.rs); these
	// differ from Solaris AND from Linux.
	_SA_SIGINFO = 0x0200_0000
	_SA_ONSTACK = 0x0400_0000
	_SA_RESTART = 0x0800_0000

	// Redox signal numbers match Linux (relibc/src/header/signal/redox.rs).
	_SIGHUP    = 1
	_SIGINT    = 2
	_SIGQUIT   = 3
	_SIGILL    = 4
	_SIGTRAP   = 5
	_SIGABRT   = 6
	_SIGBUS    = 7
	_SIGFPE    = 8
	_SIGKILL   = 9
	_SIGUSR1   = 10
	_SIGSEGV   = 11
	_SIGUSR2   = 12
	_SIGPIPE   = 13
	_SIGALRM   = 14
	_SIGTERM   = 15
	_SIGSTKFLT = 16
	_SIGCHLD   = 17
	_SIGCONT   = 18
	_SIGSTOP   = 19
	_SIGTSTP   = 20
	_SIGTTIN   = 21
	_SIGTTOU   = 22
	_SIGURG    = 23
	_SIGXCPU   = 24
	_SIGXFSZ   = 25
	_SIGVTALRM = 26
	_SIGPROF   = 27
	_SIGWINCH  = 28
	_SIGIO     = 29
	_SIGPWR    = 30
	_SIGSYS    = 31
	// Solaris had SIGEMT=7 at this offset; Redox uses it for SIGBUS. Alias
	// kept so that any shared signal-table code referring to _SIGEMT still
	// compiles — it just maps to SIGBUS.
	_SIGEMT = _SIGBUS

	_FPE_INTDIV = 0x1
	_FPE_INTOVF = 0x2
	_FPE_FLTDIV = 0x3
	_FPE_FLTOVF = 0x4
	_FPE_FLTUND = 0x5
	_FPE_FLTRES = 0x6
	_FPE_FLTINV = 0x7
	_FPE_FLTSUB = 0x8

	_BUS_ADRALN = 0x1
	_BUS_ADRERR = 0x2
	_BUS_OBJERR = 0x3

	_SEGV_MAPERR = 0x1
	_SEGV_ACCERR = 0x2

	_ITIMER_REAL    = 0x0
	_ITIMER_VIRTUAL = 0x1
	_ITIMER_PROF    = 0x2

	// Redox sysconf keys (relibc/src/header/unistd/sysconf/redox.rs).
	// Solaris uses completely different numbering; do NOT reuse it.
	__SC_PAGESIZE         = 30
	__SC_NPROCESSORS_ONLN = 58

	// Relibc: PTHREAD_CREATE_DETACHED=0, PTHREAD_CREATE_JOINABLE=1
	// (Solaris uses 0x40 / 0x0 instead; kept wrong causes an
	// "unknown detachstate" panic in relibc pthread_create.)
	_PTHREAD_CREATE_DETACHED = 0

	_MAXHOSTNAMELEN = 0x100

	// Redox-native fcntl open flags (relibc/src/header/fcntl/redox.rs).
	_O_WRONLY   = 0x0002_0000
	_O_NONBLOCK = 0x0004_0000
	_O_TRUNC    = 0x0400_0000
	_O_CREAT    = 0x0200_0000
	_O_CLOEXEC  = 0x0100_0000

	_POLLIN  = 0x1
	_POLLOUT = 0x4
	_POLLHUP = 0x10
	_POLLERR = 0x8
)

// semt is left over from the Solaris clone; Redox uses futex-based
// locking (see lock_futex.go) so this is effectively dead, but some
// shared runtime code still references the type.
type semt struct {
	sem_count uint32
	sem_type  uint16
	sem_magic uint16
	sem_pad1  [3]uint64
	sem_pad2  [2]uint64
}

// Relibc's sigset_t is a single c_ulonglong (8 bytes), not the 128-byte
// bitmask that glibc uses. Match that exactly so sigprocmask and the
// sa_mask field inside sigactiont have the right size.
type sigset uint64

// Layout matches relibc's struct sigaltstack exactly
// (relibc/src/header/signal/mod.rs:61-67). Solaris places `ss_size`
// before `ss_flags`; Redox places `ss_flags` before `ss_size`. Using the
// wrong order was corrupting sigaltstack state during runtime signal
// setup.
type stackt struct {
	ss_sp     *byte
	ss_flags  int32
	pad_cgo_0 [4]byte
	ss_size   uintptr
}

// Layout matches relibc's struct siginfo exactly
// (relibc/src/header/signal/mod.rs:80-92). Differences vs Solaris:
// - si_errno comes BEFORE si_code (Solaris has signo/code/errno).
// - Named typed fields (si_pid, si_uid, si_addr, si_status, si_value)
//   instead of a 240-byte opaque __data blob.
// Reading si_code at the Solaris offset returned si_errno, and
// reading si_addr from __data[0] returned garbage.
type siginfo struct {
	si_signo  int32
	si_errno  int32
	si_code   int32
	si_pid    int32
	si_uid    int32
	pad_cgo_0 [4]byte
	si_addr   uint64
	si_status int32
	pad_cgo_1 [4]byte
	si_value  [8]byte // sigval union (int or ptr)
}

// Layout matches relibc's `struct sigaction` exactly
// (relibc/src/header/signal/mod.rs:51-59):
//
//	sa_handler:  Option<extern "C" fn(c_int)>    // 8 bytes
//	sa_flags:    c_int                           // 4 bytes + 4 pad
//	sa_restorer: Option<unsafe extern "C" fn()>  // 8 bytes
//	sa_mask:     sigset_t                        // 8 bytes
//
// Solaris's Go layout (flags first, then handler, then a 16-byte mask)
// does NOT match; using it here caused relibc's sigaction to interpret
// our sa_flags bits as the handler function pointer (e.g. 0xD for
// SA_SIGINFO|SA_ONSTACK|SA_RESTART), producing RIP=0xd crashes on the
// first signal delivery.
type sigactiont struct {
	_funcptr    [8]byte
	sa_flags    int32
	pad_cgo_0   [4]byte
	sa_restorer [8]byte
	sa_mask     sigset
}

// Layout matches Redox relibc's mcontext on x86_64 exactly
// (relibc/src/header/signal/redox.rs:149-172). Redox stores per-thread
// ymm_upper+fxsave state inline, then a non-Solaris order of named
// general-purpose registers ending with rflags/rip/rsp. Solaris's
// gregs[28]int64 + fpregs[528]byte layout does NOT match, and using it
// caused rip/rsp reads in signal handlers to return the wrong words.
type mcontext struct {
	ymm_upper [16][2]uint64 // 256 bytes
	fxsave    [29][2]uint64 // 464 bytes (r15..rbx of fxsave "available" slots live here in relibc)
	r15       uint64
	r14       uint64
	r13       uint64
	r12       uint64
	rbp       uint64
	rbx       uint64
	r11       uint64
	r10       uint64
	r9        uint64
	r8        uint64
	rax       uint64
	rcx       uint64
	rdx       uint64
	rsi       uint64
	rdi       uint64
	rflags    uint64
	rip       uint64
	rsp       uint64
}

// Layout matches Redox relibc's ucontext exactly
// (relibc/src/header/signal/redox.rs:120-139). Solaris's ucontext has
// {uc_flags u64, uc_link, uc_sigmask (128B), uc_stack, uc_mcontext{...}}.
// Redox is {_pad u64, uc_link, uc_stack, uc_sigmask (8B), _sival u64,
// _sigcode u32, _signum u32, uc_mcontext}. The prefix is exactly 64 bytes.
type ucontext struct {
	_pad        uint64
	uc_link     *ucontext
	uc_stack    stackt
	uc_sigmask  sigset
	_sival      uint64
	_sigcode    uint32
	_signum     uint32
	uc_mcontext mcontext
}

type timespec struct {
	tv_sec  int64
	tv_nsec int64
}

//go:nosplit
func (ts *timespec) setNsec(ns int64) {
	ts.tv_sec = ns / 1e9
	ts.tv_nsec = ns % 1e9
}

type timeval struct {
	tv_sec  int64
	tv_usec int64
}

func (tv *timeval) set_usec(x int32) {
	tv.tv_usec = int64(x)
}

type itimerval struct {
	it_interval timeval
	it_value    timeval
}

// Redox pthread_t is *mut c_void (pointer-sized); Solaris was uint32.
type pthread uintptr

// Relibc's pthread_attr_t is nominally a 32-byte union, but the backing
// RlctAttr struct (detachstate u8 / inheritsched u8 / schedpolicy u8 /
// scope u8 / guardsize usize / stacksize usize / stack usize / sched_param
// i32 plus trailing align) needs more room on 64-bit. Reserve 64 bytes
// so pthread_attr_init / setstacksize / setdetachstate never scribble
// past the caller's struct.
type pthreadattr struct {
	_ [64]byte
}

// Layout matches relibc's struct stat exactly
// (relibc/src/header/sys_stat/mod.rs:59-81). Differences vs Solaris:
// - st_nlink is c_ulong (u64 on 64-bit), not u32.
// - st_blksize is c_long (i64), not i32.
// - Field order: {dev, ino, nlink, mode, uid, gid, rdev, size, blksize,
//   blocks, atim, mtim, ctim, _pad[24]} — no st_fstype trailer.
type stat struct {
	st_dev     uint64
	st_ino     uint64
	st_nlink   uint64
	st_mode    uint32
	st_uid     uint32
	st_gid     uint32
	pad_cgo_0  [4]byte
	st_rdev    uint64
	st_size    int64
	st_blksize int64
	st_blocks  int64
	st_atim    timespec
	st_mtim    timespec
	st_ctim    timespec
	_pad       [24]int8
}
