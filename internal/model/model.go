// Package model turns what the core reports (osmo.State and the results of
// operations) into what the window, the tray and the views show. It is pure:
// no UI toolkit, no clock of its own (now is passed in), so every mapping is
// tested without a window.
//
// All user-facing text comes from package locales.
package model

import (
	"errors"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Padomart/osmo-sync/pkg/osmo"

	L "github.com/Padomart/offshoot/locales"
)

// Tone colors a line of text.
type Tone int

const (
	Neutral Tone = iota
	Muted
	Good
	Warn
	Bad
)

// Line is a text and how it is colored.
type Line struct {
	Text string
	Tone Tone
}

// Newer reports whether next should replace cur as the state the UI shows.
// A StateChanged (snapshot false) must be strictly newer: one of the same
// version may carry older progress than a Client.State() snapshot taken
// meanwhile. A snapshot (Client.State()) of the same version is newer, since
// progress and statuses seen by other processes change without a new version.
func Newer(cur, next osmo.State, snapshot bool) bool {
	if snapshot {
		return next.Version >= cur.Version
	}
	return next.Version > cur.Version
}

// Age says how long ago t was, coarsely: "just now", "5 minutes ago".
func Age(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return L.AgeJustNow()
	case d < time.Hour:
		return L.AgeMinutes(int(d / time.Minute))
	case d < 48*time.Hour:
		return L.AgeHours(int(d / time.Hour))
	}
	return L.AgeDays(int(d / (24 * time.Hour)))
}

// PrettyModel writes a model name for people: "OsmoAction5Pro" is
// "Osmo Action 5 Pro".
func PrettyModel(m string) string {
	var b strings.Builder
	rs := []rune(m)
	for i, r := range rs {
		if i > 0 {
			prev := rs[i-1]
			switch {
			case unicode.IsUpper(r) && !unicode.IsUpper(prev),
				unicode.IsDigit(r) && !unicode.IsDigit(prev),
				unicode.IsLetter(r) && unicode.IsDigit(prev):
				b.WriteByte(' ')
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

// Header is the camera card at the top of the window.
type Header struct {
	Name  string // the camera's name, or that none is known
	Model string // "Osmo Action 5 Pro", "" if unknown
	// Battery is the last known percentage, -1 if none was ever seen.
	Battery     int
	BatteryText string
	// BatteryAge says how old the battery reading is; "" while it is live.
	BatteryAge string
	Link       Line
	WiFi       Line
	Op         Line
	// Progress of the operation, 0..1, or -1 when it has none.
	Progress float64
	LastSync string
}

// MakeHeader maps the state to the header.
func MakeHeader(st osmo.State, now time.Time) Header {
	h := Header{Battery: -1, BatteryText: L.BatteryUnknownValue(), Progress: -1}
	if st.Camera == nil {
		h.Name = L.NoCamera()
	} else {
		h.Name = st.Camera.Name
		if h.Name == "" {
			h.Name = L.UnnamedCamera()
		}
		h.Model = PrettyModel(st.Camera.Model)
	}
	if s := st.Status; s != nil {
		h.Battery = s.Battery
		h.BatteryText = L.BatteryPercent(s.Battery)
		if !StatusLive(st) {
			h.BatteryAge = L.AsOf(Age(s.Seen, now))
		}
	}
	h.Link = LinkLine(st.Link)
	h.WiFi = WiFiLine(st.WiFi)
	h.Op, h.Progress = OpLine(st.Op)
	h.LastSync = LastSync(st, now)
	return h
}

// StatusLive reports whether the state's camera status is current: seen live,
// or kept by a live control link, which reports every change. (osmo-sync
// v0.3.0 does not report an unchanged status when a control link resumes after
// a media operation, so Status.Live stays false then; see CORE_GAPS.md.)
func StatusLive(st osmo.State) bool {
	return st.Status != nil && (st.Status.Live || st.Control == osmo.ControlLive)
}

// LastSync says when the camera was last synced.
func LastSync(st osmo.State, now time.Time) string {
	if st.Camera == nil || st.Camera.LastSync.IsZero() {
		return L.LastSyncNever()
	}
	return L.LastSyncAt(st.Camera.LastSync, Age(st.Camera.LastSync, now))
}

// LinkLine names the connection to the camera.
func LinkLine(l osmo.Link) Line {
	switch l {
	case osmo.LinkNone, "":
		return Line{L.LinkNone(), Muted}
	case osmo.LinkControl:
		return Line{L.LinkControl(), Good}
	case osmo.LinkMedia:
		return Line{L.LinkMedia(), Good}
	}
	return Line{L.LinkOther(string(l)), Neutral}
}

// WiFiLine says where this computer's Wi-Fi is.
func WiFiLine(w osmo.WiFiState) Line {
	switch w {
	case osmo.WiFiStateUsual, "":
		return Line{L.WifiUsual(), Muted}
	case osmo.WiFiStateJoining:
		return Line{L.WifiJoining(), Warn}
	case osmo.WiFiStateCamera:
		return Line{L.WifiCamera(), Warn}
	case osmo.WiFiStateRestoring:
		return Line{L.WifiRestoring(), Warn}
	case osmo.WiFiStateUnknown:
		return Line{L.WifiUnknown(), Bad}
	}
	return Line{L.WifiOther(string(w)), Neutral}
}

// OpLine describes the running operation and its progress (-1: none). An open
// control link that is just live is not an operation the user waits for.
func OpLine(op *osmo.Operation) (Line, float64) {
	if op == nil || op.Kind == osmo.OpControl && op.Phase == osmo.PhaseLive && op.Approval == nil {
		return Line{L.OpIdle(), Muted}, -1
	}
	text := L.OpLine(OpKindName(op.Kind), PhaseName(op))
	return Line{text, Neutral}, OverallProgress(op.Progress)
}

// OverallProgress is how far a transfer is, 0..1, or -1 if unknown.
func OverallProgress(p *osmo.Progress) float64 {
	switch {
	case p == nil:
		return -1
	case p.BytesTotal > 0:
		return frac(p.BytesDone, p.BytesTotal)
	case p.FilesTotal > 0:
		return float64(p.FilesDone) / float64(p.FilesTotal)
	}
	return -1
}

func frac(done, total int64) float64 {
	if total <= 0 {
		return 0
	}
	f := float64(done) / float64(total)
	return min(max(f, 0), 1)
}

// OpKindName names an operation for people.
func OpKindName(k osmo.OpKind) string {
	switch k {
	case osmo.OpSync:
		return L.OpKindSync()
	case osmo.OpList:
		return L.OpKindList()
	case osmo.OpPull:
		return L.OpKindPull()
	case osmo.OpConnect:
		return L.OpKindConnect()
	case osmo.OpControl:
		return L.OpKindControl()
	case osmo.OpScan:
		return L.OpKindScan()
	case osmo.OpPair:
		return L.OpKindPair()
	case osmo.OpStatus:
		return L.OpKindStatus()
	case osmo.OpBattery:
		return L.OpKindBattery()
	case osmo.OpProbe:
		return L.OpKindProbe()
	case osmo.OpDisconnect:
		return L.OpKindDisconnect()
	case osmo.OpLiveView:
		return L.OpKindLive()
	}
	return L.OpKindOther(string(k))
}

// PhaseName says what an operation is doing.
func PhaseName(op *osmo.Operation) string {
	if op.Approval != nil {
		return L.PhaseApproval()
	}
	switch op.Phase {
	case osmo.PhaseStarting:
		return L.PhaseStarting()
	case osmo.PhaseFinding:
		return L.PhaseFinding()
	case osmo.PhasePairing:
		return L.PhasePairing()
	case osmo.PhaseJoiningWiFi:
		return L.PhaseJoiningWifi()
	case osmo.PhaseOpeningDatalink:
		return L.PhaseOpeningDatalink()
	case osmo.PhaseConnected:
		return L.PhaseConnected()
	case osmo.PhaseListing:
		if op.Progress != nil && op.Progress.ListPage > 0 {
			return L.PhaseListingPage(op.Progress.ListPage)
		}
		return L.PhaseListing()
	case osmo.PhaseDownloading:
		return L.PhaseDownloading()
	case osmo.PhaseRestoringWiFi:
		return L.PhaseRestoringWifi()
	case osmo.PhaseSuspendingControl:
		return L.PhaseSuspendingControl()
	case osmo.PhaseResumingControl:
		return L.PhaseResumingControl()
	case osmo.PhaseConnectingRemote:
		return L.PhaseConnectingRemote()
	case osmo.PhaseLive:
		return L.PhaseLive()
	case osmo.PhaseCommand:
		return L.PhaseCommand()
	}
	return L.PhaseOther(string(op.Phase))
}

// IsMedia reports whether an operation uses the camera's Wi-Fi.
func IsMedia(k osmo.OpKind) bool {
	return k == osmo.OpSync || k == osmo.OpList || k == osmo.OpPull || k == osmo.OpConnect
}

// Transfer is the progress of a list, pull or sync.
type Transfer struct {
	Active bool
	Phase  string
	// Overall is 0..1, or -1 while the total is not known yet.
	Overall     float64
	OverallText string // "120 MiB of 214 MiB"
	FilesText   string // "File 3 of 5"
	File        string
	FileFrac    float64
	FileText    string // "30 MiB of 60 MiB"
	Speed       string // "55.0 MiB/s", "" when not downloading
}

// MakeTransfer maps the state's operation to a transfer, if it is one of kinds.
func MakeTransfer(st osmo.State, kinds ...osmo.OpKind) Transfer {
	op := st.Op
	if op == nil || !has(kinds, op.Kind) {
		return Transfer{Overall: -1}
	}
	t := Transfer{Active: true, Phase: PhaseName(op), Overall: OverallProgress(op.Progress)}
	p := op.Progress
	if p == nil || op.Phase != osmo.PhaseDownloading {
		return t
	}
	if p.BytesTotal > 0 {
		t.OverallText = L.BytesOf(osmo.HumanBytes(p.BytesDone), osmo.HumanBytes(p.BytesTotal))
	}
	if p.FilesTotal > 0 {
		t.FilesText = L.FileOf(min(p.FilesDone+1, p.FilesTotal), p.FilesTotal)
	}
	if p.File != "" {
		t.File = p.File
		t.FileFrac = frac(p.FileDone, p.FileSize)
		if p.FileSize > 0 {
			t.FileText = L.BytesOf(osmo.HumanBytes(p.FileDone), osmo.HumanBytes(p.FileSize))
		} else {
			t.FileText = osmo.HumanBytes(p.FileDone)
		}
	}
	if p.BytesPerSec > 0 {
		t.Speed = L.Speed(osmo.HumanBytes(int64(p.BytesPerSec)))
	}
	return t
}

func has(kinds []osmo.OpKind, k osmo.OpKind) bool {
	for _, x := range kinds {
		if x == k {
			return true
		}
	}
	return false
}

// goos is the system the app runs on; tests change it.
var goos = runtime.GOOS

// Problem is an error as the user sees it.
type Problem struct {
	Title  string
	Detail string // the core's message
	Hint   string // what to do, "" if nothing
	Kind   string // osmo.ErrorKind
}

// Describe turns an error of the core into a Problem.
func Describe(err error) Problem {
	if err == nil {
		return Problem{}
	}
	p := Problem{Detail: err.Error(), Hint: osmo.Hint(err), Kind: osmo.ErrorKind(err)}
	switch p.Kind {
	case "in_use":
		p.Title = L.ErrInUse()
		p.Detail = InUseDetail(err)
	case "busy":
		p.Title = L.ErrBusy()
	case "camera_not_found":
		p.Title = L.ErrCameraNotFound()
	case "several_cameras":
		p.Title = L.ErrSeveralCameras()
	case "bluetooth_unavailable":
		p.Title = L.ErrBluetoothOff()
	case "bluetooth_unauthorized":
		p.Title = L.ErrBluetoothDenied()
	case "pairing_timeout":
		p.Title = L.ErrPairingTimeout()
	case "pairing_rejected":
		p.Title = L.ErrPairingRejected()
	case "remote_rejected":
		p.Title = L.ErrRemoteRejected()
	case "no_remote_reply", "no_pair_reply":
		p.Title = L.ErrNoReply()
	case "camera_busy":
		p.Title = L.ErrCameraBusy()
	case "camera_asleep":
		p.Title = L.ErrCameraAsleep()
	case "wifi_join_failed":
		p.Title = L.ErrWifiJoin()
	case "datalink_unavailable":
		p.Title = L.ErrDatalink()
		if goos == "darwin" {
			// A refused Local Network permission fails the same way, at
			// once; macOS says so nowhere else.
			p.Hint = L.HintLocalNetworkMac()
		}
	case "wifi_restore_failed":
		p.Title = L.ErrWifiRestore()
	case "no_sync_history":
		p.Title = L.ErrNoHistory()
	case "not_enough_space":
		p.Title = L.ErrNotEnoughSpace()
	case "incomplete":
		p.Title = L.ErrIncomplete()
	case "canceled":
		p.Title = L.ErrCanceled()
	case "control_suspended":
		p.Title = L.ErrControlSuspended()
	case "camera_disconnected", "session_expired":
		p.Title = L.ErrDisconnected()
	default:
		p.Title = L.ErrGeneric()
	}
	return p
}

// InUseDetail is what an ErrInUse says about the other process, without the
// "camera is busy: " the core puts first ("Another osmo-sync (PID 812) is using
// the camera").
func InUseDetail(err error) string {
	msg := err.Error()
	if _, rest, ok := strings.Cut(msg, "camera is busy: "); ok && rest != "" {
		msg = rest
	}
	if r, n := utf8.DecodeRuneInString(msg); n > 0 {
		msg = string(unicode.ToUpper(r)) + msg[n:]
	}
	return msg
}

// IsInUse reports whether err says another osmo-sync holds the camera.
func IsInUse(err error) bool { return errors.Is(err, osmo.ErrInUse) }

// Outcome is how an operation the app ran ended.
type Outcome struct {
	Kind    osmo.OpKind
	Err     error
	Summary osmo.PullSummary
	Files   int // for a list: how many files
	// WiFiTouched: the operation left this computer's Wi-Fi (it joined the
	// camera's); WiFiErr is why restoring it failed, "" if it worked.
	WiFiTouched bool
	WiFiErr     string
}

// End is the end of a sync or download as the sync view shows it.
type End struct {
	Shown   bool
	Title   Line
	Lines   []string // details: skipped files, failed files
	Problem Problem  // set when it failed
	WiFi    Line     // Wi-Fi restored, or not; empty if Wi-Fi was not touched
	// OfferAll: the sync had no history; offer to download everything.
	OfferAll bool
}

// MakeEnd maps the outcome of the last sync or download, with the current state
// (whose Wi-Fi state says whether restoring failed, also after the fact).
func MakeEnd(o *Outcome, st osmo.State) End {
	if o == nil || IsInUse(o.Err) {
		return End{} // the in-use notice says it, and nothing happened
	}
	e := End{Shown: true}
	switch {
	case o.Err == nil:
		e.Title = Line{SavedText(o.Summary), Good}
	case errors.Is(o.Err, osmo.ErrNoSyncHistory):
		e.Problem = Describe(o.Err)
		e.Title = Line{e.Problem.Title, Warn}
		e.OfferAll = true
	case osmo.ErrorKind(o.Err) == "canceled":
		e.Title = Line{L.Canceled(), Warn}
	default:
		e.Problem = Describe(o.Err)
		e.Title = Line{e.Problem.Title, Bad}
	}
	if n := o.Summary.Skipped; n > 0 {
		e.Lines = append(e.Lines, L.AlreadyThere(n))
	}
	if n := len(o.Summary.Failed); n > 0 {
		e.Lines = append(e.Lines, L.FilesFailed(n, strings.Join(o.Summary.Failed, ", ")))
	}
	switch {
	case st.WiFi == osmo.WiFiStateUnknown || o.WiFiErr != "":
		msg := o.WiFiErr
		if msg == "" {
			msg = L.WifiUnknown()
		}
		e.WiFi = Line{L.WifiNotRestored(msg), Bad}
	case o.WiFiTouched:
		e.WiFi = Line{L.WifiRestored(), Good}
	}
	return e
}

// SavedText sums up a pull.
func SavedText(s osmo.PullSummary) string {
	if s.Saved == 0 {
		return L.NothingNew()
	}
	return L.Saved(s.Saved, osmo.HumanBytes(s.SavedBytes))
}

// Button is a control's label, whether it can be used and, if not, why.
type Button struct {
	Label   string
	Enabled bool
	Reason  string
}

// CanSync says whether a sync can start now, and why not. busy: the app runs
// an operation of its own. Another osmo-sync holding the camera does not
// disable it: syncing is the way to try again. A running live view does not
// either: Sync now asks to end it (EndsLive).
func CanSync(st osmo.State, busy bool, now time.Time) Button {
	b := Button{Label: L.SyncNow(), Enabled: true}
	switch {
	case busy || st.Op != nil && st.Op.Kind != osmo.OpControl && !LiveControl(st):
		b.Enabled, b.Reason = false, L.ReasonOpRunning()
	case st.Link == osmo.LinkMedia:
		b.Enabled, b.Reason = false, L.ReasonSessionOpen()
	case recordingNow(st, now):
		b.Enabled, b.Reason = false, L.ReasonRecording()
	}
	return b
}

// recordingNow: the camera's status, live or seen in the last minute, says it
// records (the core refuses media operations then).
func recordingNow(st osmo.State, now time.Time) bool {
	s := st.Status
	return s != nil && s.Recording && (StatusLive(st) || now.Sub(s.Seen) <= time.Minute)
}

// ModeName names a camera mode for people.
func ModeName(m osmo.CameraMode) string {
	switch m {
	case osmo.ModeVideo:
		return L.ModeVideo()
	case osmo.ModePhoto:
		return L.ModePhoto()
	case osmo.ModeSlowMotion:
		return L.ModeSlowMotion()
	case osmo.ModeTimelapse:
		return L.ModeTimelapse()
	case osmo.ModeHyperlapse:
		return L.ModeHyperlapse()
	case osmo.ModeSuperNight:
		return L.ModeSuperNight()
	case osmo.ModeLive:
		return L.ModeLive()
	case osmo.ModeUVC:
		return L.ModeUvc()
	case osmo.ModeTracking:
		return L.ModeTracking()
	}
	return L.ModeOther(m.String())
}

// StateName names what the camera does.
func StateName(s osmo.CameraState) string {
	switch s {
	case osmo.StateScreenOff:
		return L.CamStateScreenOff()
	case osmo.StateIdle:
		return L.CamStateIdle()
	case osmo.StatePlayback:
		return L.CamStatePlayback()
	case osmo.StateCapturing:
		return L.CamStateCapturing()
	case osmo.StatePreRecording:
		return L.CamStatePreRecording()
	}
	return L.CamStateOther(s.String())
}
