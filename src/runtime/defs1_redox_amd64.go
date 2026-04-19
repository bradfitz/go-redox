// created by cgo -cdefs and then converted to Go
// cgo -cdefs defs_redox.go defs_redox_amd64.go

package runtime

const (
	// Redox errno values match Linux.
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
	// Solaris had SIGEMT=7 at this offset; Redox uses it for SIGBUS.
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

	__SC_PAGESIZE         = 30 // Redox relibc value (Solaris was 11)
	__SC_NPROCESSORS_ONLN = 0xf

	// Relibc: PTHREAD_CREATE_DETACHED=0, PTHREAD_CREATE_JOINABLE=1
	// (Solaris uses 0x40 / 0x0 instead; kept wrong causes an
	// "unknown detachstate" panic in relibc pthread_create.)
	_PTHREAD_CREATE_DETACHED = 0

	_FORK_NOSIGCHLD = 0x1
	_FORK_WAITPID   = 0x2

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

	_PORT_SOURCE_FD    = 0x4
	_PORT_SOURCE_ALERT = 0x5
	_PORT_ALERT_UPDATE = 0x2
)

type semt struct {
	sem_count uint32
	sem_type  uint16
	sem_magic uint16
	sem_pad1  [3]uint64
	sem_pad2  [2]uint64
}

// Relibc's sigset_t is a single c_ulonglong (8 bytes), not the
// 128-byte bitmask that glibc uses. Match that exactly so sigprocmask
// and the sa_mask field inside sigactiont have the right size.
type sigset uint64

type stackt struct {
	ss_sp     *byte
	ss_size   uintptr
	ss_flags  int32
	pad_cgo_0 [4]byte
}

type siginfo struct {
	si_signo int32
	si_code  int32
	si_errno int32
	si_pad   int32
	__data   [240]byte
}

// Layout matches relibc's `struct sigaction` exactly
// (src/header/signal/mod.rs):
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

type fpregset struct {
	fp_reg_set [528]byte
}

type mcontext struct {
	gregs  [28]int64
	fpregs fpregset
}

type ucontext struct {
	uc_flags    uint64
	uc_link     *ucontext
	uc_sigmask  sigset
	uc_stack    stackt
	pad_cgo_0   [8]byte
	uc_mcontext mcontext
	uc_filler   [5]int64
	pad_cgo_1   [8]byte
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

type portevent struct {
	portev_events int32
	portev_source uint16
	portev_pad    uint16
	portev_object uint64
	portev_user   *byte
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

type stat struct {
	st_dev     uint64
	st_ino     uint64
	st_mode    uint32
	st_nlink   uint32
	st_uid     uint32
	st_gid     uint32
	st_rdev    uint64
	st_size    int64
	st_atim    timespec
	st_mtim    timespec
	st_ctim    timespec
	st_blksize int32
	pad_cgo_0  [4]byte
	st_blocks  int64
	st_fstype  [16]int8
}

// created by cgo -cdefs and then converted to Go
// cgo -cdefs defs_redox.go defs_redox_amd64.go

const (
	_REG_RDI    = 0x8
	_REG_RSI    = 0x9
	_REG_RDX    = 0xc
	_REG_RCX    = 0xd
	_REG_R8     = 0x7
	_REG_R9     = 0x6
	_REG_R10    = 0x5
	_REG_R11    = 0x4
	_REG_R12    = 0x3
	_REG_R13    = 0x2
	_REG_R14    = 0x1
	_REG_R15    = 0x0
	_REG_RBP    = 0xa
	_REG_RBX    = 0xb
	_REG_RAX    = 0xe
	_REG_GS     = 0x17
	_REG_FS     = 0x16
	_REG_ES     = 0x18
	_REG_DS     = 0x19
	_REG_TRAPNO = 0xf
	_REG_ERR    = 0x10
	_REG_RIP    = 0x11
	_REG_CS     = 0x12
	_REG_RFLAGS = 0x13
	_REG_RSP    = 0x14
	_REG_SS     = 0x15
)
