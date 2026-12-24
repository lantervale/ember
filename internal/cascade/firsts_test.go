package cascade //nolint:testpackage // tests where a first letter ends

import (
	"testing"
)

func TestAFirstLetterTakesThePunctuationRoundIt(t *testing.T) {
	for s, want := range map[string]string{
		"Hello":           "H",
		"  \n Hello":      "  \n H",
		`"Well," he said`: `"W`,
		"(a) first":       "(a)",
		"«Ça» va":         "«Ç",
		"7 lanterns":      "7",
		"éte":            "é",
		"... ":            "",
		"( x":             "( x",
		"   ":             "",
	} {
		if got := s[:letterEnd(s)]; got != want {
			t.Errorf("%q: %q, want %q", s, got, want)
		}
	}
}
