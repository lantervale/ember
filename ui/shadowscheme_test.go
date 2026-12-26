package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
	"github.com/lantervale/ember/ui"
)

// A text-shadow's system colour computes in its element's colour scheme,
// as box-shadow's: a dark element's Menu is the dark Menu, and a child
// inheriting a light parent's keeps the light one. From WPT's
// system-color-compute.
func TestATextShadowsSystemColourComputesInItsScheme(t *testing.T) {
	sheet := `.parent {
	color-scheme: light;
}

.child {
	color-scheme: dark;
}

.specified {
	box-shadow: 2px 2px Menu;
	text-shadow: 2px 2px Menu;
}

.inherit {
	box-shadow: inherit;
	text-shadow: inherit;
}`
	doc := usual.Document(ui.BrowserSheets(), css.CSS(sheet))
	specified := html.Div(ui.Class("specified", "child"))
	inherited := html.Div(ui.Class("inherit", "child"))
	parent := html.Div(ui.Class("specified", "parent"), specified, inherited)
	doc.Body().Append(parent)

	doc.Layout(geom.V2(800, 600))

	for _, name := range []string{"box-shadow", "text-shadow"} {
		dark, _ := css.ComputedValue(doc, specified, name)
		light, _ := css.ComputedValue(doc, inherited, name)
		assert.NotEqual(t, light, dark, "%s: the dark child's own Menu and the light one it inherits", name)
	}
}
