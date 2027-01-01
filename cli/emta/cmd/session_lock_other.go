//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !dragonfly

package cmd

import (
	"errors"
	"os"
)

func takeSessionLock(path string) (func(), error) {
	if err := os.Mkdir(path, 0700); err != nil {
		return nil, errors.New("cannot lock e-MTA session. Check other e-MTA commands before removing a stale session.lock directory")
	}
	return func() { _ = os.Remove(path) }, nil
}
