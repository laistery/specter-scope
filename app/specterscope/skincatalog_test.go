package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func readPage(t *testing.T) string {
	b, err := os.ReadFile("frontend/dist/index.html")
	if err != nil {
		t.Skip("page not built yet: " + err.Error())
	}
	return string(b)
}

// The menu lists skins and colours by name; the page decides what exists. They must agree.
func TestSkinCatalogMatchesThePage(t *testing.T) {
	page := readPage(t)

	order := regexp.MustCompile(`var SKIN_ORDER = \[([^\]]*)\]`).FindStringSubmatch(page)
	if order == nil {
		t.Fatal("SKIN_ORDER not found in the page")
	}
	var pageIDs []string
	for _, m := range regexp.MustCompile(`'([a-z]+)'`).FindAllStringSubmatch(order[1], -1) {
		pageIDs = append(pageIDs, m[1])
	}
	var goIDs []string
	for _, s := range SkinCatalog {
		goIDs = append(goIDs, s.ID)
	}
	if strings.Join(pageIDs, ",") != strings.Join(goIDs, ",") {
		t.Fatalf("skin order differs: page %v, menu %v", pageIDs, goIDs)
	}

	for _, s := range SkinCatalog {
		name := regexp.MustCompile(`id: '` + s.ID + `', name: '([^']+)'`).FindStringSubmatch(page)
		if name == nil || name[1] != s.Name {
			t.Fatalf("name of %s: page %v, menu %q", s.ID, name, s.Name)
		}
		block := regexp.MustCompile(`(?s)\n  ` + s.ID + `: \[(.*?)\n  \]`).FindStringSubmatch(page)
		if block == nil {
			t.Fatalf("no VARIANTS block for %s", s.ID)
		}
		var got []VariantInfo
		for _, m := range regexp.MustCompile(`id: '([a-z]+)', name: '([^']+)'`).FindAllStringSubmatch(block[1], -1) {
			got = append(got, VariantInfo{m[1], m[2]})
		}
		if len(got) != len(s.Variants) {
			t.Fatalf("%s: page has %d variants, menu %d", s.ID, len(got), len(s.Variants))
		}
		for i := range got {
			if got[i] != s.Variants[i] {
				t.Fatalf("%s variant %d: page %+v, menu %+v", s.ID, i, got[i], s.Variants[i])
			}
		}
	}

	m := regexp.MustCompile(`var MOTIONS = \[([^\]]*)\]`).FindStringSubmatch(page)
	if m == nil {
		t.Fatal("MOTIONS not found")
	}
	for _, c := range MotionCatalog {
		if !strings.Contains(m[1], "'"+c.ID+"'") {
			t.Fatalf("motion %s missing from the page", c.ID)
		}
	}

	v := regexp.MustCompile(`var VIEWS = \[([^\]]*)\]`).FindStringSubmatch(page)
	if v == nil {
		t.Fatal("VIEWS not found in the page")
	}
	if len(ViewCatalog) != len(ViewPresets) {
		t.Fatalf("the menu lists %d views, the window knows %d", len(ViewCatalog), len(ViewPresets))
	}
	for _, c := range ViewCatalog {
		if !strings.Contains(v[1], "'"+c.ID+"'") {
			t.Fatalf("view %s missing from the page", c.ID)
		}
		if !ValidView(c.ID) {
			t.Fatalf("view %s has no window size", c.ID)
		}
	}
}

// Menu items build a line of JavaScript out of these names, so they must be plain lowercase words.
func TestCatalogNamesAreSafeToPutInScript(t *testing.T) {
	safe := regexp.MustCompile(`^[a-z]{1,16}$`)
	for _, s := range SkinCatalog {
		if !safe.MatchString(s.ID) {
			t.Fatalf("unsafe skin id %q", s.ID)
		}
		for _, v := range s.Variants {
			if !safe.MatchString(v.ID) {
				t.Fatalf("unsafe variant id %q", v.ID)
			}
		}
	}
	for _, c := range MotionCatalog {
		if !safe.MatchString(c.ID) {
			t.Fatalf("unsafe motion id %q", c.ID)
		}
	}
	for _, c := range ViewCatalog {
		if !safe.MatchString(c.ID) {
			t.Fatalf("unsafe view id %q", c.ID)
		}
	}
	if _, ok := findSkin(DefaultSkinID); !ok {
		t.Fatal("default skin is not in the catalog")
	}
}
