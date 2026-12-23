package font_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/ui/font"
	"github.com/lantervale/ember/ui/internal/fontfaces"
	"github.com/lantervale/ember/ui/style"
)

func TestAFaceIsTheEnginesOwn(t *testing.T) {
	face := font.Face{
		Family:   "Body",
		Sources:  []font.Source{{URL: "body.woff2"}},
		Ranges:   []font.Range{{Lo: 'a', Hi: 'z'}},
		Features: []font.Feature{{Tag: "liga", Value: 1}},
	}

	assert.IsType(t, fontfaces.Face{}, face)
}

func TestAPaletteIsTheEnginesOwn(t *testing.T) {
	palette := font.Palette{
		Name:      "--night",
		Families:  []string{"Icons"},
		Dark:      true,
		Overrides: []font.PaletteOverride{{Index: 2, Color: style.Color{R: 1, A: 1}}},
	}

	assert.IsType(t, fontfaces.Palette{}, palette)
}
