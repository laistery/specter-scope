package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestTrayIconIsAValidPNGWithContent(t *testing.T) {
	b := trayIconPNG()
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Fatalf("size %v", img.Bounds())
	}
	opaque := 0
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				opaque++
			}
		}
	}
	if opaque < 300 || opaque > 900 {
		t.Fatalf("unexpected number of painted pixels: %d", opaque)
	}
	if len(b) > 4096 {
		t.Fatalf("icon too large: %d bytes", len(b))
	}
}
