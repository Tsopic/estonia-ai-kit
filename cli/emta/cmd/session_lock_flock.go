//go:build linux || darwin || freebsd || openbsd || netbsd || dragonfly

package cmd

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

func takeSessionLock(path string) (func(), error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errors.New("cannot open e-MTA session lock")
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("cannot lock e-MTA session. Wait for other e-MTA commands to finish")
	}
	return func() { _ = f.Close() }, nil
}
