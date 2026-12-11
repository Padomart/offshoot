package model

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"

	L "github.com/Padomart/offshoot/locales"
)

// Dash stands for a value that is not known.
const Dash = "—"

// FriendlyPath writes a folder for people: the folders under the home folder
// joined with " › " ("Movies › Osmo"), the last two of a folder elsewhere, and
// "Temporary demo folder" for one under tmp. path may start with "~".
func FriendlyPath(path, home, tmp string) string {
	if path == "" {
		return Dash
	}
	if rest, ok := strings.CutPrefix(path, "~"); ok && home != "" {
		path = home + rest
	}
	path = filepath.Clean(path)
	if tmp != "" && within(path, filepath.Clean(tmp)) {
		return L.DestTemp()
	}
	var parts []string
	if home != "" && within(path, filepath.Clean(home)) {
		rel, _ := filepath.Rel(filepath.Clean(home), path)
		if rel == "." {
			return filepath.Base(path)
		}
		parts = strings.Split(rel, string(filepath.Separator))
	} else {
		parts = strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
		if len(parts) > 2 {
			parts = parts[len(parts)-2:]
		}
	}
	if len(parts) > 3 { // deep folders: the first and the last two
		parts = []string{parts[0], "…", parts[len(parts)-2], parts[len(parts)-1]}
	}
	return strings.Join(parts, " › ")
}

func within(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+string(filepath.Separator))
}

// WiFiNotice is the amber notice shown whenever this computer is, or may be,
// on the camera's Wi-Fi; "" when it is on its own network. idle is how long a
// session the Files view holds stays open unused, liveIdle how long a live
// view does.
func WiFiNotice(st osmo.State, idle, liveIdle time.Duration) string {
	switch st.WiFi {
	case osmo.WiFiStateJoining:
		return L.NoticeJoining()
	case osmo.WiFiStateRestoring:
		return L.NoticeRestoring()
	case osmo.WiFiStateUnknown:
		return L.NoticeUnknown()
	case osmo.WiFiStateCamera:
	default:
		if st.Link != osmo.LinkMedia && st.Link != osmo.LinkLive {
			return ""
		}
	}
	switch {
	case st.Op != nil && st.Op.Kind == osmo.OpLiveView || st.Link == osmo.LinkLive:
		return L.NoticeLive(max(int(liveIdle/time.Minute), 1))
	case st.Op != nil && st.Op.Kind == osmo.OpSync:
		return L.NoticeSync()
	case st.Op == nil || st.Op.Kind == osmo.OpList || st.Op.Kind == osmo.OpPull || st.Op.Kind == osmo.OpControl:
		return L.NoticeFiles(max(int(idle/time.Minute), 1))
	}
	return L.NoticeOnCamera()
}

// CameraCard is the camera at the bottom of the sidebar.
type CameraCard struct {
	Name, Model string
	// Battery is the last known percentage, -1 before the first status.
	Battery     int
	BatteryText string // "78%", or Dash
	Stale       bool   // the battery and free space are from an older status
	Free        string // "41.2 GiB free", or "— free"
	Link        string // "Bluetooth", "Wi-Fi session", "Not connected"
	Recording   bool
}

// MakeCameraCard maps the state to the sidebar's camera card.
func MakeCameraCard(st osmo.State, now time.Time) CameraCard {
	h := MakeHeader(st, now)
	c := CameraCard{Name: h.Name, Model: h.Model, Battery: -1, BatteryText: Dash, Free: L.FreeUnknown()}
	if s := st.Status; s != nil {
		c.Battery = s.Battery
		c.BatteryText = L.BatteryPercent(s.Battery)
		c.Free = L.FreeSpace(osmo.HumanBytes(int64(s.StorageFreeMB) << 20))
		c.Stale = !StatusLive(st)
	}
	c.Link = CardLink(st)
	c.Recording = RecordingNow(st, now)
	return c
}

// CardLink names how this computer is connected to the camera, in a word or two.
func CardLink(st osmo.State) string {
	switch {
	case st.Link == osmo.LinkLive || st.Op != nil && st.Op.Kind == osmo.OpLiveView && st.WiFi == osmo.WiFiStateCamera:
		return L.CardLive()
	case st.Link == osmo.LinkMedia || st.WiFi == osmo.WiFiStateCamera:
		return L.CardWifi()
	case st.Control == osmo.ControlLive:
		return L.CardBluetooth()
	case st.Control == osmo.ControlSuspended:
		return L.CardPaused()
	case st.Control == osmo.ControlOpening, st.Op != nil:
		return L.CardConnecting()
	}
	return L.CardNone()
}

// RecordingNow reports whether the camera records, by a status that is live
// or at most a minute old.
func RecordingNow(st osmo.State, now time.Time) bool { return recordingNow(st, now) }

// SyncHero is the big card of the Sync view while no sync runs.
type SyncHero struct {
	Title, Sub string
}

// MakeSyncHero says what Sync now does and when the camera was last synced.
// How many files are new is not known before the camera's list is read, so it
// does not say.
func MakeSyncHero(st osmo.State, now time.Time) SyncHero {
	if st.Camera == nil {
		return SyncHero{Title: L.HeroNoCamera(), Sub: L.HeroNoCameraSub()}
	}
	h := SyncHero{Title: L.HeroReady()}
	if t := st.Camera.LastSync; !t.IsZero() {
		h.Sub = L.HeroLastSync(t, Age(t, now))
	} else {
		h.Sub = L.HeroNeverSynced()
	}
	return h
}

// SyncCard is the running sync as the Sync view's card shows it.
type SyncCard struct {
	Eyebrow string  // "SYNCING", or the phase before the download starts
	Hero    string  // "1 of 13 files", or what it does ("Joining the camera's Wi-Fi")
	Overall float64 // 0..1, -1 while unknown
	Done    string  // "33.1 MiB" (bytes so far), "" before the download
	Total   string  // "214.7 MiB"
	Speed   string  // "27.5 MiB/s"
	ETA     string  // "About 7 s left"
	// The file being downloaded.
	File        string
	FileSize    string
	FileFrac    float64
	FileState   string // "Downloading 22%"
	More        int    // files after this one
	Downloading bool
}

// MakeSyncCard maps the sync that runs (or any transfer of kinds).
func MakeSyncCard(st osmo.State, kinds ...osmo.OpKind) SyncCard {
	op := st.Op
	if op == nil || !has(kinds, op.Kind) {
		return SyncCard{Overall: -1}
	}
	c := SyncCard{Eyebrow: strings.ToUpper(L.Syncing()), Overall: OverallProgress(op.Progress)}
	p := op.Progress
	if op.Phase != osmo.PhaseDownloading || p == nil || p.FilesTotal == 0 {
		c.Hero = PhaseName(op)
		return c
	}
	c.Downloading = true
	c.Hero = L.HeroFiles(min(p.FilesDone+1, p.FilesTotal), p.FilesTotal)
	if p.BytesTotal > 0 {
		c.Done = osmo.HumanBytes(p.BytesDone)
		c.Total = osmo.HumanBytes(p.BytesTotal)
	}
	if p.BytesPerSec > 0 {
		c.Speed = L.Speed(osmo.HumanBytes(int64(p.BytesPerSec)))
		if p.BytesTotal > p.BytesDone {
			c.ETA = ETA(time.Duration(float64(p.BytesTotal-p.BytesDone) / p.BytesPerSec * float64(time.Second)))
		}
	}
	if p.File != "" {
		c.File = p.File
		c.FileFrac = frac(p.FileDone, p.FileSize)
		if p.FileSize > 0 {
			c.FileSize = osmo.HumanBytes(p.FileSize)
		}
		c.FileState = L.FileDownloading(int(c.FileFrac * 100))
	}
	c.More = max(p.FilesTotal-p.FilesDone-1, 0)
	return c
}

// ETA says how long is left, coarsely.
func ETA(d time.Duration) string {
	switch {
	case d < time.Minute:
		return L.EtaSeconds(max(int(d.Round(time.Second)/time.Second), 1))
	case d < time.Hour:
		return L.EtaMinutes(int(d.Round(time.Minute) / time.Minute))
	}
	m := int(d.Round(time.Minute) / time.Minute)
	return L.EtaHours(m/60, m%60)
}

// SplitNumber cuts "33.1 MiB" into "33.1" and " MiB", to set the number apart.
func SplitNumber(v string) (num, rest string) {
	if i := strings.IndexByte(v, ' '); i > 0 {
		return v[:i], v[i:]
	}
	return v, ""
}

// RecElapsed is how long the camera has been recording: its own count, moved
// on by the time since that status while the link is live. 0 when it is not
// recording.
func RecElapsed(st osmo.State, now time.Time) time.Duration {
	s := st.Status
	if s == nil || !s.Recording || !recordingNow(st, now) {
		return 0
	}
	d := s.RecordTime
	if s.Live && now.After(s.Seen) {
		d += now.Sub(s.Seen)
	}
	return d
}

// Tray is what the tray shows: its status line, the recording's time, the
// progress of a sync, and Sync now.
type Tray struct {
	Status    string
	Recording bool
	RecLine   string  // "Recording · 0:01:12"
	Progress  float64 // a sync's progress, -1 for none
	Sync      Button
}

// MakeTray maps the state for the tray.
func MakeTray(st osmo.State, inUse string, busy bool, now time.Time) Tray {
	t := Tray{Status: TrayStatus(st, inUse, now), Progress: -1, Sync: CanSync(st, busy, now)}
	if recordingNow(st, now) {
		t.Recording = true
		t.RecLine = L.TrayRecTime(osmo.Clock(RecElapsed(st, now)))
	}
	if op := st.Op; op != nil && op.Kind != osmo.OpControl && op.Phase == osmo.PhaseDownloading {
		t.Progress = OverallProgress(op.Progress)
	}
	return t
}
