// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

// QNX Neutrino 8.0 system calls.
//
// QNX is a microkernel OS: user code reaches the kernel only through libc
// (each call becomes one or more IPC messages underneath). There is no raw
// syscall trap for Go code to use, so this backend follows the same
// libc-trampoline model as the Go runtime library's own QNX port
// (src/syscall/syscall_qnx.go): every //sys line below generates a call
// through a libc symbol via runtime libcCall (see syscall_qnx_libc.go).
// The exported Syscall/Syscall6/RawSyscall/RawSyscall6 trap-number entry
// points return ENOSYS.
//
// This file is compiled as ordinary Go code, but it is also input to
// mksyscall, which parses the //sys lines and generates system call stubs.
// Note that sometimes we use a lowercase //sys name and wrap it in our own
// nicer implementation, either here or in syscall_bsd.go or
// syscall_unix.go.
//
// The first //sys block below mirrors the syscall_bsd.go //sys lines
// because the QNX build is deliberately kept out of syscall_bsd.go's
// mksyscall inputs (that file's kevent //sys names a libc symbol QNX does
// not export; see the kevent stub further down). Keep the mirrored lines
// in sync with syscall_bsd.go when its signatures change, with these
// deliberate exceptions: QNX libc exports no futimes(2), madvise(2),
// preadv(2), or pwritev(2), so those shared wrappers are satisfied by
// hand-written lowercase implementations below instead of //sys lines.
// mksyscall.go routes the socket(2) family and sysctl(3) imports to
// libsocket.so.4 (QNX splits libc across shared objects and its loader
// resolves all imports eagerly at exec).

package unix

import (
	"encoding/binary"
	"sync"
	"unsafe"
)

func direntIno(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Ino), unsafe.Sizeof(Dirent{}.Ino))
}

func direntReclen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Reclen), unsafe.Sizeof(Dirent{}.Reclen))
}

func direntNamlen(buf []byte) (uint64, bool) {
	return readInt(buf, unsafe.Offsetof(Dirent{}.Namelen), unsafe.Sizeof(Dirent{}.Namelen))
}

func anyToSockaddrGOOS(fd int, rsa *RawSockaddrAny) (Sockaddr, error) {
	return nil, EAFNOSUPPORT
}

// Mirrored from syscall_bsd.go (see file header).

//sysnb	getgroups(ngid int, gid *_Gid_t) (n int, err error)
//sysnb	setgroups(ngid int, gid *_Gid_t) (err error)
//sys	wait4(pid int, wstatus *_C_int, options int, rusage *Rusage) (wpid int, err error)
//sys	accept(s int, rsa *RawSockaddrAny, addrlen *_Socklen) (fd int, err error)
//sys	bind(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sys	connect(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sysnb	socket(domain int, typ int, proto int) (fd int, err error)
//sys	getsockopt(s int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (err error)
//sys	setsockopt(s int, level int, name int, val unsafe.Pointer, vallen uintptr) (err error)
//sysnb	getpeername(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)
//sysnb	getsockname(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)
//sys	Shutdown(s int, how int) (err error)
//sysnb	socketpair(domain int, typ int, proto int, fd *[2]int32) (err error)
//sys	recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error)
//sys	sendto(s int, buf []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (err error)
//sys	recvmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	sendmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	utimes(path string, timeval *[2]Timeval) (err error)
//sys	poll(fds *PollFd, nfds int, timeout int) (n int, err error)

//sys	Mlock(b []byte) (err error)
//sys	Mlockall(flags int) (err error)
//sys	Mprotect(b []byte, prot int) (err error)
//sys	Msync(b []byte, flags int) (err error)
//sys	Munlock(b []byte) (err error)
//sys	Munlockall() (err error)

// QNX-specific and QNX-relevant libc calls.

//sys	ChannelCreate(__flags uint32) (err error)
//sys	ChannelCreatePulsePool(__flags uint32, __config *NtoChannelConfig) (err error)
//sys	ChannelDestroy(__chid int32) (err error)

//sys	accept4(fd int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (nfd int, err error)
//sys	Listen(s int, backlog int) (err error)

//sys	chdir(path string) (err error)

//sys	access(path string, mode uint32) (err error)
//sys	chmod(path string, mode uint32) (err error)
//sys	chown(path string, uid int, gid int) (err error)
//sys	chroot(path string) (err error)
//sys	close(fd int) (err error)
//sys	closedir(dir uintptr) (err error)
//sys	Confstr(name int, p []byte) (n int, err error)
//sys	Dup(fd int) (nfd int, err error)
//sys	Dup2(from int, to int) (err error)
//sys	Exit(code int)
//sys	faccessat(dirfd int, path string, mode uint32, flags int) (err error)
//sys	Fchdir(fd int) (err error)
//sys	Fchmodat(dirfd int, path string, mode uint32, flags int) (err error)
//sys	Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) (err error)
//sys	Fchmod(fd int, mode uint32) (err error)
//sys	Fchown(fd int, uid int, gid int) (err error)
//sys	fdopendir(fd int) (dir uintptr, err error)
//sys	Flock(fd int, how int) (err error)
//sys	fstat(fd int, stat *Stat_t) (err error)
//sys	fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error)
//sys	Fsync(fd int) (err error)
//sys	Ftruncate(fd int, length int64) (err error)
//sys	Getcwd(buf []byte) (n int, err error)
//sysnb	Getegid() (egid int)
//sysnb	Geteuid() (uid int)
//sysnb	Getgid() (gid int)
//sysnb	Getpid() (pid int)
//sysnb	Getppid() (ppid int)
//sysnb	Getpgid(pid int) (pgid int, err error)
//sysnb	Getpgrp() (pgrp int)
//sys	Getpriority(which int, who int) (prio int, err error)
//sysnb	Getrlimit(which int, lim *Rlimit) (err error)
//sysnb	Getrusage(who int, rusage *Rusage) (err error)
//sysnb	Gettimeofday(tv *Timeval) (err error)
//sysnb	Getuid() (uid int)
//sys	fcntl(fd int, cmd int, arg int) (n int, err error)
//sys	fcntlPtr(fd int, cmd int, arg unsafe.Pointer) (n int, err error) = SYS_FCNTL
//sys	ioctl(fd int, req uint, arg uintptr) (err error)
//sys	ioctlPtr(fd int, req uint, arg unsafe.Pointer) (err error) = SYS_IOCTL
//sys	Kill(pid int, signum syscall.Signal) (err error)
//sys	lchown(path string, uid int, gid int) (err error)
//sys	link(path string, to string) (err error)
//sys	lseek(fd int, offset int64, whence int) (newoffset int64, err error) = SYS_lseek
//sys	lstat(path string, stat *Stat_t) (err error)
//sys	mkdir(path string, mode uint32) (err error)
//sys	mkdirat(dirfd int, path string, mode uint32) (err error)
//sys	mkfifo(path string, mode uint32) (err error)
//sys	mmap(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (xaddr uintptr, err error)
//sys	munmap(addr uintptr, length uintptr) (err error)
//sys	Nanosleep(time *Timespec, leftover *Timespec) (err error)
//sys	open(path string, mode int, perm uint32) (fd int, err error)
//sys	openat(dirfd int, path string, flags int, mode uint32) (fd int, err error)
//sys	pread(fd int, p []byte, offset int64) (n int, err error)
func FcntlInt(fd uintptr, cmd, arg int) (int, error) {
	return fcntl(int(fd), cmd, arg)
}

// FcntlFlock performs a fcntl syscall for the F_GETLK, F_SETLK or F_SETLKW command.
func FcntlFlock(fd uintptr, cmd int, lk *Flock_t) error {
	_, err := fcntlPtr(int(fd), cmd, unsafe.Pointer(lk))
	return err
}

//sys	ppoll(fds *PollFd, nfds int, timeout *Timespec, sigmask *Sigset_t) (n int, err error)
//sys	Select(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timeval) (n int, err error)
//sys	pwrite(fd int, p []byte, offset int64) (n int, err error)
//sys	pselect(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timespec, sigmask *Sigset_t) (n int, err error)
//sys	readv(fd int, iovecs []Iovec) (n int, err error)
//sys	read(fd int, p []byte) (n int, err error)
//sys	_readdir_r(dir uintptr, entry *byte, result **byte, bufsize uint32) (res Errno)
//sys	readlink(path string, buf []byte) (n int, err error)
//sys	rename(from string, to string) (err error)
//sys	rmdir(path string) (err error)
//sysnb	Setegid(egid int) (err error)
//sysnb	Seteuid(euid int) (err error)
//sysnb	Setgid(gid int) (err error)
//sys	Setpriority(which int, who int, prio int) (err error)
//sysnb	Setpgid(pid int, pgid int) (err error)
//sysnb	Setreuid(ruid int, euid int) (err error)
//sysnb	Setsid() (err error)
//sysnb	Setuid(uid int) (err error)
//sys	stat(path string, st *Stat_t) (err error)
//sys	symlink(path string, link string) (err error)
//sys	Tcgetpgrp(fd int) (n int, err error)
//sys	Tcsetpgrp(fd int, pgrp int) (err error)
//sys	Uname(name *Utsname) (err error)
//sys	truncate(path string, length int64) (err error)
//sys	unlink(path string) (err error)
//sys	unlinkat(dirfd int, path string, flags int) (err error)
//sys	Umask(mask int) (oldmask int)
//sys	utimensat_libc(dirfd int, path string, times *[2]Timespec, flags int) (err error) = SYS_utimensat
//sys	write(fd int, p []byte) (n int, err error)
//sys	writev(fd int, iovecs []Iovec) (n int, err error)

// sysctl: QNX 8 has no BSD sysctl facility. libc exports a sysctl(3) in
// libsocket.so.4, but it services only a small set of networking MIBs
// with non-BSD semantics, so consulting it would return meaningless
// errors. Every exported Sysctl/SysctlRaw/SysctlUint32 entry point
// (shared BSD code) consults nametomib first, so the whole family
// reports ENOSYS here instead of passing a nil mib buffer through to
// libc. The generated lowercase sysctl wrapper (imported from
// libsocket.so.4 so the loader can resolve it) remains because the
// shared bodies reference it; it is unreachable.
//sys	sysctl(mib []_C_int, old *byte, oldlen *uintptr, new *byte, newlen uintptr) (err error)

func nametomib(name string) (mib []_C_int, err error) {
	return nil, ENOSYS
}

// kevent: QNX has no kqueue(2) and libc exports no kevent symbol. The
// exported Kevent wrapper in syscall_bsd.go calls the lowercase kevent
// below, which reports failure instead of jumping into a nonexistent
// libc trampoline.
func kevent(kq int, change unsafe.Pointer, nchange int, event unsafe.Pointer, nevent int, timeout *Timespec) (n int, err error) {
	return 0, ENOSYS
}

func Sendfile(outfd int, infd int, offset *int64, count int) (written int, err error) {
	return -1, ENOSYS
}

func Ppoll(fds []PollFd, timeout *Timespec, sigmask *Sigset_t) (n int, err error) {
	if len(fds) == 0 {
		return poll(nil, 0, int(-1))
	}
	return ppoll(&fds[0], len(fds), timeout, sigmask)
}

func Pselect(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timespec, sigmask *Sigset_t) (n int, err error) {
	return pselect(nfd, r, w, e, timeout, sigmask)
}

//sys	posix_madvise(addr unsafe.Pointer, length uintptr, adv int) (err error)

// Madvise is implemented with posix_madvise(2): QNX exports no
// madvise(2), and the MADV_* constants in types_qnx.go carry the
// POSIX_MADV_* numeric values this call expects, so callers written
// against the BSD interface behave correctly (MADV_DONTNEED is the same
// operation as POSIX_MADV_DONTNEED on QNX).
func Madvise(b []byte, behav int) error {
	if len(b) == 0 {
		return nil
	}
	return posix_madvise(unsafe.Pointer(&b[0]), uintptr(len(b)), behav)
}

// futimes reports ENOSYS rather than calling into libc: QNX exports no
// futimes(2) (utimes(2) exists; futimes(2) does not — verified with nm
// on target), and binding a nonexistent symbol aborts process start-up
// because the QNX loader resolves every import eagerly. The shared BSD
// Futimes wrapper therefore fails cleanly if called.
func futimes(fd int, timeval *[2]Timeval) (err error) {
	return ENOSYS
}

// preadv and pwritev emulate the vector calls with positional
// pread(2)/pwrite(2): QNX libc exports neither preadv(2) nor pwritev(2)
// (verified with nm on target across all /usr/lib objects). Unlike the
// BSD originals, these emulations are not atomic across iovec entries
// with respect to concurrent writers of the descriptor.
func preadv(fd int, iovs []Iovec, off int64) (n int, err error) {
	for _, iov := range iovs {
		if iov.Len == 0 {
			continue
		}
		// iov.Base was set by appendBytes from a caller-owned buffer for
		// the duration of this call (see readv_unix.go).
		var m int
		m, err = pread(fd, unsafe.Slice((*byte)(unsafe.Pointer(iov.Base)), iov.Len), off+int64(n))
		n += m
		if err != nil || int64(m) < int64(iov.Len) {
			break
		}
	}
	return n, err
}

func pwritev(fd int, iovs []Iovec, off int64) (n int, err error) {
	for _, iov := range iovs {
		if iov.Len == 0 {
			continue
		}
		var m int
		m, err = pwrite(fd, unsafe.Slice((*byte)(unsafe.Pointer(iov.Base)), iov.Len), off+int64(n))
		n += m
		if err != nil || int64(m) < int64(iov.Len) {
			break
		}
	}
	return n, err
}

// Seek wraps lseek(2). QNX libc returns EINTR when a signal (the runtime's
// asynchronous-preemption SIGURG or the profiling SIGPROF) is delivered to
// the thread while the libc call is in flight, and does not restart lseek
// the way Linux does, so an unguarded Seek fails sporadically. Retry on
// EINTR. Hand-written and calling the generated lowercase lseek wrapper,
// so this retry survives zsyscall regeneration and the generated file
// stays free of hand edits.
func Seek(fd int, offset int64, whence int) (newoffset int64, err error) {
	for {
		newoffset, err = lseek(fd, offset, whence)
		if err != EINTR {
			return newoffset, err
		}
	}
}

// utimensat is the lowercase call the shared BSD exported wrappers
// (Utimes, UtimesNano, UtimesNanoAt — i.e. os.Chtimes on every path)
// invoke directly, so the file's EINTR restart policy (see Seek) must be
// applied here rather than at an OS-specific exported layer. The ENOSYS
// sentinel the shared code tests for a missing utimensat is passed
// through untouched; QNX libc provides utimensat, so it never fires.
func utimensat(dirfd int, path string, times *[2]Timespec, flags int) (err error) {
	for {
		err = utimensat_libc(dirfd, path, times, flags)
		if err != EINTR {
			return err
		}
	}
}

// The stat family likewise restarts on EINTR for the same reason as Seek
// (see above). These calls go through the filesystem name resolution RPC,
// which libc reports as interrupted rather than restarting when a signal
// lands mid-call; not every caller wraps EINTR, so an unguarded wrapper
// surfaces sporadic "interrupted function call" errors under load.
func Fstat(fd int, stat *Stat_t) (err error) {
	for {
		err = fstat(fd, stat)
		if err != EINTR {
			return err
		}
	}
}

func Lstat(path string, stat *Stat_t) (err error) {
	for {
		err = lstat(path, stat)
		if err != EINTR {
			return err
		}
	}
}

func Stat(path string, st *Stat_t) (err error) {
	for {
		err = stat(path, st)
		if err != EINTR {
			return err
		}
	}
}

func Fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error) {
	for {
		err = fstatat(dirfd, path, stat, flags)
		if err != EINTR {
			return err
		}
	}
}

// The remaining path-resolving (namei) libc calls share the same EINTR
// exposure as the stat family above: each resolves the path through an
// RPC to the name service, which libc reports as interrupted rather than
// restarted when a signal lands mid-call, and QNX supports no SA_RESTART.
// Hand-written exported wrappers over the generated lowercase calls keep
// zsyscall regeneration clean and make the restarts transparent to every
// caller. Fd-based calls (read, write, pread, pwrite, poll) are
// deliberately not wrapped here: poll.FD owns their restarts. The
// generator (mksyscall.go, qnxNoRestart) now emits the same restart in
// every generated wrapper except the exclusions listed there, so the
// loops below are redundant safeguards kept for explicitness.
//
// Rename, Renameat, and Link are deliberately not restarted: their effects are
// non-idempotent at the name server. If the RPC commits but the reply is
// lost to the signal, libc still reports EINTR, and a retry would report
// the completed operation to the caller as ENOENT/EEXIST (for rename, an
// atomic-swap primitive, that is a data-loss hazard). Whether QNX
// guarantees that an EINTR name RPC never committed is pending an answer
// from the QNX name team; if it does, these two can rejoin the restart
// family.
func Access(path string, mode uint32) (err error) {
	for {
		err = access(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Chdir(path string) (err error) {
	for {
		err = chdir(path)
		if err != EINTR {
			return err
		}
	}
}

func Chmod(path string, mode uint32) (err error) {
	for {
		err = chmod(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Chown(path string, uid int, gid int) (err error) {
	for {
		err = chown(path, uid, gid)
		if err != EINTR {
			return err
		}
	}
}

func Faccessat(dirfd int, path string, mode uint32, flags int) (err error) {
	for {
		err = faccessat(dirfd, path, mode, flags)
		if err != EINTR {
			return err
		}
	}
}

func Lchown(path string, uid int, gid int) (err error) {
	for {
		err = lchown(path, uid, gid)
		if err != EINTR {
			return err
		}
	}
}

func Link(path string, to string) (err error) {
	// No EINTR restart: see the family header comment.
	return link(path, to)
}

func Mkfifo(path string, mode uint32) (err error) {
	for {
		err = mkfifo(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Mkdir(path string, mode uint32) (err error) {
	for {
		err = mkdir(path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Mkdirat(dirfd int, path string, mode uint32) (err error) {
	for {
		err = mkdirat(dirfd, path, mode)
		if err != EINTR {
			return err
		}
	}
}

func Openat(dirfd int, path string, flags int, mode uint32) (fd int, err error) {
	for {
		fd, err = openat(dirfd, path, flags, mode)
		if err != EINTR {
			return fd, err
		}
	}
}

func Readlink(path string, buf []byte) (n int, err error) {
	for {
		n, err = readlink(path, buf)
		if err != EINTR {
			return n, err
		}
	}
}

func Rename(from string, to string) (err error) {
	// No EINTR restart: see the family header comment.
	return rename(from, to)
}

func Rmdir(path string) (err error) {
	for {
		err = rmdir(path)
		if err != EINTR {
			return err
		}
	}
}

func Symlink(path string, link string) (err error) {
	for {
		err = symlink(path, link)
		if err != EINTR {
			return err
		}
	}
}

func Truncate(path string, length int64) (err error) {
	for {
		err = truncate(path, length)
		if err != EINTR {
			return err
		}
	}
}

func Unlink(path string) (err error) {
	for {
		err = unlink(path)
		if err != EINTR {
			return err
		}
	}
}

func Unlinkat(dirfd int, path string, flags int) (err error) {
	for {
		err = unlinkat(dirfd, path, flags)
		if err != EINTR {
			return err
		}
	}
}

func Pipe(p []int) (err error) {
	return Pipe2(p, 0)
}

//sysnb	pipe2(p *[2]_C_int, flags int) (err error)

func Pipe2(p []int, flags int) error {
	if len(p) != 2 {
		return EINVAL
	}
	var pp [2]_C_int
	err := pipe2(&pp, flags)
	if err == nil {
		p[0] = int(pp[0])
		p[1] = int(pp[1])
	}
	return err
}

// QNX libc provides no raw directory-entry syscall (no getdents(2), no
// BSD getdirentries(2)); directory reads must go through the readdir(3)
// family, which keeps its position in an opaque DIR stream. Getdirentries
// below emulates the BSD entry interface on top of fdopendir/_readdir_r,
// caching the stream per descriptor so that the repeated ReadDirent calls
// made by callers resume where the previous call stopped. The stream is
// released at end-of-directory or when the descriptor is closed.
var (
	dirMu      sync.Mutex
	dirStreams = make(map[int]uintptr) // fd -> libc DIR*
	dirStash   = make(map[int][]byte) // fd -> raw dirent bytes consumed from the
	// DIR stream but not yet emitted because
	// they did not fit the caller's buffer.

	// readdirEntry backs each _readdir_r call; guarded by dirMu.
	// It exceeds any possible record: d_name is capped at NAME_MAX.
	readdirEntry [4096]byte
)

// closeDirStream releases the cached DIR stream for fd, if any.
// The caller must hold dirMu.
func closeDirStream(fd int) {
	if d, ok := dirStreams[fd]; ok {
		if d != 0 { // 0 is the exhausted-stream sentinel, not a real DIR*
			closedir(d)
		}
		delete(dirStreams, fd)
	}
	// Drop any stashed entry too, so a recycled descriptor never inherits it.
	delete(dirStash, fd)
}

// Open wraps libc open(2) to give pure read-only opens of a directory the
// O_DIRECTORY flag. QNX's directory APIs (fdopendir/readdir, the *at(2)
// family, and fchdir) only operate on a directory descriptor that was
// opened with O_DIRECTORY, but callers such as os.Open and a raw
// unix.Open(path, O_RDONLY) do not request it, because they must also work
// for regular files and for creating or writing files (and O_DIRECTORY
// makes open fail with ENOTDIR on a non-directory). For a read-only open
// we first try with O_DIRECTORY; if the path is not a directory the open
// returns ENOTDIR and we retry without it. Opens that create, truncate,
// append, or write are passed through untouched. Both branches retry
// EINTR, like the other namei wrappers above.
func Open(path string, mode int, perm uint32) (fd int, err error) {
	if mode&(O_CREAT|O_TRUNC|O_EXCL|O_WRONLY|O_RDWR|O_APPEND) == 0 && mode&O_DIRECTORY == 0 {
		for {
			fd, err = open(path, mode|O_DIRECTORY, perm)
			if err != EINTR {
				break
			}
		}
		if err == nil {
			return fd, nil
		}
		if err != ENOTDIR {
			return fd, err
		}
	}
	for {
		fd, err = open(path, mode, perm)
		if err != EINTR {
			return fd, err
		}
	}
}

// Close wraps libc close(2) so that a closed directory descriptor also
// tears down its cached DIR stream; otherwise a later reuse of the
// descriptor number as a directory would resume the stale stream.
func Close(fd int) (err error) {
	// Release the cached stream BEFORE the descriptor. If close(2) ran
	// first, the descriptor number would be immediately available for a
	// concurrent open(2) to recycle; that goroutine's SetDirStream could
	// install a fresh stream under the reused number, which this call's
	// closeDirStream would then delete out from under it, making the other
	// reader reopen the directory from the start and report every entry
	// twice.
	dirMu.Lock()
	closeDirStream(fd)
	dirMu.Unlock()
	// QNX differs from Linux here: if close(2) is interrupted by a signal
	// it returns EINTR and LEAVES THE DESCRIPTOR OPEN (see the QNX close(2)
	// lib ref), so the caller must retry or it leaks the fd. There is no
	// SA_RESTART on QNX to do this for us. Retry until something other
	// than EINTR is returned.
	for {
		err = close(fd)
		if err != EINTR {
			return err
		}
	}
}

// SetDirStream associates a directory stream opened from path with fd so
// that Getdirentries(fd, ...) reads through the path-based stream instead
// of calling fdopendir(fd) directly. QNX's fdopendir(3) only succeeds when
// the descriptor was opened with O_DIRECTORY; the Open wrapper above
// injects O_DIRECTORY for plain read-only opens, but descriptors that
// bypass that injection (e.g. read-write opens of a directory) still
// cannot fdopendir. Reopening the path with O_DIRECTORY gives a valid
// directory handle. It is a no-op if a stream is already cached for fd.
func SetDirStream(fd int, path string) error {
	dirMu.Lock()
	defer dirMu.Unlock()
	if _, ok := dirStreams[fd]; ok {
		return nil
	}
	fdD, err := Open(path, O_RDONLY|O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	// path is resolved relative to the process working directory, but fd
	// may have been opened relative to a different directory: a recursive
	// RemoveAll can prime the stream with a bare entry name that resolves
	// to an unrelated directory. Associate the new stream with fd only if
	// both descriptors refer to the same object; otherwise the caller
	// falls back to fdopendir(fd), which is correct whenever fd itself was
	// opened with O_DIRECTORY.
	var st, stD Stat_t
	if err := Fstat(fd, &st); err != nil {
		close(fdD)
		return err
	}
	if err := Fstat(fdD, &stD); err != nil {
		close(fdD)
		return err
	}
	if st.Ino != stD.Ino {
		close(fdD)
		return EINVAL
	}
	d, err := fdopendir(fdD) // fdopendir takes ownership of fdD on success
	if err != nil {
		close(fdD)
		return err
	}
	if d == 0 {
		close(fdD)
		return EBADF
	}
	dirStreams[fd] = d
	return nil
}

func Getdirentries(fd int, buf []byte, basep *uintptr) (n int, err error) {
	// Emulate getdirentries(2) via fdopendir/_readdir_r (see note above).
	// A libc DIR position cannot be expressed as a file offset on QNX,
	// so basep is ignored.
	_ = basep
	const hdrlen = 20 // offsetof(struct dirent, d_name) on this ABI
	if len(buf) < hdrlen+8 {
		return 0, EINVAL
	}

	dirMu.Lock()
	defer dirMu.Unlock()

	d, ok := dirStreams[fd]
	if ok && d == 0 {
		// End of directory already reported for this descriptor: keep
		// reporting EOF instead of reopening (which would rewind).
		return 0, nil
	}
	if !ok {
		// fdopendir(3) takes ownership of the descriptor it is handed,
		// while our caller keeps ownership of fd: give it a duplicate.
		fd2, err := Dup(fd)
		if err != nil {
			return 0, err
		}
		d, err = fdopendir(fd2)
		if err != nil {
			close(fd2)
			return 0, err
		}
		if d == 0 {
			close(fd2)
			return 0, EBADF
		}
		dirStreams[fd] = d
		delete(dirStash, fd) // fresh stream: no carried-over entry
	}

	// emit packs one raw libc dirent (e, at least hdrlen+namelen bytes,
	// namelen > 0) into the front of buf as a Go Dirent and advances buf.
	// It reports the output record length and whether it fit.
	emit := func(e []byte, namelen int) (reclen int, ok bool) {
		// QNX convention: reclen covers the header plus the NUL-terminated
		// name, rounded up to the entry alignment (dirent_calc_reclen).
		reclen = (hdrlen + namelen + 1 + 7) & ^7
		if reclen > len(buf) {
			return reclen, false
		}
		binary.LittleEndian.PutUint64(buf[0:], binary.LittleEndian.Uint64(e[0:]))
		binary.LittleEndian.PutUint64(buf[8:], binary.LittleEndian.Uint64(e[8:]))
		binary.LittleEndian.PutUint16(buf[16:], uint16(reclen))
		binary.LittleEndian.PutUint16(buf[18:], uint16(namelen))
		copy(buf[hdrlen:], e[hdrlen:hdrlen+namelen])
		for i := hdrlen + namelen; i < reclen; i++ {
			buf[i] = 0
		}
		buf = buf[reclen:]
		return reclen, true
	}

	for {
		// If a previous call could not fit a consumed entry in the
		// caller's buffer, it stashed it here. Emit that first:
		// _readdir_r already advanced past it, so it must not be read
		// again or it would be lost.
		if st := dirStash[fd]; st != nil {
			namelen := int(binary.LittleEndian.Uint16(st[18:]))
			reclen, ok := emit(st, namelen)
			if !ok {
				if n == 0 {
					return 0, ERANGE
				}
				break // still no room; keep stashing it for the next call
			}
			delete(dirStash, fd)
			n += reclen
			continue
		}

		var result *byte
		if e := _readdir_r(d, &readdirEntry[0], &result, uint32(len(readdirEntry))); e != 0 {
			if e == EINTR {
				// Interrupted before an entry was delivered; the DIR
				// stream is unchanged, so retry rather than handing back a
				// partial listing with EINTR (which callers mistake for an
				// empty or missing directory). QNX has no SA_RESTART.
				continue
			}
			return n, e
		}
		if result == nil {
			// End of directory: release the stream and record the
			// exhausted sentinel so a later refill returns EOF (0 bytes)
			// rather than reopening the directory from the beginning and
			// looping forever.
			closedir(d)
			dirStreams[fd] = 0
			break
		}
		e := readdirEntry[:]
		ino := binary.LittleEndian.Uint64(e[0:])
		namelen := int(binary.LittleEndian.Uint16(e[18:]))
		if ino == 0 || namelen <= 0 || hdrlen+namelen >= len(e) {
			// Hole or corrupt record: drop it, like BSD does for
			// zero-inode entries.
			continue
		}
		reclen, ok := emit(e, namelen)
		if !ok {
			if n == 0 {
				return 0, ERANGE
			}
			// The entry has already been consumed from the DIR stream;
			// stash a copy so the next call emits it instead of dropping
			// it.
			dirStash[fd] = append([]byte(nil), e[:hdrlen+namelen]...)
			break // resume at this entry on the next call
		}
		n += reclen
	}
	return n, nil
}

func Accept4(fd int, flags int) (nfd int, sa Sockaddr, err error) {
	var rsa RawSockaddrAny
	var len _Socklen = SizeofSockaddrAny
	nfd, err = accept4(fd, &rsa, &len, flags)
	if err != nil {
		return
	}
	if len > SizeofSockaddrAny {
		panic("RawSockaddrAny too small")
	}
	sa, err = anyToSockaddr(fd, &rsa)
	if err != nil {
		Close(nfd)
		nfd = 0
	}
	return
}
