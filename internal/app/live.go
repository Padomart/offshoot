package app

import (
	"context"
	"errors"
	"image"
	"log"
	"sync/atomic"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/Padomart/osmo-sync/pkg/osmo/video"
	"github.com/egoist/mygo/ui"

	"github.com/Padomart/offshoot/internal/model"
)

// Live view. It starts only from Start live view in the Camera tab, and ends
// with Stop, on leaving the tab, hiding the window or quitting, or by itself
// (idle, 30 min, camera or Wi-Fi lost, an error), always with this computer's
// Wi-Fi restored by the core. It is not the app's operation (a.op): a sync or
// the file list may end it, after asking (EndLiveView).
//
// Frames: one goroutine per live view reads LiveView.Frames, decodes them in
// order and keeps only the newest picture; at most one post to the main thread
// waits at a time, which shows the newest picture there is then
// (Bitmap.UpdateYUV, no copy, no conversion). Nothing buffers frames on the
// way to the window: a slow window skips pictures, never decodes late.

// liveRun is a live view the app runs: from Start until the core reports its
// end.
type liveRun struct {
	cancel context.CancelFunc // ends StartLiveView while it waits
	done   chan struct{}      // closed once its goroutine returned
	ended  chan struct{}      // closed once the main thread took its end
	idle   int                // the idle timeout, minutes

	// Main thread.
	v           *osmo.LiveView // nil until started
	stopping    bool
	cause       model.StopCause
	wifiTouched bool
	wifiErr     string
	started     time.Time
	first       bool // the first picture was shown
	shown       int  // pictures shown
	lastTouch   time.Time

	// The decoding goroutine and the main thread.
	latest atomic.Pointer[video.Picture]
	posted atomic.Bool // a showPicture post waits
}

// liveDone is the app's message on the event channel: a live view ended, or
// did not start (err). It goes through the channel so that it reaches the main
// thread after every event of the live view (Wi-Fi restored included).
type liveDone struct {
	r   *liveRun
	v   *osmo.LiveView
	err error
}

func (liveDone) Type() string { return "offshoot_live_done" }

// liveAvailable reports whether this system has a decoder for live view.
func (a *App) liveAvailable() bool {
	d, err := a.newDecoder()
	if err != nil {
		if !errors.Is(err, video.ErrNoDecoder) {
			log.Printf("live: no decoder: %v", err)
		}
		return false
	}
	d.Close()
	return true
}

func (a *App) newDecoder() (video.Decoder, error) {
	if a.cfg.NewDecoder != nil {
		return a.cfg.NewDecoder()
	}
	return video.NewDecoder()
}

// startLive starts live view: Start live view, nothing else.
func (a *App) startLive() {
	if a.live != nil || !a.liveOK || a.quitting || a.op != nil || !a.visible || a.tab.Peek() != TabCamera {
		return
	}
	dec, err := a.newDecoder()
	if err != nil {
		a.liveEnd.Set(&model.LiveEnd{StartErr: true, Err: err})
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	r := &liveRun{cancel: cancel, done: make(chan struct{}), ended: make(chan struct{}), idle: a.prefs.LiveIdleMins(), started: time.Now()}
	a.live = r
	a.liveEnd.Set(nil)
	a.livePicture.Set(false)
	a.liveStatus.Set(false)
	a.liveHeight.Set(0)
	a.liveStopping.Set(false)
	a.liveBitmap.Set(ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 16, 9))))
	a.liveRunning.Set(true)
	a.ctlProblem.Set(model.Problem{})
	log.Printf("live: start (idle %d min)", r.idle)
	c, events, filter := a.client, a.events, a.cfg.FrameFilter
	opts := osmo.LiveViewOptions{IdleTimeout: time.Duration(r.idle) * time.Minute, MaxDuration: a.cfg.LiveMax}
	if a.cfg.LiveIdle > 0 {
		opts.IdleTimeout = a.cfg.LiveIdle
	}
	go func() {
		defer close(r.done)
		defer dec.Close()
		v, err := c.StartLiveView(ctx, opts)
		if err != nil {
			events <- liveDone{r: r, err: err}
			return
		}
		a.post(func() { a.liveStarted(r, v) })
		decodeFrames(r, v.Frames(), dec, filter, a.post, func() { a.showPicture(r) })
		<-v.Done()
		events <- liveDone{r: r, v: v}
	}()
}

// decodeFrames decodes frames in order until the channel closes, keeping the
// newest picture in r and posting show when none waits.
func decodeFrames(r *liveRun, frames <-chan osmo.Frame, dec video.Decoder, filter func(osmo.Frame) osmo.Frame, post func(func()), show func()) {
	bad := 0
	for f := range frames {
		if filter != nil {
			f = filter(f)
		}
		pic, ok, err := dec.Decode(f)
		if err != nil {
			if bad++; bad == 1 || bad%300 == 0 {
				log.Printf("live: decode (%d failed): %v", bad, err)
			}
			continue
		}
		if !ok {
			continue
		}
		r.latest.Store(&pic)
		if r.posted.CompareAndSwap(false, true) {
			post(show)
		}
	}
}

// liveStarted: the datalink is up. A stop asked meanwhile happens now.
func (a *App) liveStarted(r *liveRun, v *osmo.LiveView) {
	if a.live != r {
		go v.Stop()
		return
	}
	r.v = v
	log.Printf("live: started after %s", time.Since(r.started).Round(time.Millisecond))
	if r.stopping && r.cause != model.StopConflict {
		go v.Stop()
	}
}

// showPicture shows the newest decoded picture (main thread).
func (a *App) showPicture(r *liveRun) {
	r.posted.Store(false) // a picture decoded from here on posts again
	if a.live != r || r.stopping {
		return
	}
	pic := r.latest.Load()
	b := a.liveBitmap.Peek()
	if pic == nil || b == nil || pic.Format != video.NV12 {
		return
	}
	b.UpdateYUV(&ui.YUVImage{
		Format: ui.NV12, Width: pic.Width, Height: pic.Height,
		Planes:  [3][]byte{pic.Planes[0], pic.Planes[1]},
		Strides: [3]int{pic.Strides[0], pic.Strides[1]},
		Matrix:  ui.BT709, // the A5P's preview: BT.709, video range
	})
	r.shown++
	if !r.first {
		r.first = true
		log.Printf("live: first picture after %s (%d×%d)", time.Since(r.started).Round(time.Millisecond), pic.Width, pic.Height)
		a.livePicture.Set(true)
	}
	if a.liveHeight.Peek() != pic.Height {
		a.liveHeight.Set(pic.Height)
	}
}

// liveStatusSeen: the live view reported the camera's status, which its
// commands are checked against (before it, they fail with "no status").
func (a *App) liveStatusSeen(gen int) {
	if gen == a.gen && a.live != nil {
		a.liveStatus.Set(true)
	}
}

// stopLive ends the live view, if one runs; cause says why, for its end's
// message. A conflict's operation ends it itself (EndLiveView).
func (a *App) stopLive(cause model.StopCause) {
	r := a.live
	if r == nil || r.stopping {
		return
	}
	r.stopping, r.cause = true, cause
	a.liveStopping.Set(true)
	log.Printf("live: stop (%d)", cause)
	if cause == model.StopConflict {
		return
	}
	if v := r.v; v != nil {
		go v.Stop()
	} else {
		r.cancel()
	}
}

// liveEnded: the core reported the end (or StartLiveView failed).
func (a *App) liveEnded(d liveDone) {
	r := d.r
	if a.live != r {
		return
	}
	a.live = nil
	defer close(r.ended)
	end := &model.LiveEnd{Cause: r.cause, WiFiTouched: r.wifiTouched, WiFiErr: r.wifiErr, IdleMinutes: r.idle}
	if d.err != nil {
		end.StartErr, end.Err = true, d.err
		log.Printf("live: did not start: %s: %v", osmo.ErrorKind(d.err), d.err)
		a.noteInUse(d.err, a.startLive)
		a.pairEnded(d.err, a.startLive)
	} else {
		end.Reason, end.Err = d.v.Reason(), d.v.Err()
		if s, ok := d.v.Status(); ok {
			end.Recording = s.Recording
		}
		st := d.v.Stats()
		secs := time.Since(r.started).Seconds()
		log.Printf("live: ended: %s (err %v), %d frames, %d dropped, %d lost, %d shown in %.0f s",
			end.Reason, end.Err, st.Frames, st.Dropped, st.Lost, r.shown, secs)
		a.noteInUse(nil, nil)
	}
	a.liveEnd.Set(end)
	a.liveRunning.Set(false)
	a.liveStopping.Set(false)
	a.livePicture.Set(false)
	a.liveStatus.Set(false)
	a.liveBitmap.Set(nil) // the pictures go with it
	a.refresh()
	if a.tray != nil {
		a.tray.update()
	}
}

// touchEvery: how often activity is passed on to the live view at most.
var touchEvery = time.Second

// touchLive tells the live view the user is in the Camera tab (moving the
// pointer, typing, clicking), at most once a second.
func (a *App) touchLive() {
	r := a.live
	if r == nil || r.v == nil {
		return
	}
	if now := time.Now(); now.Sub(r.lastTouch) >= touchEvery {
		r.lastTouch = now
		r.v.Touch()
	}
}

// ---- Conflicts: a sync or the file list while live view runs ----

// Conflict is what waits for the user to end live view.
type conflict int

const (
	conflictNone conflict = iota
	conflictSync
	conflictFiles
)

// liveConflict: whether the live view stands in the way of a media operation
// (it runs and is not being ended).
func (a *App) liveConflict() bool { return a.live != nil && !a.live.stopping }

// ask opens the confirmation for k, with the window in front (the tray's
// Sync now asks there).
func (a *App) ask(k conflict, then func()) {
	a.confirmThen = then
	a.confirmKind.Set(k)
	a.confirmOpen.Set(true)
	if a.mq != nil {
		a.showWindow()
	}
}

// confirmed: the user said yes. The operation ends live view itself.
func (a *App) confirmed() {
	then := a.confirmThen
	a.confirmThen = nil
	a.confirmOpen.Set(false)
	if then != nil {
		then()
	}
}

// confirmClosed: the dialog closed (yes, Cancel, Escape, a click beside it).
func (a *App) confirmClosed() {
	a.confirmThen = nil
	a.confirmKind.Set(conflictNone)
}

// liveSurvived: an operation that was to end the live view returned and the
// live view still runs (the core refused the operation before ending it, as
// while the camera records): it is not stopping after all.
func (a *App) liveSurvived() {
	if r := a.live; r != nil && r.stopping && r.cause == model.StopConflict {
		log.Printf("live: still running after the operation that was to end it")
		r.stopping, r.cause = false, model.StopNone
		a.liveStopping.Set(false)
	}
}

// endLiveFor ends the live view for an operation the user confirmed: the
// operation asks the core to end it (EndLiveView), and the tab change that
// follows must not stop it a second time.
func (a *App) endLiveFor() bool {
	if a.live == nil {
		return false
	}
	a.stopLive(model.StopConflict)
	return true
}
