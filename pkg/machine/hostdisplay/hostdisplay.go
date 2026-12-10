// Package hostdisplay provides a best-effort check of whether a graphical
// user interface can be presented on the current host. It is used to decide
// whether debug logging may pop up a GUI window or must fall back to a
// headless (display-less) configuration.
package hostdisplay

import (
	"os"
	"runtime"
)

// UIAvailable reports whether a graphical window can plausibly be opened on
// this host. It is a best-effort heuristic, not a guarantee.
//
// On Linux a GUI is considered available when DISPLAY (X11) or
// WAYLAND_DISPLAY (Wayland) is set. This also covers `ssh -X` sessions,
// where the window is rendered on the client's local X server.
//
// Other platforms currently report true so their behavior is unchanged.
func UIAvailable() bool {
	if runtime.GOOS == "linux" {
		return os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != ""
	}
	return true
}
