package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

func computedFont(t *testing.T, declarations string) string {
	t.Helper()
	box := html.Div(css.Style(declarations))
	d := usual.Document()
	d.Body().Append(box)
	d.Layout(geom.V2(800, 600))

	value, _ := css.ComputedValue(d, box, "font")

	return value
}

func TestAComputedFontSaysWhatIsNotNormal(t *testing.T) {
	for _, c := range []struct{ declared, want string }{
		{"font: 20px serif", "20px serif"},
		{"font: normal normal 10px/normal monospace", "10px monospace"},
		{"font: italic small-caps condensed 12px/1.5 cursive", "italic small-caps condensed 12px / 1.5 cursive"},
		{"font: 12px serif; font-stretch: 80%", ""},
		{"font: 12px serif; font-kerning: none", ""},
		{"font: 12px serif; font-variant-caps: all-small-caps", ""},
	} {
		got := computedFont(t, c.declared)

		assert.Equal(t, c.want, got, c.declared)
	}
}
