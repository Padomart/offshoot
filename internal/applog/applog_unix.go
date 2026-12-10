//go:build unix

package applog

import (
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sys/unix"
)

// terminating are the signals noted. MyGo quits on SIGINT and SIGTERM. SIGHUP
// (the terminal that started the app closed) is noted, then delivered again
// with its default action, so it still ends the process. SIGQUIT keeps the
// runtime's own handling: it prints every goroutine's stack to stderr, which
// is the log when no terminal reads it.
var terminating = []os.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP}

func noted(s os.Signal) {
	if s == syscall.SIGHUP {
		signal.Reset(syscall.SIGHUP)
		_ = syscall.Kill(os.Getpid(), syscall.SIGHUP)
	}
}

func isTerminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), ioctlGetTermios)
	return err == nil
}

// redirectStderr points file descriptor 2 at f.
func redirectStderr(f *os.File) { _ = unix.Dup2(int(f.Fd()), 2) }
