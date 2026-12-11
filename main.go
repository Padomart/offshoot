// Command offshoot is a desktop app for wireless footage transfer and remote
// control of the DJI Osmo Action 5 Pro, built on the osmo-sync core.
//
// Unofficial, not affiliated with DJI.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"runtime/debug"
	"time"

	"github.com/Padomart/osmo-sync/pkg/osmo"
	"github.com/egoist/mygo"

	"github.com/Padomart/offshoot/internal/app"
	"github.com/Padomart/offshoot/internal/applog"
	"github.com/Padomart/offshoot/internal/demo"
	L "github.com/Padomart/offshoot/locales"
)

// version is the app's outside a packaged build, which takes mygo.json's
// version (mygo build -version from the release tag).
var version = "0.1.0-dev"

// coreModule is the core, and coreVersion its version in go.mod (checked by a
// test), shown when the build info has none (a go.work build).
const (
	coreModule  = "github.com/Padomart/osmo-sync"
	coreVersion = "v0.4.0"
)

// idleDisconnect ends a media session the Files view left open.
const idleDisconnect = 2 * time.Minute

func main() {
	var (
		useDemo  = flag.Bool("demo", false, "run against a simulated camera: no Bluetooth, Wi-Fi untouched, temporary folders")
		scale    = flag.Float64("demo-scale", 1, "demo: multiply the camera's delays by this (1 is real time)")
		approval = flag.Duration("demo-approval", 0, "demo: the camera waits this long for you to accept this computer as a remote")
		deny     = flag.Bool("demo-deny", false, "demo: the camera declines the remote connection")
		busy     = flag.Duration("demo-busy", 0, "demo: another osmo-sync holds the camera for this long")
	)
	flag.Parse()
	log.SetFlags(0)
	log.SetPrefix("offshoot: ")

	mygo.App.SetName(L.AppName())
	if mygo.App.IsPackaged() {
		version = mygo.App.Version()
	}
	var logDir string
	cfg := app.Config{
		Version:        version,
		CoreVersion:    coreVersionOf(),
		IdleDisconnect: idleDisconnect,
	}
	if *useDemo {
		d, err := demo.New(demo.Options{Scale: *scale, Approval: *approval, Deny: *deny, BusyFor: *busy})
		if err != nil {
			log.Fatal(err)
		}
		defer d.Close()
		fmt.Fprintf(os.Stderr, "offshoot: demo camera; files go to %s (deleted at exit)\n", d.Dest)
		cfg.Demo = true
		cfg.Options = osmo.Options{Transport: d.Transport, ConfigDir: d.ConfigDir}
		cfg.FrameFilter = new(demo.Frames).Frame // pictures for the simulated camera's live view
		cfg.PrefsDir = d.PrefsDir
		logDir = d.PrefsDir // deleted at exit, unless OFFSHOOT_LOG_DIR says otherwise
	} else {
		// One Offshoot at a time: a second launch (the Start menu, a
		// desktop entry, a double click) opens the first one's window.
		// A demo runs beside it, on its own simulated camera.
		if !mygo.App.RequestSingleInstanceLock() {
			return
		}
		dir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			log.Fatal(err)
		}
		cfg.PrefsDir = dir // osmo.Options.ConfigDir stays empty: osmo-sync's own
		logDir = dir
	}
	if d := os.Getenv("OFFSHOOT_LOG_DIR"); d != "" {
		logDir = d
	}
	what := "Offshoot " + version + " (core " + cfg.CoreVersion + ")"
	if cfg.Demo {
		what += ", demo"
	}
	lg, err := applog.Open(logDir, what)
	if err != nil {
		log.Printf("no log file: %v", err)
	}
	err = app.Run(cfg)
	if lg != nil {
		if err != nil {
			lg.Close(err.Error())
		} else {
			lg.Close("quit")
		}
	}
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

// coreVersionOf is the core's version this binary was built with.
func coreVersionOf() string {
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, m := range bi.Deps {
			if m.Path == coreModule && m.Version != "" && m.Version != "(devel)" {
				return m.Version
			}
		}
	}
	return coreVersion
}
