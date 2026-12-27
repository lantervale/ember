package css_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
)

func TestAColourNoOneSetIsReadAsTheColourItComputesTo(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]string{
		"background-color":          "#00000000",
		"border-top-color":          "#010203",
		"text-emphasis-color":       "#010203",
		"-webkit-text-fill-color":   "#010203",
		"-webkit-text-stroke-color": "#010203",
		"background-image":          "none",
		"box-shadow":                "none",
		"caret-color":               "auto",
	} {
		sheet, _ := css.Parse("t.css", "html { color: #040506 } p { color: #010203 }")
		assert.Equal(t, want, computedUnder(sheet, name), name)
	}

	bare, _ := css.Parse("t.css", "")
	assert.Equal(t, "#000000", computedUnder(bare, "color"), "color on a page that sets none")
}
