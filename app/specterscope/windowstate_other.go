//go:build !windows

package main

func resetWindowPlacement(h uintptr, dipW, dipH int32) {}

// Position memory is Windows-only for now; elsewhere the window just opens where the system puts it.
func startWindowMemory(path string, hwnd func() uintptr, getView func() string, onTop func() bool, setOnTop func(bool)) *WindowMemory {
	return &WindowMemory{Save: func() {}, SetView: func(string) {}}
}
