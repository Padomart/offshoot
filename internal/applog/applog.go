// Package applog keeps Offshoot's log file: what the app did, and the stack of
// a crash, so that a tray app that dies leaves evidence. The log lives in
// <user data>/logs/offshoot.log; the previous one is kept as offshoot.1.log
// once it grows past maxSize.
//
// A crash (an unrecovered panic in any goroutine, or a fatal runtime error)
// is written there by the Go runtime itself (debug.SetCrashOutput), with
// every goroutine's stack. A run that ends without a clean exit (killed, or
// lost in native code) is noticed at the next start by the marker file it
// left behind.
package applog

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

const (
	logName    = "offshoot.log"
	oldName    = "offshoot.1.log"
	markerName = "running"
	maxSize    = 2 << 20
)

// Log is an open log.
type Log struct {
	dir    string
	file   *os.File
	marker string
}

// Open starts logging into dir/logs: the standard logger writes there (and to
// stderr when that is a terminal), crashes write their stacks there, and the
// signals the process gets are noted. what describes the run (version, demo).
func Open(dir, what string) (*Log, error) {
	dir = filepath.Join(dir, "logs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, logName)
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxSize {
		_ = os.Rename(path, filepath.Join(dir, oldName))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	l := &Log{dir: dir, file: f, marker: filepath.Join(dir, markerName)}

	var w io.Writer = f
	if isTerminal(os.Stderr) {
		w = io.MultiWriter(f, os.Stderr)
	} else {
		// No one reads stderr (an app opened from Finder, the Start menu or
		// at login): what native code or libraries print there goes to the
		// log too.
		redirectStderr(f)
	}
	log.SetOutput(w)
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.SetPrefix("")

	debug.SetTraceback("all")
	if err := debug.SetCrashOutput(f, debug.CrashOptions{}); err != nil {
		log.Printf("crash output: %v", err)
	}

	log.Printf("---- start %s, pid %d, %s/%s", what, os.Getpid(), runtime.GOOS, runtime.GOARCH)
	if b, err := os.ReadFile(l.marker); err == nil {
		log.Printf("the previous run did not exit cleanly: %s", strings.TrimSpace(string(b)))
	}
	_ = os.WriteFile(l.marker, []byte(fmt.Sprintf("pid %d, started %s", os.Getpid(), time.Now().Format(time.RFC3339))), 0o600)
	notifySignals()
	return l, nil
}

// Path is the log file's path.
func (l *Log) Path() string { return filepath.Join(l.dir, logName) }

// Close notes a clean exit and removes the marker.
func (l *Log) Close(reason string) {
	log.Printf("---- exit: %s", reason)
	_ = os.Remove(l.marker)
	_ = l.file.Sync()
}

// notifySignals notes the signals that end the process, without changing
// what they do (see terminating).
func notifySignals() {
	ch := make(chan os.Signal, 4)
	signal.Notify(ch, terminating...)
	go func() {
		for s := range ch {
			log.Printf("signal: %v", s)
			noted(s)
		}
	}()
}
