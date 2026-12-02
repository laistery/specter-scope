//go:build windows

package main

// Wails v3.1.0 starts a drag or an edge-resize by posting WM_NCLBUTTONDOWN to the window with
// lParam = 0. Windows reads lParam as the screen point where the press happened, so the move loop
// anchors at (0,0) and the window jumps toward the mouse ("sticks" to it, then leaps).
//
// This puts the real cursor position into lParam before the message is handled. Nothing else in the
// message is touched, and every other message goes straight to Wails' own window procedure.

import (
	"syscall"
	"time"
	"unsafe"
)

const (
	gwlpWndProc     = ^uintptr(3) // GWLP_WNDPROC = -4
	wmNCLButtonDown = 0x00A1
	htCaption       = 2
	htLeft          = 10 // HTLEFT .. HTBOTTOMRIGHT are the eight resize edges
	htBottomRight   = 17
)

var (
	user32               = syscall.NewLazyDLL("user32.dll")
	procSetWindowLongPtr = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProc   = user32.NewProc("CallWindowProcW")
	procGetCursorPos     = user32.NewProc("GetCursorPos")
	originalProc         uintptr
)

type screenPoint struct{ X, Y int32 }

// anchoredLParam packs a screen point the way MAKELPARAM does (two signed 16-bit halves).
func anchoredLParam(x, y int32) uintptr {
	return uintptr(uint32(uint16(int16(x))) | uint32(uint16(int16(y)))<<16)
}

// needsAnchor reports whether a message is one of the zero-lParam presses Wails posts.
func needsAnchor(msg, wparam, lparam uintptr) bool {
	return msg == wmNCLButtonDown && lparam == 0 &&
		(wparam == htCaption || (wparam >= htLeft && wparam <= htBottomRight))
}

func anchoredProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	if needsAnchor(msg, wparam, lparam) {
		var p screenPoint
		if r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); r != 0 {
			lparam = anchoredLParam(p.X, p.Y)
		}
	}
	r, _, _ := procCallWindowProc.Call(originalProc, hwnd, msg, wparam, lparam)
	return r
}

// installDragFix subclasses the window once. hwnd comes from the Wails window.
func installDragFix(hwnd uintptr) bool {
	if originalProc != 0 || hwnd == 0 {
		return false
	}
	cb := syscall.NewCallback(anchoredProc)
	old, _, _ := procSetWindowLongPtr.Call(hwnd, gwlpWndProc, cb)
	originalProc = old
	return old != 0
}

// installDragFixWhenReady waits for the native window to exist, then installs the fix.
func installDragFixWhenReady(native func() uintptr) {
	go func() {
		for i := 0; i < 100; i++ {
			if h := native(); h != 0 {
				installDragFix(h)
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
}
