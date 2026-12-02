//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	shcore                   = syscall.NewLazyDLL("shcore.dll")
	procEnumDisplayMonitors  = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW      = user32.NewProc("GetMonitorInfoW")
	procGetDpiForMonitor     = shcore.NewProc("GetDpiForMonitor")
	procGetDpiForWindow      = user32.NewProc("GetDpiForWindow")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procIsIconic             = user32.NewProc("IsIconic")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	enumMonitorsCallbackOnce sync.Once
	enumMonitorsCallback     uintptr
	enumMonitorsResult       []Monitor
	enumMonitorsMu           sync.Mutex
)

type winRect struct{ L, T, R, B int32 }
type monitorInfo struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
}

// enumMonitors lists the displays that exist right now, with their work areas and scale.
func enumMonitors() []Monitor {
	enumMonitorsMu.Lock()
	defer enumMonitorsMu.Unlock()
	enumMonitorsCallbackOnce.Do(func() {
		enumMonitorsCallback = syscall.NewCallback(func(hMon, hdc, rc, data uintptr) uintptr {
			mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
			if r, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi))); r == 0 {
				return 1
			}
			dpi := uint32(96)
			if procGetDpiForMonitor.Find() == nil {
				var dx, dy uint32
				if hr, _, _ := procGetDpiForMonitor.Call(hMon, 0, uintptr(unsafe.Pointer(&dx)), uintptr(unsafe.Pointer(&dy))); hr == 0 && dx != 0 {
					dpi = dx
				}
			}
			enumMonitorsResult = append(enumMonitorsResult, Monitor{
				Work: Rect{mi.Work.L, mi.Work.T, mi.Work.R, mi.Work.B}, DPI: dpi, Primary: mi.Flags&1 != 0,
			})
			return 1
		})
	})
	enumMonitorsResult = nil
	procEnumDisplayMonitors.Call(0, 0, enumMonitorsCallback, 0)
	out := enumMonitorsResult
	enumMonitorsResult = nil
	return out
}

func windowRect(h uintptr) (Rect, bool) {
	var r winRect
	if ok, _, _ := procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return Rect{}, false
	}
	return Rect{r.L, r.T, r.R, r.B}, true
}

func windowDPI(h uintptr) uint32 {
	if procGetDpiForWindow.Find() != nil {
		return 96
	}
	d, _, _ := procGetDpiForWindow.Call(h)
	return cleanDPI(uint32(d))
}

func moveWindow(h uintptr, r Rect) {
	const swpNoZOrder, swpNoActivate = 0x0004, 0x0010
	procSetWindowPos.Call(h, 0, uintptr(r.L), uintptr(r.T), uintptr(r.Width()), uintptr(r.Height()), swpNoZOrder|swpNoActivate)
}

// dbg writes one line to %TEMP%\specter-win.log, but only when SPECTER_DEBUG is set (for finding out why a window did not appear).
func dbg(msg string) {
	if os.Getenv("SPECTER_DEBUG") == "" {
		return
	}
	f, err := os.OpenFile(filepath.Join(os.TempDir(), "specter-win.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(time.Now().Format("15:04:05.000") + " " + msg + "\n")
}

func near(a, b Rect, tol int32) bool {
	d := func(x, y int32) bool {
		if x > y {
			return x-y <= tol
		}
		return y-x <= tol
	}
	return d(a.L, b.L) && d(a.T, b.T) && d(a.R, b.R) && d(a.B, b.B)
}

// parkedRect: a window that is minimised (-32000) or still waiting off screen (-20000) is not a place worth remembering.
func parkedRect(r Rect) bool { return r.L <= -15000 || r.T <= -15000 }

// resetWindowPlacement puts the window back, centred on the main monitor, at its default size.
func resetWindowPlacement(h uintptr, dipW, dipH int32) {
	if r, ok := DefaultPlacement(enumMonitors(), dipW, dipH); ok && h != 0 {
		moveWindow(h, r)
	}
}

func isShownNormally(h uintptr) bool {
	iconic, _, _ := procIsIconic.Call(h)
	vis, _, _ := procIsWindowVisible.Call(h)
	return iconic == 0 && vis != 0
}

// startWindowMemory moves the window to where it was (or centres it on the main monitor the first time; it is created off
// screen), and then saves its position a moment after every move or resize. The size is remembered per view (large, small),
// and SetView gives the window another view's size around its centre.
func startWindowMemory(path string, hwnd func() uintptr, getView func() string, onTop func() bool, setOnTop func(bool)) *WindowMemory {
	var mu sync.Mutex
	var lastSaved Rect
	var lastTop = true
	sizes := map[string]DipSize{}
	viewNow := DefaultView
	if v := getView(); ValidView(v) {
		viewNow = v
	}
	saveNow := func() {
		mu.Lock()
		defer mu.Unlock()
		h := hwnd()
		if h == 0 || !isShownNormally(h) {
			return
		}
		r, ok := windowRect(h)
		if !ok || parkedRect(r) || r.Width() <= 0 || r.Height() <= 0 { // a minimised window reports -32000; before placement it waits at -20000
			return
		}
		top := onTop()
		if r == lastSaved && top == lastTop {
			return
		}
		dpi := windowDPI(h)
		sizes[viewNow] = DipOf(r, dpi) // the window is in the current view, so this is that view's size
		st := StateFor(r, dpi, enumMonitors(), top)
		st.Sizes = map[string]DipSize{}
		for k, v := range sizes {
			st.Sizes[k] = v
		}
		if SaveWinState(path, st) == nil {
			lastSaved, lastTop = r, top
		}
	}
	setView := func(v string) {
		if !ValidView(v) {
			return
		}
		mu.Lock()
		same := v == viewNow
		mu.Unlock()
		if same {
			return
		}
		saveNow() // remember the size you gave the view we are leaving
		mu.Lock()
		viewNow = v
		d := ViewDip(v, sizes)
		lastSaved = Rect{} // make the next save write, whatever the size
		mu.Unlock()
		h := hwnd()
		if h == 0 {
			return
		}
		if r, ok := windowRect(h); ok && !parkedRect(r) {
			if nr, ok := ResizeForView(r, enumMonitors(), d); ok {
				moveWindow(h, nr)
			}
		}
	}

	go func() {
		var h uintptr
		for i := 0; i < 100 && h == 0; i++ {
			h = hwnd()
			if h == 0 {
				time.Sleep(50 * time.Millisecond)
			}
		}
		dbg(fmt.Sprintf("window handle %d", h))
		// Wails sometimes applies the window's off-screen starting position again after the move below.
		// For the first twenty seconds, if that happens, the window is put back.
		var guardTarget Rect
		var guardHave bool
		guardUntil := time.Now().Add(20 * time.Second)
		if h != 0 {
			// Wails applies the window's own starting position (the off-screen one) a little after the window exists.
			// Wait for that, or it would undo the move below.
			for i := 0; i < 80; i++ {
				if r, ok := windowRect(h); ok && parkedRect(r) {
					break
				}
				time.Sleep(50 * time.Millisecond)
			}
			mons := enumMonitors()
			rr, _ := windowRect(h)
			dbg(fmt.Sprintf("parked wait done, rect now %+v, monitors %+v", rr, mons))
			var target Rect
			var have bool
			if saved, ok := LoadWinState(path); ok {
				mu.Lock()
				for k, v := range saved.Sizes {
					sizes[k] = v
				}
				mu.Unlock()
				target, have = ChoosePlacement(saved, mons)
				if have {
					// The saved width and height belong to whichever view was showing when it was saved (or, in an older
					// file, to the large one). Give the window the size of the view that starts now, around the same centre.
					mu.Lock()
					_, known := sizes[viewNow]
					d := ViewDip(viewNow, sizes)
					mu.Unlock()
					if known || viewNow != DefaultView {
						if nr, ok := ResizeForView(target, mons, d); ok {
							target = nr
						}
					}
				}
				if saved.OnTop != nil {
					setOnTop(*saved.OnTop)
					lastTop = *saved.OnTop
				}
			}
			if !have {
				mu.Lock()
				d := ViewDip(viewNow, sizes)
				mu.Unlock()
				target, have = DefaultPlacement(mons, d.W, d.H)
			}
			if have {
				// Moving onto a monitor with another scale makes Windows (and Wails) resize the window once;
				// say it again until it has settled where it should be.
				for attempt := 0; attempt < 6; attempt++ {
					moveWindow(h, target)
					time.Sleep(250 * time.Millisecond)
					r, ok := windowRect(h)
					dbg(fmt.Sprintf("attempt %d: wanted %+v, got %+v", attempt, target, r))
					if ok && near(r, target, 3) {
						break
					}
				}
				lastSaved = target
				guardTarget, guardHave = target, true
			}
		}
		var seen Rect
		var changedAt time.Time
		for range time.Tick(200 * time.Millisecond) {
			h := hwnd()
			if h == 0 || !isShownNormally(h) {
				continue
			}
			r, ok := windowRect(h)
			if ok && parkedRect(r) && guardHave && time.Now().Before(guardUntil) {
				dbg(fmt.Sprintf("window was parked again at %+v, putting it back at %+v", r, guardTarget))
				moveWindow(h, guardTarget)
				continue
			}
			if !ok || parkedRect(r) {
				continue
			}
			if r != seen {
				seen, changedAt = r, time.Now()
				continue
			}
			if !changedAt.IsZero() && time.Since(changedAt) >= 1000*time.Millisecond {
				changedAt = time.Time{}
				saveNow()
			}
		}
	}()
	return &WindowMemory{Save: saveNow, SetView: setView}
}
