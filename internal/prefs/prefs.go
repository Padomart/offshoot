// Package prefs keeps Offshoot's own settings: what the osmo-sync command has no
// use for. The camera pairing, sync history and destination folder stay in
// osmo-sync's config.json (osmo.Client.Settings), shared with the command.
package prefs

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// FileName is the settings file in the app's data directory.
const FileName = "settings.json"

// Prefs are the app's settings. Starting at login is not here: the system keeps
// it (mygo.App.OpenAtLogin).
type Prefs struct {
	// Camera is the ID of the camera to use (osmo.Options.Camera), "" for the
	// first Osmo Action 5 Pro, as the osmo-sync command picks it.
	Camera string `json:"camera,omitempty"`
	// MenuBarOnly hides the Dock icon on macOS.
	MenuBarOnly bool `json:"menu_bar_only,omitempty"`
	// LiveIdleMinutes ends a live view nobody used for this long: one of
	// LiveIdleChoices, 0 for the default (2).
	LiveIdleMinutes int `json:"live_idle_minutes,omitempty"`
}

// LiveIdleChoices are the idle timeouts Settings offers, in minutes; the first
// is the default.
var LiveIdleChoices = []int{2, 5, 10}

// LiveIdle is the live view's idle timeout.
func (p Prefs) LiveIdle() time.Duration {
	return time.Duration(p.LiveIdleMins()) * time.Minute
}

// LiveIdleMins is the live view's idle timeout in minutes, the default for a
// value Settings does not offer.
func (p Prefs) LiveIdleMins() int {
	if slices.Contains(LiveIdleChoices, p.LiveIdleMinutes) {
		return p.LiveIdleMinutes
	}
	return LiveIdleChoices[0]
}

// Load reads the settings in dir; a missing file gives the defaults.
func Load(dir string) (Prefs, error) {
	var p Prefs
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, fs.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(b, &p)
}

// Save writes the settings to dir, replacing the file atomically.
func (p Prefs) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, FileName+".*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}
