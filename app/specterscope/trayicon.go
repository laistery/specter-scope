package main

// A small pumpkin for the tray, drawn in code so the program needs no image files.

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

func trayIconPNG() []byte {
	const n = 32
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	orange := color.RGBA{240, 138, 30, 255}
	rib := color.RGBA{156, 66, 8, 255}
	stem := color.RGBA{107, 127, 44, 255}
	dark := color.RGBA{42, 18, 6, 255}
	glow := color.RGBA{255, 213, 74, 255}

	inEllipse := func(x, y, cx, cy, rx, ry float64) bool {
		dx, dy := (x-cx)/rx, (y-cy)/ry
		return dx*dx+dy*dy <= 1
	}
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			switch {
			case fx > 14.5 && fx < 18 && fy > 3 && fy < 9: // stem
				img.SetRGBA(x, y, stem)
			case inEllipse(fx, fy, 16, 19, 14, 11.5):
				c := orange
				if inEllipse(fx, fy, 16, 19, 14, 11.5) && !inEllipse(fx, fy, 16, 19, 12.4, 10) {
					c = rib
				}
				// two eyes and a mouth, lit from inside
				if (fy > 13.6 && fy < 19 && math.Abs(fx-10.5) < (fy-13.6)*0.62) ||
					(fy > 13.6 && fy < 19 && math.Abs(fx-21.5) < (fy-13.6)*0.62) {
					c = glow
				}
				if fy > 22 && fy < 25.5 && fx > 9 && fx < 23 && math.Abs(fx-16) < 7-(fy-22)*0.6 {
					c = glow
				}
				img.SetRGBA(x, y, c)
			}
		}
	}
	// a dark rim around the lit shapes so they read at 16 pixels
	for y := 1; y < n-1; y++ {
		for x := 1; x < n-1; x++ {
			if img.RGBAAt(x, y) == glow {
				for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
					if p := img.RGBAAt(x+d[0], y+d[1]); p == orange || p == rib {
						img.SetRGBA(x+d[0], y+d[1], dark)
					}
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
