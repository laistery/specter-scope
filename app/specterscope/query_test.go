package main

import (
	"strings"
	"testing"
)

func TestExtraQuery(t *testing.T) {
	if extraQuery("motion=show&skin=cat") != "&motion=show&skin=cat" {
		t.Fatal("plain options should pass")
	}
	for _, bad := range []string{"", "a b", "x#y", "<script>", "a=\"b", "a=b\n", "../x", "a=b;c", strings.Repeat("a", 201), "é"} {
		if extraQuery(bad) != "" {
			t.Fatalf("%q should be dropped", bad)
		}
	}
}
