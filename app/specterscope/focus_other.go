//go:build !windows

package main

func foregroundWindow() uintptr { return 0 }

func giveFocusBack(prev uintptr, mine func() uintptr, clicked func() bool) {}
