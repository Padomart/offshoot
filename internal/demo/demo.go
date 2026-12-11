// Package demo wires Offshoot to the core's simulated camera (osmotest), as
// `osmo-sync --demo` does: no Bluetooth, no Wi-Fi changes, a temporary config
// directory and destination folder, deleted at exit.
package demo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/Padomart/osmo-sync/pkg/osmo/osmotest"
)

// Options choose the demo camera.
type Options struct {
	// Scale multiplies the camera's delays (1: real time) and divides its speed.
	Scale float64
	// Approval makes the camera wait this long for the user to accept this
	// computer as a remote on its screen (0: it accepts at once).
	Approval time.Duration
	// Deny makes the camera decline the remote connection.
	Deny bool
	// BusyFor makes another osmo-sync hold the camera for this long from the
	// start (0: nobody does).
	BusyFor time.Duration
	// LiveErr makes live view fail as it opens the datalink (tests).
	LiveErr error
}

// Demo is a simulated camera and its config directory.
type Demo struct {
	Transport *osmotest.Transport
	ConfigDir string // osmo.Options.ConfigDir
	PrefsDir  string // the app's own settings
	Dest      string // the destination folder

	closers []func()
}

// New starts a demo camera in a new temporary directory, paired and synced
// before its osmotest.DemoFresh newest items were shot.
func New(o Options) (*Demo, error) {
	if o.Scale <= 0 {
		o.Scale = 1
	}
	dir, err := os.MkdirTemp("", "offshoot-demo-")
	if err != nil {
		return nil, err
	}
	d := &Demo{ConfigDir: filepath.Join(dir, "osmo-sync"), PrefsDir: filepath.Join(dir, "offshoot")}
	d.closers = append(d.closers, func() { os.RemoveAll(dir) })
	fail := func(err error) (*Demo, error) {
		d.Close()
		return nil, fmt.Errorf("demo: %w", err)
	}
	if d.Transport, err = camera(o.Scale, o.Approval, o.LiveErr); err != nil {
		return fail(err)
	}
	d.closers = append(d.closers, d.Transport.Close)
	if o.Deny {
		d.Transport.SetRemoteErr(fmt.Errorf("demo camera: %w", osmo.ErrRemoteRejected))
	}
	if err := os.MkdirAll(d.ConfigDir, 0o700); err != nil {
		return fail(err)
	}
	if d.Dest, err = osmotest.SeedDemo(d.ConfigDir, d.Transport); err != nil {
		return fail(err)
	}
	if o.BusyFor > 0 {
		if err := d.holdCamera(o.BusyFor); err != nil {
			return fail(err)
		}
	}
	return d, nil
}

// camera is osmotest.Demo's camera with what that one lacks: approval to accept
// a remote, if wait is set, and a live preview paced as the A5P's (30 frames a
// second, a keyframe every second, a photo pausing it about 2 s). osmotest.Demo's
// files are only reachable by listing it, which a client does in no time at
// scale 0.
func camera(scale float64, wait time.Duration, liveErr error) (*osmotest.Transport, error) {
	src := osmotest.Demo(0)
	defer src.Close()
	dir, err := os.MkdirTemp("", "offshoot-demo-list-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	c, err := osmo.New(osmo.Options{Transport: src, ConfigDir: dir})
	if err != nil {
		return nil, err
	}
	files, err := c.List(context.Background(), osmo.ListOptions{})
	if err != nil {
		return nil, err
	}
	d := func(sec float64) time.Duration { return time.Duration(sec * scale * float64(time.Second)) }
	return osmotest.New(osmotest.Camera{
		Files: files, Proxies: true,
		ScanDelay: d(1.2), WakeDelay: d(1.6), JoinDelay: d(3.5), OpenDelay: d(0.8),
		ListDelay: d(1.5), RestoreDelay: d(1.5), BytesPerSec: int64(float64(55<<20) / scale),
		RemoteDelay: d(1.2), StatusEvery: d(0.5), ModeSwitchTime: d(1.2), PhotoTime: d(1),
		ApprovalDelay:  wait,
		LiveFrameEvery: time.Second / 30, LiveKeyEvery: clipGOP, LivePhotoPause: d(1), LiveErr: liveErr,
	}), nil
}

// holdCamera plays another osmo-sync: a second client on the same config
// directory holds the camera (a control link of its own, on a camera of its
// own) for d, so that the app's operations fail with osmo.ErrInUse meanwhile.
func (d *Demo) holdCamera(hold time.Duration) error {
	cam := osmotest.Demo(0.05)
	d.closers = append(d.closers, cam.Close)
	events := make(chan osmo.Event)
	go func() {
		for range events {
		}
	}()
	other, err := osmo.New(osmo.Options{Transport: cam, ConfigDir: d.ConfigDir, Events: events})
	if err != nil {
		return err
	}
	k, err := other.OpenControl(context.Background())
	if err != nil {
		return err
	}
	t := time.AfterFunc(hold, func() { k.Close() })
	d.closers = append(d.closers, func() { t.Stop(); k.Close() })
	return nil
}

// Close stops the camera and deletes the directory.
func (d *Demo) Close() {
	for i := len(d.closers) - 1; i >= 0; i-- {
		d.closers[i]()
	}
	d.closers = nil
}
