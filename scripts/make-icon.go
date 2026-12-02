//go:build ignore

// Draws the pumpkin icon and writes it as a Windows .ico (16, 32, 48 and 256 pixels) and a 256 pixel png.
//
//	go run scripts/make-icon.go
//
// Everything is drawn in code, so the icon needs no image file as its source. Shapes are defined on a 32 x 32 grid and
// sampled 4 x 4 per pixel so the edges are smooth at any size.
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type rgba struct{ r, g, b, a float64 }

func inEllipse(x, y, cx, cy, rx, ry float64) bool {
	dx, dy := (x-cx)/rx, (y-cy)/ry
	return dx*dx+dy*dy <= 1
}

// eyeShape is a triangle: pointed at the top, wider towards the bottom, like a carved pumpkin eye.
func eyeShape(x, y, cx float64) bool { return y > 13.6 && y < 19 && math.Abs(x-cx) < (y-13.6)*0.62 }

// shade says what colour the point (x, y) of the 32 x 32 design has; alpha 0 is empty.
func shade(x, y float64) rgba {
	orange := rgba{240, 138, 30, 1}
	rib := rgba{156, 66, 8, 1}
	stem := rgba{107, 127, 44, 1}
	dark := rgba{42, 18, 6, 1}
	glow := rgba{255, 213, 74, 1}
	leaf := rgba{127, 174, 60, 1}

	eyeL := eyeShape(x, y, 10.5)
	eyeR := eyeShape(x, y, 21.5)
	mouth := y > 21.6 && y < 25.8 && x > 8.6 && x < 23.4 && math.Abs(x-16) < 7.4-(y-21.6)*0.6
	if eyeL || eyeR || mouth {
		return glow
	}
	// a thin dark rim around the lit shapes
	near := func(dx, dy float64) bool {
		xx, yy := x+dx, y+dy
		l := eyeShape(xx, yy, 10.5)
		r := eyeShape(xx, yy, 21.5)
		m := yy > 21.6 && yy < 25.8 && xx > 8.6 && xx < 23.4 && math.Abs(xx-16) < 7.4-(yy-21.6)*0.6
		return l || r || m
	}
	body := inEllipse(x, y, 16, 19, 14, 11.5)
	if body && (near(0.9, 0) || near(-0.9, 0) || near(0, 0.9) || near(0, -0.9)) {
		return dark
	}
	if x > 12.5 && x < 24 && y > 5 && y < 9.5 && inEllipse(x, y, 19, 8.5, 6.5, 3) && !(x < 15.5) {
		return leaf
	}
	if x > 14.4 && x < 17.8 && y > 3 && y < 9 {
		return stem
	}
	if body {
		if !inEllipse(x, y, 16, 19, 12.4, 10) {
			return rib
		}
		// two soft ribs
		if math.Abs(x-9) < 0.5 || math.Abs(x-23) < 0.5 {
			return rib
		}
		return orange
	}
	return rgba{}
}

func render(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	k := 32.0 / float64(size)
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					c := shade((float64(px)+(float64(sx)+0.5)/ss)*k, (float64(py)+(float64(sy)+0.5)/ss)*k)
					r += c.r * c.a
					g += c.g * c.a
					b += c.b * c.a
					a += c.a
				}
			}
			if a > 0 {
				img.SetRGBA(px, py, color.RGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(255 * a / (ss * ss))})
			}
		}
	}
	return img
}

func pngBytes(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func main() {
	sizes := []int{16, 32, 48, 256}
	var datas [][]byte
	for _, s := range sizes {
		datas = append(datas, pngBytes(render(s)))
	}
	var ico bytes.Buffer
	binary.Write(&ico, binary.LittleEndian, [3]uint16{0, 1, uint16(len(sizes))})
	offset := 6 + 16*len(sizes)
	for i, s := range sizes {
		w := byte(s)
		if s >= 256 {
			w = 0
		}
		ico.Write([]byte{w, w, 0, 0})
		binary.Write(&ico, binary.LittleEndian, [2]uint16{1, 32})
		binary.Write(&ico, binary.LittleEndian, uint32(len(datas[i])))
		binary.Write(&ico, binary.LittleEndian, uint32(offset))
		offset += len(datas[i])
	}
	for _, d := range datas {
		ico.Write(d)
	}
	out := filepath.Join("app", "specterscope", "build")
	must(os.WriteFile(filepath.Join(out, "windows", "icon.ico"), ico.Bytes(), 0o644))
	must(os.WriteFile(filepath.Join(out, "appicon.png"), datas[len(datas)-1], 0o644))
	println("wrote", filepath.Join(out, "windows", "icon.ico"), "and", filepath.Join(out, "appicon.png"))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
