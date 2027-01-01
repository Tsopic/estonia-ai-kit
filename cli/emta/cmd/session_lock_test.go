package cmd

import (
	"path/filepath"
	"testing"
)

func TestSessionLockExcludesSwitchDuringFiling(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.lock")
	release, err := takeSessionLock(path)
	if err != nil {
		t.Fatal(err)
	}
	if unlock, err := takeSessionLock(path); err == nil {
		unlock()
		t.Fatal("concurrent session use")
	}
	release()
	release, err = takeSessionLock(path)
	if err != nil {
		t.Fatal(err)
	}
	release()
}
