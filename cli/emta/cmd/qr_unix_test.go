//go:build unix

package cmd

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/stefanoamorelli/estonia-ai-kit/cli/emta/auth"
	"golang.org/x/sys/unix"
)

func TestQRLoginSelectsPresentation(t *testing.T) {
	for _, window := range []bool{false, true} {
		t.Run(map[bool]string{false: "terminal", true: "window"}[window], func(t *testing.T) {
			want := &auth.Session{SessionID: "synthetic"}
			methods := qrLoginMethods{
				terminal: func() (*auth.Session, error) {
					if window {
						t.Fatal("terminal login selected")
					}
					return want, nil
				},
				window: func() (*auth.Session, error) {
					if !window {
						t.Fatal("window login selected")
					}
					return want, nil
				},
				handoff: func(func(string) error) (*auth.Session, error) { t.Fatal("pipe login selected"); return nil, nil },
			}
			got, err := loginWithQRUsing(window, 0, methods)
			if err != nil || got != want {
				t.Fatalf("login result = %v, %v", got, err)
			}
		})
	}
}

func TestQRLoginRejectsInvalidHandoffBeforeLogin(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	regular, err := os.CreateTemp(t.TempDir(), "not-pipe")
	if err != nil {
		t.Fatal(err)
	}
	defer regular.Close()
	// F_DUPFD deliberately creates a non-CLOEXEC descriptor, as inherited by exec.
	inheritedRead, err := unix.FcntlInt(r.Fd(), unix.F_DUPFD, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(inheritedRead)
	inheritedFile, err := unix.FcntlInt(regular.Fd(), unix.F_DUPFD, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(inheritedFile)
	for _, tc := range []struct {
		name   string
		fd     int
		window bool
	}{
		{"negative", -1, false}, {"stdin", 1, false}, {"stderr", 2, false},
		{"missing", 1 << 30, false}, {"regular file", inheritedFile, false},
		{"read pipe", inheritedRead, false}, {"runtime pipe", int(w.Fd()), false},
		{"conflicting flags", 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := loginWithQRUsing(tc.window, tc.fd, qrLoginMethods{}); err == nil {
				t.Fatal("invalid handoff accepted")
			}
		})
	}
	// Validation must not close a rejected runtime descriptor.
	if _, err := w.Write([]byte("ok")); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 2)
	if _, err := io.ReadFull(r, got); err != nil || string(got) != "ok" {
		t.Fatalf("unrelated pipe = %q, %v", got, err)
	}
}

func TestQRLoginHandsOffOneURLAndPreservesCallerPipe(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	inherited, err := unix.FcntlInt(w.Fd(), unix.F_DUPFD, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(inherited)
	address := "http://127.0.0.1:12345/#" + strings.Repeat("a", 64)
	want := &auth.Session{SessionID: "synthetic"}
	methods := qrLoginMethods{handoff: func(open func(string) error) (*auth.Session, error) {
		if err := open(address); err != nil {
			t.Fatal(err)
		}
		if err := open(address); err == nil {
			t.Fatal("second handoff accepted")
		}
		return want, nil
	}}
	got, err := loginWithQRUsing(false, inherited, methods)
	if err != nil || got != want {
		t.Fatalf("login result = %v, %v", got, err)
	}
	// The caller's original descriptor remains open and writable after login.
	if _, err := unix.Write(inherited, []byte("caller\n")); err != nil {
		t.Fatal(err)
	}
	data := make([]byte, len(address)+1+len("caller\n"))
	if _, err := io.ReadFull(r, data); err != nil {
		t.Fatal(err)
	}
	if string(data) != address+"\ncaller\n" {
		t.Fatalf("unexpected handoff payload %q", data)
	}
}

func TestQRLoginReportsPipeFailureWithoutURL(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	inherited, err := unix.FcntlInt(w.Fd(), unix.F_DUPFD, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer unix.Close(inherited)
	methods := qrLoginMethods{handoff: func(open func(string) error) (*auth.Session, error) {
		return nil, open("http://127.0.0.1:12345/#private-synthetic-key")
	}}
	_, err = loginWithQRUsing(false, inherited, methods)
	if err == nil || err.Error() != "cannot hand off QR viewer URL" {
		t.Fatalf("unexpected handoff error: %v", err)
	}
}
