//go:build unix

package cmd

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func inheritedQRPipe(fd int) (*os.File, error) {
	invalid := errors.New("--qr-fd must refer to an inherited writable pipe")
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil || stat.Mode&unix.S_IFMT != unix.S_IFIFO {
		return nil, invalid
	}
	flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)
	if err != nil || flags&unix.FD_CLOEXEC != 0 {
		return nil, invalid
	}
	access, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
	if err != nil || access&unix.O_ACCMODE == unix.O_RDONLY {
		return nil, invalid
	}
	// Duplicate before wrapping: os.File must never own a caller or runtime FD.
	duplicate, err := unix.FcntlInt(uintptr(fd), unix.F_DUPFD_CLOEXEC, 3)
	if err != nil {
		return nil, invalid
	}
	return os.NewFile(uintptr(duplicate), "qr-handoff"), nil
}
