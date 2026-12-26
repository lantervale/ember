package css //nolint:testpackage // reads the package's specified forms

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestASpecifiedFontSaysWhatItSetsInOrder(t *testing.T) {
	for value, want := range map[string]string{
		"normal medium/normal sans-serif":                  "medium sans-serif",
		"bold normal small-caps italic 10px/1.2 serif":     "italic small-caps bold 10px / 1.2 serif",
		"condensed oblique 20%/calc(120% + 1.2em) cursive": "oblique condensed 20% / calc(120% + 1.2em) cursive",
		"normal normal normal normal larger monospace":     "larger monospace",
	} {
		assert.Equal(t, want, Specified("font", componentsOf(value)), "font: %s", value)
	}
}

func TestASpecifiedSystemFontIsItsKeyword(t *testing.T) {
	assert.Equal(t, "message-box", Specified("font", componentsOf("Message-Box")))
}
