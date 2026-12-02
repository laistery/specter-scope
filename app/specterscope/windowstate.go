package main

// Remembering where the window was, with several monitors in mind.
//
// Everything is in physical pixels of the virtual desktop (so a monitor to the left of the main one has negative
// coordinates). The size is also remembered as a DPI, so that a window that was 960 pixels wide on a 150 % monitor
// becomes the same size in device-independent terms on a 100 % one. ChoosePlacement is a pure function: it gets what
// was saved and the monitors that exist now, and says where the window goes. It never puts the window out of sight.

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

type Rect struct{ L, T, R, B int32 }

func (r Rect) Width() int32  { return r.R - r.L }
func (r Rect) Height() int32 { return r.B - r.T }

func overlapArea(a, b Rect) int64 {
	l, t := max32(a.L, b.L), max32(a.T, b.T)
	r, bt := min32(a.R, b.R), min32(a.B, b.B)
	if r <= l || bt <= t {
		return 0
	}
	return int64(r-l) * int64(bt-t)
}

func max32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
}
func min32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

// Monitor is one display: its work area (without the taskbar) and its scale.
type Monitor struct {
	Work    Rect
	DPI     uint32
	Primary bool
}

// DipSize is a window size in device-independent pixels (what it would be at 100 % scale).
type DipSize struct {
	W int32 `json:"w"`
	H int32 `json:"h"`
}

// WinState is what is saved between runs.
type WinState struct {
	X     int32  `json:"x"`
	Y     int32  `json:"y"`
	W     int32  `json:"w"`
	H     int32  `json:"h"`
	DPI   uint32 `json:"dpi"`
	Mon   Rect   `json:"mon"`             // work area of the monitor it was on
	OnTop *bool  `json:"onTop,omitempty"` // nil means the default (on top)
	// The size you gave each view (large, small), so switching back to one finds it as you left it.
	Sizes map[string]DipSize `json:"sizes,omitempty"`
}

// The two views and their starting sizes.
var ViewPresets = map[string]DipSize{"large": {640, 424}, "small": {160, 180}}

const DefaultView = "large"

func ValidView(v string) bool { _, ok := ViewPresets[v]; return ok }

// ViewDip is the size a view should have: what you last gave it, or its preset.
func ViewDip(view string, sizes map[string]DipSize) DipSize {
	if !ValidView(view) {
		view = DefaultView
	}
	if s, ok := sizes[view]; ok && s.W >= minDipW && s.H >= minDipH && s.W <= 4000 && s.H <= 3000 {
		return s
	}
	return ViewPresets[view]
}

// DipOf converts a window rectangle to device-independent pixels.
func DipOf(r Rect, dpi uint32) DipSize {
	d := cleanDPI(dpi)
	return DipSize{scaleDim(r.Width(), d, 96), scaleDim(r.Height(), d, 96)}
}

// cleanSizes keeps only known views with sensible sizes.
func cleanSizes(in map[string]DipSize) map[string]DipSize {
	out := map[string]DipSize{}
	for k, s := range in {
		if ValidView(k) && s.W >= minDipW && s.H >= minDipH && s.W <= 4000 && s.H <= 3000 {
			out[k] = s
		}
	}
	return out
}

// ResizeForView gives the window the size of another view, keeping its centre where it is (the window grows and shrinks
// around its middle, it does not run away to one side), converting to the scale of the monitor the centre is on, and
// keeping it fully inside that monitor.
func ResizeForView(cur Rect, mons []Monitor, d DipSize) (Rect, bool) {
	if len(mons) == 0 || cur.Width() <= 0 || cur.Height() <= 0 {
		return Rect{}, false
	}
	cx, cy := (cur.L+cur.R)/2, (cur.T+cur.B)/2
	best, bestA := -1, int64(-1)
	for i, m := range mons {
		a := overlapArea(cur, m.Work)
		if cx >= m.Work.L && cx < m.Work.R && cy >= m.Work.T && cy < m.Work.B { // the monitor under the centre wins
			a += 1 << 40
		}
		if a > bestA {
			best, bestA = i, a
		}
	}
	m := mons[best]
	dpi := cleanDPI(m.DPI)
	w, h := min32(scaleDim(d.W, 96, dpi), m.Work.Width()), min32(scaleDim(d.H, 96, dpi), m.Work.Height())
	x, y := cx-w/2, cy-h/2
	x = max32(m.Work.L, min32(x, m.Work.R-w))
	y = max32(m.Work.T, min32(y, m.Work.B-h))
	return Rect{x, y, x + w, y + h}, true
}

// WindowMemory is what the window code hands back: save now, and switch to another view's size.
type WindowMemory struct {
	Save    func()
	SetView func(view string)
}

const (
	minDipW  = 130 // the smallest the window may be, in device-independent pixels
	minDipH  = 100
	maxDim   = 20000
	maxCoord = 200000
)

func cleanDPI(d uint32) uint32 {
	if d < 48 || d > 480 {
		return 96
	}
	return d
}

func scaleDim(v int32, from, to uint32) int32 {
	return int32(math.Round(float64(v) * float64(to) / float64(from)))
}

// valid rejects anything that cannot be a real window: absurd sizes or positions.
func (s WinState) valid() bool {
	dpi := cleanDPI(s.DPI)
	if s.W <= 0 || s.H <= 0 || s.W > maxDim || s.H > maxDim {
		return false
	}
	if scaleDim(s.W, dpi, 96) < minDipW-2 || scaleDim(s.H, dpi, 96) < minDipH-2 {
		return false
	}
	return s.X > -maxCoord && s.X < maxCoord && s.Y > -maxCoord && s.Y < maxCoord
}

// ChoosePlacement says where the window goes now. false means "no saved state worth using, let the app decide".
func ChoosePlacement(s WinState, mons []Monitor) (Rect, bool) {
	if len(mons) == 0 || !s.valid() {
		return Rect{}, false
	}
	savedDPI := cleanDPI(s.DPI)
	dipW, dipH := scaleDim(s.W, savedDPI, 96), scaleDim(s.H, savedDPI, 96)
	saved := Rect{s.X, s.Y, s.X + s.W, s.Y + s.H}

	best, bestA := -1, int64(0)
	for i, m := range mons {
		if a := overlapArea(saved, m.Work); a > bestA {
			best, bestA = i, a
		}
	}
	// "still there" means at least a fifth of the window is on a monitor that exists now
	stay := best >= 0 && bestA*5 >= int64(s.W)*int64(s.H)
	if !stay {
		best = -1
		for i, m := range mons { // the same display, perhaps moved around in the layout
			if m.Work == s.Mon {
				best = i
			}
		}
		if best < 0 {
			for i, m := range mons {
				if m.Primary {
					best = i
				}
			}
		}
		if best < 0 {
			best = 0
		}
	}
	m := mons[best]
	mdpi := cleanDPI(m.DPI)
	w, h := scaleDim(dipW, 96, mdpi), scaleDim(dipH, 96, mdpi)
	w, h = min32(w, m.Work.Width()), min32(h, m.Work.Height())

	var x, y int32
	switch {
	case stay && mdpi == savedDPI:
		x, y = s.X, s.Y
	case stay: // same place, different scale: keep the centre where it was
		x, y = s.X+s.W/2-w/2, s.Y+s.H/2-h/2
	default:
		x, y = m.Work.L+(m.Work.Width()-w)/2, m.Work.T+(m.Work.Height()-h)/2
	}
	x = max32(m.Work.L, min32(x, m.Work.R-w))
	y = max32(m.Work.T, min32(y, m.Work.B-h))
	return Rect{x, y, x + w, y + h}, true
}

// DefaultPlacement centres a window of the given device-independent size on the main monitor.
func DefaultPlacement(mons []Monitor, dipW, dipH int32) (Rect, bool) {
	if len(mons) == 0 {
		return Rect{}, false
	}
	m := mons[0]
	for _, c := range mons {
		if c.Primary {
			m = c
		}
	}
	dpi := cleanDPI(m.DPI)
	w, h := min32(scaleDim(dipW, 96, dpi), m.Work.Width()), min32(scaleDim(dipH, 96, dpi), m.Work.Height())
	x, y := m.Work.L+(m.Work.Width()-w)/2, m.Work.T+(m.Work.Height()-h)/2
	return Rect{x, y, x + w, y + h}, true
}

// StateFor describes a window rectangle for saving: which monitor it mostly sits on and at what scale.
func StateFor(r Rect, dpi uint32, mons []Monitor, onTop bool) WinState {
	var best Rect
	var bestA int64
	for _, m := range mons {
		if a := overlapArea(r, m.Work); a > bestA {
			best, bestA = m.Work, a
		}
	}
	t := onTop
	return WinState{X: r.L, Y: r.T, W: r.Width(), H: r.Height(), DPI: cleanDPI(dpi), Mon: best, OnTop: &t}
}

func DefaultWinStatePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "specterscope", "window.json")
}

// LoadWinState reads the saved state; a missing, oversized or broken file is simply "nothing saved".
func LoadWinState(path string) (WinState, bool) {
	if path == "" {
		return WinState{}, false
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) > 1024 {
		return WinState{}, false
	}
	var s WinState
	if json.Unmarshal(b, &s) != nil || !s.valid() {
		return WinState{}, false
	}
	s.Sizes = cleanSizes(s.Sizes)
	return s, true
}

// SaveWinState writes atomically (temp file, then rename).
func SaveWinState(path string, s WinState) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
