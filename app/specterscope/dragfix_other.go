//go:build !windows

package main

// The zero-lParam drag problem only exists in Wails' Windows backend.
func installDragFixWhenReady(native func() uintptr) {}
