// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package unix

import (
	"syscall"
	_ "unsafe"
)

// QNX Neutrino has no raw system-call trap exposed to user code: every
// kernel interaction goes through libc, which performs the IPC to the
// microkernel. The generated libc trampolines in zsyscall_qnx_*.s are
// driven through the runtime's libcCall machinery, whose implementations
// are linknamed into the standard syscall package (runtime/sys_qnx.go
// pushes syscall.syscall & friends). Pull them, exactly as
// syscall_openbsd_libc.go does for OpenBSD.
//
// Implemented in the runtime package (runtime/sys_qnx.go)
func syscall_syscall(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func syscall_syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)
func syscall_rawSyscall(fn, a1, a2, a3 uintptr) (r1, r2 uintptr, err Errno)
func syscall_rawSyscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err Errno)

//go:linkname syscall_syscall syscall.syscall
//go:linkname syscall_syscall6 syscall.syscall6
//go:linkname syscall_rawSyscall syscall.rawSyscall
//go:linkname syscall_rawSyscall6 syscall.rawSyscall6

// QNX has no system-call trap interface; the trap-number entry points
// report failure instead of jumping into nonexistent assembly, the same
// way the runtime library's own QNX port handles them.
func Syscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err syscall.Errno) {
	return 0, 0, ENOSYS
}

func Syscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall(trap, a1, a2, a3 uintptr) (r1, r2 uintptr, err syscall.Errno) {
	return 0, 0, ENOSYS
}

func RawSyscall6(trap, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno) {
	return 0, 0, ENOSYS
}
