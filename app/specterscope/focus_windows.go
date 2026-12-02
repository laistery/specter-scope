//go:build windows

package main

// Starting the monitor gives it the keyboard focus, and the web view takes it again once the page has loaded,
// so whatever you were typing next went to the monitor (single letters are shortcuts).
// Hand the focus back to the window you were in, a few times in the first seconds.

import "time"

var (
	procGetForegroundWindow = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
)

func foregroundWindow() uintptr {
	h, _, _ := procGetForegroundWindow.Call()
	return h
}

// giveFocusBack returns the focus to prev whenever our own window holds it during the first seconds after start.
// It stops as soon as the focus is somewhere else after having been handed back, so a later click on the
// monitor is never taken away.
func giveFocusBack(prev uintptr, mine func() uintptr, clicked func() bool) {
	if prev == 0 {
		return
	}
	go func() {
		handedBack := false
		for attempt := 0; attempt < 4; attempt++ {
			time.Sleep(1500 * time.Millisecond)
			h := mine()
			if h == 0 || clicked() {
				return
			}
			if foregroundWindow() != h {
				if handedBack {
					return
				}
				continue
			}
			procSetForegroundWindow.Call(prev)
			handedBack = true
		}
	}()
}
