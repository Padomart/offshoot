package applog

import (
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The child: opens the log in $APPLOG_DIR, then crashes (or exits cleanly).
func TestMain(m *testing.M) {
	if dir := os.Getenv("APPLOG_DIR"); dir != "" {
		l, err := Open(dir, "child")
		if err != nil {
			panic(err)
		}
		switch os.Getenv("APPLOG_DO") {
		case "panic":
			done := make(chan struct{})
			go func() {
				defer close(done)
				log.Printf("about to panic")
				var m map[string]int
				m["boom"]++ // a nil map write: a runtime panic in a goroutine
			}()
			<-done
		case "clean":
			l.Close("quit")
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func child(t *testing.T, dir, do string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), "APPLOG_DIR="+dir, "APPLOG_DO="+do)
	_ = cmd.Run() // the panic exits with 2
}

func read(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "logs", logName))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCrashLeavesStackAndMarker(t *testing.T) {
	dir := t.TempDir()
	child(t, dir, "panic")
	s := read(t, dir)
	for _, want := range []string{"---- start child", "about to panic", "panic: assignment to entry in nil map", "goroutine ", "applog_test.go"} {
		if !strings.Contains(s, want) {
			t.Errorf("log lacks %q:\n%s", want, s)
		}
	}
	child(t, dir, "clean")
	s = read(t, dir)
	if !strings.Contains(s, "the previous run did not exit cleanly: pid ") {
		t.Errorf("the unclean exit was not noticed:\n%s", s)
	}
	if !strings.Contains(s, "---- exit: quit") {
		t.Errorf("no clean exit noted:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", markerName)); !os.IsNotExist(err) {
		t.Errorf("marker left after a clean exit: %v", err)
	}
	child(t, dir, "clean")
	if n := strings.Count(read(t, dir), "did not exit cleanly"); n != 1 {
		t.Errorf("after a clean exit the next start still complains (%d times)", n)
	}
}

func TestRotates(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logs, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(logs, logName), make([]byte, maxSize+1), 0o600); err != nil {
		t.Fatal(err)
	}
	child(t, dir, "clean")
	if fi, err := os.Stat(filepath.Join(logs, oldName)); err != nil || fi.Size() != maxSize+1 {
		t.Fatalf("old log not kept: %v", err)
	}
	if !strings.Contains(read(t, dir), "---- start child") {
		t.Fatal("new log not started")
	}
}
