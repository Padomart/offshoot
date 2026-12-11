package model

import (
	"hash/fnv"
	"strings"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"

	L "github.com/Padomart/offshoot/locales"
)

// Kind filters of the Files view.
const (
	ShowAll = iota
	ShowVideos
	ShowPhotos
)

// Storage filters of the Files view.
const (
	StorageAll = iota
	StorageSD
	StorageInternal
)

// FileMatches reports whether f passes the Files view's filters: its kind,
// where it is stored, and a text found in its name or its date.
func FileMatches(f osmo.File, kind, storage int, query string) bool {
	switch kind {
	case ShowVideos:
		if f.Kind != osmo.KindVideo {
			return false
		}
	case ShowPhotos:
		if f.Kind != osmo.KindPhoto && f.Kind != osmo.KindPanorama {
			return false
		}
	}
	switch storage {
	case StorageSD:
		if f.Storage != osmo.StorageSD {
			return false
		}
	case StorageInternal:
		if f.Storage != osmo.StorageInternal {
			return false
		}
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(f.Name), q) || strings.Contains(strings.ToLower(FileDate(f)), q)
}

// BothStorages reports whether the files are on the SD card and in the
// internal storage, which is when the storage switch is worth showing.
func BothStorages(files []osmo.File) bool {
	var sd, in bool
	for _, f := range files {
		sd = sd || f.Storage == osmo.StorageSD
		in = in || f.Storage == osmo.StorageInternal
	}
	return sd && in
}

// FileDate is when a file was taken, short: "Dec 8, 16:44".
func FileDate(f osmo.File) string {
	if f.Taken.IsZero() {
		return L.DateUnknown()
	}
	return L.TakenShort(f.Taken)
}

// FileSize is a file's size, "~1.2 GiB" when only a hint is known, Dash when
// none is.
func FileSize(f osmo.File) string {
	switch {
	case f.Size > 0:
		return osmo.HumanBytes(f.Size)
	case f.SizeHint > 0:
		return "~" + osmo.HumanBytes(f.SizeHint)
	}
	return Dash
}

// FileMeta is the line under a file's name: "153.9 MiB · Dec 8, 16:44".
func FileMeta(f osmo.File) string { return FileSize(f) + " · " + FileDate(f) }

// FileBadge is the label on a file's thumbnail: a video's length ("0:42"), or
// the file's type ("JPG").
func FileBadge(f osmo.File) string {
	if f.Kind == osmo.KindVideo && f.Duration > 0 {
		d := f.Duration.Round(time.Second)
		if d >= time.Hour {
			return osmo.Clock(d)
		}
		return MinSec(d)
	}
	if f.Ext != "" {
		return f.Ext
	}
	return KindName(f.Kind)
}

// KindName names a kind of file.
func KindName(k osmo.Kind) string {
	switch k {
	case osmo.KindPhoto:
		return L.KindPhoto()
	case osmo.KindVideo:
		return L.KindVideo()
	case osmo.KindPanorama:
		return L.KindPanorama()
	}
	return L.KindOther()
}

// Tint picks one of n placeholder tints for a file, the same each time.
func Tint(name string, n int) int {
	h := fnv.New32a()
	h.Write([]byte(name))
	return int(h.Sum32() % uint32(n))
}

// SelectionText sums up the chosen files: "3 selected · 178.5 MiB".
func SelectionText(files []osmo.File) (count, size string) {
	var b int64
	approx := false
	for _, f := range files {
		switch {
		case f.Size > 0:
			b += f.Size
		case f.SizeHint > 0:
			b += f.SizeHint
			approx = true
		}
	}
	size = osmo.HumanBytes(b)
	if approx {
		size = "~" + size
	}
	return L.Selected(len(files)), size
}

// FilesSummary is the line beside the Files title: "49 on the camera · 12 on
// this computer".
func FilesSummary(total, saved int) string {
	if saved == 0 {
		return L.OnCamera(total)
	}
	return L.OnCamera(total) + " · " + L.OnThisComputer(saved)
}

// CanList says whether the camera's files can be listed now, and why not.
func CanList(st osmo.State, busy bool, now time.Time) Button {
	b := Button{Label: L.FilesConnect(), Enabled: true}
	switch {
	case busy || st.Op != nil && st.Op.Kind != osmo.OpControl:
		b.Enabled, b.Reason = false, L.ReasonOpRunning()
	case recordingNow(st, now):
		b.Enabled, b.Reason = false, L.ReasonRecording()
	}
	return b
}

// CanDownload says whether the chosen files can be downloaded now, and why
// not.
func CanDownload(st osmo.State, busy bool, chosen int, now time.Time) Button {
	b := Button{Label: L.DownloadSelected(), Enabled: true}
	switch {
	case busy || st.Op != nil && st.Op.Kind != osmo.OpControl:
		b.Enabled, b.Reason = false, L.ReasonOpRunning()
	case recordingNow(st, now):
		b.Enabled, b.Reason = false, L.ReasonRecording()
	case chosen == 0:
		b.Enabled, b.Reason = false, L.ReasonNothingChosen()
	}
	return b
}
