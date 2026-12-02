package main

import (
	"os"
	"testing"
)

// The real credential store, used only when SPECTER_KEYRING_TEST=1 is set (it writes and then removes one entry).
func TestOSKeyStoreRoundTrip(t *testing.T) {
	if os.Getenv("SPECTER_KEYRING_TEST") != "1" {
		t.Skip("set SPECTER_KEYRING_TEST=1 to test the real credential store")
	}
	k := osKeyStore{}
	const name = "selftest-gateway"
	_ = k.Delete(name)
	if _, ok := k.Get(name); ok {
		t.Fatal("the entry should not exist before the test")
	}
	if err := k.Set(name, "round-trip-key-42"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got, ok := k.Get(name)
	if !ok || got != "round-trip-key-42" {
		t.Fatalf("get after set: %q %v", got, ok)
	}
	if err := k.Delete(name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, ok := k.Get(name); ok {
		t.Fatal("the entry is still there after delete")
	}
}
