package app

import (
	_ "embed"
	"runtime"

	"github.com/egoist/mygo"
)

// The icons tools/icongen draws (go run ./tools/icongen). The app bundle, the
// Windows executable and the Linux desktop entry get the app icon from
// assets/icon.png through mygo build.
var (
	//go:embed icons/tray.png
	trayPNG []byte // a template: black on transparent, which each system tints
	//go:embed icons/tray-rec.png
	trayRecPNG []byte // while the camera records: red, not a template
	//go:embed icons/window.png
	windowPNG []byte
)

// setWindowIcon gives the window the app's icon where the window shows one
// of its own (Linux; Windows takes the executable's), and the Dock the icon
// when the app runs outside its bundle, as with go run.
func setWindowIcon(w *mygo.Window) {
	switch runtime.GOOS {
	case "linux":
		_ = w.SetIcon(windowPNG)
	case "darwin":
		if !mygo.App.IsPackaged() {
			_ = mygo.App.Dock.SetIcon(windowPNG)
		}
	}
}
