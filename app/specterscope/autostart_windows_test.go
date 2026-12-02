//go:build windows

package main

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

// The tests use a throw-away key of their own, never the real Run key.
const testKey = `Software\SpecterScopeTest\Run`

func cleanup() {
	registry.DeleteKey(registry.CURRENT_USER, testKey)
	registry.DeleteKey(registry.CURRENT_USER, `Software\SpecterScopeTest`)
}

func TestAutostart_OnOffAndQuoting(t *testing.T) {
	cleanup()
	defer cleanup()
	exe := `C:\Program Files\Specter Scope\specterscope.exe`
	if autostartIsOn(testKey, "X", exe) {
		t.Fatal("on before it was set")
	}
	if err := autostartSet(testKey, "X", exe, true); err != nil {
		t.Fatal(err)
	}
	if !autostartIsOn(testKey, "X", exe) {
		t.Fatal("not on after setting")
	}
	k, _ := registry.OpenKey(registry.CURRENT_USER, testKey, registry.QUERY_VALUE)
	v, _, _ := k.GetStringValue("X")
	k.Close()
	if v != `"`+exe+`"` {
		t.Fatalf("the path must be quoted, got %q", v)
	}
	if autostartIsOn(testKey, "X", `C:\Other\thing.exe`) {
		t.Fatal("a different program counted as on")
	}
	if err := autostartSet(testKey, "X", exe, false); err != nil {
		t.Fatal(err)
	}
	if autostartIsOn(testKey, "X", exe) {
		t.Fatal("still on after turning off")
	}
	if err := autostartSet(testKey, "X", exe, false); err != nil {
		t.Fatalf("turning off twice must not fail: %v", err)
	}
	if err := autostartSet(testKey, "X", "", true); err == nil {
		t.Fatal("an empty path must be refused")
	}
}

func TestQuotedPath_StripsStrayQuotes(t *testing.T) {
	if got := quotedPath(`C:\a"b\c.exe`); got != `"C:\ab\c.exe"` {
		t.Fatalf("got %s", got)
	}
}
