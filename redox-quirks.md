# Redox kernel / relibc / redoxfs quirks & bugs

Running log of things that diverge from POSIX or from what the Go port
initially expected, and links into the relibc / kernel / redoxfs source
so we can cite them in commits and re-check when versions change.

Tested against the 2026-04-16 daily build (`redox_server_x86_64_2026-04-16_334_harddrive.img`).

---

## relibc bugs

### utimes dangling pointer

`relibc/src/header/sys_time/mod.rs:121` builds a `[timespec; 2]` as an
expression-scope temporary and hands `.as_ptr()` into `Sys::utimens`:

```rust
let times_spec = if times.is_null() {
    null()
} else {
    [
        timespec { tv_sec: ..., tv_nsec: ... },
        timespec { tv_sec: ..., tv_nsec: ... },
    ]
    .as_ptr()              // <-- dangling: array drops at end of expr
};
unsafe { Sys::utimens(path, times_spec) }...
```

The array is freed before the syscall reads it, so the kernel sees
whatever junk is on the stack — utimes silently sets mtime to garbage
(e.g. 1970-01-01 00:00:01.073741823).

**Our workaround:** route utimensat through open + futimens + close
(`src/syscall/zsyscall_redox_amd64.go`); `futimens`
(`sys_stat/mod.rs:139`) reads the array by value and is safe. See
commit `a0902598c2`.

### fstatat + AT_SYMLINK_NOFOLLOW fails EINVAL on non-symlinks

`relibc/src/platform/redox/mod.rs:448`'s fstatat, when given
`AT_SYMLINK_NOFOLLOW`, builds `O_PATH | O_CLOEXEC | O_SYMLINK |
O_NOFOLLOW` and hands that to `openat2`. `O_SYMLINK` means "open the
symlink itself," which fails with `EINVAL` on a regular file (nothing
to open as a symlink). So Lstat-equivalent fstatat is broken for every
entry that isn't actually a symlink.

**Our workaround:** on redox, route `lstatatNolog` through path-based
`Lstat` instead of `fd.Fstatat` (`src/os/statat_redox.go`). The Root
fallback already path-joins, so this matches the TOCTOU posture.

### ld.so uses argv[0] to locate the binary on exec

`relibc/src/ld_so/start.rs:399` uses `argv[0]` as the input to
`resolve_path_name` when invoked via execve. On Linux that role is
played by `AT_EXECFN` or the kernel-opened fd. The practical effect:
forging `argv[0]` (e.g. to `"-"`) makes the loader fail before Go
starts, printing `[ld.so]: failed to locate '-'`.

**Our workaround:** skip the argv[0]-forgery subcase of TestExecutable
on redox, alongside openbsd/aix which do the same thing (commit
`24d6f5ffae`).

### raise() is asynchronous via procmgr IPC

`relibc/src/platform/redox/signal.rs:98`'s `raise()` calls
`rlct_kill(self, sig)` which is `posix_kill_thread` → a ProcCall IPC
that marks the signal pending, then returns. Delivery happens at the
thread's next signal-check point — not synchronously like Linux.

Go's generic `dieFromSignal` (signal_unix.go) assumes synchronous
delivery: `raise(sig)` + `setsig(SIG_DFL)` + `raise(sig)` followed by
`exit(128+sig)` as a last resort. On Redox, the raises return before
delivery and the exit fallback runs, so the child ends up WIFEXITED
code 141 instead of WIFSIGNALED + sig.

**Workaround** (commit `12693e76a2`): add a per-OS hook
`dieFromSignalOSFallback(sig)` between the last raise and exit(). On
Redox, call `ProcCall::Exit(sig << 8)` directly via
`redox_sys_call_v0` (the libredox stable-ABI entry point), with
proc_fd from `redox_cur_procfd_v0()`. Can't go through relibc's
`posix_exit` because it does `& 0xFF` on the status. Procmgr's
`on_exit_start` interprets the high byte as the terminating signal,
so this produces the expected WIFSIGNALED. Code in
`src/runtime/diesig_redox.go`.

TestStdPipe passes with the fix.

### lseek() bypasses the scheme

`kernel/src/syscall/fs.rs:715`'s `lseek` unconditionally stores the
offset in `desc.offset` without asking the scheme whether seeking is
meaningful. On pipes (and any other un-seekable scheme) the result is
that `lseek(fd, 0, 0)` succeeds and returns 0 instead of failing with
`ESPIPE`. POSIX (and Linux) require ESPIPE.

**Known test fallout:** `os.TestSeekError` — skipped on redox.

### netpoll occasionally sees events with ev.data == 0

Redox's epoll_wait (via relibc → `/scheme/event`) sometimes returns
events with `ev.events != 0` but `ev.data == 0`, even though the
corresponding registration passed a non-zero tagged pollDesc pointer.
On Linux this doesn't happen — epoll copies the user-supplied u64
verbatim end-to-end — so `runtime.netpoll`'s code can assume
`tp.pointer()` is never nil. The result on Redox was `MOVQ 0x10(R9),
R12` faulting on R9=0 and killing the process, which was the #1
source of CRASH_SIGSEGV entries in the test suite.

The code path has been audited: relibc's epoll_pwait reinterprets the
24-byte buffer as `syscall::Event` (id/flags/data) and re-encodes as
`epoll_event`, and the kernel's event scheme stores `queue_key.data`
and echoes it on trigger. There's no obvious place where data gets
zeroed. Root cause unidentified — could be a race between EPOLL_CTL_DEL
and a queued event, or a torn 24-byte read under contention.

Workaround (`runtime/netpoll_redox.go`): defensive nil check on `pd`
after `tp.pointer()`. If nil, `continue` past the event. Not a true
fix — some tests that used to crash now time out instead, because
the dropped event was a real ready-signal — but dropping beats
killing the whole process.

### Go scheduler doesn't hand off P when a goroutine blocks in wait4

Go's runtime.sysmon is supposed to retake a P from an M that's been
in a syscall for too long, so sibling goroutines on that P can run on
another M. On Redox, this appears not to happen in practice: a
goroutine blocked in `wait4` leaves sibling goroutines `[runnable]`
but unscheduled, even with `entersyscallblock` properly handing off
the P. `time.Sleep` timers in sibling goroutines also don't fire
during the wait — they tick only after `wait4` returns.

Root cause unverified, but consistent with sysmon's own thread not
running (or its timer/retake loop stuck somewhere). Not chased
further yet.

**Known test fallout:** `os/exec.TestStdinClose`, `TestStdinCloseRace`
— skipped on redox. Workaround for these cases: either pre-fill the
pipe from the main goroutine before calling `cmd.Wait`, or call
`cmd.Wait` in a goroutine and drive `io.Copy` from main.

**Mitigation:** Bumped default `getCPUCount()` from 1 to 4 in
`runtime/os_only_redox.go` so there are multiple Ps even before
`runtime.GOMAXPROCS()` is called explicitly. That's enough for many
tests (TestCatStdin, TestPipes, ...) but not ones where the test
harness itself blocks in wait4.

### chdir through a cross-scheme symlink returns EXDEV

Redox mounts scheme endpoints as separate filesystems — `/tmp` and
`/scheme/share` are distinct. A symlink `/tmp/link -> /scheme/share/x`
has a target that lives on a different scheme. `chdir("/tmp/link")`
(i.e. chdir through the symlink) returns `EXDEV "cross-device link"`
instead of following the symlink and switching cwd to the target.

This breaks `exec.forkAndExecInChild`'s `chdir(cmd.Dir)` step for any
caller that sets `Cmd.Dir` to a cross-scheme symlink path — the child
jumps to `childerror` and `_exit(253)` before the real exec, so the
parent sees `exit status 253` with empty stderr.

**Known test fallout:** `os/exec.TestExplicitPWD` sub-case
`in_link_with_original_PWD` — skipped on redox.

### Kernel lseek EPERMs at the 32-bit boundary

On at least the scheme backing `/tmp`, `lseek(fd, 4294967295, 0)` and
`lseek(fd, 2147483647, 0)` fail with `EPERM`, while `lseek(fd, 1<<33,
0)` succeeds. Best guess: some intermediate layer does a signed-vs-
unsigned 32-bit check. Root cause not traced.

**Known test fallout:** `os.TestSeek` tests[8:] (the Issue-21681
`4G-1` / `2G-1` cases) — trimmed on redox.

### AT_SYMLINK_NOFOLLOW and AT_REMOVEDIR share the same value

`relibc/src/header/fcntl/redox.rs:33-35`:

```rust
pub const AT_SYMLINK_NOFOLLOW: c_int = 0x0200;
pub const AT_REMOVEDIR: c_int = 0x200;   // same value!
```

Not strictly a bug (they're used in different syscalls — fstatat vs
unlinkat), but confusing and trivially breakable if a future call
accepts both. Also differs from Linux (0x100 / 0x200). We had the Linux
values hard-coded and silently got symlink-following Lstat as a result
(commit `c1b17414e2`).

---

## redoxfs quirks

### No hard-link support

`link(old, new)` returns `EINVAL` on redoxfs. We added redox to
`testenv.HasLink`'s exclusion list.

### Disallowed filename characters

redoxfs rejects `:` and `\\` in filenames with `EINVAL`.

**Known test fallout:** `os.TestDirFSPathsValid` — skipped on redox.

### stat("link/") on symlink-to-dir returns the symlink

POSIX requires trailing-slash on a symlink-to-directory path to follow
the symlink and return the directory. redoxfs returns the symlink's
stat — so stat and lstat of `link/` report the same symlink.

**Known test fallout:** `os.TestSymlinkWithTrailingSlash` — skipped on
redox.

### Textual resolution of `path/..` through a symlink

POSIX: resolve `a/../x` by first following `a` to its target, then
going to `target/..`. redoxfs seems to resolve `a/..` textually,
making the path equivalent to just `x`, which then fails because
`$ROOT/x` doesn't exist.

**Known test fallout:** `os.TestRoot*` symlink subcases (the
`dotdot_after_symlink` case) — skipped on redox via makefs.

### Create through a dangling symlink doesn't create the target

On Linux, `open("link", O_CREAT)` when `link -> nothing` creates the
target file and opens it. On redox the create fails with ENOENT.

**Known test fallout:** `os.TestRootCreate/symlink` — skipped on redox.

### Lchown on a symlink follows the symlink

`lchown("link", ...)` should change the symlink's ownership. On redox
it changes the target's ownership instead.

**Known test fallout:** `os.TestRootLchown/symlink` — skipped on redox.

### Root.Rename(".") disagrees with os.Rename(".")

`os.Rename(".", "other")` succeeds on redox (renaming the directory
referred to by cwd), which it should not. Root.Rename correctly
rejects it. We can't make the two agree without real renameat
semantics.

**Known test fallout:** `os.TestRootConsistencyRename` (from/dot and
from/dot_slash subcases) — skipped on redox via testRootConsistencyMove.

### Root.Link deadlocks under some layouts

`TestRootConsistencyLink` times out deep in relibc's link path.
Haven't narrowed further; suspect a waitable-lock cycle in redoxfs's
link implementation. Skipped on redox.

### st_mtim/st_atim may not persist on tmpfs-style schemes

On /tmp the timespec round-trips cleanly through futimens, but some
scheme-backed paths still return UTIME_NOW-shaped junk when stat'd
after utimes — implying the scheme isn't saving timestamps and is
filling them in at read time. Not a hard test blocker after the
futimens fix, but worth knowing.

---

## ABI divergences (none of these are bugs; just things we got wrong
initially because we cloned from Solaris)

### errno numbering is Linux, not Solaris

relibc's errno table (`relibc/src/header/errno/mod.rs`) uses Linux
numbering. Our initial clone had Solaris numbers:
`ENAMETOOLONG=78` (should be 36), `ENOSYS=89` (should be 38), etc.
Strings were Solaris too ("not owner" for EPERM instead of
"operation not permitted"). Fixed in commit `8455dbcace`.

### AT_ / O_ / PROT_ / MAP_ flag values

All of these differ from both Linux and Solaris; values are in
`relibc/src/header/fcntl/redox.rs`. Notable:

- `PROT_READ=4, PROT_EXEC=1, PROT_WRITE=2` — READ and EXEC are
  swapped vs. Linux.
- `O_WRONLY=0x20000, O_NONBLOCK=0x40000, O_CREAT=0x2000000,
  O_TRUNC=0x4000000, O_CLOEXEC=0x1000000` — none of the low bits
  mean what you expect from Linux.
- `FD_CLOEXEC=0x01000000` — not `0x1`. Any `fcntl(fd, F_SETFD, 0x1)`
  silently fails with EINVAL.

### SA_* signal flag values

`SA_SIGINFO=0x02000000, SA_ONSTACK=0x04000000, SA_RESTART=0x08000000`
(`relibc/src/header/signal/redox.rs`). Solaris's values (0x8, 0x1,
0x4) silently disabled SA_SIGINFO in our early setsig; hilarity
ensued — relibc interpreted our flag bits as the handler function
pointer and crashed at RIP=0xD.

### sigset_t is a single u64

Not the 128-byte bitmask glibc uses. sigaction layout also differs
from Solaris: `{sa_handler:8, sa_flags:4+4pad, sa_restorer:8,
sa_mask:8}` — handler first, not flags first.

### SIG* signal numbers are Linux

`SIGCHLD=17, SIGURG=23, SIGCONT=18, SIGSYS=31, SIGEMT=7→SIGBUS`.
Solaris's numbering ruined us for a while.

### CLOCK_* ids are Linux

`CLOCK_REALTIME=0, CLOCK_MONOTONIC=1` (not Solaris's 3/4).

### struct stat layout

`nlink` is u64 (not u32), sits right after `ino`; `blksize` is i64
(not i32); `blksize/blocks` come before the three timespecs, not
after; trailing 24-byte pad. (`sys_stat/mod.rs:61-81`.) Silently
getting Size=0 from stat was the first symptom.

### struct Dirent has d_type

Solaris's dirent doesn't; redoxfs's does. Missing it caused ReadDir
to return zero entries.

### ucontext/mcontext layout

mcontext has named registers + rflags/rip/rsp, not
`gregs[28]`+`fpregs[528]`; ucontext is `{pad, uc_link, uc_stack,
uc_sigmask, sival, sigcode, signum, mcontext}`, not Solaris's
`{flags, link, mask, stack, mcontext}`. See
`relibc/src/header/signal/redox.rs:149-172`.

### pthread_attr_t is inline [64]byte

Solaris used a `*byte` pointer indirection. Inline is what relibc
expects.

### _NSIG is 65, not 73 (relibc rejects 0/32/≥65)

`relibc/redox-rt/src/signal.rs:448` returns EINVAL for sigaction on
signal 0, 32, or ≥65. Oversizing `_NSIG` just wastes initsig syscalls.

### No auxv

`relibc_start_v1` hands argv and envp as separate heap-allocated
arrays; the memory after `argv[argc]` is uninitialized. Reading it
produced intermittent garbage (famously `physPageSize=6`). Our
`sysargs()` sets `auxv = nil` and we sysconf our way to page size.

---

## kernel/procmgr semantics worth knowing

### WaitStatus format: signal in high byte

`base/bootstrap/src/procmgr.rs:1344`'s `on_exit_start`:

```rust
let (status, signal) = if status & 0xff == status {
    (status as u8, None)              // WIFEXITED
} else {
    let sig = (status >> 8) as u8;
    (0, NonZeroU8::new(sig))          // WIFSIGNALED
};
```

Exit with N in [0,255] → WIFEXITED. Exit with `sig << 8` → WIFSIGNALED
with WTERMSIG=sig. But relibc's `posix_exit` truncates `& 0xFF`, so
the signaled path requires a direct `SYS_CALL`/`ProcCall::Exit` call
that skips libc. We haven't wired that yet (blocks TestStdPipe).

### SIGKILL is special: ForceKill via ContextVerb

`procmgr.rs:2178` handles SIGKILL specially — writes
`ContextVerb::ForceKill` to each thread's `status_hndl` and returns
immediately. Exit status is set to `SIGKILL << 8` by the kill path,
so wait reports WIFSIGNALED+SIGKILL. Other signals go through
`on_send_sig` and rely on the thread hitting a sig-check point.

### waitpid takes 3 args, not 4

Redox relibc exports `waitpid(pid, *stat, options)`. Our
`cgo_import_dynamic libc_wait4 ...` has to map to `waitpid` (and
drop the rusage arg). Commit `77e4b5ad76`.

### fork is userspace

Redox has no kernel fork. relibc's `fork_impl` copies state in
userspace, which interacts poorly with Go's scheduler. Symptoms:

- `entersyscallblock/exitsyscall` transition wedges after fork — the
  first post-fork libc call completes, the second never returns. Fix:
  skip the transition in our libc wrappers (commit `3b8a803f78`).
- After enough fork activity, relibc's init in newly-spawned
  processes crashes reliably — even unrelated binaries like
  `/usr/bin/cat` page-fault. Process state in procmgr drifts. Our
  test harness reboots the VM on CRASH_SIGSEGV / STUCK and retries
  once; a lot of flaky-looking crashes recover this way.
- Error-pipe `Close` after `forkAndExecInChild` blocks indefinitely —
  the pipe scheme can't drop the write-end reference while the child
  holds it. We skip both `Close` calls and rely on exit to reap
  (commit `b7bd74b610`).

---

## Operational gotchas

### `/usr/bin/cat` is flaky after test-binary forks

Running os.test (which spawns subprocess children via ForkExec)
leaves the guest in a state where launching `cat`, `ls <file>`, etc.
page-faults during relibc init. `ls` with no args works, `ls | grep`
works (pipe instead of arg-handling), but `ls foo` or `cat foo`
reliably SIGSEGV. Same root cause as the fork-state-drift bug above.

**Workaround in the harness:** stopped redirecting test output to
`/tmp/t.out` + `cat` — parse PASS/FAIL directly from the serial-log
window.

### ion shell `$?` / `$` quirks

- `$?` expansion unreliable; we don't try to capture exit status.
- `$` in a quoted command triggers "Variable '' does not exist" —
  e.g. `-test.run=^TestName$` fails. Use `\b` (Go regex word
  boundary) instead.

### share.img reload is flaky

`reload_share.sh`'s "kill redoxfs, rebuild img, remount" sometimes
hits `No record locks available (os error 37)` and leaves the guest
reading stale img contents. Full stop_vm + rebuild + run_vm is
reliable; the fast path isn't.

### md5sum on /scheme/share crashes

Don't run md5sum inside the guest; verify file equality on the host.

### `/scheme/sys/exe` != `/proc/self/exe`

Reading `/scheme/sys/exe` returns the path *as passed to execve* — not
a canonicalized absolute path like Linux. If exec was with a relative
path, the read gives you that relative path back. Callers must
absolutize against the init-time cwd.

### `/dev/urandom` doesn't exist

Use the `getrandom(2)` syscall directly. Our `readRandom` does.

### QEMU `cache=none,aio=native` breaks the share drive

Silent failure: the guest can't read share.img. Default `cache=writeback`
is what works.

### `_SC_NPROCESSORS_ONLN` crashes early init

The "right" sysconf ID is 58 on Redox, but calling it opens
`/scheme/sys/cpu`, allocates a `String`, and parses — which crashes
before relibc is ready for heap allocation during early Go runtime
bringup. `getCPUCount` is stubbed to return 1.

### SysV stack-alignment trap

Rust-compiled relibc spills XMM with `movaps` (aligned) — glibc uses
`movups`. Go's `asmsysvicall6` trampoline needs `SUBQ $8, SP` before
the `CALL` so that `RSP ≡ 8 mod 16` at entry (SysV requirement).
Without it, any libc function that touches XMM faults at the
`movaps`. Fixed in commit `b064cd0d6b`.

### Variadic ABI: zero AL before calling variadic libc

SysV AMD64 requires `AL` = number of SSE/XMM registers used for
varargs on entry to a variadic function. `asmsysvicall6` now does
`XORL AX,AX` before `CALL R11`. fcntl is variadic; crashes cleared
when we set AL correctly. Fixed in commit `b064cd0d6b` (same commit
as the stack alignment).

### Kernel panic on OOM during large write to closed TCP peer (REDOX BUG)

Writing >~100MB to a TCP socket whose peer has already closed panics
the kernel with `not yet implemented: oom` at
`kernel/src/memory/mod.rs:1030`. The page-fault handler, when a user
page-table-correction returns `PfError::Oom`, hits `todo!("oom")`
instead of segv'ing the process.

Reproduced by Go's `net.TestWritevError` and by a minimal Rust
program writing a 1MB buffer 1024 times over a peer-closed TCP
connection. See `redox-repros/tcp_writev_oom/` for the standalone repro.

The kernel-side fix is to replace the `todo!("oom")` at
mod.rs:1030 with killing the faulting context via Segv (or a new
PfError::Oom => same as Segv), matching how Linux handles OOM on
anonymous-page allocation. Relibc-side: smolnetd and the tcp scheme
should also bound their outgoing buffers so a runaway writer can't
exhaust kernel memory in the first place.

Upstream report: not filed yet.
