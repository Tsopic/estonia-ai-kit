package cmd

import (
	"errors"
	"os"
	"path/filepath"
)

func lockSession() (func(), error) {
	root, err := os.UserCacheDir()
	if err != nil {
		return nil, errors.New("cannot locate e-MTA session lock directory")
	}
	dir := filepath.Join(root, "emta-cli")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, errors.New("cannot create e-MTA session lock directory")
	}
	return takeSessionLock(filepath.Join(dir, "session.lock"))
}
