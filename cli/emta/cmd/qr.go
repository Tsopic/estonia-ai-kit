package cmd

import (
	"errors"
	"io"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
)

type qrLoginMethods struct {
	terminal func() (*auth.Session, error)
	window   func() (*auth.Session, error)
	handoff  func(func(string) error) (*auth.Session, error)
}

func loginWithQR(qrWindow bool, qrFD int) (*auth.Session, error) {
	return loginWithQRUsing(qrWindow, qrFD, qrLoginMethods{
		terminal: func() (*auth.Session, error) { return auth.Login(auth.RenderQR) },
		window:   auth.LoginWindow,
		handoff:  auth.LoginWindowWithOpener,
	})
}

func loginWithQRUsing(qrWindow bool, qrFD int, methods qrLoginMethods) (*auth.Session, error) {
	if qrFD == 0 {
		if qrWindow {
			return methods.window()
		}
		return methods.terminal()
	}
	if qrWindow {
		return nil, errors.New("--qr-fd and --qr-window cannot be combined")
	}
	if qrFD < 3 {
		return nil, errors.New("--qr-fd must be an inherited writable pipe descriptor of at least 3")
	}
	pipe, err := inheritedQRPipe(qrFD)
	if err != nil {
		return nil, err
	}
	defer pipe.Close()
	sent := false
	return methods.handoff(func(address string) error {
		if sent {
			return errors.New("QR viewer URL already handed off")
		}
		sent = true
		if _, err := io.WriteString(pipe, address+"\n"); err != nil {
			// Do not include an address or underlying descriptor metadata in errors.
			return errors.New("cannot hand off QR viewer URL")
		}
		// Closing our duplicate lets a caller that closes its original writer see EOF.
		return pipe.Close()
	})
}
