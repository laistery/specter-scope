package main

// The skins and colour variants as the right-click menu lists them. The page owns the real definitions;
// a test reads the page and fails if this list and the page ever disagree.

type VariantInfo struct{ ID, Name string }
type SkinInfo struct {
	ID, Name string
	Variants []VariantInfo
}

var SkinCatalog = []SkinInfo{
	{"pumpkin", "Pumpkin doll", []VariantInfo{{"orange", "Orange"}, {"white", "White"}, {"blue", "Blue"}, {"cursed", "Cursed"}}},
	{"cat", "Black cat", []VariantInfo{{"black", "Black"}, {"white", "White"}, {"tabby", "Tabby"}, {"violet", "Violet"}}},
	{"mummy", "Mummy", []VariantInfo{{"linen", "Linen"}, {"gold", "Gold"}, {"frost", "Frost"}, {"blood", "Blood"}}},
	{"gingerbread", "Gingerbread man", []VariantInfo{{"classic", "Classic"}, {"chocolate", "Chocolate"}, {"matcha", "Matcha"}, {"berry", "Strawberry"}}},
}

var MotionCatalog = []VariantInfo{{"calm", "Calm"}, {"lively", "Lively"}, {"show", "Show"}}

// The two views. Their sizes are in windowstate.go (ViewPresets).
var ViewCatalog = []VariantInfo{{"large", "Large"}, {"small", "Small"}}

func viewOf(l Look) string {
	if ValidView(l.View) {
		return l.View
	}
	return DefaultView
}

const DefaultSkinID = "pumpkin"

func findSkin(id string) (SkinInfo, bool) {
	for _, s := range SkinCatalog {
		if s.ID == id {
			return s, true
		}
	}
	return SkinInfo{}, false
}
