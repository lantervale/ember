package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/css"
	"github.com/lantervale/ember/geom"
	"github.com/lantervale/ember/html"
	"github.com/lantervale/ember/internal/usual"
)

// Floating vertical text of no height of its own breaks its lines at the height of its
// parent, lower or higher than the window, and at the window's where the parent has none.
func TestFloatingVerticalTextBreaksAtTheHeightOfItsParent(t *testing.T) {
	t.Parallel()

	for height, want := range map[string]geom.Vec2{
		"100px": {X: 20, Y: 100},
		"300px": {X: 10, Y: 130},
		"auto":  {X: 20, Y: 120},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { height: ` + height + `; }
			p { float: left; margin: 0; writing-mode: vertical-rl; font-size: 0; line-height: 0; }
			b { display: inline-block; vertical-align: top; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
		text := html.P(html.B(), html.B())
		doc.Body().Append(html.Section(text))
		doc.Layout(geom.V2(400, 120))

		box := doc.BorderBox(text)

		assert.InDelta(t, want.X, box.W, 0.01, height)
		assert.InDelta(t, want.Y, box.H, 0.01, height)
	}
}
