package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A main monitor at 150 % and a second one to its left (negative coordinates) at 100 %.
var dual = []Monitor{
	{Work: Rect{-1920, 0, 0, 1040}, DPI: 96},
	{Work: Rect{0, 0, 2560, 1400}, DPI: 144, Primary: true},
}

func inside(r Rect, m Monitor) bool {
	return r.L >= m.Work.L && r.T >= m.Work.T && r.R <= m.Work.R && r.B <= m.Work.B
}

func TestChoosePlacement_SameLayoutKeepsPosition(t *testing.T) {
	s := WinState{X: 1500, Y: 300, W: 960, H: 636, DPI: 144, Mon: dual[1].Work}
	r, ok := ChoosePlacement(s, dual)
	if !ok || r.L != 1500 || r.T != 300 || r.Width() != 960 || r.Height() != 636 {
		t.Fatalf("got %+v %v", r, ok)
	}
}

func TestChoosePlacement_MonitorOnTheLeftWithNegativeCoordinates(t *testing.T) {
	s := WinState{X: -1500, Y: 200, W: 640, H: 424, DPI: 96, Mon: dual[0].Work}
	r, ok := ChoosePlacement(s, dual)
	if !ok || r.L != -1500 || r.T != 200 || r.Width() != 640 {
		t.Fatalf("got %+v %v", r, ok)
	}
}

func TestChoosePlacement_UnpluggedMonitorFallsBackToMain(t *testing.T) {
	s := WinState{X: -1500, Y: 200, W: 640, H: 424, DPI: 96, Mon: dual[0].Work}
	only := []Monitor{dual[1]}
	r, ok := ChoosePlacement(s, only)
	if !ok || !inside(r, only[0]) {
		t.Fatalf("not on the remaining monitor: %+v", r)
	}
	// 640x424 at 100 % is 960x636 at 150 %
	if r.Width() != 960 || r.Height() != 636 {
		t.Fatalf("size not rescaled: %dx%d", r.Width(), r.Height())
	}
	// centred
	if r.L != (2560-960)/2 || r.T != (1400-636)/2 {
		t.Fatalf("not centred: %+v", r)
	}
}

func TestChoosePlacement_ResolutionShrunkWindowIsPulledBackIn(t *testing.T) {
	s := WinState{X: 2300, Y: 1300, W: 960, H: 636, DPI: 144, Mon: dual[1].Work}
	small := []Monitor{{Work: Rect{0, 0, 1366, 728}, DPI: 96, Primary: true}}
	r, ok := ChoosePlacement(s, small)
	if !ok || !inside(r, small[0]) {
		t.Fatalf("out of sight: %+v", r)
	}
}

func TestChoosePlacement_ScaleChangeKeepsTheCentre(t *testing.T) {
	// the same monitor, but its scale was changed from 150 % to 100 % in Windows settings
	s := WinState{X: 1000, Y: 400, W: 960, H: 636, DPI: 144, Mon: Rect{0, 0, 2560, 1400}}
	mons := []Monitor{{Work: Rect{0, 0, 2560, 1400}, DPI: 96, Primary: true}}
	r, ok := ChoosePlacement(s, mons)
	if !ok || r.Width() != 640 || r.Height() != 424 {
		t.Fatalf("size: %+v", r)
	}
	cx, cy := (r.L+r.R)/2, (r.T+r.B)/2
	if cx != 1480 || cy != 718 {
		t.Fatalf("centre moved to %d,%d", cx, cy)
	}
}

func TestChoosePlacement_MostlyOffScreenGoesBack(t *testing.T) {
	s := WinState{X: 2500, Y: 100, W: 960, H: 636, DPI: 144, Mon: dual[1].Work} // only 60 px of it left on screen
	r, ok := ChoosePlacement(s, dual)
	if !ok || !inside(r, dual[1]) {
		t.Fatalf("got %+v", r)
	}
}

func TestChoosePlacement_PartlyVisibleIsClampedFullyIn(t *testing.T) {
	s := WinState{X: 1900, Y: 1000, W: 960, H: 636, DPI: 144, Mon: dual[1].Work} // 660 of 960 px visible
	r, ok := ChoosePlacement(s, dual)
	if !ok || !inside(r, dual[1]) || r.Width() != 960 {
		t.Fatalf("got %+v", r)
	}
}

func TestChoosePlacement_RejectsGarbage(t *testing.T) {
	bad := []WinState{
		{},
		{X: 0, Y: 0, W: -5, H: 100, DPI: 96},
		{X: 0, Y: 0, W: 100000, H: 100, DPI: 96},
		{X: 9999999, Y: 0, W: 640, H: 424, DPI: 96},
		{X: 0, Y: 0, W: 50, H: 40, DPI: 96},
	}
	for i, s := range bad {
		if _, ok := ChoosePlacement(s, dual); ok {
			t.Fatalf("case %d accepted: %+v", i, s)
		}
	}
	if _, ok := ChoosePlacement(WinState{X: 0, Y: 0, W: 640, H: 424, DPI: 96}, nil); ok {
		t.Fatal("no monitors should mean no placement")
	}
	// a nonsense DPI is treated as 96, not trusted
	r, ok := ChoosePlacement(WinState{X: 10, Y: 10, W: 640, H: 424, DPI: 7}, []Monitor{{Work: Rect{0, 0, 1920, 1040}, DPI: 96, Primary: true}})
	if !ok || r.Width() != 640 {
		t.Fatalf("bad dpi: %+v %v", r, ok)
	}
}

func TestChoosePlacement_NeverLargerThanTheMonitor(t *testing.T) {
	s := WinState{X: 0, Y: 0, W: 4000, H: 2000, DPI: 96, Mon: Rect{0, 0, 3840, 2100}}
	small := []Monitor{{Work: Rect{0, 0, 1280, 700}, DPI: 96, Primary: true}}
	r, ok := ChoosePlacement(s, small)
	if !ok || !inside(r, small[0]) {
		t.Fatalf("got %+v", r)
	}
}

func TestChoosePlacement_AlwaysInsideSomeMonitor(t *testing.T) {
	layouts := [][]Monitor{dual, {dual[1]}, {dual[0]}, {{Work: Rect{0, 0, 1366, 728}, DPI: 96, Primary: true}}}
	for _, x := range []int32{-5000, -1900, -300, 0, 900, 2400, 2559, 8000} {
		for _, y := range []int32{-2000, -100, 0, 700, 1300, 5000} {
			s := WinState{X: x, Y: y, W: 960, H: 636, DPI: 144, Mon: dual[1].Work}
			for _, mons := range layouts {
				r, ok := ChoosePlacement(s, mons)
				if !ok {
					t.Fatalf("no placement for %d,%d", x, y)
				}
				fits := false
				for _, m := range mons {
					if inside(r, m) {
						fits = true
					}
				}
				if !fits {
					t.Fatalf("%d,%d on %v ended up out of sight: %+v", x, y, mons, r)
				}
			}
		}
	}
}

func TestDefaultPlacement(t *testing.T) {
	r, ok := DefaultPlacement(dual, 640, 424)
	if !ok || r.Width() != 960 || r.Height() != 636 || !inside(r, dual[1]) {
		t.Fatalf("got %+v %v", r, ok)
	}
	if _, ok := DefaultPlacement(nil, 640, 424); ok {
		t.Fatal("no monitors should mean no placement")
	}
}

func TestResizeForView_KeepsTheCentreAndStaysInside(t *testing.T) {
	cur := Rect{1000, 400, 1960, 1036} // 960x636 physical = 640x424 at 150 %
	r, ok := ResizeForView(cur, dual, ViewPresets["small"])
	if !ok || r.Width() != 240 || r.Height() != 270 { // 160x180 at 150 %
		t.Fatalf("size: %+v %v", r, ok)
	}
	if (r.L+r.R)/2 != 1480 || (r.T+r.B)/2 != 718 {
		t.Fatalf("the centre moved: %+v", r)
	}
	back, _ := ResizeForView(r, dual, ViewPresets["large"])
	if back.Width() != 960 || back.Height() != 636 || (back.L+back.R)/2 != 1480 {
		t.Fatalf("round trip: %+v", back)
	}
}

func TestResizeForView_NearAnEdgeItIsPushedBackIn(t *testing.T) {
	cur := Rect{1620, 900, 2540, 1520} // right at the bottom right of the main monitor
	r, ok := ResizeForView(cur, dual, ViewPresets["large"])
	if !ok || !inside(r, dual[1]) {
		t.Fatalf("got %+v", r)
	}
}

func TestResizeForView_UsesTheScaleOfTheMonitorUnderTheCentre(t *testing.T) {
	cur := Rect{-1500, 200, -900, 575} // on the left monitor, 100 %
	r, ok := ResizeForView(cur, dual, ViewPresets["large"])
	if !ok || r.Width() != 640 || r.Height() != 424 || !inside(r, dual[0]) {
		t.Fatalf("got %+v", r)
	}
}

func TestResizeForView_NeverBiggerThanTheMonitorAndRefusesNothingToWork(t *testing.T) {
	tiny := []Monitor{{Work: Rect{0, 0, 500, 300}, DPI: 96, Primary: true}}
	r, ok := ResizeForView(Rect{10, 10, 400, 200}, tiny, ViewPresets["large"])
	if !ok || !inside(r, tiny[0]) {
		t.Fatalf("got %+v", r)
	}
	if _, ok := ResizeForView(Rect{}, dual, ViewPresets["small"]); ok {
		t.Fatal("an empty window has nothing to resize")
	}
	if _, ok := ResizeForView(Rect{0, 0, 100, 100}, nil, ViewPresets["small"]); ok {
		t.Fatal("no monitors means no answer")
	}
}

func TestViewDipAndSizes(t *testing.T) {
	if ViewDip("small", nil) != ViewPresets["small"] || ViewDip("nonsense", nil) != ViewPresets["large"] {
		t.Fatal("defaults")
	}
	if got := ViewDip("small", map[string]DipSize{"small": {450, 280}}); got.W != 450 {
		t.Fatalf("your own size should win: %+v", got)
	}
	if got := ViewDip("small", map[string]DipSize{"small": {5, 5}}); got != ViewPresets["small"] {
		t.Fatalf("a silly saved size must be ignored: %+v", got)
	}
	c := cleanSizes(map[string]DipSize{"small": {450, 280}, "huge": {500, 300}, "large": {99999, 5}})
	if len(c) != 1 || c["small"].W != 450 {
		t.Fatalf("cleanSizes: %+v", c)
	}
	if d := DipOf(Rect{0, 0, 960, 636}, 144); d.W != 640 || d.H != 424 {
		t.Fatalf("DipOf: %+v", d)
	}
}

func TestStateFor_RecordsTheMonitorItIsOn(t *testing.T) {
	r := Rect{-1700, 100, -1060, 524}
	s := StateFor(r, 96, dual, false)
	if s.Mon != dual[0].Work || s.W != 640 || s.OnTop == nil || *s.OnTop {
		t.Fatalf("got %+v", s)
	}
}

func TestWinState_FileRoundTripAndGarbage(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "window.json")
	top := false
	want := WinState{X: -1500, Y: 200, W: 640, H: 424, DPI: 96, Mon: dual[0].Work, OnTop: &top}
	if err := SaveWinState(p, want); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".tmp"); err == nil {
		t.Fatal("temp file left behind")
	}
	got, ok := LoadWinState(p)
	if !ok || got.X != -1500 || got.OnTop == nil || *got.OnTop {
		t.Fatalf("round trip: %+v %v", got, ok)
	}
	os.WriteFile(p, []byte("{nope"), 0o600)
	if _, ok := LoadWinState(p); ok {
		t.Fatal("broken file accepted")
	}
	os.WriteFile(p, []byte(`{"x":0,"y":0,"w":99999999,"h":1,"dpi":96}`), 0o600)
	if _, ok := LoadWinState(p); ok {
		t.Fatal("absurd size accepted")
	}
	if _, ok := LoadWinState(filepath.Join(t.TempDir(), "missing.json")); ok {
		t.Fatal("missing file accepted")
	}
}
