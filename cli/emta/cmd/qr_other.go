//go:build !unix

package cmd

import (
	"errors"
	"os"
)

func inheritedQRPipe(fd int) (*os.File, error) {
	return nil, errors.New("--qr-fd is unsupported on this platform")
}
