// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build qnx

package unix

const (
	SizeofPtr = 0x8
	SizeofInt = 0x4

	PathMax = 1024

	AT_FDCWD            = -0x64
	AT_EACCESS          = 0x1
	AT_SYMLINK_NOFOLLOW = 0x2
	AT_SYMLINK_FOLLOW   = 0x4
	AT_REMOVEDIR        = 0x8
)

// Termios mirrors QNX Neutrino's struct termios (<termios.h>):
// four uint32 mode words, NCCS(40) control characters, three
// uint32 reserved words, then the input and output speeds.
type Termios struct {
	Iflag    uint32
	Oflag    uint32
	Cflag    uint32
	Lflag    uint32
	Cc       [40]uint8
	Xreserve [3]uint32
	Ispeed   uint32
	Ospeed   uint32
}

// Winsize mirrors struct winsize (<sys/ioctl.h>).
type Winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// Clockinfo keeps the shared BSD SysctlClockinfo helper compiling; QNX
// provides no sysctl(3), so the family reports ENOSYS in nametomib and
// this type is never populated.
type Clockinfo struct {
	Hz     int32
	Tick   int32
	Stathz int32
	Profhz int32
}

const SizeofClockinfo = 0x10

// Device numbers. QNX lays out dev_t per <sys/types.h>: 10 minor bits,
// 6 major bits above them, node number above that (makedev(node,
// major, minor) = node<<16 | major<<10 | minor). The x/sys Mkdev API
// has no node argument, so it composes only the major/minor bits.
func Major(dev uint64) uint32 {
	return uint32((dev >> 10) & 0x3f)
}

func Minor(dev uint64) uint32 {
	return uint32(dev & 0x3ff)
}

func Mkdev(major, minor uint32) uint64 {
	return uint64((major&0x3f)<<10) | uint64(minor&0x3ff)
}

// madvise(2) on QNX takes the POSIX_MADV_* values (<sys/mman.h>); QNX
// defines no BSD-style MADV_* names. Alias them so shared code (and
// the mmap tests) can express the advice in the usual spelling. The
// numeric values match POSIX_MADV_* in <sys/mman.h>.
const (
	MADV_NORMAL     = 0
	MADV_SEQUENTIAL = 1
	MADV_RANDOM     = 2
	MADV_WILLNEED   = 3
	MADV_DONTNEED   = 4
)
