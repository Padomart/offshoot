//go:build !shots

package app

// startScript does nothing: the screenshot script is built with -tags shots.
func startScript(*App) {}
