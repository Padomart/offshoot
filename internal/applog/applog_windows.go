package applog

import (
	"os"

	"golang.org/x/sys/windows"
)

var terminating = []os.Signal{os.Interrupt}

func noted(os.Signal) {}

func isTerminal(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}

// redirectStderr points the process's standard error at f.
func redirectStderr(f *os.File) {
	_ = windows.SetStdHandle(windows.STD_ERROR_HANDLE, windows.Handle(f.Fd()))
	os.Stderr = f
}
