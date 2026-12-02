//go:build windows

package main

import "testing"

func TestAnchoredLParam(t *testing.T) {
	// MAKELPARAM keeps each coordinate in a signed 16-bit half; negative screen points (a monitor to the left) must survive.
	cases := [][2]int32{{0, 0}, {100, 200}, {4516, 516}, {-300, 40}, {50, -700}, {-1, -1}}
	for _, c := range cases {
		lp := anchoredLParam(c[0], c[1])
		x := int32(int16(lp & 0xFFFF))
		y := int32(int16((lp >> 16) & 0xFFFF))
		if x != c[0] || y != c[1] {
			t.Fatalf("round trip of %v gave %d,%d", c, x, y)
		}
	}
}

func TestNeedsAnchor(t *testing.T) {
	if !needsAnchor(wmNCLButtonDown, htCaption, 0) {
		t.Fatal("zero-lParam caption press must be fixed")
	}
	for ht := uintptr(htLeft); ht <= htBottomRight; ht++ {
		if !needsAnchor(wmNCLButtonDown, ht, 0) {
			t.Fatalf("zero-lParam edge press %d must be fixed", ht)
		}
	}
	if needsAnchor(wmNCLButtonDown, htCaption, 12345) {
		t.Fatal("a press that already has a point must be left alone")
	}
	if needsAnchor(0x0200, htCaption, 0) {
		t.Fatal("other messages must be left alone")
	}
	if needsAnchor(wmNCLButtonDown, 1, 0) {
		t.Fatal("client-area presses must be left alone")
	}
}
