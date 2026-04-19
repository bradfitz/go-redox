// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

#include "textflag.h"

// _rt0_amd64_redox is the ELF entry point. Redox binaries normally use
// relibc's crt0, which calls relibc_start_v1(sp, main) to initialize the
// libc (TLS, heap, signal machinery, init_array, environ) before invoking
// main. Go doesn't link crt0, so we reproduce that prelude here and pass
// our Go-side stage2 entry as main. relibc_start_v1 calls exit() after
// main returns, so we don't need to handle a return path.
TEXT _rt0_amd64_redox(SB),NOSPLIT|NOFRAME,$0
	MOVQ	SP, DI			// arg 0: stack pointer (&argc)
	ANDQ	$~15, SP		// align stack to 16 bytes
	SUBQ	$8, SP
	MOVL	$0x00001F80, 0(SP)
	LDMXCSR	0(SP)
	MOVW	$0x037F, 0(SP)
	FLDCW	0(SP)
	ADDQ	$8, SP
	LEAQ	_rt0_amd64_redox_main(SB), SI	// arg 1: Go-side main
	CALL	libc_relibc_start_v1(SB)
	INT	$3			// relibc_start_v1 does not return

// _rt0_amd64_redox_main is called by relibc_start_v1 after libc init.
// SysV ABI: DI = argc, SI = argv, DX = envp.
// Relibc hands us argv and envp as *separate* arrays (not contiguous as
// the POSIX stack layout would be), so Go's default goenvs_unix (which
// reads envp off the end of argv) doesn't work. Stash DX in a Go-side
// global that our goenvs override will consume, then tail-jump to rt0_go.
//
// Before jumping to rt0_go we give runtime.redoxProbeMaybe a chance to
// run. If argv[0] contains "_probe" it runs a pthread smoke test and
// exits; otherwise it returns and Go boots as normal.
TEXT _rt0_amd64_redox_main(SB),NOSPLIT,$32
	MOVQ	DX, runtime·redoxEnvp(SB)
	// Save argc/argv across the probe call.
	MOVL	DI, 0(SP)
	MOVQ	SI, 8(SP)
	CALL	runtime·redoxProbeMaybe(SB)
	MOVL	0(SP), DI
	MOVQ	8(SP), SI
	ADDQ	$32, SP
	JMP	runtime·rt0_go(SB)

// redoxProbeThreadStart is the new thread's entry in the probe path.
// pthread_create calls it via SysV ABI; DI holds the user arg (which we
// ignore). Writes a marker to fd 2 and returns. Because the thread is
// detached, returning is fine — relibc will clean up.
TEXT runtime·redoxProbeThreadStart(SB),NOSPLIT|NOFRAME,$0
	MOVQ	$probeThreadMsg<>(SB), SI
	MOVQ	$2, DI
	MOVQ	$18, DX
	CALL	libc_write(SB)
	XORQ	AX, AX
	RET

// "probe: thread-ran\n" = 18 bytes.
DATA probeThreadMsg<>+0(SB)/8, $"probe: t"
DATA probeThreadMsg<>+8(SB)/8, $"hread-ra"
DATA probeThreadMsg<>+16(SB)/2, $"n\n"
GLOBL probeThreadMsg<>(SB),NOPTR|RODATA,$18

TEXT _rt0_amd64_redox_lib(SB),NOSPLIT,$0
	JMP	_rt0_amd64_lib(SB)

// _init is called by relibc_start_v1 as part of the traditional
// crtbegin/crtend DT_INIT mechanism. Go binaries don't carry one, so provide
// a no-op. Exported so the assembler emits a plain C symbol.
TEXT _init(SB),NOSPLIT|NOFRAME,$0
	RET

// _fini matches for symmetry in case relibc or its loader references it.
TEXT _fini(SB),NOSPLIT|NOFRAME,$0
	RET

