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
// parent without its own margins, lower or higher than the window, and at the window's where
// the parent has none.
func TestFloatingVerticalTextBreaksAtTheHeightOfItsParent(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		height, margin string
		want           geom.Vec2
	}{
		{height: "100px", margin: "0", want: geom.V2(20, 100)},
		{height: "300px", margin: "0", want: geom.V2(10, 130)},
		{height: "auto", margin: "0", want: geom.V2(20, 120)},
		{height: "140px", margin: "15px 0", want: geom.V2(20, 110)},
		{height: "auto", margin: "15px 0", want: geom.V2(20, 90)},
	} {
		doc := usual.Document(css.CSS(`
			body { margin: 0; }
			section { height: ` + c.height + `; }
			p { float: left; margin: ` + c.margin + `; writing-mode: vertical-rl; font-size: 0; line-height: 0; }
			b { display: inline-block; vertical-align: top; width: 10px; height: 60px; }
			b + b { height: 70px; }
		`))
		text := html.P(html.B(), html.B())
		doc.Body().Append(html.Section(text))
		doc.Layout(geom.V2(400, 120))

		box := doc.BorderBox(text)

		assert.InDelta(t, c.want.X, box.W, 0.01, c.height)
		assert.InDelta(t, c.want.Y, box.H, 0.01, c.height)
	}
}
